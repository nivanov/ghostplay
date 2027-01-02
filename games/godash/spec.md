# GoDash

A single-player terminal game for GhostPlay, and a Go clone of Boulder Dash (1984). The player digs through caves, collects diamonds, stays clear of falling boulders and flies, and gets to the exit before time runs out. The game name is `godash`, spelled GoDash. The code goes in `games/godash`, and it is started with `go run ./games/godash`.

GoDash is a part of the GhostPlay source and has to show what the engine can do. The reference for structure, code style and visual polish is `games/yamdigger`: read its `spec.md` and its code before you start.

## Decisions

From the user:

| Topic | Decision |
| --- | --- |
| Name and place | `godash`, spelled GoDash, in `games/godash` |
| Rules and caves | Those of classic Boulder Dash, from GDash |
| Technical and visual reference | `games/yamdigger` |
| Quality | State of the art for a terminal game, in looks and in gameplay |
| Caves | Boulder Dash 1 and 2: 20 caves each, 5 difficulty levels. Decided on 2026-12-30. The rules for both were checked with recorded games, see [Replays](#replays). |
| Movement keys | A tap is exactly one step. Holding a key keeps moving. Tab switches to a run mode. Decided on 2026-12-30. A terminal doesn't report key releases, and one step too many is often deadly. |
| View | The built-in camera of GhostPlay (`gp.Camera`) scrolls the cave. Decided on 2026-12-30. |
| Sprites | Large, 4x2 or even 4x4 characters. Decided on 2026-12-30. See the next table for the choice between the two. |
| Colors and design | Inspired by the pictures in [The evolution of Boulder Dash](https://boulder-dash.com/retro-gamer-magazine-the-evolution-of-boulder-dash/). Decided on 2026-12-30. See [Design and colors](#design-and-colors). |

Proposed in the review of this spec on 2026-12-30. **The user has not confirmed these yet.** Unless the user changes them, implement them as written.

| Topic | Proposal | Why |
| --- | --- | --- |
| Cell size | 4x2 characters | A character is about twice as high as wide, so 4x2 looks square. 4x4 would look twice as high as wide, and an 80x24 terminal would show only 5 rows of cells, too few to see a boulder coming. |
| Smallest terminal | 80x24 | Shows 20x11 cells. The original showed 20x12. |
| Rules | Exactly those of GDash, tick by tick | Replays are then an objective test |
| Cave colors | Those of the Atari version, for the caves of both games | Most of the screenshots of the first two games on the page are from it, and GDash has its colors for all 40 caves. The rules and maps still come from the C64 files. |
| Sounds | Generated, as in Yam Digger | No questions about their origin |
| Run | All milestones without a stop. The user plays the game at the end. | As for Yam Digger |
| Git | Local branch `godash`, one commit per milestone, no push | As for Yam Digger |
| Engine | Only bug fixes, each with a test and listed in the final report. Work around missing features in `games/godash`. | As for Yam Digger |

**Before the branch is published:** "Boulder Dash" is a registered trademark of BBG Entertainment GmbH, which also claims the copyright in the game. The MIT license of GDash covers the work of the GDash authors, and it can't give permission for the caves of the original game. The user has to decide if the caves and replays can be published. The automated run must not push. Don't use the name "Boulder Dash", the original title picture or the original music in the title, logo or sounds. Take only colors and ideas from the page with the design: don't copy its pictures, the logo or the figure of Rockford, which is also a trademark. A credit line such as "Inspired by Boulder Dash (1984)" is fine.

## Sources

Use GDash at commit `545308ac13b926da7fc1e0e08f0dbfb7bdee816b`:

```sh
git clone https://github.com/meonwax/gdash
git -C gdash checkout 545308ac13b926da7fc1e0e08f0dbfb7bdee816b
```

Clone it to a temporary folder outside of this repository. Don't run its scripts. Building it needs GTK and isn't necessary.

| File in GDash | Use |
| --- | --- |
| `caves/various/Boulder_Dash_1.bd`, `Boulder_Dash_2.bd` | The caves. Copy them. |
| `caves/various/Boulder_Dash_1_Atari.bd`, `Boulder_Dash_2_Atari.bd` | Only the `Colors` lines, for the color schemes. Don't use their maps. |
| `src/cave/colors.cpp` | The palette `Vice new` for the 16 color names of the C64 |
| `replays_example.bd` | 12 won games in BD1. Copy it to `testdata`. |
| `caves/Dustin/Boulder_Dash-The_Expert_Levels.bd` | 94 won games in harder caves with the BD1 rules. Copy it to `testdata`. |
| `caves/Dustin/Boulder_Dash_2-The_Expert_Levels.bd` | 97 won games in harder caves with the BD2 rules. Copy it to `testdata`. |
| `src/cave/caverenderedengine.cpp`, function `iterate` | The rules, if something in this spec is unclear |
| `src/cave/caverendered.cpp` | How a cave is built, and its speed |
| `src/cave/object/*.cpp` | How the objects of a cave are drawn |
| `src/cave/cavestored.cpp`, function `set_gdash_defaults` | Default values of the properties |
| `src/cave/helper/caverandom.cpp`, `cavereplay.cpp` | Random numbers and the format of replays |

GDash has the MIT license, so its code can be used with its copyright notice. Write idiomatic Go from the rules in this spec, and don't translate the C++ line by line. Put the GDash license text into `caves/CREDITS.md`, together with the sources of the caves and replays and the open question about publishing them. Don't copy its sounds, music or graphics.

Further reading, only for background: [Inside BoulderDash](https://elmerproductions.com/sp/peterb/insideBoulderdash.html) and the [BDCFF object pages](https://elmerproductions.com/sp/peterb/BDCFF/objects/0000.html) by Peter Broadribb. If they differ from GDash, GDash is right.

## Scope

In the first version: 40 caves with 5 difficulty levels, title with a choice of game, cave and level, play, pause, game over and win screens, sounds, and loading a cave file.

Not in the first version: cave editor, saved high scores, saved games, replays in the game, diagonal moves, gamepads, two players, and the other elements of GDash (bombs, acid, biters, water, keys and so on).

## Rules

### Grid and ticks

- A cave is 40x22 cells. Row 0 is at the top. The visible part of an intermission is only 20x12, but the whole map is simulated.
- The world changes only in ticks. A tick scans all cells by rows from the top, and in each row from left to right, and processes each element once.
- **Border:** row and column can be outside of the map. For x < 0 or x >= 40, the position goes on in the row above or below: x = -1 in row y is x = 39 in row y-1. Then y wraps around modulo 22. All reads and writes in a tick use this.

### Scanned elements

An element that is written during a tick is marked as scanned, so that it doesn't move twice. The mark changes the results, so it must work exactly like this:

- These elements get the mark: boulder, diamond (both also when falling), firefly, butterfly, amoeba, player, expanding wall, the first stage of an explosion, and the first stage of a diamond birth. All other elements never have it.
- When the scan gets to a marked cell, it only removes the mark.
- After an element was processed, the mark of its own cell is removed. A mark in a cell above or to the left stays until the end of the tick.
- An element with the mark isn't equal to the one without it, and has none of the properties below. For example, nothing rolls off a marked boulder, the player can't push it or take a marked diamond, and a marked fly doesn't explode when it is hit. The only exception: flies also explode next to a marked player.
- After the scan, all marks are removed. Then each first stage of an explosion or of a diamond birth becomes the second stage.

### Elements

| Element | Rolls off | Explodes when hit | Kills flies next to it | Other |
| --- | --- | --- | --- | --- |
| Space | | | | |
| Dirt | | | | The player digs it. Amoeba grows into it and into space. |
| Wall | yes | | | |
| Steel wall | | | | The only element that explosions don't destroy |
| Magic wall | | | | Looks like a wall until it is active |
| Boulder, diamond | yes | | | Only when they don't fall |
| Falling boulder, falling diamond | | | | |
| Firefly, butterfly, each in 4 directions | | yes | | |
| Amoeba | | | yes | |
| Player | | yes | yes | |
| Slime, expanding wall | | | | Only in BD2 |
| Inbox, 3 birth stages, closed and open exit | | | | |
| Explosion stages 1 to 5, diamond birth stages 1 to 5 | | | | |

### What each element does in a tick

"Move" means: write the element to the new cell, and space to the old one.

- **Boulder, diamond:** if there is space below, it moves down and is now falling. Otherwise, if the element below is one that things roll off: if the cells to the left and below left are space, it moves **left** and is now falling. If not, the same to the right.
- **Falling boulder, falling diamond.** The first rule that applies:
  1. Below is a magic wall: see [Magic wall](#magic-wall).
  2. Below is an element that explodes when hit: that element explodes.
  3. Below is space: it moves down.
  4. Things roll off the element below: it moves left or right as above, and is still falling.
  5. It stops, and is a normal boulder or diamond again.
- **Firefly, butterfly:** if one of the 4 cells next to it kills flies, it explodes. Otherwise it tries its preferred turn: to the left (counterclockwise) for a firefly, to the right for a butterfly. If there is space, it turns and moves there. If not, it moves straight on if there is space. If not, it stays and turns in the other direction, away from its preferred turn.
- **Explosion:** all 9 cells around and including the center become stage 1 of an explosion, or stage 1 of a diamond birth if a butterfly explodes. Steel walls stay. Everything else is destroyed, also the exit. Other flies or players in the 9 cells don't start another explosion.
- **Stages:** each stage becomes the next one. After stage 5, an explosion becomes space, and a diamond birth becomes a diamond.
- **Closed exit:** becomes an open exit if enough diamonds are collected.
- **Expanding wall:** if there is space to the left, it writes an expanding wall there. If not, the same to the right.
- **Slime:** draws a number from the C64 generator in each tick, also if nothing can pass. If `number & SlimePermeabilityC64` is 0, there is space below, and there is a boulder or diamond (not falling) above, then the cell above becomes space and the same element appears below, falling.

### Player

- **Birth:** the cave starts 2 seconds after the first tick (see [Time](#time-and-speed)). After that, an inbox becomes birth stage 1 as soon as its flash is off, then stages 2 and 3, then the player. The flash is a flag that starts as off. It is toggled at the start of each tick, and for the scan also after each inbox.
- **Move:** in each tick the player can go 1 cell left, right, up or down. Into space, dirt, a diamond or the open exit the player moves. Everything else blocks.
- **Push:** a boulder that doesn't fall, to the left or right, with space behind it. The chance is 25% per tick. The random number is drawn only if there is space behind it. If it works, the boulder and the player both move 1 cell, and the boulder isn't falling.
- **Snap:** the player does the same as in a move, but stays in place, and the target cell becomes space. This also works for pushing.
- **Diamonds:** each gives the first number of `DiamondValue`. When `DiamondsRequired` are collected, the exit opens, and from then on each gives the second number.
- **Win:** the player goes into the open exit.
- **Death:** an explosion destroys the player. The cave goes on for the effects. It is over when no player, inbox or birth stage was processed for 16 ticks.
- More diamonds than required are allowed.

### Magic wall

- It is dormant, then active, then expired. It becomes active when the first falling boulder or diamond hits it, and stays so for `MagicWallTime`.
- A falling boulder or diamond that hits it always disappears. If the wall is active and the cell below the wall is space, a falling diamond appears there for a boulder, and a falling boulder for a diamond.

### Amoeba

- It is asleep, awake, too big or enclosed. It wakes up when one of its cells has dirt or space next to it.
- Each cell counts itself. While no cell in this tick could grow, the cell checks if there is dirt or space next to it. If so, the amoeba isn't enclosed in this tick, and is awake.
- If it is awake, each cell draws a random number and grows with a chance of 3.125%, or 25% after `AmoebaTime`. If it grows, it draws a direction: 0 up, 1 down, 2 left, 3 right. It grows there if the cell is dirt or space.
- At the end of a tick in which it is awake: with 200 or more cells it is too big. If no cell could grow, it is enclosed, also if it is too big at the same time.
- In the next tick each cell of a too big amoeba becomes a boulder, and of an enclosed one a diamond.
- `AmoebaTime` counts from the first tick. With `AmoebaProperties.immediately=false` it counts only while the amoeba is awake.
- If `MagicWallProperties.convertamoeba` isn't `false`, an active magic wall makes the amoeba enclosed at the end of each tick.

### Time and speed

The length of a tick depends on the cave, and changes during the game. In whole milliseconds, each division rounded down:

```
extra    = 2600 if the cave has fireflies + 2600 if butterflies + 5200 if amoeba (at the start only)
BD1      = int(88 + 3.66*CaveDelay + (cost+extra)/1000)      an intermission has 60 in place of 88
BD2      = max(60 + (cost+extra)/1000, 20*CaveDelay)
ms       = FrameTime
```

`cost` is the sum over all elements that were processed in the last tick: boulder and diamond, also when falling, 156, firefly and butterfly 384, amoeba 260, player 32, each stage of an explosion or diamond birth 280, slime 211, expanding wall 111, and 1200 for each explosion that starts. Cells with the scanned mark have no cost. Before the first tick it is the sum over the whole map.

A tick takes 98 to 191 ms in the normal BD1 caves and 61 to 116 ms in the intermissions. BD2 has 120 to 180 ms.

After each scan, calculate the length of the tick, then subtract it from all running times, in this order: cave time (only after the start of the cave), magic wall (only if active), amoeba, time to the start of the cave. A second has 1200 ms with `PALTiming=true` and 1000 ms without. The cave starts after `HatchingTime` seconds, by default 2. With `CaveScheduling=ms` it starts after `HatchingDelay` ticks, by default 21.

If the cave time gets to 0, the player loses a life. If the player gets into the exit in the same tick, the cave is won.

### Random numbers

There are two generators. Both are a part of the world, so that a copy of it goes on with the same numbers.

1. The C64 generator fills the cave and is used by slime. The slime goes on where the filling has stopped.

   ```go
   // next returns a number from 0 to 255. The start is a = 0, b = RandSeed of the level.
   func (r *c64Rand) next() int {
       t1, t2 := r.a&1<<7, r.b>>1&0x7f
       s := r.b + r.b&1<<7
       s = s&255 + s>>8 + 0x13
       r.b = s & 255
       s = r.a + s>>8 + t1
       s = s&255 + s>>8 + t2
       r.a = s & 255
       return r.a
   }
   ```

2. Pushing and amoeba use the generator of GLib, which is MT19937 with the usual seeding (`x[i] = 1812433253*(x[i-1]^(x[i-1]>>30)) + i`). A number from 0 to n-1 is made like this:

   ```go
   // The same as g_rand_int_range(0, n).
   left := (0x80000000 % n) * 2
   if left >= n { left -= n }
   // Draw until the 32-bit number is <= 0xffffffff-left. The result is that number % n.
   ```

   A chance is `intn(1000000) < p`: 250000 for pushing, 31250 and 250000 for amoeba. In the game the seed is random, and in a test it is that of the replay.

### Score, lives and progress

| Event | Points |
| --- | --- |
| Diamond | `DiamondValue` of the cave |
| Each second that is left at the end | `TimeValue`, by default the level, 1 to 5 |

- The time that is left is counted down after a win. Above 60 seconds, each step takes 9 seconds and gives 9 times the points. A part of a second at the end counts as a whole one.
- The player starts with 3 lives and gets one more at every 500 points, up to 9.
- A death, a timeout or giving up costs a life, and the cave starts again. The points stay.
- In an intermission a failure costs no life, and the next cave follows in any case. The player gets a life when an intermission starts.
- The order is that of the file: caves A to D, intermission 1, E to H, intermission 2, and so on. After the last cave the first one follows with the next level. After level 5 comes the win screen.
- A new game can start at each of the 16 normal caves and at levels 1 to 5.

## Cave files

The format is BDCFF, a text format with `[cave]`, `[objects]` and `[replay]` sections.

- Lines are `Key=Value`. The number of levels is 5: a value with 5 numbers has one for each level, and a single number is for all levels. An empty value is the same as a missing one.
- A `[cave]` section has other sections in it, such as `[highscore]`. After their end, the properties of the cave go on.
- `Name`, `Description` and `Story` are texts. Ignore unknown properties, and also `TitleScreen`.

| Property | Default | Meaning |
| --- | --- | --- |
| `Intermission` | false | |
| `Size` | `40 22 0 0 39 21` | Width, height, and the visible part: left, top, right, bottom |
| `Colors` | | Border, background, colors 1 to 3, amoeba, slime. See [Design and colors](#design-and-colors). |
| `DiamondsRequired`, `CaveTime` | 10, 999 | Per level |
| `DiamondValue` | `0 0` | Before and after the exit opens |
| `TimeValue` | `1 2 3 4 5` | Per level |
| `CaveScheduling` | `ms` | `bd1`, `bd2` or `ms` |
| `CaveDelay`, `FrameTime` | 0, 200 | Per level |
| `PALTiming` | false | |
| `HatchingTime`, `HatchingDelay` | 2, 21 | Per level, see above |
| `RandSeed` | `0 1 2 3 4` | Per level |
| `InitialFill` | `DIRT` | |
| `RandomFill` | | 4 pairs of element and number |
| `AmoebaTime`, `MagicWallTime` | 999 | Per level |
| `AmoebaThreshold` | 200 | Per level |
| `AmoebaProperties.immediately` | true | |
| `MagicWallProperties.convertamoeba` | true | |
| `SlimePermeabilityC64` | 0 | Per level |

Build the map in this order:

1. Rows 1 to 20, all 40 columns, row by row: draw a number, start with `InitialFill`, and go through the pairs of `RandomFill`. Each pair with number < its value replaces the element, so the last one wins.
2. Steel wall around the map.
3. The objects, in the order of the file. If x is outside of the map, it goes on in the next row as in the border rule, but y doesn't wrap: what is above or below the map isn't drawn.

| Object | Meaning |
| --- | --- |
| `Point=x y E` | |
| `Line=x1 y1 x2 y2 E` | See `CaveLine::draw`, which has its own way to round |
| `Rectangle=x1 y1 x2 y2 E` | Only the border |
| `FillRect=x1 y1 x2 y2 E [F]` | Border of E, filled with F, or with E if there is no F |
| `Raster=x y nx ny dx dy E` | **nx by ny points** with the distances dx and dy. These aren't corners. |
| `Add=dx dy E F` | For each E in the map, from the top left, write F at that distance |

Elements in the files: `SPACE`, `DIRT`, `WALL`, `STEELWALL`, `MAGICWALL`, `BOULDER`, `DIAMOND`, `INBOX`, `OUTBOX` (the closed exit), `AMOEBA`, `SLIME`, `HEXPANDINGWALL`, and `FIREFLYx` and `BUTTERFLYx`, where x is the direction: `l`, `u`, `r` or `d`.

The flag `-caves <file>` loads another file. An unknown element, object or value of `CaveScheduling`, a size other than 40x22, or a cave without an inbox or exit is an error with the file and line. The game doesn't start with a part of a file.

## Replays

`[replay]` sections have a `Level` (default 1), a `RandomSeed`, the `Score`, sometimes a `CheckSum`, and `Movements`. This is one entry for each tick, from the first one: `u`, `d`, `l`, `r`, or `.` for no move. Capital letters are snaps. A number after it repeats it: `r7` is 7 ticks to the right. With two letters such as `ur`, the horizontal one counts.

`CheckSum` is Adler-32 over the characters of the start map, row by row, printed as a signed 32-bit number:

```
space ' '   dirt '.'   wall 'w'   steel 'W'   magic 'M'   exit 'X'   inbox 'P'
boulder 'r'   diamond 'd'   amoeba 'a'   slime 's'   expanding wall 'x'
firefly l u r d: 'Q' 'o' 'O' 'q'      butterfly l u r d: 'C' 'b' 'B' 'c'
```

The rules in this spec were checked with a prototype in Go. These are its results, and the test must get the same ones:

| File | Replays | Exit on the last entry of the replay | Same score |
| --- | --- | --- | --- |
| `replays_example.bd` | 12, all with the right checksum | 12 | 11 |
| `Boulder_Dash-The_Expert_Levels.bd` | 94, no checksums | 92 | 78 |
| `Boulder_Dash_2-The_Expert_Levels.bd` | 97, no checksums | 97 | 94 |

The exceptions, for a table in the test:

| File | Cave and level | Stored score | Expected score |
| --- | --- | --- | --- |
| Example | F1 | 234 | 276 |
| Expert 1 | B3, B4 | 227, 328 | 297, 408 |
| Expert 1 | E4, E5 | 416, 445 | 408, 427 |
| Expert 1 | G4, H2, L3, M3 | 844, 336, 552, 756 | 964, 396, 692, 826 |
| Expert 1 | N2, N3, N4 | 828, 850, 796 | 888, 920, 876 |
| Expert 1 | O2, O3, P4 | 460, 600, 304 | 580, 740, 472 |
| Expert 1 | M2, M4 | 754, 743 | **No win.** Skip them with a reason. |
| Expert 2 | C2, C3, D4 | 747, 729, 440 | 927, 939, 443 |

In all score exceptions except D4, the difference is a whole number of seconds, mostly 10, 20 or 30. So the author probably changed the cave times after the recording. The reason for M2 and M4 isn't known. If your implementation wins them, that is fine: remove them from the table and say so in the final report.

A replay that ends differently means a bug in the rules. Never change a replay, a cave or a number in these tables to make a test pass. To find the bug, look for the first tick that is wrong: print the map around the player, and compare it with the rule in `iterate`.

The same replays also win 15 of the 20 original BD1 caves at level 1: all except G, N, O, P and intermission 3. For A, B, C, D, F, H, I, K, L, M and intermission 1 use the replay in `replays_example.bd`, and for E, J and intermissions 2 and 4 one of those in the first expert file. Add a test for this. The other caves don't need a recorded win, because they were a part of published games.

## Controls

Terminals report key presses but no key releases, and the engine passes on only the last key of each frame. A held key is repeated by the terminal after a delay of about 0.4 seconds.

| Key | Action |
| --- | --- |
| Arrow keys, or W A S D | Move |
| Shift with W A S D, or X and then a direction | Snap: take the cell without moving |
| C, or `.` | Stop, and forget waiting steps |
| Tab | Switch between step mode and run mode |
| P | Pause and continue |
| R | Give up: lose a life and restart the cave |
| N | Skip: go to the next cave. The points of this cave from all tries are lost, and also the new lives for them, but not the last life. It doesn't work after a death, or in the first 0.8 seconds of a cave, because the key can still be held down from the title screen. |
| Ctrl-A | Sound on and off, as in the other games |
| Space | Back to the title screen. There, Enter continues the game and N starts a new one, as in Yam Digger. |
| Q, Ctrl-C | Quit |

The engine uses Ctrl-Q and F12.

**Step mode** is the default:

- A key press is one step, in the next tick. Up to 2 steps wait. A key for another direction replaces the waiting steps.
- If two events of the same key are at most 110 ms apart, the key is held. Then the player moves in each tick, until there was no event for 120 ms or another key is pressed. Events while a key is held don't add steps.
- A step against a boulder tries to push until it works, for at most 8 ticks. Another key ends this. Without it, 3 out of 4 taps would do nothing.

**Run mode:** a key press starts a run that goes on until another key is pressed or the way is blocked. A run pushes in the same way.

The status line shows the mode. The first key in a cave isn't needed to start it, because the birth of the player gives enough time. After Space and Enter, the cave is paused until a key is pressed.

The code for the keys has no clock and no engine in it: it gets key events with a time, and returns the action for a tick. That way all these cases can be tested.

## From graphics to ASCII

### Size and view

- A cell is 4 columns by 2 rows. Use the constants `cellW` and `cellH` everywhere, so that the size can be changed together with the art.
- A whole cave is 160x44 characters, and an intermission 80x24.
- `GameInfo.MinDim` is 80x24: 22 rows for the cave, 1 row for a line and 1 row for the status. A larger terminal shows more of the cave.

### Camera

The play scene uses `gp.Camera` for all scrolling. Read `camera.go`, `examples/camera` and the type `view` in `game_loop.go` first.

- **Scene:** its size is the cave plus 2 rows at the bottom: 160x46, or 80x26 for an intermission. Without these 2 rows, the status line would always hide the last row of cells. All positions of the cave, the effects and the lights are those in the scene.
- **One scene for each try.** The size of a scene can't change, and on the first frame of a scene the camera is at the tracked object at once. So each start of a cave, also after a death, is a new play scene with a new ID, and the old one is deleted. Score, lives, music and the mode of the keys are kept outside of it. The music goes on from one scene to the next.
- **Tracking:** the camera tracks an object with the ID `player`. Its `Rect` is the 4x2 area where the player is drawn in this frame, between two cells too, and it is set in `Update`. Before the birth it is at the inbox. After the death it stays where the player was, and the object must not be deleted, because the tracking would stop.
- **Focus frame:** the insets are a quarter of the visible area on each side, and 2 more rows at the bottom for the status line. Set them again when the size of the camera frame changes.
- **Panning:** `SetMinPanningX(false)` and `SetMinPanningY(false)`, so that the camera goes on until the player is in the center and shows what is ahead. The step is 2 columns and 1 row per frame. The default of 1 column is too slow: in the fastest cave the player moves 4 columns in 2 frames. Tune this when you see it.
- **Status line and dialogs** must stay in place while the camera moves. Draw them in `Render` at positions relative to `ctx.CameraFrame()`. In `Update`, this is still the frame before the camera has moved, so they would shake. `gp.CenteredImageSprite` centers on the whole scene and not on the visible part, so write a sprite for the dialogs that centers on the camera frame.
- **Status line:** the last 2 rows of the camera frame, over its full width, in front of the cave and all effects.
- **Shaders** with `EntireFrame` already use the camera frame. The own shaders for light and waves must also calculate only the pixels inside of it. Lights outside of it can still shine into it.
- If the terminal is larger than the scene, the engine centers the scene.
- The title, game over and win scenes have the size of the terminal and don't use the camera.

If the camera has a bug or can't do one of these things, follow the decision about the engine above: fix bugs with a test, and list everything else in the final report. Don't write a second camera in the game.

### Smooth movement

The rules move things by whole cells, and the screen has 30 frames per second, so there are 2 to 6 frames for each tick. The world records for each cell where its element came from in the last tick. The renderer moves the element from there during the tick. This is only the look: the rules never use it.

- The player, flies, boulders and diamonds glide. A pushed boulder and the player move together.
- A tick starts when its time has passed. At most one tick runs per frame, so that the game slows down after a hiccup and doesn't jump.

### Cells

First draft. Improve it when you see it on the screen, but keep it so that all elements can be told apart by their shape alone, without colors.

```
boulder   diamond   dirt      wall      steel     magic wall, active
/""\      /==\      .:,.      _|__       o o      ~*~+
\__/      \==/      ,.':      __|_       o o      +~*~

firefly A and B     butterfly A and B   amoeba    slime     exit
[/\]      [<>]      \\//      .\/.       o        ~-~-      closed: like steel
[\/]      [<>]      //\\      ./\.         o      -~-~      open: a blinking door
```

`.` in the butterfly is an empty character. In the dirt it is a dot. Almost every cell also has background colors, see [Design and colors](#design-and-colors). They are what makes a cell look like a solid block.

The player is a small miner with a head, a lamp and 2 legs, in 4x2 characters: stand, run left and right in 2 frames each, push left and right, up and down, and snap. A player who stands still blinks, and after 5 seconds taps with a foot.

- **Boulders** turn while they roll and fall, in 4 frames.
- **Diamonds** glint, one after the other.
- **Dirt** has a texture that is always the same at a place. Its edge to space is ragged.
- **Expanding wall and dormant magic wall** look exactly like a wall. That is a part of the game.

### Design and colors

The design follows the pictures in [The evolution of Boulder Dash](https://boulder-dash.com/retro-gamer-magazine-the-evolution-of-boulder-dash/), mostly those of the Atari version. Look at them before you draw. All that is needed from them is written down here, in case the page isn't available.

What to take from them:

- **3 colors for each cave.** Dirt, walls, steel, boulders, diamonds and flies all use the same 3 colors and black. Each cave has other colors: orange and gray, purple, blue and lime, teal and orange. That is why each cave looks different with the same elements.
- **Full surfaces.** Steel is a colored plate with rows of dark holes. Dirt has horizontal layers, with some specks in the color of the walls. Bricks are light, on a darker wall. Only empty space is black.
- **Light from above.** The upper part of a boulder has the light color, and the lower part the color of the walls.
- **Diamonds are the brightest thing in the cave**, with horizontal stripes.
- **Fireflies are squares in squares**, with a light frame. **Amoeba** is a surface in a color that nothing else has, with small dark spots.
- **Later versions** of the game have dark caves with light around the player and shining diamonds. The light and effects below follow them.

Colors 1, 2 and 3 are those of `Colors`. "2 at 55%" is color 2 mixed with 45% of the background color. These mixes were checked in a picture with 6 schemes.

| Element | Background | Characters |
| --- | --- | --- |
| Space | Background color | |
| Dirt | 1 at 62% in the upper row, 1 at 42% in the lower row | 1, a bit lighter. One in 6 has color 2. |
| Wall, dormant magic wall, expanding wall | 2 at 55% | 3 |
| Steel, closed exit | 2 at 70% | 2, very dark |
| Boulder | In the middle: 2 with 20% of color 3 above, 2 below. The 2 outer columns: 2 at 50%. | 3 above, a mix of 2 and 3 below |
| Diamond | In the middle: 3 with 50% white above, 3 below. The outer columns are transparent. | Stripes: 2, a bit darker. Edges: 3 with 40% white. |
| Firefly | Outer columns: 3. In the middle: 2, dark. | White in the middle. The `[` and `]` are only the frame, and aren't drawn. |
| Butterfly | In the middle: 2 at 60% | White in the middle, 3 at the edges |
| Amoeba, slime | Their own color from `Colors` | The same, dark |
| Active magic wall | 2 and 3 in turns | White |
| Player | Transparent | The same in all caves: head white, lamp `#FFE27A`, body and legs `#FF5AAA` |
| Open exit | Transparent | The same in all caves: `#40FF60` |

The pink of the player is inspired by the drawing of the hero on the page. The figure is an own one: a miner with a lamp, without the striped shirt.

**Schemes:** put them into `colors.go`, as a table from game and cave to 6 colors: background, 1, 2, 3, amoeba, slime. Take them from the `Colors` lines of the 2 Atari files. The caves there have the same order and the same letters as in the C64 files. Don't change the copied cave files. For example:

| Cave | Background | 1 | 2 | 3 | Amoeba | Looks like |
| --- | --- | --- | --- | --- | --- | --- |
| BD1 A | `#380F0C` | `#98510E` | `#5B595D` | `#BEBEBE` | `#4E5606` | Orange dirt, gray stone, dark red background |
| BD1 B | `#000000` | `#671869` | `#0D4596` | `#A9C83C` | `#404040` | Purple dirt, blue boulders, lime bricks |
| BD1 E | `#000000` | `#64421F` | `#4D378A` | `#E0A4EA` | `#404040` | Brown dirt, violet steel |
| BD1 G | `#000000` | `#69312C` | `#893D8E` | `#E8A7AE` | `#4E5606` | Red-brown dirt, purple boulders, olive amoeba |
| BD1 H | `#000000` | `#56252B` | `#1963A2` | `#78A4DB` | `#404040` | Dark red dirt, light blue stone |
| BD2 D | `#000000` | `#0A5651` | `#98510E` | `#FDCF81` | `#4E5606` | Teal dirt, orange stone, sand-colored bricks |

The Atari files have codes such as `Atari26`. Use these values for them. Those with a star were measured in the pictures on the page. The others are the palette `BuiltIn` of GDash, with some blue and violet ones made darker to fit the measured ones.

| Codes | Values |
| --- | --- |
| 00 to 0c | 00 `#000000`, 04 `#404040`, 06 `#5B595D`*, 08 `#808080`, 0c `#BEBEBE`* |
| 14 to 2e | 14 `#64421F`*, 16 `#986000`, 20 `#380F0C`*, 24 `#69312C`*, 26 `#98510E`*, 2c `#FFB263`, 2e `#FDCF81`* |
| 30 to 3e | 30 `#3A0000`, 34 `#56252B`*, 36 `#9A464C`, 3c `#E8A7AE`*, 3e `#FFC6CC` |
| 44 to 5c | 44 `#671869`*, 46 `#893D8E`*, 4c `#E0A4EA`, 54 `#3F2F88`, 56 `#4D378A`*, 5a `#A58AE0`, 5c `#C6ABEF` |
| 66 to 7c | 66 `#4A42B0`, 72 `#282984`*, 74 `#1B3790`, 76 `#0D4596`*, 7c `#78A4DB`* |
| 84 to a6 | 84 `#12489C`, 86 `#2C64B4`, 96 `#1963A2`*, a4 `#0A5651`*, a6 `#267A74` |
| b4 to cc | b4 `#165F08`, b6 `#367F28`, c4 `#2F5F00`, c6 `#4F7F00`, cc `#A9C83C`* |
| d4 to fc | d4 `#4E5606`*, d6 `#6B7800`, e6 `#856D00`, f6 `#986000`, fc `#F1BA2D`* |

- **Other cave files** (`-caves`) can have C64 names: take the palette `Vice new` of GDash. For the codes in the table above, take its values. If a cave has no colors or others, use the scheme of BD1 A. That isn't an error.
- **Contrast:** the characters of boulders, diamonds, flies and the player have a contrast ratio of at least 3 to the background color of the cave (WCAG formula). If a scheme doesn't reach it, make the character lighter, and keep the hue.
- **Light** makes these colors brighter and warmer near its source. Without light, a cell has at least 70% of its color, so that the scheme can always be recognized.
- **Status line:** as at the top of the pictures, only numbers and a small diamond on black: the needed diamonds and lives in color 2, made lighter, and the rest in color 3.
- **Title, game over and win screens:** background `#01121A`, a very dark blue, logo in red `#E51D0C`, texts white, as in the header of the page. The small map of a cave uses the scheme of that cave.
- **Effects** use the colors of the cave: crumbs and dust in colors 1 and 2, sparkles in color 3 and white. Explosions are white, yellow and red in all caves.
- **8-bit colors:** choose the nearest ones. The 3 colors of a cave must stay different from each other. If 2 of them become the same, make color 3 lighter.

### Light and effects

Start from `light.go` and `effects.go` of Yam Digger. Games can't import each other, so copy what is needed and adapt it. Don't change Yam Digger.

| Event | How it looks |
| --- | --- |
| Always | The player has a lamp. Diamonds, flies, amoeba, an active magic wall and the open exit light the cave around them. Everything stays visible without light. |
| Start of a cave | The cells uncover in a random order, as in the original. The inbox flashes, and the player appears in a burst. |
| Digging | A few crumbs in the color of the dirt |
| Boulder lands | Dust, and a small shake of the picture if it fell 4 cells or more |
| Diamond taken | Sparkles, a light, and the points move up |
| Last required diamond | A flash over the whole screen and a green wave. An arrow at the edge of the camera frame shows where the exit is. |
| Fly or player explodes | Flash, wave and pieces in all 9 cells. For a butterfly the diamonds grow out of the sparks. |
| Magic wall active | It shimmers, and things that fall through it change in a flash |
| Amoeba | It pulses. New cells grow in. It gets darker when it is enclosed. |
| Less than 10 seconds left | The time blinks, and the edge of the cave gets red in the same rhythm |
| Player dies | As in an explosion, then the soul goes up, and the cave closes in a circle around that place |
| Cave won | The time runs down into the score, then the cells are covered again |
| New life | The status line glows, and stars twinkle in the empty cells for 2 seconds |
| Pause | The cave gets dark |

The effects use their own random numbers and never change the world.

Status line: diamonds that are collected and needed, value of a diamond, time, score, lives, cave and level, mode, "Sound off" if it is off, and "[Space] - Menu". It has to fit into 80 columns, so leave out labels first.

Title screen: the logo GODASH in a font of `prefabs/fonts` falls into place as boulders and diamonds, and below it a cave with the real rules plays by itself: boulders fall, flies fly around, and amoeba grows. The player chooses game, cave and level with the arrow keys and sees a small map of the cave. Game over and win screens have their own scenes, as in Yam Digger.

### Speed

- Drawing a frame with all lights and effects must take less than 10 ms at 160x46. Write a benchmark for this.
- The engine sends only changed characters to the terminal. So lights change at most 10 times per second, and colors have 64 steps per channel, as in Yam Digger.
- With 8-bit colors the background color of the cave is black, also in BD1 A and I. The surfaces of the elements keep their colors.

## Code structure

The simulation doesn't import the engine, so it can be tested without a terminal.

| File | Content |
| --- | --- |
| `main.go` | Flags `-caves`, `-cave` and `-level`, `GameInfo`, the scenes |
| `bdcff.go` | Cave files and replays: parsing and errors |
| `cave.go` | From a cave and a level to a map |
| `random.go` | The two generators |
| `element.go` | Elements and their properties |
| `world.go` | The world, the tick, time and speed |
| `player.go`, `creature.go`, `amoeba.go` | The rules of these elements |
| `round.go` | Score, lives and the order of the caves |
| `control.go` | From key events to actions |
| `camera.go` | The tracked object, the focus frame, and positions relative to the camera frame |
| `art.go` | Images, and the colors of each element |
| `colors.go` | The color schemes of the caves, and the palettes |
| `cave_sprite.go` | Draws the world |
| `light.go`, `play_effects.go` | Light, and the effects for events. Particles and waves are from `prefabs/particles` and `prefabs/shaders` |
| `play_scene.go`, `title_scene.go`, `end_sprite.go`, `dialog.go` | Scenes and dialogs |
| `audio.go`, `sounds/*.wav` | Sounds |
| `internal/gensounds` | The program that makes the sounds |
| `caves/*.bd`, `caves/CREDITS.md` | Caves |
| `testdata/*.bd` | Replays |

```go
// newWorld returns the start of a cave at a level from 0 to 4. The seed is for pushing and amoeba.
func newWorld(c *cave, level int, seed uint32) *world

// tick moves the world forward by one tick. The events are for sounds, effects and the score. They are
// valid until the next tick.
func (w *world) tick(in action) []event

// tickTime returns how long the last tick takes.
func (w *world) tickTime() time.Duration
```

- The world is deterministic: the same cave, level, seed and actions always have the same result.
- A tick doesn't allocate memory.
- Follow `CLAUDE.md`: license header, logo comment, the alias `gp`, no new dependencies.

## Sounds

- Generated with `internal/gensounds`, as in Yam Digger: digging, step in space, boulder lands, diamond lands (8 variants in different pitches), diamond taken, push, explosion, exit opens, amoeba (loop), magic wall (loop), last 9 seconds (a tone that rises), time over, cave uncovers, time runs down, new life.
- Title music, a loop for the caves, win and game over: copy those of Yam Digger.
- In one tick, each sound plays once at most. Boulders that land far outside of the camera frame are quieter.

## Tests

- **Replays:** the 3 tables above. This is the most important test.
- **Parser:** each object, defaults, sections in sections, and each error. All 40 caves at all 5 levels load, with one inbox and one exit each.
- **Generators:** the first numbers for a few seeds. For MT19937 with seed 5489 the first output is 3499211612.
- **Rules:** small maps written as text in the test, with the expected map after each tick, for each rule above. Include the scanned mark, the border, rolling to the left first, both turns of the flies, 9 cells of an explosion, all states of the amoeba and the magic wall.
- **Keys:** a tap is one step, 2 quick taps are 2 steps, a held key goes on and stops, a new direction, pushing, run mode, snaps. For repeat times of 33 and 90 ms, and for ticks of 61 and 191 ms.
- **Score:** new lives, intermissions, order of the caves, level 5.
- **Drawing:** the canvas for a small world, in and between ticks, and the status line at 80 columns with the longest values.
- **Colors:** all 40 caves have a scheme, and the 6 schemes above have exactly these values. The contrast rule is true for all schemes. Colors 1 to 3 of each scheme are different, also as 8-bit colors.
- **Camera:** with the player in each corner of a cave, at 80x24, 120x40 and 200x60, the whole player is visible and not behind the status line. The status line and a dialog stay in place on the screen while the camera moves. An intermission works too.
- **Scenes:** play a replay through the play scene with a fake clock, up to the next cave.

## Milestones

Create the branch `godash` from `main` first, and commit this spec. Each milestone ends with `gofmt -l .`, `go vet ./...`, `go test ./...` and one commit. Continue with the next one without asking.

1. **Caves.** Parser, map, both generators. Done when all 12 checksums in `replays_example.bd` are right.
2. **Rules.** Done when the results for all 203 replays are those in the tables. Don't start with the looks before that.
3. **Playable.** Keys, camera, smooth movement, simple drawing, score, lives, order of the caves. Done when a replay runs through the play scene.
4. **Look.** Final art, light, effects, title, pause, game over and win screens. Check frames at 80x24, 120x40 and 160x46: as text, and as pictures if you can make them. Look at each element, and at a cave with many diamonds, one with amoeba and one with a magic wall. Check the 6 schemes in [Design and colors](#design-and-colors), and compare BD1 A, B and G and BD2 D with the pictures on the page. Improve what is hard to read, and run the benchmark.
5. **Sound and docs.** Sounds, `-caves`, and the game in the tables of `README.md`, without a picture.
6. **Review.** Read all of the code once more with fresh eyes. Start the real game in a terminal, for example in `tmux`, at the smallest and at a large size: go through all screens, play a cave, die, pause, leave and continue. Fix what you find.

If something is unclear on the way, choose the behavior of GDash for the rules and of Yam Digger for everything else, and list the choice in the final report. Don't stop to ask, except for a new dependency or something that can't be undone.

## Done

- All milestones are committed on the branch `godash`, and nothing is pushed.
- `gofmt -l .` prints nothing, and `go vet ./...` and `go test ./...` pass.
- The replay test has no exceptions other than those in the tables.
- Nothing outside of `games/godash` has changed, except `README.md` and fixes of engine bugs.

## Final report

- Results of the replays, and what is different from the tables.
- Engine bugs that were fixed.
- Choices that this spec doesn't cover.
- What needs a person: how the keys feel in both modes, how the camera feels, how the sounds sound, the picture for `README.md`, and the decision about publishing the caves.
