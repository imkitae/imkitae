# Repository Guidelines

## Purpose
This is a **public** GitHub profile repository (`imkitae/imkitae`) that also stores curated macOS development preferences under `preferences/`.

## Hard Rules (Public Repository Hygiene)
- **Public by default — zero secrets or PII**: Never commit API keys, tokens, passwords, SSH keys, private endpoints, or personal identifiers. Use placeholders (e.g., `<TOKEN>`) or untracked local files (e.g., `~/.zshrc.local`).
- **No private or work-specific info**: Never include company names, internal repo paths, internal AWS/cloud profiles, private hostnames, or personal local document paths (e.g., `~/Documents/...`).
- **No blind local syncing**: When syncing from local directories (e.g., `~/.hammerspoon`, `~/.zshrc`, VSCode/Cursor configs), inspect every file and diff first—never bulk-copy blindly. Always exclude private/personal tools or scripts, local overrides (`*.local`, `*.local.*`), backups (`*.zip`, `*.bak.*`), and OS junk (`.DS_Store`).
- **No hardcoded home paths**: Use `$HOME` or `~` instead of `/Users/<username>`.
- **Prevent leaks before commit**: Git history on a public repo is effectively permanent. Always review `git status` and `git diff` for accidental leaks before committing or pushing—never commit sensitive data intending to remove it later.
- **No unrequested destructive edits**: Do not delete or rewrite existing personal workflows, Spoons, or preferences without confirming first.
- **No unverified profile claims**: Keep root `README.md` concise, factual, and free of invented metrics or buzzwords.

## Local Environment Bootstrap
When the user asks to set up the local machine from this repository (e.g., *"이대로 로컬 환경 설정해"*, *"Set up my Mac"*):
1. Follow `preferences/README.md` **in order** (Steps 1 through 5).
2. **Idempotency & Backup**: Before overwriting any existing user config (`~/.zshrc`, `~/.vimrc`, `~/.hammerspoon`, VSCode `settings.json`, etc.), create a timestamped backup (`<path>.bak.<YYYYMMDD-HHMMSS>`). Skip already-installed tools/plugins cleanly.
3. **Preserve local secrets**: Never overwrite an existing `~/.zshrc.local`; only create it from `preferences/home/.zshrc.local.example` if absent.
4. **Verify**: Run Step 7 (Verification) and report pass/fail results.
5. **Report manual steps**: Do not fake GUI logins, SSH key uploads, or macOS Accessibility permissions—list remaining items from Step 6 clearly at the end.

## Conventions
- Target **Apple Silicon macOS** (`/opt/homebrew`) unless explicitly noted otherwise.
- Keep configs portable, minimal, and idempotent.
- Think critically about every proposal (including user suggestions): actively look for flaws and prefer simpler, faster, lower-resource solutions over extra dependencies or wrappers.
