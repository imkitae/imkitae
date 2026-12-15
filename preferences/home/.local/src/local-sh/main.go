package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

const (
	maxOut         = 8000 // 토큰 절약용 출력 상한(바이트)
	defaultTimeout = 30000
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

func trunc(s string) string {
	if len(s) <= maxOut {
		return s
	}
	return s[:maxOut] + fmt.Sprintf("\n...[truncated %d bytes]", len(s)-maxOut)
}

func runShell(cmdStr, cwd string, timeoutMs int) (bool, string) {
	if timeoutMs <= 0 {
		timeoutMs = defaultTimeout
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(timeoutMs)*time.Millisecond)
	defer cancel()

	cmd := exec.CommandContext(ctx, "/bin/zsh", "-lc", cmdStr)
	if cwd != "" {
		cmd.Dir = cwd
	} else if home, err := os.UserHomeDir(); err == nil {
		cmd.Dir = home
	}
	cmd.Env = append(os.Environ(),
		"GIT_TERMINAL_PROMPT=0",
		"SSH_ASKPASS_REQUIRE=never",
	)

	var outBuf, errBuf bytes.Buffer
	cmd.Stdout = &outBuf
	cmd.Stderr = &errBuf

	err := cmd.Run()
	timedOut := errors.Is(ctx.Err(), context.DeadlineExceeded)
	exitCode := 0
	isErr := false

	if err != nil {
		isErr = true
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			exitCode = exitErr.ExitCode()
		} else if !timedOut {
			return true, fmt.Sprintf("[EXEC_ERROR] %v", err)
		} else {
			exitCode = -1
		}
	}

	header := fmt.Sprintf("exit=%d", exitCode)
	if timedOut {
		header += " (TIMEOUT)"
	}

	parts := []string{header}
	if s := strings.TrimSpace(outBuf.String()); s != "" {
		parts = append(parts, "STDOUT:\n"+trunc(s))
	}
	if s := strings.TrimSpace(errBuf.String()); s != "" {
		parts = append(parts, "STDERR:\n"+trunc(s))
	}
	return isErr, strings.Join(parts, "\n")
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
					"serverInfo":      map[string]string{"name": "local-sh", "version": "1.0.0"},
				},
			})

		case "tools/list":
			send(enc, rpcRes{
				JSONRPC: "2.0", ID: req.ID,
				Result: map[string]any{
					"tools": []map[string]any{{
						"name":        "sh",
						"description": "Run local zsh command with user PATH and SSH.",
						"inputSchema": map[string]any{
							"type": "object",
							"properties": map[string]any{
								"cmd":        map[string]string{"type": "string", "description": "Shell command"},
								"cwd":        map[string]string{"type": "string", "description": "Working dir (optional)"},
								"timeout_ms": map[string]string{"type": "number", "description": "Timeout ms (default 30000)"},
							},
							"required": []string{"cmd"},
						},
					}},
				},
			})

		case "tools/call":
			var p struct {
				Name      string `json:"name"`
				Arguments struct {
					Cmd       string `json:"cmd"`
					Cwd       string `json:"cwd"`
					TimeoutMs int    `json:"timeout_ms"`
				} `json:"arguments"`
			}
			if err := json.Unmarshal(req.Params, &p); err != nil || p.Name != "sh" || p.Arguments.Cmd == "" {
				send(enc, rpcRes{
					JSONRPC: "2.0", ID: req.ID,
					Result: map[string]any{
						"isError": true,
						"content": []map[string]string{{"type": "text", "text": "[INVALID_ARGS] cmd is required"}},
					},
				})
				continue
			}
			isErr, text := runShell(p.Arguments.Cmd, p.Arguments.Cwd, p.Arguments.TimeoutMs)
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
