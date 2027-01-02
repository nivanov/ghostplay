# Progress of GoBrothers

Read this first when you go on after a break. Delete it in the last milestone.

## Done

- Milestone 1: world, player, blocks, loaf, Clod, Roly, rope, level parser, 1-1 and its recorded win.
- Milestone 2: the terminal writer (6bfe762).

## Next

- Milestone 3: keys, camera, simple drawing, status line, bytes per frame.
- Milestone 4: other enemies; lifts, flues, vines, springs; water, castles, Wardens; save file, second quest.
- The bot, then the levels.

Sounds for milestone 7 exist (`internal/gensounds`, `sounds`), and are committed with `audio.go`.

## Choices and deviations, for the final report

- Gravity goes on after the speed of a fall is cut to 16384. Only so the jump table comes out.
- A run steps up onto a ledge up to 2 units above the feet, so that it crosses a gap of 1 tile.
- For a stomp, the feet are judged where they were before the tick. Two enemies can be stomped in one tick.
- The grip on the rope is measured from the lower edge of the rope to the feet.
- `surface` and `night` have 32 bars. All sounds are 23.9 MB of 24.
- The writer leaves out positions only between printable ASCII characters, because half blocks can be 2 columns wide.

## Open problems

- A kicked shell bounces off the far side of a 1-tile gap. Left as it is.
