# Hollowtone

A single-player terminal game for GhostPlay. A tuner digs tunnels through the deep earth and strikes a tuning fork. The sound runs along the tunnels, rings lost bells, turns creatures to crystal and shakes stones off the ceiling. When all bells of a level ring, the lift opens. The code goes in `games/hollowtone`, and it is started with `go run ./games/hollowtone`.

Hollowtone is an original game. Its name, characters, art, levels, rules and music are its own. Don't take art, characters, level layouts, sounds or melodies from any other game.

The idea to keep in mind during all work: **the tunnels are the instrument.** Every cell the player digs changes how far the sound gets. A narrow tunnel carries it far, and a wide cave swallows it.

## Decisions

Chosen by the user on 2026-12-31:

| Topic | Decision |
| --- | --- |
| Levels | 24 made levels, then endless generated ones |
| Git | Local branch `hollowtone`, one commit per milestone, no push |
| Run | All milestones without a stop. The user plays the game at the end. |
| Engine | Only bug fixes, each with a test and listed in the final report. Work around missing features in `games/hollowtone`. |
| Quality | State of the art for a terminal game in play and looks: camera, particles, shaders, light. The effects must be new and not copies of those in `games/yamdigger` and `games/godash`. |
| Music | An original score |

Defaults that the user hasn't confirmed. Implement them as written:

| Topic | Default | Why |
| --- | --- | --- |
| Concept and name | Sound as the tool, Hollowtone | It gives waves, light and stereo sound a reason in the rules |
| Cell size | 4x2 characters | Looks square in a terminal |
| Level size | 36x24 cells, 144x48 characters | Larger than a small terminal, so the camera has work to do |
| Smallest terminal | 80x24 | Same as GoDash |
| Keys | A tap is one step, holding a key keeps moving | A terminal reports no key releases |
| Death | Tunnels and ringing bells stay | A retry isn't a repetition |

All numbers in the rules are starting values. If a level or the bot shows that one is wrong, change it, and list the change in the final report.

## Read first

| File | For |
| --- | --- |
| `CLAUDE.md` | License header, logo comment, alias `gp`, dependencies |
| `games/godash/control.go` and its test | Taps and held keys. Same problem, same timing. |
| `games/godash/camera.go`, `camera.go`, `examples/camera` | Following an object with `gp.Camera` |
| `games/godash/light.go`, `effects.go` | How a light map, a particle and a full-screen shader are written for this engine |
| `games/godash/scene_test.go`, `bench_test.go` | Playing scenes without an engine, and the benchmark |
| `games/godash/internal/gensounds` | Generating WAV files |
| `prefabs/shaders`, `prefabs/scenes`, `prefabs/fonts` | What already exists |

Games can't import each other. Copy small helpers (light map, noise, 64-step colors, key timing) and adapt them. Write the looks described below from scratch.

## Scope

In the first version: 24 levels, endless mode, title, level choice, play, pause, game over and win screens, music and sounds, a high score file.

Not in the first version: level editor, gamepads, two players, replays in the game, packaging scripts.

## Rules

### Time and grid

- A level is 36 columns by 24 rows. The outer border is rock.
- The world changes only in ticks, 10 per second. The engine draws 30 frames per second, so there are 3 frames per tick. At most one tick runs per frame.
- "Next to" means up, down, left and right. There are no diagonal moves.
- There is no gravity for the player and the creatures. They climb freely in tunnels.

### Cells

| Char | Cell | Player | Sound |
| --- | --- | --- | --- |
| space | Air | Walks, 1 tick | Passes |
| `.` | Loam | Digs and enters, 2 ticks | Stopped |
| `:` | Clay | Digs and enters, 5 ticks | Stopped |
| `#` | Rock | Blocked | Stopped |
| `L` `H` | Low bell, high bell | Blocked | Arrives, but doesn't go on |
| `v` | Hanging stone | Blocked | Arrives, but doesn't go on |
| `n` | Nest | Walks | Passes |
| `E` | Lift, 1 cell | Walks. Wins if it is open. | Passes |
| `@` | Start of the player | An air cell | |
| `m` `s` `b` `h` | Start of a creature | An air cell | |

### Sound

The player strikes one of two tones, low or high.

- A strike takes 3 ticks in which the player stands still. The pulse starts in the first one. The next strike can start 10 ticks after the start of the last one.
- A pulse has the strength 18. On the strike, calculate `dist` for each cell from the player's cell, with the map of that moment. Later digging doesn't change this pulse.
- `dist` is the cheapest way through cells that sound passes. Entering a cell costs 1 if it has at most 2 open neighbors, and 2 if it has 3 or 4. An open neighbor is one that sound passes. Entering a bell or a hanging stone costs 1.
- `left = 18 - dist` is the strength that is left at a cell. Cells with `left < 0` aren't reached.
- The front moves 2 per tick. In tick `t` after the strike, starting with 1, it is at `2*t`. A thing is hit in the first tick in which `2*t-3 <= dist <= 2*t`, and once per pulse at most. The window of 3 is there so that a creature can't slip through the front between two ticks.
- Several pulses can run at the same time. They don't affect each other.

What a pulse does where it arrives:

| Target | Condition | Effect |
| --- | --- | --- |
| Bell | `left >= 4`, same tone | It rings, and goes on ringing |
| Bell | `left >= 4`, other tone | A dull clank. Nothing else. |
| Hanging stone | `left >= 6`, low tone | It comes loose |
| Creature | `left >= 2`, its tone | 1 resonance, and it freezes for 6 ticks |
| Creature | Everything else | It hears the pulse, see below |
| Crystal | `left >= 2`, any tone | It sends out an echo of the same tone, once in its life |

- An echo is a pulse with the strength 9 that starts at the crystal.
- A creature loses 1 resonance after 30 ticks without a hit.
- With enough resonance a creature becomes a crystal.
- Sound never hurts the player.

### Crystals

- A crystal stays in its cell for 80 ticks. For the last 20 it flickers. Then it is the creature again, with no resonance.
- It blocks other creatures, but not sound.
- The player shatters it by walking into its cell. The creature is gone for good.
- Each crystal has a chain number: 0 if the player's own pulse made it, and otherwise 1 more than the crystal whose echo made it.

### Hanging stones

- Only a low tone loosens a stone. Digging below it does nothing, and the player can work under it without danger. This is deliberate: a stone is a weapon that the player fires.
- A loose stone shakes for 5 ticks, then falls 1 cell per tick while the cell below is open.
- It kills each creature, crystal or player in a cell that it enters.
- It stops above everything that isn't open, and turns into loam there. So it also closes a tunnel, and changes how sound runs.
- If the cell below is closed when it wants to fall, it hangs firmly again.

### Creatures

They move only through open cells, except for the Bore. Two creatures are never in the same cell. A creature that touches the player's cell, or swaps cells with the player, kills the player.

| Creature | Tone | Resonance | A step takes | Behavior |
| --- | --- | --- | --- | --- |
| Murmur | low | 2 | 4 ticks | Strolls. Follows sounds. |
| Skitter | high | 1 | 2 ticks | Runs along the wall on its left. Follows sounds. |
| Bore | low | 3 | 4 ticks, 8 through loam or clay | Digs straight toward sounds, and leaves a tunnel |
| Hush | high | 2 | 5 ticks | Swallows sound and silences bells |

**Hearing:** a creature that hears a pulse remembers the cell where it was struck, and goes there. It forgets it when it arrives, after 60 ticks, or if there is no way. Newer pulses replace older ones.

- **Murmur:** with a target it takes the shortest open way, in the order up, left, down, right if there are several. Without one it goes straight on. At a junction it picks a random way, but goes back only in a dead end. If the player is in the same straight open line and at most 6 cells away, the player's cell is its target.
- **Skitter:** with a target as the Murmur. Without one it follows the left wall: try left, straight on, right, back.
- **Bore:** it sleeps until it hears its first pulse. Then it goes to the target in a straight line, first along the longer axis. It digs loam and clay. It goes around rock, bells and stones with a shortest path in which these are blocked. Without a target it stands still.
- **Hush:** entering a cell that is at most 2 cells away from a Hush costs a pulse 3 more. It goes to the nearest ringing bell on the shortest open way and stands next to it. After 40 ticks there the bell is silent again. Without a ringing bell that it can get to, it strolls as a Murmur. It doesn't follow sounds.

**Nests:** a level has a par time. After it, and then every 200 ticks, a nest that is at least 8 cells away from the player lets out a Murmur, as long as fewer than 8 creatures are alive. A level without a nest has no late creatures.

### Order in a tick

1. The player moves, digs or strikes.
2. Pulses move on and hit things, oldest pulse first, targets by row and column.
3. Stones shake and fall.
4. Creatures move, in the order in which they entered the level.
5. Crystals and resonance get older, bells are silenced, nests let out creatures.
6. The lift opens or closes. Check for death, then for a win.

Contact is checked after 1, 3 and 4.

### Winning, dying, score

- The lift is open while all bells ring. If a Hush silences one, it closes again.
- The player wins by being in the cell of the open lift. A death in the same tick counts as a death.
- The player starts with 3 lives and gets one more at 10,000 points, then at every 20,000, up to 9.
- After a death the level goes on with the same tunnels, stones and ringing bells. The player is at the start again, living creatures too, and shattered ones stay gone. If a stone turned to loam at a start, that cell is air again. The time goes on. For 20 ticks nothing can kill the player.
- With 0 lives the game is over.

| Event | Points |
| --- | --- |
| Bell rings for the first time | 100 |
| Crystal shattered | 200, times 2 for each chain number, up to 3200 |
| Creature killed by a stone | 400, and 400 more for each further one of the same stone |
| Level won | 1000 |
| Won before par | 10 for each second left |
| Level won without a death | 500 |

## Levels

### Files

`levels/01.txt` to `levels/24.txt`, embedded with `go:embed`. A file has header lines `name:`, `region:` (1 to 4), `par:` in seconds, an optional `hint:`, an empty line, and 24 lines of 36 characters.

The parser returns an error with file, line and column for: a wrong size, an unknown character, a border that isn't rock, not exactly one `@` and one `E`, no bell, and a bell without a neighbor that the player can get to by walking and digging.

`-level <n>` starts at a level, `-levels <folder>` loads other files, and `-seed <n>` starts the endless mode with a seed.

### Level 1

```
name: First Light
region: 1
par: 90
hint: Dig to a bell. Strike low with Z. Tunnels carry sound.

####################################
#..................................#
#.       ..........................#
#. @          ...L.................#
#..................................#
#..................................#
#.......................#..........#
#.......................#..........#
#.......##############..#...   ....#
#.......................#.    m  ..#
#.......................#...   ....#
#.................::::..#..........#
#.................::::..#..........#
#.......................#..........#
#....############.......#..........#
#..................................#
#..................................#
#...         .L....................#
#...................#########......#
#..................................#
#..........................      ..#
#..........................    E ..#
#..................................#
####################################
```

It has no danger that comes by itself. The first bell is in reach after a short dig. The Murmur is locked into its own cave, and wakes up the player's interest in crystals.

### The 24 levels

Design each level around the one idea in the table. Draw each layout yourself, with a silhouette that the player remembers. Use loam for 45 to 65% of the inner cells (level 1 has more, because it teaches digging), and at least one cave of 12 or more air cells from level 3 on.

| Level | Region | Idea |
| --- | --- | --- |
| 1 | Chalk Warrens | Dig, strike, ring two low bells |
| 2 | | High bells. Both tones are needed. |
| 3 | | Two Murmurs. A narrow tunnel as a trap. |
| 4 | | The first hanging stones, above a Murmur's path |
| 5 | | A wide cave that swallows sound. The bell needs its own tunnel. |
| 6 | | Three Murmurs in one tunnel: the first echo chain |
| 7 | Fungus Galleries | The first Skitter, in a ring tunnel |
| 8 | | Clay walls: a slow short way or a fast long way |
| 9 | | Skitters and stones together |
| 10 | | Two caves that must not be connected |
| 11 | | Bells of both tones side by side |
| 12 | | Six creatures around a hub, for long chains |
| 13 | Salt Cathedral | The first Bore. Its tunnel leads to a bell. |
| 14 | | A Bore ruins narrow tunnels |
| 15 | | Stones as plugs: close a wide cave to make sound go further |
| 16 | | Two Bores that must be called to the right places |
| 17 | | Long rock corridors with bells at the ends |
| 18 | | A cathedral: a huge cave with bells high on its walls |
| 19 | The Quiet | The first Hush |
| 20 | | A Hush and bells far apart: the order matters |
| 21 | | A Hush locked in. Don't let it out. |
| 22 | | Skitters, Bore and Hush |
| 23 | | Eight bells, two Hushes |
| 24 | | The great bell: all creatures, ten bells around one hall |

A level that introduces something has a `hint` of at most 60 characters. It is shown on the level card.

### Endless mode

It starts after level 24, and from the title once level 6 was won. Level `d`, starting with 1, is made from the seed and `d` alone:

1. Fill the inside with loam. Add `2 + d/3` rock bars, 3 to 9 cells long, and `1 + d/4` clay patches with a radius of 2 to 3.
2. Dig 3 to 5 caves, each a union of 2 or 3 ellipses, with at least 3 cells between two caves. Connect about half of them with tunnels that are 1 cell wide and have 1 to 3 bends.
3. Put the start and the lift at least 18 steps apart.
4. Put `min(3 + d/3, 10)` bells next to loam or air, at least 5 cells apart, with both tones.
5. Put up to `2 + d/2` stones, at most 8, on ceilings with at least 3 open cells below.
6. Add creatures with a budget of `3 + d`, at most 8 creatures, none closer than 9 steps to the start. Prices: Murmur 1, Skitter 2, Bore 3, Hush 4. Skitters from `d = 2`, Bores from 4, Hushes from 6.
7. Par is 60 seconds plus 12 for each bell.
8. Run the parser checks and the bot below. If the bot doesn't win within 6000 ticks, try again with the next sub-seed. After 20 tries use the last level that passes the parser checks.

Do step 8 on another goroutine while the player sees the level card, so that no frame is late.

The palette changes every 5 levels, through the 4 regions.

### The bot

`bot.go` plays with the same actions as a player: it digs to a cell from which the next bell can be rung, waits while a creature is close to the way, strikes, and then goes to the lift. It fights only what blocks it. It is used for the endless mode, for the demo on the title screen, and to find wins for the 24 levels.

Each made level needs a recorded win in `testdata/wins/NN.txt`: a seed and a list of ticks and actions. If the bot can't win a level, write the route by hand or change the level. No level may be left without a win.

## Controls

| Key | Action |
| --- | --- |
| Arrow keys, or W A S D | Move and dig |
| Z or `,` | Strike the low tone |
| X or `.` | Strike the high tone |
| P | Pause |
| R | Give up: lose a life and start the level again from its file |
| Ctrl-A | Sound on and off |
| Space | Back to the title. There, Enter continues. |
| Q, Ctrl-C | Quit |

- Take the timing of taps and held keys from `games/godash/control.go`, without its run mode, snapping and pushing. Up to 2 steps wait. A key for another direction replaces them.
- A step into loam or clay goes on until the cell is dug, also after a tap.
- A strike key during a step is kept until the step is done, then goes first. A strike deletes waiting steps.
- The engine passes on only the last key of each frame, and uses Ctrl-Q and F12.
- The key code has no clock in it: it gets the time as an argument, so that tests can set it.

## Look

### View

- The scene is 144x50: the level, and 2 rows for the status line. One scene for each level start, because the size of a scene can't change.
- `gp.Camera` follows an invisible object with the ID `tuner`, which is where the player is drawn in this frame. Focus insets are a quarter of the frame, and 2 more at the bottom. Panning 2 columns and 1 row per frame, with `SetMinPanningX(false)` and `SetMinPanningY(false)`.
- In `Update`, `CameraFrame` is still the one before the camera moves. Draw the status line and dialogs in `Render`, relative to `CameraFrame()`.
- In a terminal larger than the scene the engine centers it.
- Movement is smooth: the renderer draws a moving thing between its old and new cell. The rules never use this.

### Characters and cells

Each thing must be recognized by its shape alone, without color. First draft, 4x2 characters, `.` is transparent:

```
tuner, stands   walks A   walks B   digs      strikes   Murmur A  Murmur B
.oY.            .oY.      .oY.      .o=<      \oY/      (oo)      (oo)
./|.            ./>.      .<\.      ./>.      ./|.      ~~~~      -~-~

Skitter A   Skitter B   Bore A   Bore B   Hush A   Hush B   crystal   stone
.^^.        .^^.        <##=     <%%=     .--.     .__.     /\/\      \##/
/\/\        \/\/        <##=     <%%=     (  )     (  )     \/\/      .\/.

low bell    high bell   nest     lift closed   lift open
/==\        ./\.        .::.     [XX]          [  ]
\__/        .\/.        (  )     [XX]          [/\]
```

- **The tuner** is a small figure in a long yellow coat with a fork as tall as its head. It looks in the direction of the last step. When it stands still for 4 seconds, it holds the fork to its ear.
- **Murmurs** hum: their lower edge ripples. **Skitters** are all legs. **Bores** are drills with a dark tail. **Hushes** are holes in the picture: their middle is black, and the light around them is weaker.
- Creatures with resonance tremble by 1 column, and more of their characters turn to crystal with each hit.
- A ringing bell swings, and shines in the color of its tone.

### Colors

Low is always amber `#FFB000`, high is always cyan `#38E1FF`. Nothing else uses these two hues, and shape repeats the information: low things are wide and round, high things narrow and pointed.

| Region | Air | Loam, dark and light | Clay | Rock | Accent |
| --- | --- | --- | --- | --- | --- |
| Chalk Warrens | `#0B0D14` | `#5A5F73` `#8A90A6` | `#A07F78` | `#2C3040` | `#F2EBDD` |
| Fungus Galleries | `#0A0710` | `#4B2E57` `#744A80` | `#8C4A5C` | `#241830` | `#B7F06A` |
| Salt Cathedral | `#100809` | `#7A4048` `#B0656A` | `#5E4A6B` | `#33191F` | `#FFE3E0` |
| The Quiet | `#050607` | `#23302F` `#3A4C49` | `#4A4238` | `#12191A` | `#C9D6D2` |

- Loam lies in layers that bend in slow waves over the whole level, made from noise and always the same at a place. A dug edge is ragged.
- The characters of the player, creatures, bells and stones have a contrast of at least 3 to the air color (WCAG formula). A test checks it.
- With 8-bit colors: no light on backgrounds, and air is black.

### The effects that make this game its own

1. **Sound that can be seen.** A pulse is drawn cell by cell along the tunnels with the same `dist` as in the rules, and not as a circle. The front is a bright band of `)` `|` `(` `-` in the color of the tone, brightness by `left`. Interpolate it between ticks. It splits at junctions, and gets broad and pale in caves. So the player sees why a bell wasn't reached.
2. **The earth moves with it.** Beside the front, the two columns of loam on each side are shifted by up to 1 character, and the layers light up for a moment.
3. **Afterglow.** Cells where sound went keep a faint color of the tone, which fades over 3 seconds. Below 90 columns of terminal width it is weaker.
4. **Sound figures.** Sand on a vibrating plate forms patterns. For plate coordinates `x`, `y` from 0 to 1 and whole numbers `n != m`, the lines are where `cos(n*pi*x)*cos(m*pi*y) - cos(m*pi*x)*cos(n*pi*y)` is close to 0. The game uses this instead of fades: at a level start, sand grains cover the screen, move through two figures and fall away. After a win, the level turns to sand and forms the figure of its region: (1,2), (2,3), (3,5), (4,7).
5. **Crystals** split light: three weak lights in red, green and blue around each one, that turn slowly. Shattering throws splinters that bounce off walls and ring.
6. **Bells** send thin rings through the open cells next to them, in the rhythm of the music.
7. **A Hush** takes color away: within 3 cells everything is gray and darker.

| Event | How it looks |
| --- | --- |
| Digging | Crumbs in loam colors that fall and settle, dust in the light of the lamp |
| Strike | The fork blurs, a flash in the color of the tone, the picture shakes by 1 character for 2 frames with the low tone only |
| Pulse too weak at a bell | The bell twitches, and a small `?` goes up |
| Creature becomes a crystal | Facets grow from the outside in, in 6 frames |
| Chain | Lines of light from crystal to crystal, and `x2`, `x4`, `x8` that move up |
| Stone comes loose, lands | Dust from the ceiling. Then a wave through the layers of the earth, and splinters. |
| Last bell | All bells flash one after the other in the order in which they were rung. A beam rises from the lift. An arrow at the edge of the frame shows the way. |
| Bell is silenced | Its light is sucked into the Hush |
| Death | The tuner breaks into notes that float up. The colors drain from the picture, then come back at the start. |
| After par | A slow dark pulse from the nests, every 2 seconds |
| Pause | The picture is dark, and the last front stands still |

Effects use their own random numbers and never change the world.

### Light

One light map for the visible part, updated every third frame. Lamp of the tuner: radius 26 columns, warm white. Bells, crystals, fronts, creatures with resonance and the open lift also shine. Without light a cell has 55% of its color, 40% in The Quiet, so everything stays visible.

### Screens

- **Logo:** `scenes.NewFadeShimmerLogoScene`, as in the other games.
- **Title:** sand falls onto a dark plate. A tone is struck, and the grains form a sound figure, then the word HOLLOWTONE. Behind it, the bot plays a level in dim colors. Below: Enter, the level choice with left and right (levels that were reached), E for endless, and the high score. A strike key on the title sends a wave through the letters.
- **Level card**, 2 seconds or until a key: number, name, region, hint.
- **Pause and dialogs:** centered in the camera frame.
- **Game over:** the bells of the lost level hang in the dark and ring once each, from high to low. Score, level, high score. Enter, Space.
- **Win after level 24:** the great bell swings, and each swing makes a new sound figure from thousands of grains. Then Enter goes on to the endless mode.

Status line at 80 columns: level, bells as `o` and `*` in the color of their tone, time or `LATE`, score, lives, the strike cooldown as a short bar, "Sound off" if it is off. Leave out labels first if there isn't enough space.

High score and reached level are in a JSON file from `Engine.HomeFile`. If it is missing or broken, start with empty values and write a warning to the log.

### Speed

- A frame with all effects takes less than 10 ms at 144x50 on the user's Mac. Write a benchmark with 3 pulses, 4 crystals and 300 particles.
- The engine sends only changed characters. Lights change at most 10 times per second, and colors have 64 steps per channel.

## Sound and music

Everything comes from `internal/gensounds`, written with the Go standard library, with fixed seeds, so that each run makes identical files. Compose the music from the plan below. Don't quote or imitate an existing melody.

**The fork:** low is D3, 146.83 Hz, and high is A4, 440 Hz. Each is a sine with weak overtones at 2.76 and 5.4 times the frequency, a click at the start, and a decay of 1.2 seconds.

**Bells and music fit together.** All music is in D minor pentatonic: D, F, G, A, C. The bells of a level get their pitches from this scale in reading order, with one file and `Sound.SetRate`, so that ringing them is a melody.

| File | Content |
| --- | --- |
| `title.wav` | 32 seconds. 60 BPM. Slow bowed tones, single bells, a sub-bass on D. |
| `region1.wav` | 96 BPM, 16 bars of 4/4, 40 seconds. Plucked bass on beats 1 and 3, wooden clicks, a line of short bells with rests. |
| `region2.wav` | 104 BPM, 16 bars. Off-beat bass, bubbling triangle arpeggios. |
| `region3.wav` | 88 BPM, 16 bars. Long organ tones, large drums on beat 1, echo of a quarter note. |
| `region4.wav` | 72 BPM, 12 bars, 40 seconds. A drone, a heartbeat, few notes. More silence than sound. |
| `win.wav`, `lost.wav` | 6 and 4 seconds, from the notes of the title |

Structure of a region loop: A A B A, with 4 bars each (3 in region 4). The end of the file must continue into its start: write the tails of the last notes into the beginning.

Music is 22,050 Hz, 16-bit, mono, at most 2 MB per file. Effects are 44,100 Hz, mono.

**Effects:** strike low, strike high, clank, bell, step, dig loam, dig clay, creature hit, crystal grows, crystal shatters (`SetRate` goes up with the chain), stone shakes, stone lands, Bore digs (loop), Hush close (a loop of soft noise, louder when it is closer), bell silenced, lift opens, lift closes, after par, death, new life, grains.

- Balance: `SetBalance` from the column in the camera frame, -0.7 to 0.7. Sounds outside the frame have 30% of the volume.
- While a Hush is within 4 cells, the music has 40% of its volume.
- In one tick each sound plays once at most.
- Check the files by numbers, because nobody listens during the run: length, peak at most 0.9, no jump at the loop point, RMS of the music between -24 and -16 dBFS.

## Code structure

The simulation doesn't import the engine.

| File | Content |
| --- | --- |
| `main.go` | Flags, `GameInfo` with `MinDim` 80x24, the scenes |
| `level.go`, `generate.go` | Level files, endless levels |
| `world.go` | The world, the tick, events, copying |
| `pulse.go` | `dist`, fronts, hits, echoes |
| `creature.go`, `stone.go`, `tuner.go` | Their rules |
| `bot.go` | The bot |
| `progress.go` | Score, lives, order of the levels, the high score file |
| `control.go` | From keys to actions |
| `camera.go` | The followed object, positions in the frame |
| `art.go`, `colors.go`, `level_sprite.go` | Images, palettes, drawing the world |
| `light.go`, `effects.go`, `pulse_shader.go`, `figure.go`, `play_effects.go` | Light, particles, visible sound, sound figures, effects for events |
| `play_scene.go`, `title_scene.go`, `end_scene.go`, `hud.go`, `dialog.go` | Scenes |
| `audio.go`, `sounds/*.wav`, `internal/gensounds` | Sound |
| `palette/` | Colors of the logo scene, as in the other games |

```go
// newWorld returns the start of a level. The seed is for the ways of the creatures.
func newWorld(l *level, seed uint64) *world

// tick moves the world forward. The events are valid until the next tick.
func (w *world) tick(in action) []event

// clone returns an independent copy, for the bot.
func (w *world) clone() *world
```

- The same level, seed and actions always have the same result.
- A tick without a strike allocates no memory.

## Tests

- **Sound:** small maps with the expected `dist`: a straight tunnel, a bend, a junction, a cave, a Hush. The exact limits: a bell at `left` 4 and 3, a stone at 6 and 5, a creature at 2 and 1. A creature that walks toward the front is hit once. A change of the map during a pulse has no effect on it.
- **Rules:** each row of the tables above, the order in a tick, chains with 3 crystals, a stone that kills two creatures, a stone that closes a tunnel, death with a new start, a lift that closes again.
- **Creatures:** for each rule a map, a position and the expected step.
- **Parser:** each error. All 24 levels load, and each has the creatures that its row in the table asks for.
- **Wins:** the 24 recorded wins with the real rules.
- **Endless:** levels 1 to 30 for 20 seeds pass the checks, the same seed gives the same level, and the bot wins at least 90% within the 20 tries. In short mode, 3 seeds.
- **Keys:** tap, two taps, hold, change of direction, strike during a dig, with repeat times of 33 and 90 ms.
- **Drawing:** all things have different shapes, contrast, the status line at 80 columns with the longest values, the visible front matches `dist`.
- **Camera:** the player in each corner at 80x24, 120x40 and 200x60 is visible and not behind the status line.
- **Scenes:** a recorded win through the play scene with a fake clock, up to the next level. Death, pause, back to the title and on.
- **Sounds:** the numbers above.

## Milestones

Create the branch `hollowtone` from `main` and commit this spec first. The working tree has changes that belong to the user: don't commit, change or stash them, and add files by name. Each milestone ends with `gofmt -l .`, `go vet ./...`, `go test ./...` and one commit. If tests outside of `games/hollowtone` fail because of the user's changes, write that down and go on.

1. **Sound and digging.** Level files, tuner, pulses, bells, lift. Done when a test wins level 1.
2. **Dangers.** Creatures, crystals, echoes, stones, nests, lives, score.
3. **Levels.** The bot, 24 levels, 24 recorded wins, endless mode. Play each level as text and check that its idea is needed to win. Change those that can be won without it.
4. **Playable.** Keys, camera, smooth movement, simple drawing, all scenes. Done when a recorded win runs through the scenes.
5. **Look.** Final art, light, all effects, title, end screens. Render frames at 80x24, 120x40 and 144x50 as text and, if possible, as pictures. Look at each creature, each region, a chain and a sound figure. Improve what is hard to read. Run the benchmark.
6. **Sound.** The generator, music, effects, balance.
7. **Review and docs.** Read all code with fresh eyes. Start the real game in `tmux` at 80x24 and at a large size, and go through all screens. Add the game to the tables of `README.md`, without a picture.

If something is unclear, choose what makes the sound rule easier to understand for the player, and list the choice in the final report. Stop only for a new dependency or something that can't be undone.

## Done

- All milestones are committed on the branch `hollowtone`, and nothing is pushed.
- `gofmt -l .` prints nothing, and vet and tests pass.
- 24 levels have recorded wins, without an exception.
- The benchmark is below 10 ms.
- Nothing outside of `games/hollowtone` has changed, except `README.md` and fixes of engine bugs.

## Final report

- Rule numbers that were changed, and why.
- How often the bot wins in the endless mode.
- Engine bugs that were fixed.
- Choices that this spec doesn't cover.
- What needs a person: how the game and the keys feel, how hard the levels are, how the music sounds, and the picture for `README.md`.
