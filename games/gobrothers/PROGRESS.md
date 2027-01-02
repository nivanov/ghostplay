# Progress of GoBrothers

Read this first when you go on after a break. Delete it in the last milestone.

## Done

- Milestone 1: world, player, blocks, loaf, Clod, Roly, rope, level parser, 1-1 and its recorded win.
- Milestone 2: the terminal writer (6bfe762).
- Milestone 3: keys, camera, simple drawing, scenes, save file. 10 KB per frame at 96x41, 20 KB at 200x60, before the art.
- Milestone 4: all enemies, lifts, flues, vines, springs, water, castles, Wardens, second quest.

## Next

- The bot and the checks of the maps, then the levels world by world (milestone 5).
- Look (milestone 6) and audio.go (milestone 7). `internal/gensounds` and `sounds` are ready, but not committed.
- Checks for the maps of castles: a loop looks the same from 7 columns before to 9 after both of its ends, has no lifts or things to collect, and starts at column 7 or later. The arrival column of `back:` and of a flue without a rim needs ground.

## Choices and deviations, for the final report

- Gravity goes on after the speed of a fall is cut to 16384. Only so the jump table comes out.
- A run steps up onto a ledge up to 2 units above the feet, so that it crosses a gap of 1 tile.
- For a stomp, the feet are judged where they were before the tick. Two enemies can be stomped in one tick.
- The grip on the rope is measured from the lower edge of the rope to the feet.
- `surface` and `night` have 32 bars. All sounds are 23.9 MB of 24.
- The writer leaves out positions only between printable ASCII characters, because half blocks can be 2 columns wide.

- Eels need 16 ticks to rise and 16 to sink, besides the 60 up and 60 down.
- A dart above the water jumps out of it every 120 ticks (7-1).
- The next Magpie comes from the right edge of the view. It flies faster than a run.
- 25% more speed in the second quest is for everything that walks or rolls.
- The world and its timer stand still for the 48 ticks in a flue.
- On lifts in pairs, the player, each awake enemy and each item weigh the same. Anything that weighs starts a falling lift.
- After 5 sparks a Warden falls, and the level still ends at the lever. The empty Hush walks and hurts, but throws nothing.
- After the lever, the time is counted into points as after the rope, without extra bells.
- Rising out of water with jump held gives a standing jump, so that the player gets onto a bank.
- The held jump of the fallback is 60 ticks. `-level` skips the title.

## Open problems

- A kicked shell bounces off the far side of a 1-tile gap. Left as it is.
