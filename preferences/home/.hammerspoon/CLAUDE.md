# Hammerspoon Configuration

~/.hammerspoon — macOS automation & window management via Hammerspoon.

## Structure

- `init.lua` — Entry point. Loads remapper and Spoons.
- `foundation_remapping.lua` — Low-level key remap via macOS IOKit (capslock → f18). External lib, don't touch lightly.
- `Spoons/` — Custom Spoon plugins:
  - **MoveWindow** — Window management (center, resize, 3x2 grid 슬롯 제어. 화살표 키 통합: 슬롯 없는 창은 좌우=창 중심 앵커 기준 가장 가까운 빈 슬롯 진입 / 상하=기존 디스플레이 이동, 슬롯 창은 좌우=행 우선 다음 빈 슬롯, 상하=반대 줄 이동(막히면 타 디스플레이 같은 슬롯으로))
  - **HomeAndOut** — Natural scrolling + Wi-Fi 동시 토글 (`cmd+shift+home`)
  - **FooBar** — Spoon 개발용 보일러플레이트

## Conventions

- Lua. Hammerspoon API (`hs.*`).
- Spoon pattern: local `obj` table → methods → `return obj`. Metadata fields: `name`, `version`, `author`, `license`.
- Hotkey binding: `obj:bindHotkeys(mapping)` pattern. Always delete previous hotkeys before rebinding.
- Korean comments OK. Author: KT Kang.

## Key Reminders

- `foundation_remapping.lua` uses raw HID key codes. Changes here can break keyboard input at OS level. Test carefully.
- `HomeAndOut` drives System Settings via AppleScript UI automation — fragile, may break on macOS updates.
- Reload config after changes: `hs.reload()` or Hammerspoon menu → Reload Config.
