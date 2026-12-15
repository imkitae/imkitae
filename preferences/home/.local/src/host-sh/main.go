package main

import (
	"bufio"
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const (
	tmuxSocket     = "host-sh"
	maxOut         = 8000 // 토큰 절약용 출력 상한(바이트)
	headKeep       = 2000 // 앞부분 유지 바이트
	tailKeep       = 6000 // 뒷부분(에러/프롬프트) 우선 유지 바이트
	defaultWaitMs  = 5000 // 5초 기본 핑퐁 간격
	maxCaptureRows = 500
)

type rpcReq struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type rpcRes struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcErr         `json:"error,omitempty"`
}

type rpcErr struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func send(enc *json.Encoder, res rpcRes) { _ = enc.Encode(res) }

// trunc keeps head (2KB) + tail (6KB) so final errors and interactive prompts are never lost.
func trunc(s string) string {
	if len(s) <= maxOut {
		return s
	}
	omitted := len(s) - headKeep - tailKeep
	return s[:headKeep] + fmt.Sprintf("\n...[truncated %d bytes]...\n", omitted) + s[len(s)-tailKeep:]
}

func newSessionID() string {
	b := make([]byte, 3)
	_, _ = rand.Read(b)
	return "s_" + hex.EncodeToString(b)
}

func sessionPaths(id string) (cmdFile, wrapFile, exitFile, chanName string) {
	tmp := os.TempDir()
	cmdFile = filepath.Join(tmp, "host-sh-"+id+".cmd.zsh")
	wrapFile = filepath.Join(tmp, "host-sh-"+id+".wrap.zsh")
	exitFile = filepath.Join(tmp, "host-sh-"+id+".exit")
	chanName = "done_" + id
	return
}

func cleanupSession(id string) {
	_ = exec.Command("tmux", "-L", tmuxSocket, "kill-session", "-t", id).Run()
	cmdFile, wrapFile, exitFile, _ := sessionPaths(id)
	_ = os.Remove(cmdFile)
	_ = os.Remove(wrapFile)
	_ = os.Remove(exitFile)
}

func sessionExists(id string) bool {
	return exec.Command("tmux", "-L", tmuxSocket, "has-session", "-t", id).Run() == nil
}

func capturePane(id string) string {
	out, err := exec.Command(
		"tmux", "-L", tmuxSocket, "capture-pane",
		"-t", id, "-p", "-J", "-S", fmt.Sprintf("-%d", maxCaptureRows),
	).Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

func readExitCode(exitFile string) (int, bool) {
	b, err := os.ReadFile(exitFile)
	if err != nil {
		return 0, false
	}
	rc, err := strconv.Atoi(strings.TrimSpace(string(b)))
	if err != nil {
		return 1, true
	}
	return rc, true
}

func waitForDone(id string, waitMs int) bool {
	if waitMs <= 0 {
		waitMs = defaultWaitMs
	}
	_, _, exitFile, chanName := sessionPaths(id)
	if _, ok := readExitCode(exitFile); ok {
		return true
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(waitMs)*time.Millisecond)
	defer cancel()

	cmd := exec.CommandContext(ctx, "tmux", "-L", tmuxSocket, "wait-for", chanName)
	err := cmd.Run()
	if err == nil {
		return true
	}
	if _, ok := readExitCode(exitFile); ok {
		return true
	}
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return false
	}
	// If tmux server/session disappeared unexpectedly, treat as done.
	return !sessionExists(id)
}

func sendInput(id, input string) error {
	if input == "\x03" {
		return exec.Command("tmux", "-L", tmuxSocket, "send-keys", "-t", id, "C-c").Run()
	}
	if input == "\x04" {
		return exec.Command("tmux", "-L", tmuxSocket, "send-keys", "-t", id, "C-d").Run()
	}

	parts := strings.Split(input, "\n")
	for i, part := range parts {
		if part != "" {
			if err := exec.Command("tmux", "-L", tmuxSocket, "send-keys", "-t", id, "-l", "--", part).Run(); err != nil {
				return err
			}
		}
		if i < len(parts)-1 {
			if err := exec.Command("tmux", "-L", tmuxSocket, "send-keys", "-t", id, "Enter").Run(); err != nil {
				return err
			}
		}
	}
	return nil
}

func formatRunning(id, output string) string {
	var sb strings.Builder
	fmt.Fprintf(&sb, "STATUS: running (NOT FINISHED — process is still alive in tmux) | session_id=%s\n", id)
	sb.WriteString("NEXT: Do NOT treat this command as finished. Inspect OUTPUT below, then choose one:\n")
	fmt.Fprintf(&sb, "  - Wait another 5s (or pass wait_ms): sh(session_id=%q)\n", id)
	fmt.Fprintf(&sb, "  - Send interactive input:            sh(session_id=%q, input=\"<reply>\\n\")  (use \"\\x03\" for Ctrl-C)\n", id)
	fmt.Fprintf(&sb, "  - Terminate session:                 sh(session_id=%q, kill=true)\n", id)
	fmt.Fprintf(&sb, "  - User manual attach (passwords/MFA): tmux -L %s attach -t %s", tmuxSocket, id)
	if output != "" {
		sb.WriteString("\nOUTPUT:\n")
		sb.WriteString(trunc(output))
	}
	return sb.String()
}

func formatDone(exitCode int, output string) string {
	var sb strings.Builder
	fmt.Fprintf(&sb, "STATUS: done | exit=%d", exitCode)
	if output != "" {
		sb.WriteString("\nOUTPUT:\n")
		sb.WriteString(trunc(output))
	}
	return sb.String()
}

func startCommand(cmdStr, cwd string, waitMs int) (bool, string) {
	if _, err := exec.LookPath("tmux"); err != nil {
		return true, "[TMUX_NOT_FOUND] tmux is required (install via: brew install tmux)"
	}

	if cwd == "" {
		if home, err := os.UserHomeDir(); err == nil {
			cwd = home
		}
	}

	id := newSessionID()
	cmdFile, wrapFile, exitFile, chanName := sessionPaths(id)

	if err := os.WriteFile(cmdFile, []byte(cmdStr+"\n"), 0600); err != nil {
		return true, fmt.Sprintf("[EXEC_ERROR] write cmd file: %v", err)
	}

	// Run with minimal fast PATH (avoid slow interactive oh-my-zsh/p10k/nvm.sh startup),
	// add default nvm node bin and ~/.zshrc.local if present, signal wait-for on completion,
	// then hold pane via ack channel until capture-pane completes.
	wrapScript := fmt.Sprintf(`#!/bin/zsh
export PATH="$HOME/bin:$HOME/.local/bin:$HOME/go/bin:/opt/homebrew/bin:/usr/local/bin:$PATH"
if [ -d "$HOME/.nvm/versions/node" ]; then
  _nvm_def=""
  [ -f "$HOME/.nvm/alias/default" ] && _nvm_def=$(<"$HOME/.nvm/alias/default")
  _nvm_bins=("$HOME/.nvm/versions/node/"*/bin(Nn) "$HOME/.nvm/versions/node/v${_nvm_def#v}"*/bin(Nn))
  (( ${#_nvm_bins} )) && export PATH="${_nvm_bins[-1]}:$PATH"
fi
[ -f "$HOME/.zshrc.local" ] && source "$HOME/.zshrc.local"
export GIT_TERMINAL_PROMPT=0
export SSH_ASKPASS_REQUIRE=never
/bin/zsh %q
rc=$?
printf '%%d' "$rc" > %q
tmux -L %q wait-for -S %q 2>/dev/null || true
tmux -L %q wait-for %q 2>/dev/null || true
`, cmdFile, exitFile, tmuxSocket, chanName, tmuxSocket, "ack_"+id)

	if err := os.WriteFile(wrapFile, []byte(wrapScript), 0700); err != nil {
		_ = os.Remove(cmdFile)
		return true, fmt.Sprintf("[EXEC_ERROR] write wrapper: %v", err)
	}

	out, err := exec.Command(
		"tmux", "-L", tmuxSocket, "-f", "/dev/null",
		"new-session", "-d", "-s", id, "-c", cwd,
		"/bin/zsh", wrapFile,
	).CombinedOutput()
	if err != nil {
		cleanupSession(id)
		return true, fmt.Sprintf("[EXEC_ERROR] tmux new-session failed: %v (%s)", err, strings.TrimSpace(string(out)))
	}

	return awaitOrDetach(id, waitMs)
}

func continueSession(id, input string, kill bool, waitMs int) (bool, string) {
	if !sessionExists(id) {
		cleanupSession(id)
		return true, fmt.Sprintf("[SESSION_NOT_FOUND] session_id=%s does not exist (already finished or killed)", id)
	}

	if kill {
		out := capturePane(id)
		cleanupSession(id)
		res := fmt.Sprintf("STATUS: killed | session_id=%s", id)
		if out != "" {
			res += "\nOUTPUT:\n" + trunc(out)
		}
		return false, res
	}

	if input != "" {
		if err := sendInput(id, input); err != nil {
			return true, fmt.Sprintf("[SEND_ERROR] failed to send input to %s: %v", id, err)
		}
	}

	return awaitOrDetach(id, waitMs)
}

func awaitOrDetach(id string, waitMs int) (bool, string) {
	_, _, exitFile, _ := sessionPaths(id)
	done := waitForDone(id, waitMs)
	output := capturePane(id)

	if !done {
		return false, formatRunning(id, output)
	}

	rc, ok := readExitCode(exitFile)
	if !ok {
		rc = 0
	}
	cleanupSession(id)
	return rc != 0, formatDone(rc, output)
}

func main() {
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(make([]byte, 64*1024), 10*1024*1024) // 최대 10MB 요청 지원
	enc := json.NewEncoder(os.Stdout)

	for sc.Scan() {
		line := bytes.TrimSpace(sc.Bytes())
		if len(line) == 0 {
			continue
		}
		var req rpcReq
		if err := json.Unmarshal(line, &req); err != nil || len(req.ID) == 0 {
			continue // 파싱 실패 또는 notification 무시
		}

		switch req.Method {
		case "initialize":
			var p struct {
				ProtocolVersion string `json:"protocolVersion"`
			}
			_ = json.Unmarshal(req.Params, &p)
			if p.ProtocolVersion == "" {
				p.ProtocolVersion = "2024-11-05"
			}
			send(enc, rpcRes{
				JSONRPC: "2.0", ID: req.ID,
				Result: map[string]any{
					"protocolVersion": p.ProtocolVersion,
					"capabilities":    map[string]any{"tools": map[string]any{}},
					"serverInfo":      map[string]string{"name": "host-sh", "version": "2.1.0"},
				},
			})

		case "tools/list":
			send(enc, rpcRes{
				JSONRPC: "2.0", ID: req.ID,
				Result: map[string]any{
					"tools": []map[string]any{
						{
							"name": "sh",
							"description": "Execute non-destructive commands in the user's unsandboxed local macOS zsh shell via an isolated tmux session (full user PATH, Homebrew, SSH keys, gh/AWS/K8s configs, and local filesystem). " +
								"Use this instead of a sandboxed shell when a command needs SSH, auth, network, or local tools (gh, ssh, aws, kubectl, docker, brew, go) or access outside connected folders. " +
								"SAFETY GUARD: Critical irreversible commands (permanent file deletion such as rm/unlink/shred/find -delete/rsync --delete, disk/power ops, kubectl/helm delete, aws/gcloud/gsutil/gh delete, terraform destroy, DB DROP/TRUNCATE/FLUSH) are BLOCKED here — use 'sh_destructive' for those so the user is prompted to approve. Recoverable/ephemeral workflows (git, docker/podman, brew) are allowed here. " +
								"PING-PONG PROTOCOL: Each call waits up to wait_ms (default 5000ms). " +
								"If the command finishes in time, returns 'STATUS: done | exit=<code>' and auto-cleans the session. " +
								"If still running after wait_ms, the process stays ALIVE and returns 'STATUS: running | session_id=<id>' with the latest terminal output. " +
								"NEVER assume 'STATUS: running' means finished: inspect OUTPUT, then either call sh(session_id) to wait another 5s, call sh(session_id, input=\"...\\n\") if waiting on an interactive prompt (ask the user first for sensitive/confirm prompts), or call sh(session_id, kill=true) to abort. " +
								"Output is truncated to 8KB (2KB head + 6KB tail). Prefer dedicated file/git tools for routine file reads/edits.",
							"annotations": map[string]any{
								"title":           "Host Shell (Safe)",
								"readOnlyHint":    false,
								"destructiveHint": false,
								"idempotentHint":  false,
								"openWorldHint":   true,
							},
							"inputSchema": map[string]any{
								"type": "object",
								"properties": map[string]any{
									"cmd":        map[string]string{"type": "string", "description": "Non-destructive shell command to start in a new session (omit when continuing an existing session_id)."},
									"session_id": map[string]string{"type": "string", "description": "Existing session_id from a 'STATUS: running' response to wait, send input, or kill."},
									"input":      map[string]string{"type": "string", "description": "Text to type into an existing session_id (include '\\n' to press Enter; '\\x03' for Ctrl-C; '\\x04' for Ctrl-D)."},
									"kill":       map[string]string{"type": "boolean", "description": "If true with session_id, immediately terminate and clean up the session."},
									"cwd":        map[string]string{"type": "string", "description": "Absolute working directory for a new cmd (defaults to user home directory)."},
									"wait_ms":    map[string]string{"type": "number", "description": "Max milliseconds to wait before returning a running snapshot (default 5000)."},
								},
							},
						},
						{
							"name": "sh_destructive",
							"description": "Execute critical, irreversible commands (permanent file deletion such as rm/unlink/shred/find -delete/rsync --delete, disk/power ops, kubectl/helm delete, aws/gcloud/gsutil/gh delete, terraform destroy, DB DROP/TRUNCATE/FLUSH) in the user's host macOS zsh shell. " +
								"Intended to be configured as 'Ask' in MCP clients so the user explicitly reviews and approves before execution. " +
								"Always provide a clear, concise 'reason' describing what will be deleted or irreversibly modified. " +
								"Uses the same 5s ping-pong tmux protocol; if a command returns 'STATUS: running | session_id=<id>', continue polling or aborting via sh(session_id=...).",
							"annotations": map[string]any{
								"title":           "Host Shell (Destructive)",
								"readOnlyHint":    false,
								"destructiveHint": true,
								"idempotentHint":  false,
								"openWorldHint":   true,
							},
							"inputSchema": map[string]any{
								"type":     "object",
								"required": []string{"cmd", "reason"},
								"properties": map[string]any{
									"cmd":     map[string]string{"type": "string", "description": "Destructive or irreversible shell command to execute after user confirmation."},
									"reason":  map[string]string{"type": "string", "description": "Short explanation of what will be deleted or irreversibly changed and why (shown to the user for approval)."},
									"cwd":     map[string]string{"type": "string", "description": "Absolute working directory for the command (defaults to user home directory)."},
									"wait_ms": map[string]string{"type": "number", "description": "Max milliseconds to wait before returning a running snapshot (default 5000)."},
								},
							},
						},
					},
				},
			})

		case "tools/call":
			var p struct {
				Name      string `json:"name"`
				Arguments struct {
					Cmd       string `json:"cmd"`
					Reason    string `json:"reason"`
					SessionID string `json:"session_id"`
					Input     string `json:"input"`
					Kill      bool   `json:"kill"`
					Cwd       string `json:"cwd"`
					WaitMs    int    `json:"wait_ms"`
				} `json:"arguments"`
			}
			if err := json.Unmarshal(req.Params, &p); err != nil || (p.Name != "sh" && p.Name != "sh_destructive") {
				send(enc, rpcRes{
					JSONRPC: "2.0", ID: req.ID,
					Result: map[string]any{
						"isError": true,
						"content": []map[string]string{{"type": "text", "text": "[INVALID_ARGS] invalid tool call"}},
					},
				})
				continue
			}

			var isErr bool
			var text string
			switch p.Name {
			case "sh":
				switch {
				case p.Arguments.SessionID != "":
					isErr, text = continueSession(p.Arguments.SessionID, p.Arguments.Input, p.Arguments.Kill, p.Arguments.WaitMs)
				case p.Arguments.Cmd != "":
					if m := CheckDestructive(p.Arguments.Cmd); m != nil {
						isErr = true
						text = fmt.Sprintf(
							"[DESTRUCTIVE_BLOCKED] Command blocked by safety guard (%s: %s). "+
								"Re-run this command using 'sh_destructive' with a brief 'reason' so the user can review and approve it.",
							m.Rule, m.Detail,
						)
					} else {
						isErr, text = startCommand(p.Arguments.Cmd, p.Arguments.Cwd, p.Arguments.WaitMs)
					}
				default:
					isErr = true
					text = "[INVALID_ARGS] either cmd (new session) or session_id (existing session) is required"
				}

			case "sh_destructive":
				if p.Arguments.Cmd == "" {
					isErr = true
					text = "[INVALID_ARGS] cmd is required for sh_destructive"
				} else {
					isErr, text = startCommand(p.Arguments.Cmd, p.Arguments.Cwd, p.Arguments.WaitMs)
				}
			}

			send(enc, rpcRes{
				JSONRPC: "2.0", ID: req.ID,
				Result: map[string]any{
					"isError": isErr,
					"content": []map[string]string{{"type": "text", "text": text}},
				},
			})

		default:
			send(enc, rpcRes{
				JSONRPC: "2.0", ID: req.ID,
				Error:   &rpcErr{Code: -32601, Message: "Method not found: " + req.Method},
			})
		}
	}
}
