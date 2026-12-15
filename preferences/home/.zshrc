# Enable Powerlevel10k instant prompt. Should stay close to the top of ~/.zshrc.
# Initialization code that may require console input (password prompts, [y/n]
# confirmations, etc.) must go above this block; everything else may go below.
if [[ -r "${XDG_CACHE_HOME:-$HOME/.cache}/p10k-instant-prompt-${(%):-%n}.zsh" ]]; then
    source "${XDG_CACHE_HOME:-$HOME/.cache}/p10k-instant-prompt-${(%):-%n}.zsh"
fi

export PATH="$HOME/bin:$HOME/.local/bin:$HOME/go/bin:/opt/homebrew/bin:/usr/local/bin:$PATH"

# Path to your oh-my-zsh installation.
export ZSH="$HOME/.oh-my-zsh"

ZSH_THEME="powerlevel10k/powerlevel10k"

plugins=(
    aws
    kubectl
    kubectl-autocomplete
    kube-ps1
    docker
    git
    poetry
    sudo
    web-search
    zsh-autosuggestions
    zsh-syntax-highlighting
    history-substring-search
)

source "$ZSH/oh-my-zsh.sh"

# Language environment
export LANG=en_US.UTF-8

# Don't store commands prefixed with a space in the history
setopt hist_ignore_space

# ---------------------------------------------------------------------
# Custom configurations
# ---------------------------------------------------------------------

prompt_context() {}

ZSH_AUTOSUGGEST_HIGHLIGHT_STYLE="fg=23"

# Set timestamp
RPROMPT='$(kube_ps1) %{$fg[yellow]%}[%D{%f} %D{%H:%M:%S}]%{$reset_color%}'

# nvm (Apple Silicon first, Intel fallback)
export NVM_DIR="$HOME/.nvm"
if [ -s "/opt/homebrew/opt/nvm/nvm.sh" ]; then
    . "/opt/homebrew/opt/nvm/nvm.sh"
    [ -s "/opt/homebrew/opt/nvm/etc/bash_completion.d/nvm" ] && . "/opt/homebrew/opt/nvm/etc/bash_completion.d/nvm"
elif [ -s "/usr/local/opt/nvm/nvm.sh" ]; then
    . "/usr/local/opt/nvm/nvm.sh"
    [ -s "/usr/local/opt/nvm/etc/bash_completion.d/nvm" ] && . "/usr/local/opt/nvm/etc/bash_completion.d/nvm"
fi

# mysql-client (keg-only)
[ -d "/opt/homebrew/opt/mysql-client/bin" ] && export PATH="/opt/homebrew/opt/mysql-client/bin:$PATH"

# Define `wifi` cli command
wifi ()
{
    if [ -z "${1}" ]; then
        echo "Usage: wifi [SID]"
    else
        echo -n "${1} Password: "; read -s WIFI_PASSWORD
        echo
        echo "Connecting.."
        networksetup -setairportnetwork en0 "${1}" "${WIFI_PASSWORD}"
    fi
}

# Python
alias python=python3
alias pip=pip3

# Java (Amazon Corretto 17, if installed)
if [ -d "/Library/Java/JavaVirtualMachines/amazon-corretto-17.jdk/Contents/Home" ]; then
    export JAVA_HOME="/Library/Java/JavaVirtualMachines/amazon-corretto-17.jdk/Contents/Home"
    export PATH="$JAVA_HOME/bin:$PATH"
    export CPPFLAGS="-I$JAVA_HOME/include"
fi

# Android
if [ -d "$HOME/Library/Android/sdk" ]; then
    export ANDROID_HOME="$HOME/Library/Android/sdk"
    export ANDROID_SDK_ROOT="$ANDROID_HOME"
    export PATH="$PATH:$ANDROID_HOME/emulator:$ANDROID_HOME/platform-tools"
fi

# Terraform
alias tf=terraform

# wttr.in
alias weather='curl wttr.in'

# Modern ls (eza preferred, exa fallback)
if command -v eza >/dev/null 2>&1; then
    alias ls=eza
elif command -v exa >/dev/null 2>&1; then
    alias ls=exa
fi

# Editor
export EDITOR="vim"

# bun
[ -s "$HOME/.bun/_bun" ] && source "$HOME/.bun/_bun"
export BUN_INSTALL="$HOME/.bun"
[ -d "$BUN_INSTALL/bin" ] && export PATH="$BUN_INSTALL/bin:$PATH"

# flutter
[ -d "$HOME/playground/flutter/bin" ] && export PATH="$HOME/playground/flutter/bin:$PATH"

# Google Cloud SDK
[ -f "$HOME/google-cloud-sdk/path.zsh.inc" ] && . "$HOME/google-cloud-sdk/path.zsh.inc"
[ -f "$HOME/google-cloud-sdk/completion.zsh.inc" ] && . "$HOME/google-cloud-sdk/completion.zsh.inc"

# Machine-specific & secret overrides (gitignored / untracked)
[ -f "$HOME/.zshrc.local" ] && source "$HOME/.zshrc.local"

# To customize prompt, run `p10k configure` or edit ~/.p10k.zsh.
[[ ! -f ~/.p10k.zsh ]] || source ~/.p10k.zsh
