# DeepGo

A fast single-player arcade game for GhostPlay. A lamplighter digs freely through the earth while creatures hunt them through the tunnels. The only weapon is the lantern: throw it to dazzle a creature, then kick the creature down the tunnel so that it takes others with it. A round ends when all creatures are gone.

The code goes in `games/deepgo`, and it is started with `go run ./games/deepgo`. The name on all screens is DeepGo.

DeepGo is an original game. Its characters, weapon, art, rounds, rules, texts and music are its own. Don't take any of these from another game, and don't add references to one.

**The idea to keep in mind:** the lantern is weapon and light in one. While it flies, the player stands in the dark and can't throw again. Each throw is a small risk, and each tunnel the player digs is a bowling lane.

## Decisions

Chosen by the user on 2026-12-31:

| Topic | Decision |
| --- | --- |
| Kind of game | Arcade: free digging in 4 directions, creatures that hunt, one weapon, terrain as a weapon, short rounds that get harder, lives, high score |
| Name and folder | DeepGo, in `games/deepgo` |
| Rounds | 24 made rounds, then endless generated ones |
| Git | Local branch `deepgo`, one commit per milestone, no push |
| Run | All milestones without a stop. The user plays the game at the end. |
| Engine | Only bug fixes, each with a test and listed in the final report. Work around missing features in the game. |
| Quality | State of the art for a terminal game: camera, particles, shaders, light. New effects, not copies of those in `games/yamdigger` and `games/godash`. |

Defaults that the user hasn't confirmed. Implement them as written: the lantern and the kick, the four creatures, cells of 4x2 characters, a smallest terminal of 80x24, and that dug tunnels stay after a death.

All numbers in the rules are starting values. Change one if play or the bot shows that it is wrong, and list the change in the final report.

## Read first

| File | For |
| --- | --- |
| `CLAUDE.md` | License header, logo comment, alias `gp`, dependencies |
| `games/godash/control.go` and its test | Key presses and held keys in a terminal |
| `games/godash/camera.go`, `camera.go`, `examples/camera` | Following an object with `gp.Camera` |
| `games/godash/light.go`, `prefabs/particles/effects.go` | How light maps, particles and full-screen shaders are written |
| `games/godash/scene_test.go`, `bench_test.go` | Scenes without an engine, and the benchmark |
| `games/godash/internal/gensounds` | Generating WAV files |
| `prefabs/shaders`, `prefabs/scenes`, `prefabs/fonts` | What already exists |

Games can't import each other. Copy small helpers (light map, noise, 64-step colors) and adapt them.

## Scope

In the first version: 24 rounds, endless mode, title with a demo, play, pause, game over and win screens, music, sounds, a high score file.

Not in the first version: editor, gamepads, two players, saved replays, packaging scripts.

## Rules

### Grid and time

- A round is 30 columns by 20 rows of cells. The border is rock.
- The world changes only in ticks, 15 per second, so there are 2 frames per tick. At most one tick runs per frame.
- Moves go up, down, left and right. The player and the creatures climb freely, without gravity.
- "Open" means air, gas, web or relic.

| Char | Cell | Rule |
| --- | --- | --- |
| space | Air | |
| `.` | Earth | The player digs it |
| `$` | Gold in earth | Dug like earth, gives points |
| `#` | Rock | Blocks everything, also explosions |
| `%` | Gas | Open. Burns, see below. |
| `=` | Slab | Heavy stone. Blocks. |
| `T` | Prop | A wooden post under a slab. Blocks. |
| `*` | Relic in earth | Dug like earth. One in each round. |
| `@` | Start of the player | An air cell |
| `s` `b` `w` `f` | Start of a Snuffler, Burr, Weaver, Filch | An air cell |

Webs aren't in files. Weavers make them.

### The player

- A step takes 2 ticks through open cells, 3 through earth, 4 into a web, which is then gone.
- A direction key starts moving, and the player goes on until another key is pressed or the way is blocked by something that can't be dug. The same key again, or C, stops at the next cell. The next direction can be pressed early: it is kept for up to 6 ticks and used at the next cell.
- The player looks in the direction of the last key, also if the way there is blocked.

### The lantern

- A throw takes 1 tick. The lantern flies in the direction in which the player looks, 1 cell per tick, for at most 9 cells, and only through open cells.
- If the cell ahead isn't open and exactly one of the two side cells is open, it turns there. Otherwise it comes back.
- The first creature that it meets is dazzled, and the lantern comes back.
- It comes back on the shortest open way to the player, 1 cell per tick, and dazzles nothing on that way. The player can move meanwhile, and can throw again when it is back.
- It burns webs and goes on. It lights gas. It breaks a prop that stops it.

### Dazzled creatures and kicks

- A dazzled creature stands still for 45 ticks and is harmless. For the last 15 it blinks.
- The player kicks it by moving into it. It slides in that direction, 1 cell per tick, through open cells, until the next cell isn't open. There it bursts.
- Each creature that it meets on the way is taken along and bursts at the end too. A sliding creature burns through webs, lights gas and breaks a prop at the end of its way.
- If there is no space behind the creature, it bursts at once.

### Gas and slabs

- Gas burns when a lantern or a sliding creature gets into it. The fire spreads to connected gas cells, 1 cell per tick. A burning cell burns for 4 ticks, then it is air. It destroys earth, props and webs next to it, and kills creatures and the player in the cell itself or next to it.
- Connected slab cells are one block. When its last prop is gone, it shakes for 8 ticks, then falls 1 cell per tick until a cell of it would enter something that isn't open. It kills everything in the cells that it enters.
- Digging under a slab never makes it fall. Only its props count, so the player decides when it happens.

### Creatures

Two creatures are never in the same cell, except in a slide. An awake creature that enters the cell of the player, or swaps cells with them, kills the player.

| Creature | A step takes | Behavior |
| --- | --- | --- |
| Snuffler | 4 ticks | Goes the shortest open way to the player. If there is none, it waits for 120 ticks, then gnaws straight toward the player, 12 ticks per earth cell, and leaves a tunnel. |
| Burr | 3 ticks | Rolls straight on. At a wall or a junction it picks a random open direction, back only in a dead end. |
| Weaver | 5 ticks | Strolls like a Burr, and leaves a web in every third cell. At most 12 webs in a round. |
| Filch | 3 ticks | Keeps 5 cells away from the player if it can. If a flying lantern is at most 6 steps away, it runs there and takes it. |

- A Filch with the lantern runs from the player, 4 ticks per step, and is harmless. The player gets the lantern back by touching it, which also dazzles it. It drops the lantern after 150 ticks, and the lantern then comes back by itself.
- Ties between shortest ways: up, left, down, right.
- **Anger:** after 45 seconds in a round, each step takes 1 tick less, but at least 3 ticks. After 75 seconds, Snufflers no longer wait before they gnaw. The player is always faster in open cells.

### Order in a tick

Player, lantern, slides, fire, slabs, creatures, timers. Check contact after the player, the slides and the creatures. Then check for a death, and then for the end of the round.

### Score, lives and rounds

| Event | Points |
| --- | --- |
| Cell of earth | 1 |
| Gold | 25 |
| Relic | 500 |
| Creatures killed by one kick, 1, 2, 3, 4 and more | 200, 600, 1500, 3000 |
| Creatures killed by one fire or one slab | The same, times 2 |
| End of the round before the anger | 10 for each second left of the 45 |

- One kick that lights gas or drops a slab counts everything together, with the higher factor. This is the big score of the game.
- 3 lives, one more at 10,000 points and then at every 25,000, up to 6.
- After a death the round goes on with the same tunnels. The creatures that are left and the player are at their starts again. The anger starts from 0. For 20 ticks nothing can kill the player.
- A round is won when no creature is left. The relics found so far are shown on the title screen, 24 places.

## Rounds

`rounds/01.txt` to `rounds/24.txt`, embedded. Header lines `name:` and `region:`, an optional `hint:` of at most 50 characters, an empty line, then 20 lines of 30 characters.

The parser returns an error with file, line and column for: a wrong size, an unknown character, a border that isn't rock, not exactly one `@` and one `*`, no creature, a slab without a prop below it, and a creature or relic that the player can't get to by walking and digging.

Flags: `-round <n>`, `-rounds <folder>`, `-seed <n>` for the endless mode.

### Round 1

```
name: First Light
region: 1
hint: Throw with Z. Kick what you dazzle.

##############################
#............................#
#............................#
#............................#
#..............   s     s ...#
#............................#
#.........$$$$...............#
#............................#
#.......................$$$..#
#..  @  .....................#
#.............###............#
#............................#
#............................#
#.................... .......#
#....##.....$........ .......#
#....##.....$........s.......#
#...........$........ .......#
#..*........$........ .......#
#............................#
##############################
```

Three Snufflers in two caves. The long cave at the top right is a ready-made lane: a kick along it can take two at once.

### The 24 rounds

Draw each one with its own silhouette. From round 2 on, 55 to 75% of the inner cells are earth or gold.

| Round | Region | New or special |
| --- | --- | --- |
| 1 to 6 | Rootcellar | 1: Snufflers and the kick. 2: gold trails. 3: the first Burr. 4: the first slab. 5: a ring tunnel. 6: a slab over a crossing with 5 creatures. |
| 7 to 12 | Clockwork Mine | 7: the first gas. 8: gas below a slab. 9: the first Weaver. 10: a long shaft with side rooms. 11: gas in three separate pockets. 12: a web maze. |
| 13 to 18 | Glass Lake | 13: the first Filch. 14: Filch and Burrs. 15: two slabs on shared props. 16: rock corridors, little space to dig. 17: a fuse of gas through the whole round. 18: two Filches. |
| 19 to 24 | The Furnace | 19: all four creatures. 20: a round with almost no earth. 21: four slabs. 22: eight Burrs. 23: gas everywhere. 24: ten creatures around one hall. |

Creatures: 3 in round 1, 4 or 5 up to round 8, 6 to 8 up to round 18, 7 to 10 after that.

### Endless mode

It follows round 24, and can be chosen on the title once round 6 was won. Round `d`, starting with 1, depends only on the seed and `d`:

1. Earth everywhere, then 3 to 6 rock pieces of 2 to 6 cells.
2. 4 to 7 caves, 1 or 2 cells high and 3 to 9 long, horizontal or vertical, at least 2 cells apart. The start of the player is a cave without creatures.
3. `min(4 + d/2, 10)` creatures in the other caves, at least 8 cells from the start. Snufflers and Burrs from `d = 1`, Weavers from 2, Filches from 4, at most 2 Filches.
4. Up to 3 slabs, 3 to 6 cells wide, with 1 or 2 props, and up to 3 gas pockets of 3 to 8 cells, at least 5 cells from the start.
5. 3 to 6 trails of gold, and the relic at the place that is farthest from the start.
6. Run the parser checks and the bot. If it doesn't win within 3 minutes of game time with 3 lives, take the next sub-seed. After 20 tries, use the last one that passes the parser checks. Do this on another goroutine during the round card.

The time to the anger is `max(45 - d, 25)` seconds. The region changes every 4 rounds.

### The bot

`bot.go` uses the same actions as a player. It goes to a place with a straight open line to a creature, throws, kicks, runs from awake creatures that are at most 3 steps away, and prefers a kick that takes several. It is used for the demo on the title, for the endless mode, and to record a win for each made round in `testdata/wins/NN.txt`: a seed, and ticks with actions. If it can't win a round, write the route by hand or change the round. No round may be left without a win.

## Controls

| Key | Action |
| --- | --- |
| Arrow keys, or W A S D | Move and dig |
| Z, X, or `/` | Throw the lantern |
| C | Stop |
| P | Pause |
| R | Give up: lose a life |
| Ctrl-A | Sound on and off |
| Space | Back to the title. There, Enter continues and N starts a new game. |
| Q, Ctrl-C | Quit |

A terminal reports no key releases, and the engine passes on only the last key of each frame. That is why the player keeps moving. A throw during a step is kept and done at the next cell, and doesn't stop the movement. Repeated events of a held direction key must not count as "the same key again": ignore those that come less than 120 ms after the last one, and the first repeat, which comes up to 600 ms after the press if nothing else was pressed. So stopping with the same key works only after 600 ms, and C always works. The key code gets the time as an argument, so that tests can set it. The engine uses Ctrl-Q and F12.

## Look

### View

- The scene is 120x42: 40 rows of earth and 2 for the status line. At 120x42 the whole round is visible. In a smaller terminal `gp.Camera` follows an invisible object with the ID `lamplighter`, with insets of a quarter of the frame, 2 columns and 1 row per frame, and `SetMinPanningX(false)` and `SetMinPanningY(false)`.
- One scene for each start of a round, because the size of a scene can't change.
- Draw the status line and dialogs in `Render`, relative to `CameraFrame()`. In `Update` it is still the old one.
- Things glide between cells. The rules never use this.
- An arrow at the edge of the frame points to each awake creature that is outside of it.

### Characters

Each thing must be recognized by its shape alone. First draft, `.` is transparent:

```
lamplighter       without lantern   Snuffler A  Snuffler B   Burr A   Burr B
.A_o              .A_.              (oo>        (oo>         \||/     -\/-
/|\.              /|\.              /"\.        ."/\         /||\     -/\-

Weaver A   Weaver B   Filch A   Filch B   dazzled   lantern   relic
/''\       /''\       .^.^      .^.^      the same  .()       .<>
\/\/       /\/\       <_/.      <_\.      with @@   .''       .<>

slab     prop     gas      web
[##]     .||.     ' ,      \.|/
[##]     .||.     , '      /|.\
```

- The lamplighter wears a pointed hood and a long scarf that trails behind for 3 cells and follows the way. It hangs down when they stand still.
- Each creature has an expression: eyes follow the player, close when it is dazzled, and are wide open in a slide.

### Colors

| Region | Air | Earth, dark and light | Rock | Accent |
| --- | --- | --- | --- | --- |
| Rootcellar | `#0C0A08` | `#4A3322` `#6E4E32` | `#2B2A2E` | `#9CCB5A` |
| Clockwork Mine | `#080B0D` | `#2F4A4F` `#4A6E70` | `#1E2226` | `#D98E4A` |
| Glass Lake | `#070916` | `#2A3570` `#43539C` | `#171B33` | `#8FE8F0` |
| The Furnace | `#0F0606` | `#4F1E26` `#7A2F33` | `#241318` | `#FF7A45` |

Lamplighter: hood `#E8E4D8`, scarf `#E0405A`. Lantern `#FFD98A`. Snuffler `#C79A7B`, Burr `#8FD14F`, Weaver `#C9B8FF`, Filch `#5FD0E0`. Gas `#7FBF6A`, gold `#FFC93C`.

Characters of the player and the creatures have a contrast of at least 3 to the air (WCAG formula), and a test checks it. Earth has a texture from noise that is always the same at a place, with roots, gears, shells or embers in it, one kind for each region. Dug edges are ragged.

### Effects that make this game its own

1. **Real shadows.** The light of the lantern doesn't go through earth. Calculate for each character near the lantern if there is a free line to it. Creatures throw long shadows that move along the walls when the lantern flies by.
2. **The dark.** While the lantern is away, only a weak glow stays around the player. The rest has 35% of its color, and eyes shine in it. Everything that matters stays visible.
3. **The flight.** The lantern draws a ribbon of light along its real way through the tunnels, which fades in half a second. Where it turns, it sprays sparks.
4. **The slide.** The kicked creature leaves speed lines, the picture shifts by 1 character against the direction, and earth at both sides crumbles. Each creature that is taken along makes the trail hotter, from white to gold to red. At the end: 3 frames of standstill, a flash, a wave through the earth, and the points in large digits.
5. **Slow motion.** A slide or fire that takes 3 or more runs at half speed for the last 5 cells. Only the time between ticks changes, not the rules.
6. **Gas** drifts as a slow noise field and bends what is behind it by 1 character. Its fire runs as a front of blue, white and orange, and leaves glowing edges that cool down.
7. **Slabs** drop dust while they shake. When they land, all loose crumbs in the round jump.
8. **Crumbs stay.** Digging throws crumbs that fall, pile up on the floor of tunnels, and are kicked aside by anything that runs through, at most 400.

| Event | How it looks |
| --- | --- |
| Start of a round | The picture is black. The lantern is lit, and its light runs through the tunnels and uncovers the round. |
| Creature dazzled | A white flash with the creature as a dark shape, then stars around its head |
| Gold | A row of glints that runs along the trail |
| Relic near the light | A faint shine through the earth |
| Anger | The edge of the picture glows in the accent color, and the eyes turn red |
| Death | The lantern falls and breaks. The light shrinks to a point. |
| Round won | The lantern rises, and its light fills the round until it is white |

Effects have their own random numbers and never change the world.

### Screens

- **Logo:** `scenes.NewFadeShimmerLogoScene`, as in the other games.
- **Title:** a cut through the earth. The lamplighter digs the letters DEEPGO, and light fills them. Below, the bot plays a round in dim colors. Enter, N, E for endless, high score, 24 relics.
- **Round card**, 1.5 seconds or until a key: number, name, hint.
- **Pause:** the lantern swings, everything else is dark.
- **Game over:** the creatures sit around the lantern and warm themselves. Score, round, high score.
- **Win after round 24:** the lamplighter comes out of the earth at sunrise, and the light runs down through all four regions. Then the endless mode.

Status line at 80 columns: round, score, high score, lives as small lanterns, creatures that are left, a bar for the time to the anger, "Sound off" if it is off. Leave out labels first.

High score, relics and best round are in a JSON file from `Engine.HomeFile`. If it is missing or broken, start with empty values and write a warning to the log.

### Speed

A frame with all effects takes less than 10 ms at 120x42. Write a benchmark with 10 creatures, a fire and 400 crumbs. The engine sends only changed characters, so slow lights change at most 10 times per second, and colors have 64 steps per channel. With 8-bit colors, air is black and light changes only characters.

## Sound and music

Everything is made by `internal/gensounds` with the Go standard library and fixed seeds. Compose original music from this plan. Don't quote or imitate an existing melody, and don't let the music depend on the steps of the player.

| File | Content |
| --- | --- |
| `title.wav` | 30 seconds, 96 BPM, 12 bars, G Dorian. A curious bass clarinet line (filtered square) over plucked chords. |
| `region1.wav` | 120 BPM, 16 bars, G Dorian. Walking bass, shakers, short off-beat chords. |
| `region2.wav` | 128 BPM, 16 bars, A minor. Ticking percussion in sixteenths, a riff in fifths. |
| `region3.wav` | 112 BPM, 16 bars, E Lydian. Glassy arpeggios, soft bass. |
| `region4.wav` | 140 BPM, 16 bars, D Phrygian. Driving toms, low brass. |
| `win.wav`, `lost.wav` | 5 and 3 seconds, from the title |

- Form A A B A, 4 bars each. The tails of the last notes are written into the start, so that the loop has no gap.
- During the anger `SetRate` is 1.06.
- Music: 22,050 Hz, 16-bit, mono, at most 2 MB for each file. Effects: 44,100 Hz.
- Effects: dig in 3 variants, gold (rising within a trail), relic, throw, catch, dazzle, kick, slide (loop), burst for 1 to 4 creatures, web, gas, fire, prop breaks, slab shakes, slab lands, Snuffler gnaws, Filch takes the lantern, anger, death, new life, round won.
- `SetBalance` from the column in the frame, -0.7 to 0.7. In one tick each sound plays once at most.
- Check the files by numbers, because nobody listens during the run: length, peak at most 0.9, no jump at the loop point, RMS of the music between -24 and -16 dBFS.

## Code structure

The simulation doesn't import the engine.

| File | Content |
| --- | --- |
| `main.go` | Flags, `GameInfo` with `MinDim` 80x24, scenes |
| `round.go`, `generate.go` | Round files, endless rounds |
| `world.go`, `player.go`, `lantern.go`, `slide.go`, `hazard.go`, `creature.go` | The world and its rules |
| `bot.go`, `progress.go`, `control.go` | Bot, score and file, keys |
| `camera.go`, `art.go`, `colors.go`, `round_sprite.go` | View and drawing |
| `light.go`, `shadow.go`, `effects.go`, `crumbs.go`, `play_effects.go` | Light and effects |
| `play_scene.go`, `title_scene.go`, `end_scene.go`, `hud.go`, `dialog.go` | Scenes |
| `audio.go`, `sounds/*.wav`, `internal/gensounds`, `palette/` | Sound, colors of the logo scene |

```go
// newWorld returns the start of a round. The seed is for the ways of the creatures.
func newWorld(r *round, seed uint64) *world

// tick moves the world forward. The events are valid until the next tick.
func (w *world) tick(in action) []event

// clone returns an independent copy, for the bot.
func (w *world) clone() *world
```

The same round, seed and actions always have the same result.

## Tests

- **Rules:** small maps in the test for each rule: digging times, each case of a lantern that turns or comes back, dazzle times, kicks with 1 to 4 creatures, no space behind, gas chains, blocks with 1 and 2 props, a kick that lights gas and drops a slab, points for all of these, a death and the new start.
- **Creatures:** a map and the expected steps for each behavior, also a Filch with the lantern, and the anger.
- **Parser:** each error. All 24 rounds load, and have what their row in the table asks for.
- **Wins:** the 24 recorded wins with the real rules.
- **Endless:** rounds 1 to 30 for 20 seeds pass the checks, and the same seed gives the same round. 3 seeds in short mode.
- **Keys:** press, held with repeat times of 33 and 90 ms, stop, early turn, throw during a step.
- **Drawing:** shapes differ, contrast, the status line at 80 columns with the longest values, a wall stops the light.
- **Camera:** the player in each corner at 80x24, 100x30, 120x42 and 200x60 is visible and not behind the status line.
- **Scenes:** a recorded win through the play scene with a fake clock, death, pause, title and back.
- **Sounds:** the numbers above.

## Milestones

Create the branch `deepgo` from `main` and commit this spec (`games/deepgo/deepgo-spec.md`) first. `games/deepgo/spec.md` is an older note by the user: leave it as it is, and don't implement it. The working tree has changes that belong to the user: don't commit, change or stash them, and add files by name. Each milestone ends with `gofmt -l .`, `go vet ./...`, `go test ./...` and one commit. If tests outside of the game fail because of the user's changes, write that down and go on.

1. **Core.** Round files, digging, lantern, kick, Snuffler, score. Done when a test wins round 1.
2. **Playable early.** Keys, camera, simple drawing. Start it in `tmux`, and tune speeds before anything else is built.
3. **All rules.** Gas, slabs, the other creatures, anger, lives.
4. **Rounds.** Bot, 24 rounds and wins, endless mode.
5. **Look.** Final art, light, shadows, all effects and screens. Render frames at 80x24 and 120x42 as text and, if possible, as pictures, and improve what is hard to read. Run the benchmark.
6. **Sound.** Generator, music, effects.
7. **Review and docs.** Read all code with fresh eyes, go through all screens in `tmux` at both sizes, and add the game to the tables of `README.md`, without a picture.

If something is unclear, choose what makes the game faster and easier to read, and list the choice in the final report. Stop only for a new dependency or something that can't be undone.

## Done

- All milestones are committed on `deepgo`, and nothing is pushed.
- Formatting, vet and tests pass, 24 rounds have recorded wins, and the benchmark is below 10 ms.
- Nothing outside of `games/deepgo` has changed, except `README.md` and fixes of engine bugs.

## Final report

Changed numbers and why, how often the bot wins in the endless mode, engine bugs that were fixed, choices that this spec doesn't cover, and what needs a person: how the game and the keys feel, how hard the rounds are, how the music sounds, and the picture for `README.md`.
