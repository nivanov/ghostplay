# Yam Digger

A single-player terminal game for GhostPlay. The player collects yams, shoots holes in brick walls and runs from guards. The maps, the shooting, the lava and the exit door are from LAND (1986), and the guards, the lives and the score are from Lode Runner (1983). The code goes in `games/yamdigger`, and it is started with `go run ./games/yamdigger`.

## Decisions

Decided by the user on 2026-12-29:

| Topic | Decision |
| --- | --- |
| Digging | Sideways, in the player's own row, as in LAND. Diagonal digging doesn't work in ASCII. |
| Levels | 5 warm-up maps, then the 15 maps of `LAND.SAV`, all embedded. Other LAND maps can be loaded from a folder. |
| Warm-up maps | They go from very easy to harder, so that the player doesn't start in a complex map. Added after the first play tests: first 3 maps, then 2 more, because the step to the first LAND map was too big. See [Warm-up maps](#warm-up-maps). |
| Lava and exit | As in LAND: lava flows and kills, and the door opens. In LAND this needs all yams, here 75%. Changed after the play tests, to make the game simpler. |
| Death | Yams that are gone stay gone when a level restarts. Added after the play tests, to make the game simpler. |
| Guards | 2, from the gaps in the top row, with the AI of the 1983 game. They take yams. |
| Closed hole | Kills the player or the guard in it. |
| Other rules | From the 1983 game where the maps allow it: score, 5 lives. |
| Guard speed | 1/3 of the player's speed, as in LAND. Changed after the first play test: before, it was 1/2, from the 1983 game. |
| Terminal | 112x34 is acceptable. The field needs only 100x34, so that is the minimum. |
| Movement keys | The player keeps running until another key is pressed or a ladder is reached. No key releases, no engine change for them. |
| Blocked direction | A key for a direction that isn't possible stops the player at the next cell. Changed after the first play test: before, the player kept running and turned at the first chance. |
| Sounds | Effects are generated with a script. Title music, win and game over are copied from the other games. The music of the levels is `gameplay_loop.wav`. |
| Letting go of a ladder | The player can drop from the lower end of a ladder with Down. Added after the first play test: the rule of LAND was missing. The guards don't do it. |
| Shooting | The player can shoot while bullets are flying: to the other side always at once, so left and right can alternate without a delay. A second shot in a row in the same direction has to wait 1.5 seconds. Before, only one bullet could fly at a time. |
| Holes | Open for 20 seconds. Before, it was 25 seconds, and the user made it 20% shorter. |
| Proof of the levels | A recorded win with the real rules and guards for each of the 15 maps. |
| Run | All 5 milestones without a stop. The user plays the game at the end. |
| Git | Local branch `yamdigger`, one commit per milestone, no push. |
| Engine | Only bug fixes, each with a test and listed in the final report. Work around missing features in `games/yamdigger`. |

**Before the branch is published:** the LAND repository has no license file. The user has, or will get, the author's permission to include the maps. The automated run must not push.

### Defaults that follow from these decisions

The user wasn't asked about these. They can be changed after the first play test.

- The LAND maps have no bars, hidden ladders or trap bricks, so the game doesn't have them either.
- A hole stays open for much longer than in the 1983 game. In LAND it is 19 to 28 seconds. With the 8 seconds of the 1983 game, the player couldn't get far through the thick brick walls in these maps.
- Guards aren't held in holes, and nobody can stand on a guard's head. Both rules need holes in the floor that are 1 tile deep.
- The player stops after a fall, as in LAND, so that nobody runs into lava after landing.

## Sources

- LAND, a C# port of a 1986 game for PDP-11 compatible computers: <https://github.com/semack/land>. The maps to copy are in `src/Game/Content/Maps/LAND.SAV`.
- Lode Runner Total Recall, a JavaScript remake of the 1983 game: <https://github.com/SimonHung/LodeRunner_TotalRecall>. The guard AI in this spec is from its AI version 4.
- Lode Runner: <https://en.wikipedia.org/wiki/Lode_Runner>

Copy only the maps. Neither repository has a license file, so don't copy their code, graphics or sounds.

## Scope

In the first version: the rules below, 20 levels, title, play, pause, game over and win screens, sounds, and loading levels from a folder.

Not in the first version: level editor, high scores, demo mode, saved games, gamepads, two players, digging down, bars, and the sound and picture files that need a person (see [Final report](#final-report)).

## Game rules

### Grid, positions and ticks

- A map is 50 columns by 16 rows of cells. Row 0 is at the top.
- A cell is 2 screen columns by 2 screen rows. Actors, ladders and the door are 2 cells wide, and everything else is 1 cell wide.
- The position of an actor is its top left character in the field: `px` from 0 to 96, `py` from 0 to 30. Its left cell is `px/2`, `py/2`. An actor is aligned if both `px` and `py` are even.
- The world changes only in ticks. The normal speed is 18 ticks per second. The player can choose 11, 14, 18 or 23. These are the speeds of the 1983 game, for steps of 1 character.
- The player moves 1 column per tick sideways, and 1 row every 2 ticks up, down and in a fall. That is 9 cells per second sideways.
- Moves start only when the actor is aligned, and continue until it is aligned again. The rules below are checked for aligned actors. The player can turn back between two cells.

Each tick has this order:

1. If the player is shooting, continue. Otherwise move the player.
2. Take yams, and check the door.
3. Move the bullet.
4. Move the guards.
5. Move the lava, every 4th tick.
6. Update the holes, then guards that are being reborn.
7. Check if the player dies.

### Cells

| Char | Cell | Rules |
| --- | --- | --- |
| space | Empty | Actors fall through it |
| `#` | Solid | Blocks everything |
| `%` | Brick | Blocks like solid. A bullet makes a hole in it. |
| `^` | Floor | Holds actors that stand, walk or climb on it. Actors can walk and climb through it, and a falling actor falls through it. |
| `[` `]` | Left and right half of a ladder | |
| `$` | Yam | Like empty, until it is taken |
| `1` to `4` | Lava, in 4 animation phases | Like empty for movement, but kills |
| `<` `>` | Left and right half of the exit door | Closed until 75% of the yams are taken |

### Movement

These rules are the same for the player and the guards. "Both cells" are the two cells next to each other that an actor covers.

- **Fall:** a standing actor starts to fall if both cells below are empty, yams, lava or holes, and none of its own cells is a ladder. A fall continues until a cell below is solid, a brick or a ladder. Floors don't stop it. An actor that is in lava with both cells doesn't fall further. A fall is never harmful by itself.
- **Left and right:** possible if the next cell isn't solid or a brick.
- **Up:** possible if both cells are a ladder, and no cell above is solid or a brick. The closed door also blocks.
- **Down:** possible if both cells below are a ladder. The player can also let go of the lower end of a ladder, as in LAND: if one of the player's cells is a ladder and both cells below are empty, yams, lava or holes, the player goes down 1 cell and falls from there. Maps 1, 2, 7 and 14 can't be won without this.
- An actor that wants to go up or down and is 1 cell beside a ladder is moved to the ladder first.

For the player:

- The last direction key is kept. If that direction is possible, the player goes there. If it isn't, the player stops at the next aligned position and stands still. The request is kept, so the player goes there if it becomes possible, for example when the door opens.
- A player who runs left or right stops in the middle of each ladder, also on top of one. The same key again goes on past it. If Up or Down was pressed on the way, the player climbs without a stop.
- C, a shot, a fall and a new level delete the direction. Keys are ignored during a fall.

### Shooting

- The player can shoot left or right while standing, running or on a ladder, but not during a fall. Any number of bullets can fly at the same time.
- The player first gets to an aligned position, then stops for 4 ticks and doesn't fall during that time. The bullet appears after 2 of them, in the player's cell on that side.
- A shot to the other side doesn't wait: it can start in any of the 4 ticks, and the player then stops for 4 ticks again. The first bullet still appears.
- Between the starts of two shots in a row in the same direction there are at least 27 ticks, 1.5 seconds at normal speed. This is also so if the bullet has already hit. After a shot to the other side there is no delay, so the player can shoot left and right in every tick. A key that comes earlier is ignored and doesn't stop the player.
- The bullet flies 1 cell every 2 ticks. It passes everything except solid cells and bricks, so it is harmless for guards. It ends at the first solid cell or brick, and a brick becomes a hole.
- A shot removes 1 cell. An actor is 2 cells wide, but can walk into a hole that is 1 cell wide, because only the next cell is checked.

### Holes

- A hole is open for 360 ticks, 20 seconds at normal speed. For the last 36 ticks it is drawn as closing, but is still open.
- Then the cell is a brick again. The player dies if one of their cells touches it. A guard that touches it is killed and reborn.
- If lava has flowed into a hole, the brick doesn't come back.

### Lava

Every 4th tick, go through the columns from left to right, and in each column through the rows from top to bottom. For each lava cell:

1. Change to the next phase: 1, 2, 3, 4, 1.
2. If the cell below isn't solid, a brick, a floor, a ladder or a yam, move the lava there. Lava that moves onto lava replaces it, so there is less lava afterwards.
3. Otherwise, if the cell to the left isn't one of these and isn't lava, move the lava there.

Lava never flows to the right. This is the behavior of LAND, including the order of the cells, and the maps depend on it.

The player dies when both of their cells are lava. A guard is killed and reborn.

### Exit

The door is in row 0, above a ladder. Until 75% of the yams of the level are gone, rounded up, there is only a red neon sign, "EXIT LOCKED", in its place. Then the door opens. The other yams are only for points. The status line shows the yams that are gone and how many the door needs, for example `12/17`. The level is complete when the player goes up into the open door.

### Guards

- There are 2 guards. They start in row 0 at columns 15 and 30. The two cells there are empty in every map, whatever the file has.
- Speed: in every 3 ticks, each guard moves 1 step: the first guard in the first tick, the second one in the second, and none in the third. So a guard has 1/3 of the speed of the player. A guard that is being reborn uses up its turn.
- A guard is a wall for the other guard.
- The player dies when a guard is at most 2 columns and 1 row away. A guard that is being reborn is harmless.
- A killed guard is reborn at its own start position, and moves after 8 ticks.

Choice of the move for an aligned guard, using the first rule that applies. Columns are the left cell of an actor.

1. A guard falls under the same conditions as the player.
2. If the player is in the same row and isn't falling, walk from the guard to the player column by column. Each column on the way must have a ladder, or a cell below that holds an actor. Walls on the way are ignored. If the walk gets to the player, go in that direction.
3. Otherwise scan the floor:
   - Find the left and right end of the floor that the guard can walk on. The scan stops at a brick or solid cell, and includes the first column without a floor.
   - Rate the paths down and up from the guard's own column, then from each column from the left end to the guard, then from the right end to the guard.
   - A path down continues while an actor could climb down or fall there. A path up continues while an actor could climb up. Both stop early at a row where the guard could step off to the left or right, if that row is level with the player or already past them.
   - The rating depends on the row where the path ends. In the player's row it is the distance between the guard's column and the column of the path. Above the player it is 100 plus the number of rows between them, and below the player 200 plus that number.
   - The lowest rating wins, and the first one if there are several. The guard goes up or down for a path in its own column, and otherwise left or right to the column. If there is no path, it stays.

The scan uses the map without the holes for the cells below, so guards fall into holes in the floor. Lava counts as empty, so guards can also be led into lava. Don't replace the scan with a shortest-path search.

Yams:

- A guard without a yam takes the yam from one of its cells and gets a random counter from 24 to 74. The counter goes down by 1 each time the guard is aligned after a move. At 0 the guard drops the yam in its left cell, as soon as that cell is empty and the cell below it is solid, a brick, a floor or a ladder. It can't take a yam again until it has left both cells.
- If a guard with a yam is killed, the yam is gone and counts as taken. It gives no points.

### Score, lives and levels

| Event | Points |
| --- | --- |
| Yam taken | 250 |
| Guard killed by a hole or by lava | 75 |
| Level complete | 1500 |

- The player starts with 5 lives and gets 1 more for each completed level, up to 100.
- A death costs a life and restarts the level. The score stays, and the yams that are gone stay gone. Yams that a guard has or has moved go back to their places. Everything else starts again.
- The player starts at column 1, row 14. A level starts when the player presses a movement or shooting key.
- The player can skip a level. They lose all points from this level, also those from before a death, and 1500 more, but the score never goes below 0. They keep their lives and get no new one. The last level can't be skipped.
- After the last level the player sees the win screen.

### Warm-up maps

The game starts with 5 maps that aren't from LAND. They are in `levels/warmup` and count as levels 1 to 5, with the same rules, points and extra lives. The first LAND map is level 6. In the rest of this spec, map numbers are the file names of the LAND maps.

| Map | Yams | Guards that can move | New for the player |
| --- | --- | --- | --- |
| `1.map` | 6 | 0 | Running, climbing, the door |
| `2.map` | 8 | 1 | A guard, and shooting through a brick to get to 2 yams |
| `3.map` | 12 | 2 | Lava, a gap in the floor above it, 2 rooms behind bricks |
| `4.map` | 16 | 2 | Walls of 2 or 3 bricks, a room with a way through |
| `5.map` | 21 | 2 | Digging down from a ladder and out of a room, lava behind a brick, walls after the start and before the exit |

A guard that must not move has solid cells below its start position. The rules have no exception for it.

A test searches for a win on each of these maps with the real rules and guards.

## Controls

Terminals report key presses but no key releases, and the engine passes on only the last key of each frame. So the player keeps moving until another key is pressed, the way is blocked, or a run gets to a ladder.

| Key | Action |
| --- | --- |
| Arrow keys, or W A S D | Move |
| Z or `,` | Shoot left. The player stops. |
| X or `.` | Shoot right. The player stops. |
| C, or a direction that isn't possible | Stop |
| P | Pause and continue |
| R | Give up: lose a life and restart the level |
| N | Skip the level and lose points, also before the level starts and during a pause. Holding it down skips only one level. |
| `+` and `-` | Speed |
| Ctrl-A | Sound on and off, as in the other games |
| Space | Go back to the title screen, at any time. There, Enter continues the game and N starts a new one from the first level. A continued level waits for a movement or shooting key. If the player was already dead or in the door, the next try or the next level starts. After a win or a loss, there is only Enter for a new game. Space does nothing on the title screen, so that holding it down does not lead back into the game. |
| Q, Ctrl-C | Quit, as in the other games |

The engine uses Ctrl-Q and F12. A key that is pressed between two ticks is kept until the next tick, so that quick presses are not lost.

## From graphics to characters

### Size and movement

- Field: 50 x 2 = 100 columns, 16 x 2 = 32 rows.
- Below it: 1 row for a line and 1 row for the score, yams, lives, level and speed. This status line is centered under the field. The number of yams is light blue, the other numbers are white.
- `GameInfo.MinDim` is 100x34. In a larger terminal the field is centered.
- Positions are already in characters, so the renderer doesn't round. An actor uses animation frame A if `px/2 + py/2` is even and frame B if it is odd. An actor that stands still doesn't animate.

### Cells

The map is drawn with block characters as pixel art, without letters and punctuation. A `▀` has one color for its upper and one for its lower half, so a character has 2 square dots, and a cell has 2x4. Before, all cells were ASCII characters such as `_|`, `::` and `()`. Changed after the play tests, because the map looked like text.

```
brick   solid   floor   yam    ladder   exit locked   door open
▁▁      ▀▀      ▀▀       ▖     ▐▂▂▌     ╭ EXIT ╮       ▞▚
▁▁      ▀▀              ▟▛     ▐▂▂▌     ╰LOCKED╯       ▞▚
```

| Element | Look |
| --- | --- |
| Brick | Red bricks, 2 columns wide and 1 row high, each in its own shade. `▁` is the dark mortar. |
| Solid | Gray blocks of stone with joints. The upper edge has the color of the cave: frost, rose quartz, moss, amethyst or verdigris. |
| Floor | Planks, half a row thick |
| Ladder | Nearly white left rail, darker right rail, darkest rungs |
| Lava | 2 dots in each character, with dark crusts that drift. The surface has the characters `▁` to `▇`. |
| Yam | Yellow and orange tuber with a green stem |
| Exit | Red neon sign when locked, white and green door when open |
| Cave | 2 dots in each character. Walls and floors throw a shadow on it. |
| Bullet | Bright red `▂`, with a white and yellow trail |

Edges of walls that are next to a free cell are lighter at the top and on the left, and darker at the bottom and on the right.

Use fixed colors. `games/yamdigger/palette` picks random colors at each start, and the player must always recognize a brick. Only the GhostPlay logo scene uses `games/yamdigger/palette`.

### Player and guards

The player has a yellow helmet with a lamp on the side where they look, a face, and blue clothes. The guards have the same bodies in magenta, and a head with two white eyes that look to where they go. A guard with a yam is violet, also its light, and has the yam on its back. The shapes are in `art.go`, with a key for the color of each glyph and of its background.

```
          run right    run left     climb        fall    shoot right  shoot left
frame A    ▀▀▘         ▝▀▀          ▐▀▀          ▐▀▀▌     ▀▀▂          ▂▀▀
          ▗▛▜▖         ▗▛▜▖          ▛▀▘          ▛▜      ▛▜▘          ▝▛▜

frame B    ▀▀▘         ▝▀▀           ▀▀▌
           ▜▛▘         ▝▜▛          ▝▀▜
```

- Standing: both legs on the ground, and the head looks in the last direction.
- Reborn guard: the lower half of a body for 6 ticks, then a body without a face for 2 ticks.

To look at the art without a terminal, `go test ./games/yamdigger -run TestSnap -snap <folder>` writes the characters and colors of several screens to files.

### Effects

| Event | How it looks |
| --- | --- |
| Always | The lava, the yams, the actors and the door light the cave around them. The caves are blue, bordeaux, green, indigo or teal, one after the other. Their color is never close to the orange and red of lava, so lava and other warm lights only make the wall brighter. |
| Lava | Its colors flow. Sparks go up for 1 to 2 seconds, and bubbles burst. |
| Yam | Glints and sparkles |
| Yam taken | `+250` moves up and fades into the cave, a gold burst and a light |
| Shot | Muzzle flash, and a trail behind the bullet |
| Particles | A mix of small squares and ASCII characters such as `*`, `+`, `%` and `;`. The squares are in a half or a quarter of a character, so that they move in smaller steps than characters. Most particles start as a square and turn into ASCII characters as they cool down. Every second particle of a burst stays a square. With only squares, the game looked too blocky in the play tests. Both fly behind actors, ladders, floors, yams and walls. |
| Brick hit | A bright block, then a checkered one, then empty, 2 ticks each. Pieces of the brick fly away and bounce off the walls. |
| Hole closing, 36 ticks | A brick grows from the bottom for 24 ticks. Then it has the pattern of a brick in a dim color for 12 ticks. With crumbs. |
| Player runs, falls, lands | Dust, wind, dust |
| Guard dies | It flies apart, with a wave. Particles gather where it is reborn. |
| Player dies | The actors stop. The player flies apart with a wave that bends the picture, and the soul goes up. After 900 ms the level closes in a circle. |
| Closed door | Red lamps beside it and a sign in the wall: `EXIT`, `LOCKED` |
| Door opens | A green wave. The lock flashes, and the two panels slide into the wall in 1 second. |
| Open door | Until the end of the level: a green portal with an arrow that moves up, a beam of light into the cave, sparks that fly up, arrows on the sign that run to the door, and a green wave every 3 seconds |
| Level complete | Confetti for 400 ms, then the level closes in a circle |
| New level | It opens in a circle around the player, with `FadeInShader` |
| Pause | The field gets dark |

Title screen: a chase in three acts on a ledge below the logo, bats, a sea of lava, and a logo that falls into place, melts, and explodes when the game starts. Win screen: fireworks, rays of light and a rain of yams. Game over screen: rising lava, dancing guards and the soul of the player.

The surface of the lava on the title and game over screens is drawn with the block characters `▁` to `▇`, so that close columns differ by one eighth of a row at most. In a level, the waves are in the upper row of the lava cells, and the lava slopes down to a side where nothing holds it. This is only the look: the whole cell still counts as lava.

The effects use their own random numbers and never change the world. The engine sends only changed characters to the terminal, so lights flicker 10 times per second and colors have 64 steps per channel. With 8-bit colors the wall of the cave is black.

Effects never stop the simulation, except for the death and the end of a level.

## Levels

- Copy the 15 files unchanged to `levels/001.map` to `levels/015.map`, embedded with `go:embed`. Add `levels/CREDITS.md` with the source and a line that the user has to confirm the permission before publishing. Show "Maps from LAND, 1986" on the title screen.
- In a file, the map is the 16 lines after the line `{`. The text before and after it is ignored.
- `-levels <folder>` loads all `.map` files of a folder instead, sorted by name. `-level <n>` starts at a level.
- The loader returns an error with the file, line and column for: an unknown character, a wrong size, a border that isn't solid (except for the door and the two gaps in row 0), no door or more than one, a start position in a wall, and no yams.
- `?` is read as empty. Two of the other LAND maps have one.
- Half a ladder isn't an error, because one of the other LAND maps has one. It holds actors but can't be climbed.

All 65 different LAND maps must load. Only the 15 embedded ones need a recorded win.

## Code structure

The simulation doesn't use the engine. That way the rules can be tested without a terminal, tick by tick, and the search for wins is fast.

| File | Content |
| --- | --- |
| `main.go` | Flags, `GameInfo`, the scenes, audio, as in `games/snake` |
| `level.go` | Map files: parsing and checks |
| `world.go` | The world, the tick, holes, yams, score |
| `lava.go` | Lava |
| `actor.go` | Movement rules of the player and the guards |
| `player.go` | Keys, turning and shooting |
| `guard.go` | AI, yams, rebirth |
| `art.go` | Images of cells and actors, colors |
| `field_sprite.go` | Draws the world |
| `play_scene.go` | Keys, speed, HUD, dialogs, sounds |
| `play_effects.go` | Effects for the events of the world |
| `effects.go` | Particles with squares, labels, and the place of the field. The rest is from `prefabs/particles` |
| `light.go` | Light, the look of the cave and the lava, shaders |
| `end_sprite.go` | The picture of the win and game over screens |
| `title_chase.go` | The chase on the title screen |
| `title_scene.go` | Title and keys. The title is made with a font of `prefabs/fonts`. |
| `levels/*.map`, `levels/warmup/*.map`, `sounds/*.wav` | Assets |
| `testdata/wins/*.txt` | Recorded wins |

```go
// newWorld returns the start of a level. rng picks the yam counters.
func newWorld(l *level, rng *rand.Rand) *world

// tick moves the world forward by one tick. The events are for sounds, effects and the score.
func (w *world) tick(in action) []event
```

- The world is deterministic: the same level, seed and actions always have the same result. It can be cloned for the search.
- Each frame, `playScene` adds the time since the last frame and runs a tick when 1/18 second has passed, or the time for the chosen speed. It runs at most one tick per frame, so that the game slows down after a hiccup and doesn't jump. The engine has 30 frames per second.
- `fieldSprite` is one `CanvasSprite` that draws all cells and actors.
- Lives, score and level number are kept outside the world, because they stay when a level restarts.

## Sounds

- Generated: shot, brick hit, falling (loop), landing, yam taken, door opens, guard killed, player dies, level complete. Write them with a small Go program in `games/yamdigger/internal/gensounds`, so that they can be changed and generated again. No new dependencies.
- Copied: title music, win and game over, from `games/snake`.
- `gameplay_loop.wav`: loops in all levels, also during a pause, and on the win and game over screens after their own sound. The title screen has its own music.

## Tests

- Map parser: each error, and all embedded maps.
- Rules, on small maps written in the test: each row of the cell table, falling through floors, ladders, blocked directions, shooting and its limits, holes, death in a closed hole and in lava, a guard that takes, drops and loses a yam, a reborn guard, the door, and level completion.
- Lava: small maps with the expected cells after each step.
- Guard AI: a map, a player position and the expected move, for each rule.
- A recorded win for each embedded map: a seed and a list of ticks and actions. The test plays it with the real rules and guards, and checks that the level is complete without a death.
- Rendering: the canvas for a small world, and actors between two cells.

### Finding the wins

Use any method: a planner that goes from yam to yam and simulates the guards, a beam search over cloned worlds, or routes written by hand. The search code isn't part of the game. Keep it in a `_test.go` file that runs only with a flag.

If a map has no win after a real effort, don't change the map or the rules, and don't weaken the test. Skip that map in the test with the reason, continue, and list it in the final report with what blocks it: for example the number of yams that were reached.

## Milestones

Create the branch `yamdigger` from `main` first, and commit this spec. Each milestone ends with `gofmt -l .`, `go vet ./...`, `go test ./...` and one commit. Continue with the next one without asking.

1. **Map and player.** Map parser, movement, falling, yams, the door, simple drawing. Done when a test takes yams and completes a small map.
2. **Shooting and lava.** Bullet, holes, closing, lava, death, lives, restart.
3. **Guards.** AI, speed, yams, rebirth. Recorded wins for the 15 maps.
4. **Look.** Final art, animation, HUD, effects, title, pause, game over and win screens. Check rendered frames as text.
5. **Sound and docs.** Sounds, `-levels`, and the game in the tables of `README.md`, without a picture.

If something is unclear on the way, choose the behavior of LAND for the map and the movement, and the 1983 game for the guards, and list the choice in the final report.

## Final report

- Maps without a recorded win, and why.
- Engine bugs that were fixed.
- Choices that this spec doesn't cover.
- What needs a person: how the game feels, how the sounds sound, the picture for `README.md`, and the permission for the maps before a push.
