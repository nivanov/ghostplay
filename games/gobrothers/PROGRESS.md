# Progress of GoBrothers

Read this first when you go on after a break. Delete it in the last milestone.

## Done

- Milestone 1: world, player, blocks, loaf, Clod, Roly, rope, level parser, 1-1 and its recorded win.
- Milestone 2: the terminal writer (6bfe762).
- Milestone 3: keys, camera, simple drawing, scenes, save file. 10 KB per frame at 96x41, 20 KB at 200x60, before the art.
- Milestone 4: all enemies, lifts, flues, vines, springs, water, castles, Wardens, second quest.
- The bot, the checks of the maps, and the first six levels (1-1 to 1-4, 2-3, 3-4).
- Milestone 6, look: art, backgrounds, light, weather, effects. At 200x60 a castle has 99 KB per frame at most, at 96x41 45 KB. A frame takes 0.24 ms at 96x41 and 0.65 ms at 200x60.
- Milestone 7, sound: generator, music, effects, audio.go.

## Next

Stopped on 2027-01-01 at the wish of the user. All 32 levels are in, and the reviews of rules, look, screens, writer and level checks are merged. Left, in this order:

1. Branch `gb-rev-bot` (f349344): fixes of the bot review, committed but without a report, and not read or merged yet. The reviewer was stopped, so the questions may be only partly answered: are recorded wins real proof, what does rule 4 miss, is the demo safe.
2. 6-4 should become harder: 24 and 26 lives lost, less than 6-1 to 6-3. Columns 90 to 165 are nearly empty.
3. All levels in both quests: wins, `-rule4`, `-worse`. Rule 4 was last run on 5-3 before its last beetle.
4. Bytes and time per frame on a quiet machine, `go vet` and `go test` for the whole repo.
5. Branch `gb-rev-docs` (ef57187): `README.md`, `AGENTS.md`, `games/README.md`, read and ready to merge.
6. Delete this file and `levels/AUTHORS.md`, remove the worktrees and branches, write the final report.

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

- World 2: the outline has a contrast of 2.77 to the upper sky, because no color has 3 to both the dark upper and the light lower sky.
- Where a dark edge can't be seen, such as at night, the edge is light.
- Effects are drawn by the painter of the game, not by engine shaders. The light map leaves out the actors, so that they stay readable.
- The bot holds each action for 6 ticks, but it knows a map of distances with walls, flues and lifts.

- A terminal that becomes too small in play pauses the level.
- A ducking big player in a dead end below a low ceiling is pushed out to the other side.
- Kicked shells are not faster in the second quest. The bounce after a spring throw uses the gravity of the spring.
- 2-2 (30), 7-2 (30) and 7-3 (34) have more enemies than the guide of 10 to 25.
- With 256 colors, dark skies and deep water turn gray.
- 5-3 is easier than the guide (the worse bot loses 13 and 11 lives). A step was added in the gap before the halfway point, which was nearly a trap.
- `games/README.md` has a row for the game, because `README.md` links there.

## Open problems

- A kicked shell bounces off the far side of a 1-tile gap. Left as it is.

Bot review complete. Regenerated all five fallback files. Rule 4 now samples 20 playable positions. All repo tests passed before editing 6-4.

6-4 complete. Both quests won again, 46 and 56 losses. Wrong corridors now have a bot regression test.

Final checks: 64 rule 4 runs and 64 difficulty runs passed. The last version uses the ordinary estimate for short loops. Frame results and level numbers are in the final report.

Docs merged. Clarified the camera reset and kept the credit in the root README.
