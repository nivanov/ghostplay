# SquallGo

A single-player arcade shooter for GhostPlay. A storm skiff skims the sea below a thunderstorm. Weather creatures circle the eye of the storm above it and dive at the skiff. Each creature that bursts drops a spark. The skiff collects sparks and sends them back up as one bolt of lightning that jumps from creature to creature.

The code goes in `games/squallgo`, and it is started with `go run ./games/squallgo`. The name on all screens is SquallGo.

SquallGo is an original game in a classic genre: a ship at the bottom that moves left and right, a formation above, enemies that dive, waves that get harder, lives and a high score. Its name, characters, art, stages, rules, numbers, texts, music and sounds are its own. Don't take any of these from another game, don't look up another shooter to copy its values, and don't add references to one.

**The idea to keep in mind:** sparks are ammunition, score and danger in one. A full load gives the largest bolt, pulls divers toward the skiff, and is lost with the skiff. The player decides on each second when to let go.

## Decisions

From the first version of this spec:

| Topic | Decision |
| --- | --- |
| Engine | GhostPlay, in Go |
| Kind of game | Fixed arcade shooter: formation, dives, waves |
| Quality | State of the art for a terminal game, a showpiece of the engine |
| Keys | Kitty keyboard protocol for held keys, with a fallback |
| Sound | All music and effects are made for this game |

Defaults that the user hasn't confirmed. Implement them as written:

| Topic | Default |
| --- | --- |
| Name, folder, theme | SquallGo, `games/squallgo`, a storm at sea |
| Length | 30 stages in 5 regions, then endless stages |
| Smallest terminal | 96x40 |
| Git | Local branch `squallgo`, one commit per milestone, no push |
| Run | All milestones without a stop. The user plays the game at the end. |
| Engine changes | Only bug fixes, each with a test and listed in the final report. Work around missing features in the game. |
| Dependencies | No new ones |

All numbers in the rules are starting values. Keep them in `tuning.go`. Change one if play or the bot shows that it is wrong, and list the change in the final report.

## Read first

| File | For |
| --- | --- |
| `CLAUDE.md`, `AGENTS.md` | Repository rules, and how to use the engine. Read both completely. |
| `examples/heldkeys` and its test | Held keys, the fallback, and how to test both |
| `games/bombergo/art.go` | Art with 2 colored dots per character |
| `games/bombergo/arena_view.go` | More than one tick per frame |
| `games/bombergo/snap_test.go`, `look_snap_test.go` | Frames for a visual check |
| `games/bombergo/boss.go` | Bosses with phases and warnings |
| `games/bombergo/internal/gensounds` | Music as notes in Go files |
| `games/deepgo/play_scene.go`, `audio.go` | Phases of a stage, slow motion, sounds by event |
| `games/deepgo/bot.go`, `wins_test.go` | A bot on copies of the world, and recorded wins |
| `games/bird/world.go` | Sky and parallax |
| `games/deepgo/bench_test.go` | The benchmark |

Games can't import each other. Copy small helpers and adapt them.

## Scope

In the first version: 30 stages, endless mode, 5 bosses, 5 bonus stages, title with a demo, play, pause, game over and win screens, music, sounds, save file.

Not in the first version: two players, gamepads, an editor, online scores, packaging scripts, pictures for `README.md`.

## Rules

### Field and time

- The field is 96x76 dots. A character shows 2 dots, one above the other, so the field is 96x38 characters. Dots are about square. (0, 0) is the top left.
- The world runs at 60 ticks per second, 2 per frame. At most 2 ticks run per frame, so the game slows down after a slow frame and never jumps.
- Positions and speeds are integers in 1/256 dot. Use a table for sine and cosine. There are no floats in the world, so recorded wins are the same on each machine.
- Speeds below are in dots per second.
- All hits compare rectangles. The hit box of a creature is its picture, that of the skiff is the 5x4 dots in its middle. So a close miss is a miss.

### The skiff

- 9x6 dots, its center is always at `y = 70`. It moves only left and right, at 48, and reaches full speed in 4 ticks. It stays completely in the field.
- It fires straight up at 120. At most 3 shots are in the air, with at least 8 ticks between two. A shot is 1x3 dots and ends at the first creature.
- While the fire key is held, it fires as often as these limits allow.

### Sparks and the bolt

- A creature killed by a shot drops 1 spark, a Stormcrown 3. Creatures killed by a bolt drop none.
- A spark falls at 24 and sways by 2 dots. The skiff catches it with its whole picture plus 2 dots on each side. A spark that touches the sea is gone.
- The skiff holds up to 12 sparks. A spark above that gives its points only.
- **Bolt:** with at least 4 sparks, the bolt key uses all of them. The bolt hits `sparks / 2` creatures, rounded down, so 2 to 6.
- The first target is the creature nearest to the skiff that is within 20 dots to the left or right of its center. Each next one is the creature nearest to the last target that wasn't hit yet, at most 16 dots away between centers. If there is none, the bolt ends. Ties: the creature with the lower number.
- If there is no first target, nothing happens and the sparks stay.
- A bolt needs 3 ticks for each jump. It does 3 damage and removes enemy shots within 5 dots of each target.
- **Overload:** with 9 or more sparks, divers steer toward the skiff 50% harder. The skiff crackles, and a low hum plays.

### The storm

The formation is up to three rings of slots around the eye. The eye is at (48, 26) and drifts 5 dots to each side, once in 8 seconds.

| Ring | Radius x, y | Slots at most | Direction |
| --- | --- | --- | --- |
| Inner | 14, 7 | 6 | clockwise |
| Middle | 26, 13 | 12 | counterclockwise |
| Outer | 38, 19 | 16 | clockwise |

- Slots are at equal angles. A ring turns once in 24 seconds. Each stage can change that.
- Empty slots stay empty, so the player shoots gaps into the outer rings to reach what is inside.
- With 6 creatures or fewer left, the rings turn twice as fast, and up to all of them dive.

**A Stormcrown** sits in the eye in most stages. When it is killed, all rings stand still for 3 seconds and nothing starts a dive or shoots. After that, the rings turn 1.5 times as fast until the end of the stage. So killing it early buys a pause and makes the rest harder.

### Order of a stage

1. Card with number and name, 90 ticks. The player can already move.
2. Squads fly in on their paths, 3 to 8 creatures each, and take their slots. They can be shot on the way.
3. The storm attacks when all squads have arrived, or 15 seconds after the first one started.
4. The stage is won when no creature is left. Sparks still fall for up to 120 ticks and can be caught.

If a squad is killed completely before its first creature is in its slot, the last one gives a bonus of 1000.

### Creatures

| Creature | Dots | Health | From stage | Dive |
| --- | --- | --- | --- | --- |
| Drizzlet | 7x6 | 1 | 1 | Falls in a slalom at 34 and shoots once, straight down |
| Gustling | 7x6 | 1 | 2 | Flies a wide loop at 40. While it is within 14 dots to the side of the skiff and below `y = 50`, it pushes the skiff away at 14. |
| Murk | 9x6 | 1 | 5 | Sinks to `y = 48` at 20 and leaves a fog bank of 20x8 dots for 6 seconds, then goes back |
| Hailback | 7x6 | 2 | 7 | Falls straight at 52 after a warning of 36 ticks. When it is killed in a dive, it breaks into 3 hailstones that fall at 30, one straight and two at 25 degrees. |
| Stormcrown | 9x6 | 3 | 2 | Never dives. Every 5 seconds it makes one creature glow, and that one dives next with 2 shots more. |

- Fog hides creatures from view, but their eyes and all shots shine through it. A bolt clears all fog that it crosses.
- A dive starts with a warning of 24 ticks: the creature shakes and its eyes light up. Then it leaves its slot.
- A diver that leaves the field at the bottom comes back from the top and flies to its slot, which keeps turning meanwhile.
- Divers steer at most 30 degrees per second, and never below `y = 58`. So the player can always step aside at the end.
- Enemy shots are 1x2 dots, fly at 36 and end at the sea. Two shots never start within 12 ticks of each other.
- Contact with a creature destroys both the creature and the skiff.

### Difficulty

For stage `s`, from 1 to 30:

| Value | Formula |
| --- | --- |
| Divers at the same time | `min(2 + s/6, 6)` |
| Ticks between two dives | `max(150 - 3*s, 60)` |
| Enemy shots in the air at most | `min(4 + s/4, 10)` |
| Speed of enemy shots | `36 + s/2` |
| Speed of dives | 100% + 1% for each stage |

Divisions round down. A dive is chosen at random among the creatures that are free to go, with the random numbers of the world.

### Points

| Event | Points |
| --- | --- |
| Drizzlet, in the ring and in a dive | 50, 100 |
| Gustling | 80, 160 |
| Murk | 120, 240 |
| Hailback | 150, 300 |
| Stormcrown | 400 |
| Spark caught | 20 |
| Enemy shot removed by a bolt | 10 |
| Squad killed on its way in | 1000 |
| Each target of a bolt | Its points times its place in the bolt, 1 to 6 |
| Boss | 5000 times the number of its region |

- A creature on its way in counts as in a dive.
- 3 lives. One more at 25,000 points and then at every 50,000, up to 5.

### Losing a life

- The skiff is destroyed by a creature, an enemy shot, a hailstone or the attack of a boss. All sparks are lost.
- The world goes on for 60 ticks. Then divers fly back to their slots, all shots are removed, and a new skiff comes in from the bottom. Nothing can hit it for 120 ticks.
- The creatures that are left stay as they are.
- After the last life the game is over. Continue starts at the first stage of the region with 3 lives and 0 points.

## Stages

Each region has 6 stages: storm, storm, calm, storm, storm, boss.

| Region | Stages | Place |
| --- | --- | --- |
| 1 Harbor Lights | 1 to 6 | Evening, a town with lit windows, a lighthouse |
| 2 Glass Shoals | 7 to 12 | Cold morning, ice floes, pale light |
| 3 The Long Grey | 13 to 18 | Fog, buoys with bells, a wreck |
| 4 Copper Reach | 19 to 24 | Hot dusk, masts and pylons with wires |
| 5 The Eyewall | 25 to 30 | Night, a wall of cloud, high waves |

### Storms

`D`, `G`, `M`, `H` are the numbers of Drizzlets, Gustlings, Murks and Hailbacks. All storms but the first also have a Stormcrown.

| Stage | Name | Inner, middle, outer | D | G | M | H | What it is about |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 1 | First Drops | 0, 12, 0 | 12 | | | | Shoot, catch sparks, first bolt |
| 2 | Pinwheel | 6, 10, 0 | 10 | 6 | | | Gaps, the first Stormcrown |
| 4 | Two Winds | 6, 0, 14 | 12 | 8 | | | Rings far apart, a bolt can jump between them only above and below the eye |
| 5 | Squall Line | 4, 10, 6 | 10 | 8 | 2 | | First fog |
| 7 | Hailstones | 4, 10, 0 | 10 | | | 4 | First Hailbacks |
| 8 | Anvil | 4, 8, 8 | 8 | 6 | | 6 | Hailbacks outside as a shield |
| 10 | Crosswind | 6, 0, 14 | 6 | 10 | | 4 | Gustlings dive in pairs from both sides |
| 11 | Shutters | 6, 8, 8 | 8 | 6 | | 8 | The outer ring turns in steps |
| 13 | Blind Alley | 4, 12, 0 | 12 | | 4 | | Fog in front of the storm |
| 14 | Lighthouse | 6, 6, 10 | 8 | 6 | 4 | 4 | A beam of light crosses the fog |
| 16 | Soup | 6, 4, 10 | 14 | | 6 | | Most fog of all stages |
| 17 | Slow Bell | 6, 8, 10 | 6 | 8 | 4 | 6 | Rings turn slowly, dives come in time with a bell |
| 19 | Live Wire | 6, 6, 10 | 10 | 8 | | 4 | Creatures close together, for long bolts |
| 20 | Whirligig | 6, 8, 8 | 8 | 14 | | | Rings turn twice as fast |
| 22 | Ironclad | 6, 8, 8 | 8 | | 2 | 12 | A closed shield that only bolts open quickly |
| 23 | Downpour | 6, 10, 10 | 20 | 6 | | | Many weak divers |
| 25 | Eyewall | 6, 12, 6 | 8 | 8 | | 8 | The eye drifts twice as far |
| 26 | Undertow | 6, 10, 12 | 10 | 8 | 6 | 4 | Squads come in from below the horizon at both sides |
| 28 | All Hands | 6, 10, 14 | 12 | 8 | 4 | 6 | Everything together |
| 29 | Last Light | 6, 12, 16 | 10 | 10 | 6 | 8 | All slots are taken |

In stage 25 the outer ring would leave the field with the wider drift, so its radius there is 33, 19.

### Stage files

`stages/01.txt` to `stages/30.txt`, embedded, without files for calms and bosses. Example:

```text
name: Pinwheel
hint: The crown holds the rings together
crown: yes
turn: 24 24 24
drift: 5

# start  path        creature  count  gap  ring
0        hook-left   drizzlet  5      10   middle
0        hook-right  drizzlet  5      10   middle
200      spiral      gustling  6      12   inner
```

- `start` and `gap` are in ticks. `turn` has the seconds for a turn of each ring. A negative number turns it the other way, and `step` after it turns it in steps.
- A squad takes the next free slots of its ring. The number of slots of a ring is the sum of its squads.
- Paths are in `paths.go` as control points of Catmull-Rom curves: `hook`, `spiral`, `wave`, `dive-in`, `figure`, `low-pass`, each with `-left` and `-right`. Creatures fly them at a constant speed. Make each path on the field at least 2 seconds long.
- The parser returns an error with file, line and column for: an unknown key, path, creature or ring, a missing name, a hint above 50 characters, too many creatures for a ring, a squad outside of 3 to 8 creatures, and 2 squads on the same path less than 60 ticks apart.

### Calms

Stages 3, 9, 15, 21 and 27. The eye of the storm is overhead. Nothing attacks and no life can be lost.

- 40 sparks fall in 5 figures of 8, each another curve, in 25 seconds. Every figure can be caught completely at the speed of the skiff, and a test checks it.
- A spark gives 50 points times the number of the figure. A complete figure gives 1000, all 40 give 10,000 more.
- The skiff starts the next stage with the sparks that it holds, at most 8.

### Bosses

Each has a health bar and two phases. The second one starts at half of the health. Shots do 1 damage, each target of a bolt 3. A boss can be hit by the same bolt once for each of its parts. Each attack has a warning of at least 40 ticks that shows where it will hit. Sparks fall from a boss for every 4 damage by shots.

| Stage | Boss | Health | Phase 1 | Phase 2 |
| --- | --- | --- | --- | --- |
| 6 | **Old Kettle**, a fat cloud with a lid and a spout | 50 | Whistles, then pours a column of hot rain, 12 dots wide, that moves to one side | Two columns that move toward each other and leave a gap of 16 dots |
| 12 | **The Chandelier**, an ice crown with 6 hanging icicles | 70 | Drops single icicles above the skiff. Each grows back in 6 seconds. | Swings, and drops three at a time with a gap between them |
| 18 | **Mother Murk**, two eyes in a fog bank | 80 | Hides in fog. Only its eyes can be hit, and they close when it moves. | Splits into 3 pairs of eyes, and only the real one blinks |
| 24 | **Coil and Coda**, two thunderheads with a wire between them | 45 each | The wire sags and sparks, and shots that hit it are lost. They take turns in firing 5 shots as a fan. | The one that is left is faster and lays a charge on the sea that runs to both sides, with a gap |
| 30 | **The Eye**, the storm itself | 160 | Three rings of Drizzlets around a closed lid. It opens for 3 seconds when a ring is gone. | The lid stays open. It uses the attacks of the other bosses in turn, one at a time. |

No attack may cover all places that the skiff can reach. A test checks this for 1000 random states per boss.

### Endless

It follows stage 30, and can be chosen on the title once stage 12 was won. Stage `d` depends only on the seed and `d`: 14 to 34 creatures from the squads of random stages, difficulty of stage `min(12 + d, 40)`, a calm every 5th and a random boss with 1% more health for each `d` every 10th stage. The stage files have to pass the same checks as the made ones.

## Save file

JSON at the path from `Engine.HomeFile("squallgo.json")`, with a version: high score, best region, best endless stage, sound on or off. Write it into a temporary file first and rename it. A missing file is a new start. A broken one is renamed to `.bad`, with a warning in the log. All tests use `t.TempDir()`. A game that was started with `-stage` is never saved.

Flags: `-stage N`, `-seed N`, `-save FILE`.

## Controls

| Key | Action |
| --- | --- |
| Left and Right, or A and D | Move |
| Space | Fire, also while it is held |
| X, Up, or W | Bolt |
| Down, or S | Stop, only in the fallback |
| P | Pause |
| Esc | Back to the title. There, Enter continues. |
| Ctrl-A | Sound on and off |
| Q, Ctrl-C | Quit |

**With key releases** (`GameInfo.KeyReleases = true` and `ctx.HasKeyReleases()`): `LastKeyDown` for the direction and `IsKeyDown` for fire, so that moving and firing work together. The bolt starts when its key goes down, once for each press.

**Fallback**, for Terminal.app, `tmux` and others: a direction key starts moving, and the skiff goes on until the other direction, Down or the edge. Space turns steady fire on and off. Ignore its repeats: those that come less than 120 ms after the last one, and the first one up to 600 ms after the press. The title screen shows the keys of the mode that is active.

`HasKeyReleases` is false until the first repeat or release. So the change from the fallback to held keys can happen during play. Then the skiff stops and steady fire ends, unless the keys are down.

The key code gets the time as an argument and has no engine import except for the key names. Keys that are held from the last screen do nothing for half a second. During the card, fire and bolt do nothing.

## Look

### View

- The scene has the size of the terminal (`gp.Dim{}`). The field is in the center, and sky, clouds and sea go on to the edges in a larger terminal. A thin line of buoys marks the edges of the field.
- 2 rows below the field are the status line. At 96x40 everything fits exactly.
- No camera. Draw everything in one `CanvasSprite`, then the shaders in one `NewOffScreenSprite`.
- Drawing interpolates nothing, because the world moves at least once per frame.

### Art

Creatures are drawn with 2 dots per character (`▀` and `▄`), and have ASCII characters on top for eyes, edges and sparks. Each one has to be recognized by its shape alone, in one color:

| Thing | Shape | Movement |
| --- | --- | --- |
| Skiff | A flat hull, a short mast with a ring on top, two fins that tilt against the direction | The ring glows with the number of sparks. Spray behind it. |
| Drizzlet | A drop with the tip up and two wide eyes | It wobbles, and stretches in a dive |
| Gustling | A spiral with three arms and one eye in the middle | It turns, faster in a dive |
| Murk | A flat, ragged cloud with sleepy eyes | Its edges change slowly |
| Hailback | A hexagon with a cracked shell and a grim slit of light | The crack opens after the first hit |
| Stormcrown | A ring of 5 points over a calm face | The points light up one after the other before it chooses a creature |

Two pictures for rest and two for a dive for each creature. Eyes look at the skiff. When a creature is hit, it is white for 2 frames.

### Colors

| Region | Sky, top and horizon | Cloud | Sea | Accent |
| --- | --- | --- | --- | --- |
| Harbor Lights | `#0B1026` `#3A2A4E` | `#2A2C48` | `#0D1B30` | `#FFB45E` |
| Glass Shoals | `#0C1A26` `#3F6474` | `#2C4454` | `#0E2A38` | `#A8F0F4` |
| The Long Grey | `#14171A` `#3C4448` | `#2A3034` | `#161E22` | `#D6E27A` |
| Copper Reach | `#1C0D16` `#6A3324` | `#40222A` | `#221018` | `#FF7D4D` |
| The Eyewall | `#05060F` `#1B1F4A` | `#171A38` | `#070B1C` | `#B79BFF` |

Skiff `#F2EBDD` with fins `#E4484D`. Drizzlet `#5CB8FF`, Gustling `#7CE8B5`, Murk `#A9A4C4`, Hailback `#E3EEF5`, Stormcrown `#FFD25E`. Sparks and the bolt `#FFF6B0` with a blue edge `#7FA8FF`. Everything that can kill the player is `#FF5577` with a white core, in all regions, and nothing else has this color.

Creatures, shots and sparks have a contrast of at least 3 to the sky and clouds of each region (WCAG formula), and a test checks it.

### Effects that make this game its own

1. **The bolt is a light source.** It is a jagged, branching line that is made again every 2 frames. It lights clouds, sea and creatures around it, from white to blue to violet, and stays as an afterglow for 20 frames.
2. **Living clouds.** Three layers of noise that move at different speeds. Lightning far away lights them from inside, in time with the drums of the music.
3. **Rain with wind.** Up to 300 drops that fall in the direction of the wind. Gustlings bend it, a bolt makes it glow, and after the death of a Stormcrown it hangs in the air for 3 seconds.
4. **The sea is a mirror.** The last 5 rows show the lights above them, broken by waves. Shots, sparks and explosions are reflected. Falling things make rings.
5. **Bursting creatures** turn into what they are made of: drops, a gust that turns, fog, ice splinters, a crown that falls apart.
6. **Slow motion.** A bolt with 5 or 6 targets runs at a third of the speed until its last jump. Only the time between ticks changes.
7. **The air bends** around a bolt and the gust of a Gustling, by 1 character.

| Event | How it looks |
| --- | --- |
| Start of a stage | Clouds open, and the card is written in rain |
| Spark caught | It flies around the ring of the mast, and the ring gets brighter |
| Overload | Small arcs between mast and sea, a light shake |
| Stormcrown killed | Everything stands still, all rings are drawn as thin lines of light for a moment |
| Skiff lost | 4 frames of standstill, a white flash, pieces that swim on the sea |
| Stage won | The clouds open and light falls on the skiff |
| Boss appears | The sky gets dark, its name in large letters, its eyes first |
| Boss killed | A chain of explosions over 2 seconds, then the sky of the next region |

No flash fills the screen for more than 2 frames, and there are at most 3 in a second. Effects have their own random numbers and never change the world.

### Screens

- **Logo:** `scenes.NewFadeShimmerLogoScene`, as in the other games.
- **Title:** lightning writes SQUALLGO into the clouds, and the sea reflects it. Below, the bot plays in dim colors. Enter starts, R chooses a region that was reached, E is the endless mode. High score, keys.
- **Pause:** the rain stands still.
- **Game over:** the empty skiff on a calm sea. Score, stage, high score, Continue.
- **Win after stage 30:** the sun rises through all five skies in turn, the creatures sit on a rainbow as a small crowd. Then the endless mode.

Status line at 96 columns: score, high score, stage, 12 marks for sparks with a line at 4 and 9, lives as small skiffs, "Sound off" if it is off. Leave out labels first.

### Speed

A frame with all effects takes less than 10 ms at 96x40 and less than 20 ms at 200x60. The benchmark has 34 creatures, 300 drops, 6 divers, 10 shots and a bolt with 6 targets. Clouds and lights change at most 12 times per second, and colors have 64 steps per channel. Measure the bytes per frame that the clouds cost, and make them slower if they are more than half of all. With 8-bit colors, the sky is plain and light changes only characters.

## Sound and music

Everything is made by `internal/gensounds` with the Go standard library and fixed seeds, with the notation of BomberGo. Write new melodies. Don't quote, imitate or cover an existing one. If a theme reminds you of a known one, change it.

Sound of the score: a small sea band in a storm. Plucked strings, a reed organ (two detuned pulse waves), a round bass, and drums that sound like rain and thunder. The main theme has 7 notes, and all tracks use it.

| Track | Tempo and key | Character | Length |
| --- | --- | --- | --- |
| `title` | 92, D Dorian | Slow waves, the theme on the reed organ | 24 bars, loop |
| `region1` | 126, D Dorian | Light, like a shanty | 24 bars, loop |
| `region2` | 118, B minor | Bells, sparse bass | 24 bars, loop |
| `region3` | 104, F# Phrygian | Uneasy, a buoy bell on beat 1 | 24 bars, loop |
| `region4` | 138, A minor | Driving, strings in sixteenths | 24 bars, loop |
| `region5` | 146, C minor | Full band, toms | 24 bars, loop |
| `calm` | 84, D major | The theme with plucked strings only | 12 bars, loop |
| `boss` | 152, E minor | Chromatic bass, the theme in pieces | 24 bars, loop |
| `ending` | 92, D major | The theme, complete for the first time | 24 bars, once |
| `start`, `won`, `lost`, `over` | | From the theme | 1.5 to 5 seconds, once |

- Effects: shot (3 variants), hit without a kill, burst for each creature, warning of a dive, dive for each creature, enemy shot, spark caught (rises with the number of sparks, in the scale of the track), bolt for 2 to 6 targets, bolt not possible, overload (loop), gust, fog, hail breaks, Stormcrown chooses, Stormcrown killed, squad bonus, skiff lost, new skiff, new life, figure complete, each attack of a boss and its warning, boss hit, boss killed, menu move, menu choose, pause.
- `SetBalance` from the column, -0.7 to 0.7. In one tick each sound plays once at most. A shot is quiet, because it is heard most often.
- After a bolt with 4 or more targets, the music is at 40% for 0.4 seconds. In a pause it is at 30%.
- Music 22,050 Hz, effects 44,100 Hz, WAV, 16 bits, mono, together less than 24 MB. The tails of the last notes go on at the start of a loop.
- Check by numbers, because nobody listens during the run: length, peak at most -1 dBFS, no jump at the loop point, the same RMS for all music tracks within 2 dB, and the generator makes the same files again.

## Code structure

The world doesn't import the engine.

| File | Content |
| --- | --- |
| `main.go` | Flags, `GameInfo` with `MinDim` 96x40 and `KeyReleases`, scenes |
| `tuning.go`, `fixed.go` | All numbers of the rules, integer math |
| `stage.go`, `paths.go`, `generate.go` | Stage files, paths, endless stages |
| `world.go`, `skiff.go`, `storm.go`, `creature.go`, `bolt.go`, `calm.go`, `boss.go` | The world and its rules |
| `bot.go`, `control.go`, `save.go` | Bot, keys, save file |
| `art.go`, `boss_art.go`, `colors.go`, `field_sprite.go` | Drawing |
| `sky.go`, `sea.go`, `rain.go`, `lightning.go`, `light.go`, `warp.go`, `effects.go`, `play_effects.go` | Sky, light and effects |
| `play_scene.go`, `title_scene.go`, `end_scene.go`, `hud.go`, `dialog.go` | Scenes |
| `audio.go`, `sounds/*.wav`, `internal/gensounds`, `palette/` | Sound, colors of the logo scene |

```go
// action is what the player does in a tick.
type action struct {
	dir        int // -1, 0 or 1.
	fire, bolt bool
}

// newWorld returns the start of a stage. The same stage, seed and actions always have the same result.
func newWorld(st *stage, seed uint64, carry skiffState) *world

// tick moves the world forward. The events are valid until the next tick.
func (w *world) tick(in action) []event

// clone returns an independent copy, for the bot.
func (w *world) clone() *world
```

Order in a tick: skiff, shots, storm and creatures, enemy shots and hail, bolt, sparks, hits, timers. Then check for a lost skiff, and then for the end of the stage. If both happen in the same tick, the skiff is lost and the stage is won.

## Tests

- **Rules:** a small world for each rule: speed and edges, 3 shots and 8 ticks, each health, sparks caught and missed, the 13th spark, bolts with 0, 3, 4, 11 and 12 sparks, chains that end early, ties, points for each place in a bolt, a bolt through fog and shots.
- **Storm:** slots keep their distance and no two creatures overlap in a full storm for 60 seconds, all stay in the field, the effect of the Stormcrown, 6 creatures left.
- **Creatures:** the dive of each one from both sides with the expected positions, warnings, the limit at `y = 58`, a return to a slot that has moved.
- **Stages:** each parser error. All 20 storms load and have the numbers of the table in this file, which is in the test as a second copy. All paths have the minimum length, and no creature comes in on top of the skiff.
- **Calms:** a skiff can catch all 40 sparks.
- **Bosses:** each phase, each attack and its warning, a safe place for 1000 random states.
- **Always true,** after each tick of random play, 50 seeds for each stage: positions are inside of their limits, the limits for divers and shots, 0 to 12 sparks, no panic, the same result for the same seed. 5 seeds in short mode.
- **Endless:** stages 1 to 40 for 20 seeds pass the checks.
- **Keys:** both modes, the change between them, repeats at 33 and 90 ms, both directions held, moving and firing together, one bolt for each press.
- **Drawing:** shapes differ in one color, contrast, the danger color is used for nothing else, the status line at 96 columns with the longest values.
- **Save file:** missing, broken, another version, a folder without the right to write.
- **Scenes:** with a fake clock from the logo through the title, a stage, a lost life, pause, title and continue, a calm, a boss, game over and the ending.
- **Sounds:** the numbers above.

### The bot

`bot.go` uses the same actions as a player. Every 6 ticks it clones the world, tries left, right and stay, each with and without fire, and looks 60 ticks ahead. It takes the plan that survives, then the one with the most points and sparks. It uses the bolt with 8 sparks, or earlier if that saves it. It may see everything except for future random numbers: a clone for the bot gets another seed.

It plays the demo on the title, and wins all 20 storms and 5 bosses with 3 lives. The wins are in `testdata/wins` as a seed and the actions, and a fast test plays them again with the real rules. The search runs only with a flag. If the bot can't win a stage in 20 seeds, improve the bot first, then change `tuning.go` or the stage. No stage may be left without a win. Also write down how many lives it loses in each stage, and use it to check that the stages get harder.

## Milestones

Create the branch `squallgo` from `main` and commit this spec (`games/squallgo/spec.md`) first. The folder was renamed from an older name: if that rename isn't committed yet, it belongs to the same commit. If there are changes in the working tree that aren't from you, leave them alone and add files by name. Each milestone ends with `gofmt -l .`, `go vet ./...`, `go test ./...` and one commit. Go on with the next one without asking.

1. **Core.** Integer math, skiff, shots, rings, Drizzlet, sparks, bolt, points, stage files. Done when a test wins stage 1.
2. **Playable early.** Keys in both modes, simple drawing, status line, lives. Start it in `tmux` and tune the speeds before anything else is built. `tmux` drops key releases, so test held keys with the context from `examples/heldkeys/main_test.go`.
3. **All rules.** The other creatures, Stormcrown, fog, calms, save file.
4. **Stages.** Bot, 20 storms, 5 bosses, recorded wins, endless mode.
5. **Look.** Final art, sky, sea, rain, lightning, all effects and screens. Render frames at 96x40, 120x45 and 200x60 as text and as PNG files, and look at them: each creature in rest and dive in each region, each boss in both phases, a full storm with a bolt of 6, fog, 8-bit colors. Improve what is hard to read. Run the benchmark.
6. **Sound.** Generator, music, effects.
7. **Review and docs.** Read all code with fresh eyes. Go through all screens in `tmux` at 96x40 and a large size: play a stage, lose a life, pause, leave and continue, and quit during a boss. Add the game to `README.md` like DeepGo, without pictures, and to the tables in `AGENTS.md`, with held keys as what to read it for.

If something is unclear, choose what makes the game faster and easier to read, and list the choice in the final report. If a test fails because of code outside of the game, write that down and go on. Stop only for a new dependency or something that can't be undone.

## Done

- All milestones are committed on `squallgo`, and nothing is pushed.
- Formatting, vet and tests pass, all 25 storms and bosses have recorded wins, and the benchmark is within its limits.
- Nothing outside of `games/squallgo` has changed, except `README.md`, `AGENTS.md`, the moved spec and fixes of engine bugs.
- `MIGRATION.md` changes only for engine fixes, because the game isn't ported from Scala.

## Final report

Changed numbers and why, lives that the bot lost in each stage, results of the benchmark, engine bugs that were fixed, choices that this spec doesn't cover, and what needs a person: how the keys feel in a terminal with key releases and in one without, how hard the stages are, how the music sounds, and the pictures for `README.md`.
