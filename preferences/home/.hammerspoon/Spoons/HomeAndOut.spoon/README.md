# HomeAndOut

Toggle between "home" and "out" (office) modes — flips natural scroll direction and Wi-Fi simultaneously.

## Hotkeys

| Action | Key | Description            |
|--------|-----|------------------------|
| toggle | —   | Run the toggle action  |

## Behavior

- Natural scrolling ON → turns it OFF + disables Wi-Fi ("out" mode)
- Natural scrolling OFF → turns it ON + enables Wi-Fi ("home" mode)

## Warnings

- Scroll direction toggle uses AppleScript UI automation on System Settings — fragile, may break on macOS updates.
- Wi-Fi toggle uses `hs.wifi.setPower`.
