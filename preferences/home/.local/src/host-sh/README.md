# host-sh

샌드박스 밖 **호스트 macOS `zsh` 환경**에서 명령을 실행하기 위한 경량 stdio MCP(Model Context Protocol) 서버입니다. 외부 Go 의존성 없이 표준 라이브러리만으로 단일 바이너리를 빌드하며, 격리된 `tmux` 세션(`tmux -L host-sh`)을 사용해 장기 실행·대화형 명령을 처리합니다.

## 배경 (Why `host-sh`?)

AI 에이전트(Gemini 등)에 기본 내장된 로컬 셸 도구는 보안상 **샌드박스** 안에서 실행됩니다. 이로 인해 실제 개발 작업에서는 다음과 같은 제약이 생깁니다.

- 연결된 폴더 외부 경로 접근 불가
- 호스트의 SSH 키, `gh` / AWS / Kubernetes 인증 정보, Docker 소켓 접근 제한
- Homebrew·`nvm` 등 사용자 전체 `PATH` 미적용
- 장기 실행 프로세스나 대화형 프롬프트(y/N, 비밀번호, MFA 등) 제어 불가

`host-sh`는 이 제약을 풀기 위해 **호스트 셸 접근 전용 MCP 서버**로 분리한 도구입니다.

- **단일 바이너리 & 최소 오버헤드**: 무거운 대화형 `oh-my-zsh`/`p10k`/`nvm.sh` 초기화 대신 필수 `PATH`, `nvm` 기본/최신 `node/bin`, `~/.zshrc.local`만 빠르게 로드합니다.
- **5초 핑퐁 프로토콜 (v2.0+)**: 각 호출은 최대 `wait_ms`(기본 5000ms) 동안 완료를 대기합니다. 시간 내 종료되면 결과와 함께 세션을 자동 정리하고, 계속 실행 중이면 `STATUS: running | session_id=<id>`와 최신 화면 출력을 반환해 이어서 대기·입력·종료할 수 있습니다.
- **파괴적·비가역적 명령 분리 및 강제 가드 (v2.1+)**: 일반 명령(`sh`)과 파괴적·비가역적 명령(`sh_destructive`)을 별도 도구로 분리했습니다. `sh`는 실행 전 명령어를 파싱해 삭제·강제 푸시·인프라 삭제 등을 자동 차단하고 `sh_destructive` 호출을 유도하므로, MCP 클라이언트에서 `sh`는 **Allow**, `sh_destructive`는 **Ask**로 설정해 안전하게 운용할 수 있습니다.
- **사용자 직접 개입(attach)**: 비밀번호·MFA처럼 에이전트에게 넘기기 어려운 프롬프트가 뜨면 사용자가 직접 터미널에서 `tmux -L host-sh attach -t <session_id>`로 붙어 입력할 수 있습니다.
- **토큰 절약**: 출력이 8KB를 넘으면 앞 2KB + 뒤 6KB만 유지해 최종 에러와 프롬프트가 잘리지 않도록 합니다.

## 사전 요구사항

- macOS (Apple Silicon `/opt/homebrew` 또는 Intel `/usr/local`)
- `go` 1.22+
- `tmux` (`brew install tmux`)

## 빌드 및 설치

저장소 루트에서 실행합니다.

```bash
mkdir -p "$HOME/.local/bin" "$HOME/.local/src/host-sh"
cp -R preferences/home/.local/src/host-sh/* "$HOME/.local/src/host-sh/"
(cd "$HOME/.local/src/host-sh" && go test ./... && go build -o "$HOME/.local/bin/host-sh" .)
```

### 동작 확인 (Smoke Test)

```bash
# 1) MCP initialize & tools/list 응답 확인
printf '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2024-11-05"}}\n{"jsonrpc":"2.0","id":2,"method":"tools/list"}\n' \
  | "$HOME/.local/bin/host-sh"

# 2) sh에서 파괴적 명령 차단 확인 ([DESTRUCTIVE_BLOCKED] 반환)
printf '{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"sh","arguments":{"cmd":"rm -rf /tmp/nonexistent"}}}\n' \
  | "$HOME/.local/bin/host-sh"

# 3) 일반 호스트 셸 호출 확인
printf '{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"sh","arguments":{"cmd":"whoami && which node"}}}\n' \
  | "$HOME/.local/bin/host-sh"
```

## MCP 등록 방법

> **경로 주의**: 대부분의 MCP 클라이언트는 JSON 설정에서 `~`나 `$HOME`을 자동 확장하지 않습니다. 반드시 `/Users/<username>/.local/bin/host-sh` 형태의 **절대 경로**를 입력하고 `<username>`을 본인 macOS 계정명으로 바꾸세요.

### 1. 표준 MCP JSON 설정 (Gemini CLI / Cursor / Claude Desktop 등)

클라이언트의 MCP 설정 파일에 아래 항목을 추가합니다.

```json
{
  "mcpServers": {
    "host-sh": {
      "command": "/Users/<username>/.local/bin/host-sh"
    }
  }
}
```

### 2. Gemini 데스크톱 앱 등록 및 권한 권장 설정

1. 앱에서 **Customize > Connectors**로 이동합니다.
2. 로컬 stdio MCP 서버를 추가하고 아래와 같이 입력합니다.
   - **Name**: `host-sh`
   - **Command**: `/Users/<username>/.local/bin/host-sh`
3. 도구별 승인 정책을 다음과 같이 설정하는 것을 권장합니다.
   - `sh` (`destructiveHint: false`): **Always Allow** (일상 조회·빌드·테스트 자동 실행)
   - `sh_destructive` (`destructiveHint: true`): **Ask** (삭제·비가역적 명령 실행 전 사용자 확인)
4. 저장 후 **새 대화**를 시작하거나 프롬프트에서 `@host-sh`로 멘션해 사용합니다.

> 기존에 바이너리를 교체(재빌드)한 경우, 실행 중인 MCP 프로세스가 새 바이너리를 로드하도록 커넥터를 재연결하거나 새 세션을 시작하세요.

## 제공 도구

### 1. `sh` (일반 명령 / 실행 중인 세션 제어)

| 파라미터 | 타입 | 설명 |
| --- | --- | --- |
| `cmd` | `string` | 새 `tmux` 세션에서 실행할 비파괴적 셸 명령 (`session_id`를 넘길 때는 생략) |
| `session_id` | `string` | `STATUS: running` 응답으로 받은 세션 ID (대기·입력·종료 시 사용) |
| `input` | `string` | 실행 중인 세션에 전달할 입력 (`\n` Enter, `\x03` Ctrl-C, `\x04` Ctrl-D) |
| `kill` | `boolean` | `true`면 해당 `session_id`를 즉시 종료하고 정리 |
| `cwd` | `string` | 새 명령의 작업 디렉토리 절대 경로 (기본값: `$HOME`) |
| `wait_ms` | `number` | 이번 호출에서 완료를 기다릴 최대 시간(ms, 기본값: `5000`) |

### 2. `sh_destructive` (파괴적·비가역적 명령 전용)

| 파라미터 | 타입 | 설명 |
| --- | --- | --- |
| `cmd` | `string` (필수) | 사용자 승인 후 실행할 파괴적·비가역적 셸 명령 |
| `reason` | `string` (필수) | 무엇을 왜 삭제/변경하는지 요약 (승인 프롬프트에 표시) |
| `cwd` | `string` | 작업 디렉토리 절대 경로 (기본값: `$HOME`) |
| `wait_ms` | `number` | 이번 호출에서 완료를 기다릴 최대 시간(ms, 기본값: `5000`) |

> `sh_destructive`로 시작한 명령이 5초를 초과해 `STATUS: running | session_id=<id>`를 반환하면, 이후 대기·종료는 `sh(session_id=...)`로 이어서 제어합니다.

## `sh`에서 자동 차단되는 크리티컬 명령 (`guard.go`)

따옴표·이스케이프·파이프(`|`, `&&`, `;`)·서브셸(`$(...)`, `` `...` ``, `(...)`)·래퍼(`sudo`, `env`, `xargs`, `sh -c`, `eval`, `find -exec`)를 파싱해 **복구가 어렵거나 영향 범위가 큰 비가역 작업**만 `sh`에서 `[DESTRUCTIVE_BLOCKED]`로 차단합니다. 복구 가능하거나 휘발성이 높은 일상 작업(`git`, `docker`/`podman`, `brew` 등)과 단순 문자열 인자(`grep "rm -rf"` 등)는 그대로 허용합니다.

- **영구 파일 삭제**: `rm`, `unlink`, `shred`, `srm`, `find -delete` / `-exec rm`, `fd -x rm`, `rsync --delete` / `--remove-source-files`, 인라인 스크립트 파일 삭제(`python`/`node`/`ruby`/`perl`의 `shutil.rmtree`, `os.remove`, `.rmSync(`, `FileUtils.rm` 등)
- **디스크·파티션·전원**: `dd of=...`, `/dev/*` 리다이렉션(`/dev/null` 등 안전 장치 제외), `mkfs*`/`newfs*`, `fdisk`/`parted`/`wipefs`, `diskutil erase*/partition*/apfs delete*`, `shutdown`/`reboot`/`halt`/`poweroff`
- **클라우드·인프라·저장소·DB 삭제**: `kubectl delete`, `helm uninstall/delete`, `aws s3 rm/rb/sync --delete` 및 `aws <svc> delete-*/terminate-*/destroy-*/purge-*/drop-*`, `gcloud ... delete/destroy`, `gsutil rm/rb`, `gh <res> delete`, `terraform/tofu/pulumi destroy`, `psql`/`mysql`/`sqlite3`/`mongosh`/`redis-cli`의 `DROP`/`TRUNCATE`/`FLUSHALL`/`FLUSHDB`

## 보안 주의사항

`host-sh`는 의도적으로 샌드박스를 우회하여 **사용자 본인 권한**으로 호스트 명령을 실행합니다.
- `guard.go`는 에이전트의 실수로 인한 파괴적 명령 실행을 막기 위한 안전장치이며, 악의적 우회(예: 외부 스크립트 파일 실행, 대화형 세션 `input`으로 직접 입력 등)까지 원천 차단하는 샌드박스는 아닙니다.
- 신뢰할 수 있는 MCP 클라이언트와 에이전트에서만 활성화하고, 민감한 인증 입력은 `tmux -L host-sh attach -t <session_id>`로 직접 처리하는 것을 권장합니다.
