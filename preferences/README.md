# macOS Local Environment Setup Runbook

Apple Silicon macOS 기준 로컬 개발 환경 세팅 가이드입니다.
저장소를 `git clone`한 뒤 AI 에이전트에게 **"이대로 로컬 환경 설정해"**라고 요청하면 Step 1~5와 Step 7(검증)을 순서대로 수행할 수 있도록 idempotent(재실행 가능)하게 구성되어 있습니다.

> **실행 원칙 (Agent / Human 공용)**
> - 모든 명령은 저장소 루트 디렉토리에서 실행합니다.
> - 기존 설정 파일을 덮어쓰기 전에 반드시 타임스탬프 백업(`*.bak.YYYYMMDD-HHMMSS`)을 남깁니다.
> - `~/.zshrc.local`이 이미 존재하면 절대 덮어쓰지 않습니다.

---

## Step 1. Homebrew & Packages

Homebrew 설치 후 `preferences/Brewfile`로 CLI, 런타임, 폰트, GUI 앱을 일괄 설치합니다.

```bash
if ! command -v brew >/dev/null 2>&1; then
  /bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)"
fi
eval "$(/opt/homebrew/bin/brew shellenv)"

brew bundle --file=preferences/Brewfile
```

### Node (via `nvm`)

```bash
mkdir -p "$HOME/.nvm"
export NVM_DIR="$HOME/.nvm"
[ -s "/opt/homebrew/opt/nvm/nvm.sh" ] && . "/opt/homebrew/opt/nvm/nvm.sh"
nvm install --lts
nvm alias default 'lts/*'
```

---

## Step 2. Shell (Oh My Zsh + Powerlevel10k + Plugins)

이미 설치된 디렉토리가 있으면 건너뜁니다.

```bash
if [ ! -d "$HOME/.oh-my-zsh" ]; then
  RUNZSH=no CHSH=no sh -c "$(curl -fsSL https://raw.githubusercontent.com/ohmyzsh/ohmyzsh/master/tools/install.sh)"
fi

ZSH_CUSTOM="${ZSH_CUSTOM:-$HOME/.oh-my-zsh/custom}"

[ -d "$ZSH_CUSTOM/themes/powerlevel10k" ] || \
  git clone --depth=1 https://github.com/romkatv/powerlevel10k.git "$ZSH_CUSTOM/themes/powerlevel10k"

[ -d "$ZSH_CUSTOM/plugins/zsh-autosuggestions" ] || \
  git clone https://github.com/zsh-users/zsh-autosuggestions "$ZSH_CUSTOM/plugins/zsh-autosuggestions"

[ -d "$ZSH_CUSTOM/plugins/zsh-syntax-highlighting" ] || \
  git clone https://github.com/zsh-users/zsh-syntax-highlighting "$ZSH_CUSTOM/plugins/zsh-syntax-highlighting"
```

---

## Step 3. Dotfiles & App Configs

기존 파일이 있으면 백업 후 복사합니다.

```bash
TS="$(date +%Y%m%d-%H%M%S)"
backup_and_copy() {
  local src="$1" dst="$2"
  mkdir -p "$(dirname "$dst")"
  if [ -e "$dst" ] || [ -L "$dst" ]; then
    mv "$dst" "${dst}.bak.${TS}"
  fi
  cp -R "$src" "$dst"
}

# Home dotfiles
backup_and_copy "preferences/home/.zshrc" "$HOME/.zshrc"
backup_and_copy "preferences/home/.vimrc" "$HOME/.vimrc"
backup_and_copy "preferences/home/.gitignore_global" "$HOME/.gitignore_global"
backup_and_copy "preferences/home/.terraformrc" "$HOME/.terraformrc"
backup_and_copy "preferences/home/.hammerspoon" "$HOME/.hammerspoon"

# Local-only secrets/work overrides (never overwrite if exists)
if [ ! -f "$HOME/.zshrc.local" ]; then
  cp "preferences/home/.zshrc.local.example" "$HOME/.zshrc.local"
fi

# Global gitignore & Terraform plugin cache dir
git config --global core.excludesfile "$HOME/.gitignore_global"
mkdir -p "$HOME/.terraform.d/plugin-cache"

# iTerm2 Dynamic Profiles
mkdir -p "$HOME/Library/Application Support/iTerm2/DynamicProfiles"
cp preferences/iTerm2/*.json "$HOME/Library/Application Support/iTerm2/DynamicProfiles/"

# VSCode settings
backup_and_copy "preferences/VSCode/settings.json" "$HOME/Library/Application Support/Code/User/settings.json"
```

---

## Step 4. Go Dev Environment & Gemini MCP (`host-sh`)

Go 개발 도구 설치 및 Gemini 샌드박스 외부에서 호스트 `zsh` 명령을 실행하기 위한 stdio MCP 서버(`host-sh` v2.1, `tmux -L host-sh` 기반 5초 핑퐁 프로토콜 + `sh`/`sh_destructive` 도구 분리)를 `~/.local/bin/host-sh`로 빌드합니다. (`tmux`는 Step 1의 `Brewfile`로 설치되며, 상세 배경 및 등록 방법은 [`preferences/home/.local/src/host-sh/README.md`](home/.local/src/host-sh/README.md)를 참고하세요.)

```bash
# Go dev tools
go install golang.org/x/tools/gopls@latest
go install github.com/go-delve/delve/cmd/dlv@latest

# Build & install host-sh MCP server
mkdir -p "$HOME/.local/bin" "$HOME/.local/src/host-sh"
cp -R preferences/home/.local/src/host-sh/* "$HOME/.local/src/host-sh/"
(cd "$HOME/.local/src/host-sh" && go build -o "$HOME/.local/bin/host-sh" .)
```

---

## Step 5. macOS System Defaults

CLI로 적용 가능한 macOS 시스템 설정을 일괄 적용합니다.

```bash
# Dock: small, left, hide recents, auto-hide with zero delay/animation
defaults write com.apple.dock tilesize -int 36
defaults write com.apple.dock orientation -string "left"
defaults write com.apple.dock show-recents -bool false
defaults write com.apple.dock autohide -bool true
defaults write com.apple.dock autohide-delay -float 0
defaults write com.apple.dock autohide-time-modifier -int 0

# Keyboard: fast repeat, disable press-and-hold & auto-corrections
defaults write NSGlobalDomain ApplePressAndHoldEnabled -bool false
defaults write NSGlobalDomain KeyRepeat -int 2
defaults write NSGlobalDomain InitialKeyRepeat -int 15
defaults write NSGlobalDomain NSAutomaticSpellingCorrectionEnabled -bool false
defaults write NSGlobalDomain NSAutomaticCapitalizationEnabled -bool false
defaults write NSGlobalDomain NSAutomaticPeriodSubstitutionEnabled -bool false
defaults write NSGlobalDomain NSAutomaticQuoteSubstitutionEnabled -bool false
defaults write NSGlobalDomain NSAutomaticDashSubstitutionEnabled -bool false

# Trackpad: faster scaling & three-finger drag
defaults write -g com.apple.trackpad.scaling -float 10.0
defaults write com.apple.AppleMultitouchTrackpad TrackpadThreeFingerDrag -bool true
defaults write com.apple.driver.AppleBluetoothMultitouch.trackpad TrackpadThreeFingerDrag -bool true

# Finder: show all filename extensions
defaults write NSGlobalDomain AppleShowAllExtensions -bool true

killall Dock Finder
```

---

## Step 6. Manual Steps (GUI / Auth / Permissions)

아래 항목은 수동 개입이 필요하므로 자동 실행하지 말고 완료 후 사용자에게 안내합니다.

1. **SSH Key 등록**
   ```bash
   [ -f "$HOME/.ssh/id_ed25519" ] || ssh-keygen -t ed25519 -C "<your-email>"
   open https://github.com/settings/ssh/new
   ```
2. **`~/.zshrc.local` 채우기**: 개인 API 키(`OPENAI_API_KEY`, `CR_PAT`), 회사 AWS 설정(`AWS_CONFIG_FILE`) 입력.
3. **macOS 시스템 설정 (GUI)**
   - **Keyboard > Input Sources**: `Use the 한/영 key to switch to and from ABC` 활성화
   - **Display > Night Shift**: Sunset to Sunrise 설정
   - **Screen Saver**: 5분 후 시작
   - **Privacy & Security > Accessibility**: Hammerspoon, Rectangle, Maccy 권한 허용
   - **Calendar > Accounts**: Google Calendar 동기화 활성화
4. **앱 로그인 & 세부 설정**: Chrome, Slack, JetBrains Toolbox(`Keep only the latest version: on`), Cursor/VSCode, Docker Desktop.
5. **Gemini / MCP 클라이언트에 `host-sh` 등록** (상세 안내: [`home/.local/src/host-sh/README.md`](home/.local/src/host-sh/README.md))
   ```json
   {
     "mcpServers": {
       "host-sh": {
         "command": "/Users/<username>/.local/bin/host-sh"
       }
     }
   }
   ```

---

## Step 7. Verification Checklist

설치 완료 후 아래 명령으로 핵심 구성을 검증합니다.

```bash
brew --version
git --version && gh --version
go version
node -v
eza --version
ls -la "$HOME/.zshrc" "$HOME/.vimrc" "$HOME/.gitignore_global" "$HOME/.terraformrc" "$HOME/.hammerspoon"
ls -la "$HOME/.local/bin/host-sh"

# host-sh MCP initialize smoke test
printf '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2024-11-05"}}\n' \
  | "$HOME/.local/bin/host-sh"
```
