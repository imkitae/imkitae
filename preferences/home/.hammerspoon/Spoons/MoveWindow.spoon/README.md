# MoveWindow

Move/resize the focused window across displays and within the current screen.

## Hotkeys

| Action  | Key           | Description                              |
|---------|---------------|------------------------------------------|
| up      | Ctrl+Alt+↑   | Slot navigation (↑) / display move        |
| down    | Ctrl+Alt+↓   | Slot navigation (↓) / display move        |
| left    | Ctrl+Alt+←   | Slot navigation (←)                       |
| right   | Ctrl+Alt+→   | Slot navigation (→)                       |
| full    | Ctrl+Alt+F   | Center window at full-screen size (1:1)  |
| center  | Ctrl+Alt+D   | Center window at 70%×75%                 |
| small   | Ctrl+Alt+S   | Shrink to 40%×30%, near bottom-left      |

## Arrow keys

Arrow keys behave differently depending on whether the focused window sits in
a 3×2 grid slot (a window whose frame matches one of the six slots).

### Window NOT in a slot

- **←/→**: enter the nearest empty slot, using the window's *center point* as
  the anchor. Slots on the input side of the window are preferred first; a slot
  exactly aligned with the window's center x (center column) counts for both
  directions. If that side is full, the nearest empty slot on the other side is
  used. Distance ties resolve deterministically: the row matching the window
  center's screen half (above vertical middle → top row, below → bottom row)
  wins, then the lower slot number.
- **↑/↓**: plain display move, keeping the window's size — same as the old
  display-move hotkeys.

### Window in a slot → navigate slots

- **←/→**: move to the next empty slot scanning row-major through the whole
  grid (slot 3 → 4, slot 1 → 6), skipping occupied slots.
- **↑/↓**: move to the same column's opposite row (1↔4, 2↔5, 3↔6). If that
  slot is occupied, or the arrow points at a screen edge (up from top row /
  down from bottom row), the window moves to the *same slot* on the next
  display — like the old display-move hotkeys did.

## Notes

- Grid slots form a 3×2 layout on the current screen (each cell ⅓ width × ½ height),
  computed from the usable area (`screen:frame()`, i.e. excluding menu bar and Dock).
- A window counts as "occupying" a slot only when another window's frame matches
  the slot frame exactly (small tolerance for terminal cell-snapping); resized or
  misaligned windows leave the slot free.
- Display moves disable animation (`moveToScreen` with duration 0). When moving
  from a slot to another display, the window lands on the same slot number there.
- Display wrap-around is circular via modulo arithmetic.
