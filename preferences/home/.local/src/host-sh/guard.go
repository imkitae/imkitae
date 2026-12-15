package main

import (
	"fmt"
	"path/filepath"
	"strings"
)

const maxInspectDepth = 8

// DestructiveMatch describes why a shell command was classified as critical & irreversible.
type DestructiveMatch struct {
	Rule   string
	Detail string
}

// CheckDestructive inspects a shell command string and returns a non-nil DestructiveMatch
// if any segment, subshell, command substitution, or wrapper executes a critical,
// irreversible operation (permanent file deletion, disk/power ops, cloud/infra/DB destruction).
// Recoverable/ephemeral workflows (git, docker/podman, brew, etc.) are intentionally allowed.
func CheckDestructive(cmd string) *DestructiveMatch {
	return checkDestructiveDepth(cmd, 0)
}

func checkDestructiveDepth(cmd string, depth int) *DestructiveMatch {
	if depth > maxInspectDepth {
		return nil
	}
	segments, embedded, devWrite := splitShellSegments(cmd)
	if devWrite != "" {
		return &DestructiveMatch{
			Rule:   "device-write",
			Detail: fmt.Sprintf("redirection to raw device %s", devWrite),
		}
	}
	for _, seg := range segments {
		if m := inspectSegment(seg, depth); m != nil {
			return m
		}
	}
	for _, sub := range embedded {
		if m := checkDestructiveDepth(sub, depth+1); m != nil {
			return m
		}
	}
	return nil
}

// splitShellSegments performs lightweight, quote-aware splitting of a shell command into
// simple command token slices, plus any embedded command/process substitutions or subshells.
func splitShellSegments(s string) (segments [][]string, embedded []string, devWrite string) {
	var curSeg []string
	var curTok strings.Builder
	hasTok := false
	nextIsRedirTarget := false

	flushTok := func() {
		if !hasTok {
			return
		}
		tok := curTok.String()
		curTok.Reset()
		hasTok = false
		if nextIsRedirTarget {
			nextIsRedirTarget = false
			if isDangerousDevTarget(tok) && devWrite == "" {
				devWrite = tok
			}
			return
		}
		curSeg = append(curSeg, tok)
	}
	flushSeg := func() {
		flushTok()
		nextIsRedirTarget = false
		if len(curSeg) > 0 {
			segments = append(segments, curSeg)
			curSeg = nil
		}
	}

	n := len(s)
	i := 0
	for i < n {
		c := s[i]

		if c == ' ' || c == '\t' || c == '\r' {
			flushTok()
			i++
			continue
		}

		if c == '\n' {
			flushSeg()
			i++
			continue
		}

		if c == '#' && !hasTok {
			for i < n && s[i] != '\n' {
				i++
			}
			continue
		}

		if c == '\'' {
			hasTok = true
			i++
			for i < n && s[i] != '\'' {
				curTok.WriteByte(s[i])
				i++
			}
			if i < n {
				i++
			}
			continue
		}

		if c == '"' {
			hasTok = true
			i++
			for i < n && s[i] != '"' {
				if s[i] == '\\' && i+1 < n {
					curTok.WriteByte(s[i+1])
					i += 2
					continue
				}
				if s[i] == '$' && i+1 < n && s[i+1] == '(' {
					body, nextIdx := extractBalancedParen(s, i+2)
					embedded = append(embedded, body)
					curTok.WriteString("$(" + body + ")")
					i = nextIdx
					continue
				}
				if s[i] == '`' {
					body, nextIdx := extractBacktick(s, i+1)
					embedded = append(embedded, body)
					curTok.WriteString("`" + body + "`")
					i = nextIdx
					continue
				}
				curTok.WriteByte(s[i])
				i++
			}
			if i < n {
				i++
			}
			continue
		}

		if c == '\\' {
			hasTok = true
			if i+1 < n {
				if s[i+1] == '\n' {
					i += 2
					continue
				}
				curTok.WriteByte(s[i+1])
				i += 2
				continue
			}
			i++
			continue
		}

		if c == '$' && i+1 < n && s[i+1] == '(' {
			hasTok = true
			body, nextIdx := extractBalancedParen(s, i+2)
			embedded = append(embedded, body)
			curTok.WriteString("$(" + body + ")")
			i = nextIdx
			continue
		}

		if c == '`' {
			hasTok = true
			body, nextIdx := extractBacktick(s, i+1)
			embedded = append(embedded, body)
			curTok.WriteString("`" + body + "`")
			i = nextIdx
			continue
		}

		if (c == '<' || c == '>') && i+1 < n && s[i+1] == '(' {
			body, nextIdx := extractBalancedParen(s, i+2)
			embedded = append(embedded, body)
			i = nextIdx
			continue
		}

		if c == '(' && !hasTok && len(curSeg) == 0 {
			body, nextIdx := extractBalancedParen(s, i+1)
			embedded = append(embedded, body)
			i = nextIdx
			continue
		}

		if c == ';' {
			flushSeg()
			i++
			continue
		}
		if c == '|' {
			flushSeg()
			if i+1 < n && (s[i+1] == '|' || s[i+1] == '&') {
				i += 2
			} else {
				i++
			}
			continue
		}
		if c == '&' {
			if i+1 < n && s[i+1] == '>' {
				flushTok()
				i += 2
				if i < n && s[i] == '>' {
					i++
				}
				nextIsRedirTarget = true
				continue
			}
			flushSeg()
			if i+1 < n && s[i+1] == '&' {
				i += 2
			} else {
				i++
			}
			continue
		}

		if c == '>' {
			if hasTok && isAllDigits(curTok.String()) {
				curTok.Reset()
				hasTok = false
			} else {
				flushTok()
			}
			i++
			if i < n && (s[i] == '>' || s[i] == '|' || s[i] == '&') {
				if s[i] == '&' {
					i++
					continue
				}
				i++
			}
			nextIsRedirTarget = true
			continue
		}

		if (c == '{' || c == '}') && !hasTok && (i+1 == n || s[i+1] == ' ' || s[i+1] == '\t' || s[i+1] == '\n' || s[i+1] == ';') {
			flushSeg()
			i++
			continue
		}

		hasTok = true
		curTok.WriteByte(c)
		i++
	}

	flushSeg()
	return segments, embedded, devWrite
}

func extractBalancedParen(s string, start int) (string, int) {
	depth := 1
	i := start
	inSingle := false
	inDouble := false
	for i < len(s) && depth > 0 {
		c := s[i]
		if inSingle {
			if c == '\'' {
				inSingle = false
			}
			i++
			continue
		}
		if inDouble {
			if c == '\\' && i+1 < len(s) {
				i += 2
				continue
			}
			if c == '"' {
				inDouble = false
			}
			i++
			continue
		}
		switch c {
		case '\\':
			i += 2
			continue
		case '\'':
			inSingle = true
		case '"':
			inDouble = true
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				return s[start:i], i + 1
			}
		}
		i++
	}
	return s[start:i], i
}

func extractBacktick(s string, start int) (string, int) {
	var sb strings.Builder
	i := start
	for i < len(s) {
		if s[i] == '\\' && i+1 < len(s) {
			sb.WriteByte(s[i+1])
			i += 2
			continue
		}
		if s[i] == '`' {
			return sb.String(), i + 1
		}
		sb.WriteByte(s[i])
		i++
	}
	return sb.String(), i
}

func isAllDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

func isEnvAssign(tok string) bool {
	eq := strings.IndexByte(tok, '=')
	if eq <= 0 {
		return false
	}
	for i := 0; i < eq; i++ {
		c := tok[i]
		if i == 0 && !(c == '_' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')) {
			return false
		}
		if !(c == '_' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9')) {
			return false
		}
	}
	return true
}

func isDangerousDevTarget(path string) bool {
	if !strings.HasPrefix(path, "/dev/") {
		return false
	}
	safe := []string{"/dev/null", "/dev/stdout", "/dev/stderr", "/dev/tty", "/dev/stdin"}
	for _, s := range safe {
		if path == s {
			return false
		}
	}
	if strings.HasPrefix(path, "/dev/fd/") {
		return false
	}
	return true
}

func inspectSegment(tokens []string, depth int) *DestructiveMatch {
	if depth > maxInspectDepth {
		return nil
	}

	for len(tokens) > 0 {
		head := tokens[0]
		switch head {
		case "if", "then", "else", "elif", "fi", "do", "done", "while", "until", "time", "!", "coproc", "{", "}":
			tokens = tokens[1:]
			continue
		}
		if isEnvAssign(head) {
			tokens = tokens[1:]
			continue
		}

		exe := filepath.Base(head)
		switch exe {
		case "sudo":
			tokens = skipWrapperFlags(tokens[1:], map[string]bool{
				"-u": true, "-g": true, "-C": true, "-h": true, "-p": true, "-r": true, "-t": true, "-T": true, "-U": true,
			})
			continue
		case "doas":
			tokens = skipWrapperFlags(tokens[1:], map[string]bool{"-u": true, "-C": true})
			continue
		case "env":
			tokens = skipWrapperFlags(tokens[1:], map[string]bool{"-u": true, "-C": true, "-S": true})
			continue
		case "command", "builtin", "exec", "nohup":
			tokens = skipWrapperFlags(tokens[1:], nil)
			continue
		case "nice":
			tokens = skipWrapperFlags(tokens[1:], map[string]bool{"-n": true})
			continue
		case "ionice":
			tokens = skipWrapperFlags(tokens[1:], map[string]bool{"-c": true, "-n": true, "-p": true})
			continue
		case "timeout", "gtimeout":
			rest := skipWrapperFlags(tokens[1:], map[string]bool{"-k": true, "-s": true})
			if len(rest) > 0 {
				rest = rest[1:]
			}
			tokens = rest
			continue
		case "xargs":
			tokens = skipWrapperFlags(tokens[1:], map[string]bool{
				"-I": true, "-J": true, "-L": true, "-n": true, "-P": true, "-s": true, "-E": true, "-d": true, "-R": true, "-a": true,
			})
			continue
		}
		break
	}

	if len(tokens) == 0 {
		return nil
	}

	exe := filepath.Base(tokens[0])
	args := tokens[1:]

	// 1. Nested shell evaluation: sh/bash/zsh -c "...", eval "..."
	switch exe {
	case "sh", "bash", "zsh", "dash", "ksh":
		for i := 0; i < len(args); i++ {
			a := args[i]
			if a == "--" {
				break
			}
			if a == "-c" || (strings.HasPrefix(a, "-") && !strings.HasPrefix(a, "--") && strings.ContainsRune(a[1:], 'c')) {
				if i+1 < len(args) {
					if m := checkDestructiveDepth(args[i+1], depth+1); m != nil {
						return m
					}
				}
				break
			}
		}
		return nil
	case "eval":
		if len(args) > 0 {
			return checkDestructiveDepth(strings.Join(args, " "), depth+1)
		}
		return nil
	}

	// 2. Permanent filesystem deletion & wiping
	switch exe {
	case "rm", "unlink", "shred", "srm":
		return &DestructiveMatch{Rule: "fs-delete", Detail: fmt.Sprintf("permanent delete command '%s'", exe)}
	case "find":
		return checkFind(args, depth)
	case "fd", "fdfind":
		return checkFd(args, depth)
	case "rsync":
		for _, a := range args {
			if a == "--delete" || strings.HasPrefix(a, "--delete-") || a == "--remove-source-files" {
				return &DestructiveMatch{Rule: "rsync-delete", Detail: fmt.Sprintf("rsync with %s", a)}
			}
		}
		return nil
	}

	// 3. Disk / partition / system power destruction
	switch exe {
	case "dd":
		for _, a := range args {
			if strings.HasPrefix(a, "of=") {
				return &DestructiveMatch{Rule: "disk-dd", Detail: fmt.Sprintf("dd write (%s)", a)}
			}
		}
		return nil
	case "mkfs", "fdisk", "gdisk", "parted", "wipefs", "newfs", "newfs_apfs", "newfs_hfs", "newfs_msdos", "newfs_exfat":
		return &DestructiveMatch{Rule: "disk-format", Detail: fmt.Sprintf("disk format/partition command '%s'", exe)}
	case "diskutil":
		if sub := firstPositional(args, nil); sub != "" {
			low := strings.ToLower(sub)
			if strings.HasPrefix(low, "erase") || strings.HasPrefix(low, "partition") ||
				low == "zerodisk" || low == "secureerase" || low == "randomdisk" {
				return &DestructiveMatch{Rule: "diskutil-destructive", Detail: fmt.Sprintf("diskutil %s", sub)}
			}
			if low == "apfs" {
				for _, a := range args {
					if strings.HasPrefix(strings.ToLower(a), "delete") {
						return &DestructiveMatch{Rule: "diskutil-destructive", Detail: fmt.Sprintf("diskutil apfs %s", a)}
					}
				}
			}
		}
		return nil
	case "shutdown", "reboot", "halt", "poweroff":
		return &DestructiveMatch{Rule: "system-power", Detail: fmt.Sprintf("system power command '%s'", exe)}
	}
	if strings.HasPrefix(exe, "mkfs.") {
		return &DestructiveMatch{Rule: "disk-format", Detail: fmt.Sprintf("filesystem format command '%s'", exe)}
	}

	// 4. Critical cloud / infra / repo / DB destruction
	switch exe {
	case "kubectl":
		flags := map[string]bool{
			"-n": true, "--namespace": true, "--context": true, "--kubeconfig": true, "--cluster": true, "--user": true,
		}
		if sub := firstPositional(args, flags); sub == "delete" {
			return &DestructiveMatch{Rule: "kubectl-delete", Detail: "kubectl delete"}
		}
		return nil
	case "helm":
		flags := map[string]bool{
			"-n": true, "--namespace": true, "--kube-context": true, "--kubeconfig": true,
		}
		if sub := firstPositional(args, flags); sub == "uninstall" || sub == "delete" || sub == "del" {
			return &DestructiveMatch{Rule: "helm-delete", Detail: fmt.Sprintf("helm %s", sub)}
		}
		return nil
	case "aws":
		return checkAWS(args)
	case "gcloud":
		return checkGcloud(args)
	case "gsutil":
		if sub := firstPositional(args, map[string]bool{"-o": true}); sub == "rm" || sub == "rb" {
			return &DestructiveMatch{Rule: "gcs-delete", Detail: fmt.Sprintf("gsutil %s", sub)}
		}
		return nil
	case "gh":
		return checkGH(args)
	case "terraform", "tofu", "pulumi":
		if sub := firstPositional(args, map[string]bool{"-chdir": true, "-C": true}); sub == "destroy" {
			return &DestructiveMatch{Rule: "iac-destroy", Detail: fmt.Sprintf("%s destroy", exe)}
		}
		return nil
	case "psql", "mysql", "mariadb", "sqlite3", "mongosh", "redis-cli":
		return checkDBClient(exe, args)
	case "python", "python3", "node", "ruby", "perl":
		return checkInlineScript(exe, args)
	}

	return nil
}

func skipWrapperFlags(args []string, flagsWithArg map[string]bool) []string {
	i := 0
	for i < len(args) {
		a := args[i]
		if a == "--" {
			return args[i+1:]
		}
		if isEnvAssign(a) {
			i++
			continue
		}
		if strings.HasPrefix(a, "-") && a != "-" {
			if flagsWithArg != nil && flagsWithArg[a] && i+1 < len(args) {
				i += 2
				continue
			}
			i++
			continue
		}
		break
	}
	return args[i:]
}

func firstPositional(args []string, flagsWithArg map[string]bool) string {
	rest := skipWrapperFlags(args, flagsWithArg)
	if len(rest) == 0 {
		return ""
	}
	return rest[0]
}

func checkFind(args []string, depth int) *DestructiveMatch {
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "-delete":
			return &DestructiveMatch{Rule: "find-delete", Detail: "find -delete"}
		case "-exec", "-execdir", "-ok", "-okdir":
			j := i + 1
			for j < len(args) && args[j] != ";" && args[j] != "+" {
				j++
			}
			if j > i+1 {
				if m := inspectSegment(args[i+1:j], depth+1); m != nil {
					return m
				}
			}
			i = j
		}
	}
	return nil
}

func checkFd(args []string, depth int) *DestructiveMatch {
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "-x", "-X", "--exec", "--exec-batch":
			if i+1 < len(args) {
				if m := inspectSegment(args[i+1:], depth+1); m != nil {
					return m
				}
			}
		}
	}
	return nil
}

func checkAWS(args []string) *DestructiveMatch {
	flags := map[string]bool{
		"--profile": true, "--region": true, "--endpoint-url": true, "--output": true,
	}
	rest := skipWrapperFlags(args, flags)
	if len(rest) < 2 {
		return nil
	}
	service := rest[0]
	action := firstPositional(rest[1:], flags)
	if service == "s3" {
		if action == "rm" || action == "rb" {
			return &DestructiveMatch{Rule: "aws-delete", Detail: fmt.Sprintf("aws s3 %s", action)}
		}
		if action == "sync" {
			for _, a := range rest[2:] {
				if a == "--delete" {
					return &DestructiveMatch{Rule: "aws-delete", Detail: "aws s3 sync --delete"}
				}
			}
		}
		return nil
	}
	for _, prefix := range []string{"delete-", "terminate-", "destroy-", "purge-", "drop-"} {
		if strings.HasPrefix(action, prefix) {
			return &DestructiveMatch{Rule: "aws-delete", Detail: fmt.Sprintf("aws %s %s", service, action)}
		}
	}
	return nil
}

func checkGcloud(args []string) *DestructiveMatch {
	for _, a := range args {
		if strings.HasPrefix(a, "-") {
			continue
		}
		if a == "delete" || a == "destroy" {
			return &DestructiveMatch{Rule: "gcloud-delete", Detail: fmt.Sprintf("gcloud ... %s", a)}
		}
	}
	return nil
}

func checkGH(args []string) *DestructiveMatch {
	rest := skipWrapperFlags(args, map[string]bool{"-R": true, "--repo": true})
	if len(rest) < 2 {
		return nil
	}
	action := firstPositional(rest[1:], map[string]bool{"-R": true, "--repo": true})
	if action == "delete" {
		return &DestructiveMatch{Rule: "gh-delete", Detail: fmt.Sprintf("gh %s delete", rest[0])}
	}
	return nil
}

func checkDBClient(exe string, args []string) *DestructiveMatch {
	joined := strings.ToUpper(strings.Join(args, " "))
	for _, kw := range []string{"DROP TABLE", "DROP DATABASE", "DROP SCHEMA", "TRUNCATE TABLE", "TRUNCATE ", "FLUSHALL", "FLUSHDB"} {
		if strings.Contains(joined, kw) {
			return &DestructiveMatch{Rule: "db-destructive", Detail: fmt.Sprintf("%s with %s", exe, strings.TrimSpace(kw))}
		}
	}
	return nil
}

func checkInlineScript(exe string, args []string) *DestructiveMatch {
	var code string
	for i := 0; i < len(args); i++ {
		if (args[i] == "-c" || args[i] == "-e") && i+1 < len(args) {
			code = args[i+1]
			break
		}
	}
	if code == "" {
		return nil
	}
	patterns := []string{
		"shutil.rmtree", "os.remove(", "os.unlink(", "Path.unlink", ".unlink(",
		".rmSync(", ".unlinkSync(", ".rmdirSync(", "fs.rm(", "fs.unlink(", "promises.rm(", "promises.unlink(",
		"FileUtils.rm", "File.delete", "File.unlink",
	}
	for _, pat := range patterns {
		if strings.Contains(code, pat) {
			return &DestructiveMatch{Rule: "inline-script-delete", Detail: fmt.Sprintf("%s inline delete (%s)", exe, pat)}
		}
	}
	return nil
}
