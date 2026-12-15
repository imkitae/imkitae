# TODO

`imkitae/imkitae` 저장소 정리 및 개선 작업 목록입니다.

## 1. 공개 저장소 프라이버시 및 구조 정리

- [ ] `preferences/`를 별도의 `dotfiles` 저장소(Private 권장)로 분리할지 여부 결정
- [x] `preferences/home/.zshrc`에서 회사/개인 전용 설정(`AWS_CONFIG_FILE`, `OPENAI_API_KEY`, `CR_PAT` 등)을 `~/.zshrc.local`로 분리 (`.zshrc.local.example` 추가)
- [x] `preferences/home/.zshrc` 내 `/Users/<username>` 하드코딩 경로를 `$HOME`으로 치환
- [ ] `preferences/Cursor/.cursor/rules/directory-policy.mdc` 내 특정 프로젝트 경로(`lambda/slack_agent`) 정리

## 2. 설정 파일 오타 수정 및 최신화

- [x] 디렉토리명 오타 수정: `preferences/home/.hammersoon` → `preferences/home/.hammerspoon`
- [x] `preferences/README.md` 오타 및 명령어 수정 (실행 가능한 런북으로 전면 개편)
- [x] Apple Silicon(`/opt/homebrew`) 기준으로 Intel(`/usr/local`) 경로 전환
- [x] 단종·구버전 도구 교체 및 정리 (`eza`, `sequel-ace`, `rectangle`, `maccy`, `Brewfile` 반영)
- [ ] `preferences/VSCode/settings.json` 내 미사용 설정 정리 (`FIG_NEW_SESSION`, `calva`, 만료된 `vs-kubernetes` 타임스탬프 등)

## 3. Dotfiles 자동화 및 재현성 개선

- [x] `preferences/Brewfile` 생성으로 CLI·GUI 앱 및 폰트 선언적 관리
- [x] macOS `defaults` 설정 및 백업/복사/검증 단계를 `preferences/README.md`와 `AGENTS.md` 플레이북으로 통합
- [x] Go 개발 환경 및 Gemini MCP(`local-sh`) 소스(`preferences/home/.local/src/local-sh/`)와 빌드 절차 추가
- [ ] `preferences/Cursor/.cursor/rules/` 정비 (빈 `service.mdc` 정리, 재사용 가능한 규칙 구조화)

## 4. GitHub 프로필 `README.md` 개선

- [ ] `Highlights` 항목에 공개 가능한 수준의 구체적 맥락·성과 보강
- [ ] `Selected Signals` 블록을 대표 프로젝트 링크 또는 Current Focus 섹션으로 개편
- [ ] 외부 링크 추가 검토 (LinkedIn, 기술 블로그 등)
- [ ] `Toolbox` 내 `amazonaws` Shields.io 배지 렌더링 정상 여부 확인
