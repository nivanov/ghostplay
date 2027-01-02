# GoBrothers

A single-player platform game for GhostPlay, with the rules and the feel of the classic side-scrollers of 1985. Two brothers are bell founders. The Hush has stolen the eight great bells of their land, and all sound and color fade with them. One brother runs, jumps and stomps through 8 worlds to bring the bells back. The other one does it again in the harder second quest.

The code goes in `games/gobrothers`, and it is started with `go run ./games/gobrothers`. The name on all screens is GoBrothers.

**The idea to keep in mind:** speed and weight. Running takes a second to build up and half a second to lose, and a jump is decided by how long the key is held. Everything else in the game, from the levels to the camera and the drawing, has to keep that feeling clean at full speed.

## Decisions

From the user, on 2027-01-01:

| Topic | Decision |
| --- | --- |
| Identity | Faithful rules and physics of Super Mario Bros. (1985), in an own world: own characters, names, art, level maps, texts, music and sounds |
| Length | 32 levels: 8 worlds of 4, the last of each is a castle with a boss |
| Tile size | 6x3 characters, which is 6x6 dots |
| Mode | One player, one mode with the classic rules, and a second quest after the win |
| Quality | State of the art for a terminal game, a showpiece of the engine |
| Keys | Kitty keyboard protocol for held keys |
| Sound | All music and effects are made for this game |

Defaults that the user hasn't confirmed. Implement them as written:

| Topic | Default | Why |
| --- | --- | --- |
| Theme | Bell founders, the Hush, bell ropes at the end of levels | It gives the ending of a level and each castle a sound and a light effect of their own |
| Smallest terminal | 96x41 | 16x13 tiles, the view of 1985, and 2 rows for the status line |
| Help for the jump | A jump pressed up to 6 ticks early or 4 ticks late still counts | The screen has 30 frames per second, and the terminal adds its own delay. The game of 1985 had neither. |
| Engine | Bug fixes, and one change of the terminal writer, see [Scrolling](#scrolling) | Without it, a run sends about twice as many bytes as needed |
| Git | Local branch `gobrothers`, one commit per milestone, no push | As for the other large games |
| Run | All milestones without a stop. The user plays the game at the end. | As for the other large games |
| Dependencies | No new ones | |

All numbers are starting values, except for those in [Running and jumping](#running-and-jumping). Keep them in `tuning.go`. Change one if play or the bot shows that it is wrong, and list the change in the final report.

## What is ours and what isn't

Rules and physics are facts, and this spec has all that are needed. The characters, pictures, level maps, texts and melodies of the original belong to Nintendo, and this repository is public. So:

- Don't look up, open or copy maps, sprites, disassemblies, MIDI files, sheet music or clones of the original. The first version of this spec had links to a recorded play-through and a clone. They are gone on purpose.
- Write new melodies. Don't cover, quote or imitate one from the original. The same goes for the recognizable effects, such as those for a coin, a jump or a lost life. If something reminds you of one, change it.
- Design new levels from the table in this file. Its order of places, ideas and enemies is our own. Don't rebuild a level of the original from memory, not even a part that is well known.
- The heroes aren't plumbers and have no mustaches, caps with letters, or overalls in red or green with blue. No turtles, no mushrooms with faces, no plants with teeth in pipes, no question mark blocks, no flagpole, no princess, no dragon-turtle.
- "Inspired by Super Mario Bros. (1985)" may appear once on the title screen and once in the docs. Use no other names from it, also not in code or comments.

Background, if needed: <https://en.wikipedia.org/wiki/Super_Mario_Bros.>

## Read first

| File | For |
| --- | --- |
| `CLAUDE.md`, `AGENTS.md` | Repository rules, and how to use the engine. Read both completely. |
| `examples/heldkeys` and its test | Held keys, the fallback, and how to test both |
| `games/bombergo/art.go` | Art with 2 colored dots per character and tiles of 6x3 |
| `games/bombergo/arena_view.go` | More than one tick per frame |
| `games/bombergo/snap_test.go`, `look_snap_test.go` | Frames for a visual check |
| `games/bombergo/internal/gensounds` | Music as notes in Go files, with the voices of 1985 |
| `games/bombergo/boss.go`, `save.go`, `dialog.go` | Bosses, save file, pause |
| `games/deepgo/bot.go`, `wins_test.go` | A bot on copies of the world, and recorded wins |
| `games/deepgo/play_scene.go` | Card, play, death, win and next level |
| `games/bird/world.go` | Sky and parallax |
| `games/godash/light.go`, `prefabs/particles/effects.go` | Light map, waves, particles |
| `terminal.go` and its test | Before the change of the writer |

Games can't import each other. Copy small helpers and adapt them.

## Scope

In the first version: 32 levels, bonus rooms, warps, 8 bosses, the second quest, title with a demo, world map card, play, pause, game over and ending screens, music, sounds, save file.

Not in the first version: two players, gamepads, a level editor, online scores, packaging scripts, pictures for `README.md`.

## Rules

### Units, tiles and time

- A tile is 16x16 units. All positions and speeds are integers in 1/4096 unit, called subs. There are no floats in the world, so recorded wins are the same on each machine.
- On the screen a tile is 6x3 characters, or 6x6 dots.
- A level is 13 rows high and 120 to 230 tiles long. Row 0 is at the top. The ground is normally in rows 11 and 12.
- The world runs at 60 ticks per second, 2 per frame. At most 2 ticks run per frame, so the game slows down after a slow frame and never jumps.
- The timer has units of 24 ticks. A level starts with 300 or 400.

Order in a tick: player, lifts, enemies, sparks and other things in the air, hits, pick-ups, timer, scrolling. A player on a lift moves with it in the same tick.

### Scrolling and who is awake

- The logical view is always 16 tiles wide, also in a larger terminal, so that the game is the same everywhere. `scroll` is its left edge.
- It moves only to the right, never back. It follows the player when they are more than 7 tiles from the left edge. The player can't go left of `scroll`.
- An enemy is asleep until it is less than 18 tiles to the right of `scroll`. It is removed when it is more than 4 tiles to the left of it, or below the level. Kicked shells are removed when they are more than 20 tiles to the right of `scroll`.
- Castles with a loop and bonus rooms have their own rules, see below.

### Running and jumping

Values in subs per tick, or subs per tick and tick. Don't change these: levels, bot and feel depend on them.

| On the ground | Value |
| --- | --- |
| Highest speed, walking and running | 6400, 10496 |
| Speeding up, walking and running | 152, 228 |
| Slowing down without a key | 208 |
| Slowing down against the direction (skid) | 416. Below 2304 the player turns at once. |
| The highest speed stays at that of a run after the run key is released | 10 ticks |

The speed at the start of a jump chooses its values for the whole jump:

| Speed at the start | Jump | Gravity while the key is held and the player rises | Other gravity |
| --- | --- | --- | --- |
| below 4096 | 16384 | 512 | 1792 |
| 4096 to 9471 | 16384 | 480 | 1536 |
| from 9472 | 20480 | 640 | 2304 |

- When the speed of a fall goes above 18432, it becomes 16384.
- In the air, the player speeds up with 152 below 6400 and with 228 above. They can't go faster than walking speed if the jump started at that speed or below. Without a key, the speed in the air stays. They look in the direction of the start of the jump.
- A test has to get these results, calculated from the table with speed before gravity in each tick:

| | Held jump | 1 tick | Length of a held jump to the same height |
| --- | --- | --- | --- |
| Standing | 4.12 tiles high, 53 ticks | 1.45 tiles high | |
| Walking at 6400 | 4.39 tiles high, 58 ticks | 1.63 tiles high | 5.7 tiles |
| Running at 10496 | 5.16 tiles high, 57 ticks | 1.77 tiles high | 9.1 tiles |

- From standing to full running speed: 61 ticks and 4.6 tiles. From there to a stop: 4.0 tiles without a key, 1.9 tiles in a skid.
- **Jump early or late:** a jump pressed in the last 6 ticks before landing starts at the landing. A player who walks off an edge can still jump for 4 ticks.
- A jump starts once for each press of the key.

### The player

| | Box in units | Notes |
| --- | --- | --- |
| Small | 10x12 | Any hit is a lost life |
| Big | 10x26 | Breaks bricks from below. A hit makes the player small. |
| With tinder | 10x26 | Big, and throws sparks. A hit makes the player small. |
| Big and ducking | 10x12 | Down on the ground. The player slides on with the normal slowing down, and can jump while ducking. |

- After a hit, nothing but pits, molten bronze and the timer can hurt the player for 120 ticks.
- A player who stops ducking below a low ceiling is pushed 1 unit per tick in the direction they look, until they can stand.
- **Head against a block:** if at most 4 units of the player are below it and the tile next to it is free, the player is moved aside and goes on rising. Otherwise the block is hit. If there are two, the one nearer to the center counts.
- A wall stops the player. They lose their speed.

### Blocks

| Block | Hit from below by a small player | By a big one |
| --- | --- | --- |
| Brick | Bumps | Breaks, 50 points |
| Drum (the bonus block, a drum with a round skin) | Gives what is in it, then it is a plain block | the same |
| Brick with something in it | the same as a drum | the same |
| Hidden block | Can be hit only from below. Gives what is in it. | the same |
| Stone, plain block | A dull sound | the same |

- A bumped block moves up by 8 units and back in 16 ticks. An enemy on it is flipped and dies. A power-up on it jumps. A chime over it is collected.
- A brick with many chimes gives one for each hit for 240 ticks after the first, and then one last one.
- A drum with a power-up gives a loaf to a small player and a tinder jar to a big one.

### Things to collect

| Thing | Effect |
| --- | --- |
| Chime (small bell, the coin of this game) | 200 points. 100 of them give a life. |
| Loaf | The small player becomes big. Comes out of the block, goes to the right at 4096, falls, turns at walls. |
| Tinder jar | Sparks. Stays on the block. |
| Comet | Nothing but pits, molten bronze and the timer can hurt the player for 720 ticks, and enemies die on contact. Hops. |
| Heart bell | One life. Moves like a loaf. |

A loaf, a tinder jar and a comet are 1000 points, also if they have no other effect.

**Sparks** (run key with tinder): at most 2 at the same time. 16384 to the side, they bounce on the ground to a height of 12 units, and end at a wall or an enemy.

### Enemies

All walk at 2048 unless there is another value. They start to the left, turn at walls and at each other, and fall off edges unless the table says so.

| Enemy | What it looks like | Rule | Points |
| --- | --- | --- | --- |
| Clod | A lump of earth in boots that are too large | A stomp squashes it | 100 |
| Roly, slate | A woodlouse with a striped shell | A stomp curls it up. A touch kicks the shell at 12288, and it kills enemies and hits blocks at its sides. A stomp stops it. It uncurls after 480 ticks. Falls off edges. | 100 |
| Roly, amber | The same in amber | As above, but turns at edges | 100 |
| Skip | A Roly with long back legs | Slate ones hop forward, amber ones go up and down in the air over 4 tiles. A stomp makes it a Roly. | 400 |
| Anvil beetle | Square, iron, glowing seam | As a slate Roly, and sparks do nothing | 100 |
| Flue eel | Rises out of a flue, with a lamp on its forehead | Up for 60 ticks, down for 60. Stays down while the player is on the flue or within 24 units of its center. Can't be stomped. | 200 |
| Tinker | Thin, with goggles and a belt of tools | Often in pairs. Walks over 2 tiles, hops between platforms, and throws spanners in an arc, 1 to 3 in a row. Walks toward the player after 30 seconds. | 1000 |
| Magpie | Flies at the top with a basket | Follows the player and drops a burr every 150 ticks, at most 3. If killed, another one comes after 10 seconds. Leaves 20 tiles before the end of the level. | 800 |
| Burr | A rolling ball of thorns with two eyes | Can't be stomped, sparks kill it | 200 |
| Mortar and kettle | A squat cannon, and a whistling kettle that flies straight | Shoots at 6144 every 120 to 240 ticks, never while the player is within 2 tiles. A kettle can be stomped. | 200 |
| Lamp jelly | A glowing bell with arms, in water | Sinks, then pushes itself diagonally toward the player. Can't be stomped. | 200 |
| Dart | A thin fish | Straight ahead, slate at 2048, amber at 3072, moves up and down by 8 units | 200 |
| Ember | A drop of molten bronze with a face | Jumps out of the bronze every 120 ticks, 5 to 9 tiles high. Nothing kills it. | |
| Sparkwheel | 6 sparks on a turning chain, 12 for long ones | A turn takes 180 ticks, or 120 for fast ones. Nothing stops it. | |

- **Stomp:** the player falls and their feet are above the middle of the enemy. They bounce up with 16384, with the gravity values of the last jump, and the held key makes the bounce higher.
- A comet, a spark, a shell or a bumped block flips an enemy. It falls out of the picture and hurts nobody.
- **Series:** stomps without touching the ground, and hits by one shell, give 100, 200, 400, 500, 800, 1000, 2000, 4000, 5000, 8000, and then a life each. Shells start at 500.

### Flues, ropes and time

- Flues are 2 tiles wide, of brick, with a rim. Some can be entered: Down on top, or Right at the side of a lying one. It takes 48 ticks. An entrance that can be used has faint smoke, so that secrets are fair.
- A **bonus room** is one view wide, doesn't scroll, and has a flue as its exit. The timer goes on.
- **Warp rooms** are secret. There are two, each with one exit: in the clouds of 2-1 to world 4, and below 5-2 to world 7. World 8 has no warp.
- **Vines** grow out of a brick up to a room in the clouds, with moving lifts and many chimes. Falling out of it leads back to the level.
- **Springs** throw the player up by 4 tiles, or by 9 if jump is pressed in the 8 ticks around the lowest point.
- **Lifts** go up and down, left and right, always up or always down, fall when someone stands on them, or hang in pairs on a rope: the one with more on it goes down and the other one up, and if it reaches the top, the rope breaks for 1000 points.
- **Bell rope:** the end of each level that isn't a castle. A staircase leads to a belfry with a long rope. The player jumps at the rope, slides down, and the bell rings. The height of the grip, in parts of 128 units: below 18 is 100, below 58 is 400, below 82 is 800, below 110 is 2000, and the rest is 5000.
- Then each unit of time gives 50 points. If its last digit is 1, 3 or 6 when the rope is taken, the bell rings as many times more, for 500 points each.
- At 100 units a warning is played and the music gets faster. At 0 the player loses a life.

### Water

- The same player, but in the air of a water level they swim: a press of jump sets the speed up to 6144, gravity is 208 while the key is held and 160 otherwise, and the highest speeds are 4352 to the side and 8192 down. On the ground it is 4352, too.
- They can't leave the surface at row 1, can't stomp, and sparks fly straight.
- Currents pull down above some pits with 64 per tick.

### Castles and bosses

- Stone, molten bronze, Sparkwheels, Embers, lifts. No halfway point.
- **Loops** in 3-4, 6-4 and 8-4: the corridor has 2 or 3 ways one above the other, and with the wrong one the same part comes again. The world sets player, scroll and enemies back by the length of the part. The right way has a soft bell as the player enters it, and a wrong one a muted one. So it can be found by listening, and also by looking: lamps along the right way swing, and in 8-4 the color of a door is that of its note.
- The boss stands on a bridge over molten bronze. Behind it hangs the lever. **Pull it** and the bridge opens tile by tile, 4 ticks each, and the boss falls. Or hit the boss with 5 sparks, for 5000 points. A touch hurts the player.
- All bosses are **Wardens**: a huge mole with a stolen bell as a helmet, 32x32 units. It walks over 4 tiles, hops every 90 to 180 ticks, and breathes rings of silence, 24x8 units, that fly straight at 5120 at one of three heights. From 12 tiles before the bridge on, rings come from outside of the view at the height of the player.

| World | Warden | What is new |
| --- | --- | --- |
| 1 | Dimmer | Rings only, every 180 ticks |
| 2 | Brine | Hops higher, so that the player can run below it |
| 3 | Gloam | The lamps go out for 60 ticks after each ring. Eyes and rings still glow. |
| 4 | Thresher | The bridge has two gaps of 1 tile |
| 5 | Rime | The bridge is ice: speeding up and slowing down are halved |
| 6 | Slagg | Throws spanners in arcs, without rings |
| 7 | Gale | Spanners and rings in turn |
| 8 | The Hush, a shadow with all eight faces | Spanners and rings together. 5 sparks reveal it as an empty bell, and then only the lever helps. |

After a boss, the freed bell swings up and rings. Each one adds a voice to the victory jingle: the first has one voice, and the eighth all eight.

### Lives, points and order of a game

- 3 lives. Everybody starts small. After a lost life, the level starts again, or at its halfway point if the player was there. World 8 and castles have no halfway point.
- A lost life: the world stands still for 30 ticks, and then the player falls out of the picture. A fall into a pit has no stop.
- After the last life the game is over. Continue starts at the first level of the same world with 3 lives and 0 points.
- Size, tinder, points, chimes and lives are kept between levels.
- At most 99 lives, and 9,999,990 points.

**Second quest**, after the first win, or from the title: the other brother plays. Clods are replaced by Anvil beetles, enemies walk 25% faster, lifts are a third shorter, and there are more Embers and Sparkwheels at places that the level files mark. The rules for the player are the same.

## Levels

Each level has one idea. It is shown in a safe place first, then with danger, and then together with something known. That is the work of this table. The maps are made during the run.

Kinds: S is the surface, U is below the ground, T is treetops, roofs and other platforms over nothing, W is water, C is a castle.

| Level | Name | Kind | Tiles | Time | Enemies | Idea | Secrets |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 1-1 | Morning Bell | S | 190 | 400 | Clod, slate Roly | Run, jump, stomp, the first drum, one shell with a row of Clods | Bonus room, hidden life |
| 1-2 | Haystacks | T | 160 | 300 | Roly, Skip | First lifts, jumps between round stacks | Many chimes |
| 1-3 | Cellar Door | U | 180 | 400 | Clod, Roly, eel | Breaking bricks from below to choose between a low and a high way | Bonus room |
| 1-4 | Dimmer's Keep | C | 150 | 300 | Sparkwheel | Waiting for the right moment | |
| 2-1 | Tidewall | S | 200 | 400 | Clod, Roly, Skip, eel | Flues of different height as a rhythm | Vine to the clouds, with the first warp |
| 2-2 | Herring Row | S | 200 | 300 | Roly, Clod, many | Long rows of enemies for one shell or a comet | Comet |
| 2-3 | Sunken Chapel | W | 170 | 400 | Jelly, dart | Swimming, currents above pits | |
| 2-4 | Brine's Keep | C | 150 | 300 | Sparkwheel, Ember | Embers between lifts | |
| 3-1 | Rooftops | T | 170 | 300 | Roly, Skip | Lifts in pairs, small platforms, awnings as springs | |
| 3-2 | Lantern Street | S | 200 | 400 | Clod, Roly, kettle, mortar | A street with an upper floor. Mortars shoot along one of the two. | Life on the upper floor |
| 3-3 | Thieves' Cellar | U | 190 | 400 | Tinker, Roly | The first pair of Tinkers, in rooms with two floors | Bonus room |
| 3-4 | Gloam's Keep | C | 180 | 400 | Sparkwheel, Ember | First loop, with 2 ways | |
| 4-1 | Root Cellar | U | 200 | 400 | Roly, beetle, eel | Anvil beetles, lifts over pits | Bonus room |
| 4-2 | Canopy | T | 170 | 300 | Skip, Tinker | Lifts at three heights, a Tinker on a branch | |
| 4-3 | Magpie Orchard | S | 220 | 400 | Magpie, burr, eel | The Magpie | Bonus room |
| 4-4 | Thresher's Keep | C | 160 | 300 | Sparkwheel, eel | Two Sparkwheels turning against each other | |
| 5-1 | Under the Ice | W | 180 | 400 | Jelly, dart | Blocks of ice that close the way and have to be swum around, a low surface | |
| 5-2 | White Morning | S | 210 | 300 | Roly, Skip, Clod | Icy ground, rows of Skips that run toward the player | Bonus room, with the second warp |
| 5-3 | Kettle Pass | T | 180 | 400 | Kettle, mortar, beetle | Kettles as steps over nothing | |
| 5-4 | Rime's Keep | C | 150 | 300 | Long Sparkwheel, Ember | Long Sparkwheels | |
| 6-1 | Flue Maze | S | 220 | 400 | Eel, beetle, Roly | Flues everywhere, a row of rooms below | 3 bonus rooms |
| 6-2 | Counterweight | U | 180 | 300 | Beetle, kettle | A mine shaft of lifts in pairs, where the weight of enemies counts too | Many chimes |
| 6-3 | Night Shift | T | 190 | 300 | Tinker, Roly | Springs and falling lifts between cranes, hardly any ground | |
| 6-4 | Slagg's Keep | C | 190 | 400 | Sparkwheel, Ember | Loop with 3 ways, low ceilings, ducking while sliding | |
| 7-1 | Storm Bridge | T | 220 | 300 | Dart out of the water, Skip | A bridge at full speed with gaps, and fish jumping over it | Many chimes for who never stops |
| 7-2 | Gun Coast | S | 200 | 400 | Mortar, Tinker, Skip | Mortars in pairs at two heights | Bonus room |
| 7-3 | The Wreck | W | 190 | 400 | Jelly, dart | Narrow ways, currents, many jellies | |
| 7-4 | Gale's Keep | C | 170 | 300 | Ember, long Sparkwheel | Lifts that always go up, with Embers from below | |
| 8-1 | Broken Stairs | T | 210 | 400 | Mortar, Skip | Stairs with holes, all in motion | Bonus room |
| 8-2 | The Quiet Road | S | 230 | 300 | Clod, Roly, beetle | A long run against the time, gaps with a landing of 1 tile | Life |
| 8-3 | Last Watch | U | 220 | 400 | Tinker, Magpie, beetle | The Magpie below a ceiling, Tinkers on open ground | |
| 8-4 | The Hush | C | 230 | 400 | All of the castles, a part below water | Loop of 4 rooms with 3 doors. Each door has a note, and the right one has the note that was heard at the entrance of the room. | |

World places and colors are in [Colors](#colors). The ice in world 5 halves speeding up and slowing down, only on tiles that look like ice.

### Rules for maps

1. A gap is at most 4 tiles if it can be taken from walking speed, and at most 7 with a run. A run needs 5 free tiles before it. Blocks to hit are 4 rows above where the player stands.
2. The first 10 tiles are safe. The first enemy or gap of a new kind is alone, and a mistake there costs time and no life.
3. No leap of faith: the landing of each jump is in the logical view when the player jumps. No enemy can hit the player in the first 30 ticks in which it is in view.
4. No dead ends: from each place that the player can reach, the end can be reached, or the player loses a life there at once. Scrolling can't trap the player.
5. 1 to 3 power-ups in each level, one in the first 40 tiles and one after the halfway point. 20 to 60 chimes. Chimes show the way of a good jump.
6. Each level has a way for running: a good player hardly ever has to stop, except in castles.
7. No group of 24 columns appears in two levels, except for the staircases at the end. Levels with a similar idea get new shapes.
8. The halfway point is at 45 to 60% of the length, on safe ground. Castles and world 8 have none.

### Level files

`levels/1-1.txt` to `levels/8-4.txt`, embedded. A header, then the map, then more rooms:

```text
name: Morning Bell
kind: surface
time: 400
next: 1-2
flue: 57 room cave 2      # Column of the flue, room, column of the arrival.
lift: 84 7 3 vertical 5   # Column, row, width, kind, distance in tiles.

map:
(13 rows of the same length)

room: cave underground
exit: 13 main 163
(13 rows of 16 columns)
```

| Char | Tile | Char | Thing |
| --- | --- | --- | --- |
| space | Air | `@` | Start |
| `#` | Ground | `:` | Halfway point |
| `X` | Stone | `o` | Chime |
| `B` | Brick | `c` | Clod |
| `=` | Platform or bridge, solid | `r` `f` | Roly, amber and slate |
| `I` | Ice | `R` `F` | Skip, amber and slate |
| `?` | Drum with a chime | `a` | Anvil beetle |
| `P` | Drum with a power-up | `e` | Flue eel, above the left half of a flue |
| `p` | Brick with a power-up | `t` | Tinker |
| `m` | Brick with many chimes | `M` | Magpie starts here |
| `s` | Brick with a comet | `u` | Top of a mortar |
| `l` | Brick with a life | `j` | Lamp jelly |
| `v` | Brick with a vine | `d` `D` | Dart, slate and amber |
| `h` | Hidden block with a life | `k` | Ember |
| `i` | Hidden block with a chime | `w` `W` | Sparkwheel, short and long, at its center |
| `[` `]` | Rim of a flue | `y` | Spring |
| `(` `)` | Body of a flue | `\|` | Bell rope |
| `^` | Molten bronze | `!` | Lever |
| `*` | Only in the second quest: Ember in a castle, beetle elsewhere | `G` | Warden |

The parser returns an error with file, line and column for: an unknown key, character or room, rows of different lengths, more or fewer than 13 rows, no start or no end, half a flue, a lift outside of the map, a flue without an exit, and a length, time or name that is missing.

## Save file

JSON at the path from `Engine.HomeFile("gobrothers.json")`, with a version: high score, highest world in each quest, whether the game was won, sound on or off. Write it into a temporary file first and rename it. A missing file is a new start. A broken one is renamed to `.bad`, with a warning in the log. All tests use `t.TempDir()`. A game that was started with `-level` is never saved.

Flags: `-level 3-2`, `-quest 2`, `-save FILE`.

## Controls

| Key | Action |
| --- | --- |
| Left and Right, or A and D | Move |
| Z, K or Space | Jump, swim |
| X or J | Run while it is held, throw a spark when it is pressed |
| Down, or S | Duck, enter a flue |
| Up, or W | Climb a vine |
| P | Pause |
| Esc | Back to the title. There, Enter continues. |
| Ctrl-A | Sound on and off |
| Q, Ctrl-C | Quit |

**With key releases** (`GameInfo.KeyReleases = true` and `ctx.HasKeyReleases()`): `LastKeyDown` for Left and Right, and `IsKeyDown` for jump, run, duck and climb. The world gets the state of the keys in each tick, and finds new presses itself. A key that is pressed and released between two frames is down for one frame, so a short tap is 2 ticks.

**Fallback**, for Terminal.app, `tmux` and others. It can't be as good, but each level has to be possible:

- A direction starts a walk that goes on. The other direction turns, and Down stops. Down while standing ducks or enters a flue, and the next key ends it.
- X switches between walking and running, and with tinder it also throws a spark. The status line shows the state.
- Space, Z or K is a held jump, and C is a short one of 6 ticks. Up goes up on a vine.
- Ignore repeats: those that come less than 120 ms after the last one, and the first one up to 600 ms after the press.
- The title screen shows the keys of the mode that is active, and in the fallback one line that names terminals with held keys: kitty, Ghostty, WezTerm, iTerm2.

`HasKeyReleases` is false until the first repeat or release. So the change to held keys can happen during play. Then the latched walk, run and jump end, unless their keys are down.

The key code gets the time as an argument and has no engine import except for the key names. Keys that are held from the last screen do nothing for half a second, except for directions and run, so that a player can run into a level.

## Look

### View

- The scene has the size of the terminal (`gp.Dim{}`), and the game has its own camera. Don't use `gp.Camera`: a scene with the size of a level would be up to 1380 columns wide and is cleared on each frame, and parallax needs the exact position anyway.
- The status line has the 2 rows at the top, and the level is below it. At 96x41 everything fits exactly.
- **Larger terminals** show more: up to 32 tiles, at most 4 of them to the left of the logical view, and the rest to the right. What is left of it is drawn at 60% brightness, because the player can't go there. Enemies that are asleep are drawn asleep, with closed eyes. Above 192 columns, the level is centered between dark curtains. More rows show more sky above and more earth below.
- The camera is in whole characters, calculated from the position in subs: round down, for the level and for everything in it, from the same camera position. So nothing shakes against the ground while the player runs at a constant speed. A test checks it.
- Draw the level, actors and effects in one `CanvasSprite`, then the shaders in one `NewOffScreenSprite`.

### Scrolling

At full speed the level moves by 1.9 columns per frame, and each character that changes is sent to the terminal. These are measurements with the writer of the engine on a test level that scrolls by 2 columns per frame:

| Picture | 96x41 | 144x50 | 200x60 |
| --- | --- | --- | --- |
| Plain sky, or a slow gradient with hills, and textured tiles | 35 KB per frame | 51 KB | 71 KB |
| Texture or light in each character | 132 KB | 239 KB | 393 KB |

So the drawing has to be made for it:

- The sky is in bands that are the same in each column, so it costs nothing when it scrolls. Far hills move at a quarter of the speed and near ones at half of it, in flat colors with ragged edges. Nothing in the background has a texture in each character.
- Tiles have large areas of one color. The pattern of ground and bricks is on their edges and in few dots.
- Light from things that move is added in at most 8 steps, and only within its radius. There is no light map over the whole picture on the surface. Below the ground and in castles there is one, with 16 steps.
- The limit is 60 KB per frame at 96x41 and 120 KB at 200x60 in a run at full speed, as the median of 120 frames in each world. A test measures it.

**The change of the engine**, as its own commit with tests in `terminal_test.go`. `terminal.render` writes a cursor position and both colors for each character.

1. Leave out the cursor position if the last written character was directly to the left, and the colors if they are the same as the last ones. On the test level this cuts the bytes by half (35 to 18 KB) and by 20% with a texture everywhere. Take care of characters that are 2 columns wide: after one of them, always write the position.
2. Put `\x1b[?2026h` before and `\x1b[?2026l` after each frame (synchronized output), so that the terminal shows complete frames. Terminals without it ignore both. Close has to leave it turned off.

Nothing in the public API changes. All examples and games have to look the same, and the fake device in the tests has to understand the shorter output. Write it into `MIGRATION.md` as a difference from Scala. If one of the two can't be done without a risk for other games, leave it out and report it.

### Art

Everything is drawn with 2 dots per character (`▀` and `▄`), with ASCII characters on top for eyes, edges and sparks. A small player and most enemies are 6x6 dots, a big player 6x12, the Wardens 12x12. Pictures can stick out of the box of the actor by 1 dot. Each one has to be recognized by its shape alone, in one color.

| Thing | Shape | Movement |
| --- | --- | --- |
| Pip, the younger brother | Large leather apron, wild hair, a long scarf | 3 pictures for a run, and one each for standing, jump, skid, duck, swim (2), climb (2), throw, rope and lost life. The scarf has 5 points that follow him, so it shows speed and direction. |
| Tam, the older brother, in the second quest | Taller hair, rolled up sleeves, a flat hat without a sign | The same pictures with another head and other colors |
| Drum | A round skin with a light rim | It vibrates when hit. A full one glows slowly. |
| Chime | A small bell | 4 pictures, it swings |
| Brick, ground, stone | For each world one set | Ground has grass, sand, snow or soot on top |

Each enemy has at least 2 pictures. Eyes look in the direction of the walk. A squashed Clod is flat for 30 ticks, and only its boots stay.

### Colors

| World | Place | Sky, top and horizon | Hills, far and near | Ground | Accent |
| --- | --- | --- | --- | --- | --- |
| 1 | Clover Downs, morning | `#3E7CB8` `#A9D6E5` | `#7FB6A8` `#4F9A72` | `#7A4E2D` | `#FFD166` |
| 2 | Saltmarsh, late afternoon | `#2B5C74` `#F2C48D` | `#6F8F8C` `#3F6F6B` | `#8A7350` | `#FF9F6B` |
| 3 | The Night Market | `#0E1030` `#3B2A5A` | `#2A2550` `#1D1A3C` | `#4A3A58` | `#FFB347` |
| 4 | High Orchard, noon | `#4A90A4` `#D8EBC2` | `#8DBF7A` `#4E8C4A` | `#6B4A2B` | `#F25F5C` |
| 5 | Frostwork, pale sun | `#6E8FAF` `#E6EEF5` | `#B4C8DA` `#8AA6C1` | `#5E6E86` | `#7BDFF2` |
| 6 | Copper Yards, night shift | `#1A1214` `#6B3420` | `#3D241F` `#2A1817` | `#5A3A2C` | `#FF7B3A` |
| 7 | Storm Coast | `#1B262F` `#4C6470` | `#33454F` `#22313A` | `#4B4F4A` | `#C9F26B` |
| 8 | The Silent City | `#17171A` `#4A4A50` | `#303036` `#222227` | `#3E3E44` | `#E8E8EC` |

- Below the ground: near black with the accent of the world on edges and lamps. Water: the colors of the world, darker and bluer to the bottom, with caustics in at most 2% of the characters. Castles: dark stone, molten bronze `#FF8A1F` with a core of `#FFE08A`.
- Pip: scarf `#E4572E`, apron `#F3E3C3`, hair `#5B3A29`. Tam: scarf `#2EC4B6`, apron `#D9C7A7`, hair `#B5651D`. With tinder, the apron glows in `#FFB000`.
- Player, enemies, chimes, and everything that hurts have a contrast of at least 3 to the sky and hills of each world (WCAG formula), and a test checks it. Where it isn't enough, they get a dark edge.
- **World 8 has no colors**, except around the player: within 10 tiles, all colors come back, weaker toward the edge. After the Hush has fallen, the color runs over the whole city.

### Effects that make this game its own

1. **The ring of the bell.** At the end of a level, a wave of light goes out from the belfry through the whole view. It bends the picture by 1 character, and behind it everything has brighter colors. The grip on the rope decides how bright it is.
2. **Sound that can be seen.** Drums, chimes, bumped blocks and the rings of the Wardens make thin arcs in the air for 8 frames. Rings of silence take the color out of what they pass.
3. **Speed.** At full running speed: the scarf is straight, the dust of the feet stays behind, and two short lines follow the player. In a skid, dust flies to the front.
4. **Living ground.** Grass, snow and soot bend under the feet and come back up in 12 frames.
5. **Bricks break** into 4 large pieces and up to 12 crumbs, which bounce on the ground.
6. **Lights below the ground:** sparks, the comet, the lamps of eels and the molten bronze light bricks around them. A thrown spark shows the way.
7. **The comet** leaves a tail in the colors of all eight worlds, and the player glows through them, in time with the music.
8. **Weather:** pollen, mist, lanterns in the wind, falling leaves, snow, soot, rain with lightning, and in world 8 ash that stands still in the air. At most 2% of the characters.

| Event | How it looks |
| --- | --- |
| Start of a level | A card with the world, a small map of its 4 levels, lives and name, 90 ticks. Then a circle opens around the player. |
| Loaf | The world stands still for 40 ticks while the player grows in 3 steps |
| Hit | The world stands still for 30 ticks, the player shrinks and blinks |
| Flue | The player sinks in, a puff of soot, the circle closes and opens |
| Time below 100 | The timer in the status line beats |
| Castle won | The bridge falls tile by tile, the Warden with it, the bronze splashes, the bell rises and the color of the world comes back |
| Life lost | The colors fade to those of world 8, except for the player |

Shaking is at most 1 character for 6 frames, and never while the player runs. No flash fills the screen for more than 2 frames, and there are at most 3 in a second. Effects have their own random numbers and never change the world.

### Screens

- **Logo:** `scenes.NewFadeShimmerLogoScene`, as in the other games.
- **Title:** GOBROTHERS in large letters made of bells, which swing one after the other when it appears. Below, the bot plays a level of world 1, 3 or 5. Enter starts, left and right choose a world that was reached, T is the second quest after the win. Eight bells show which ones are free. High score, keys.
- **Pause:** the picture gets darker, and the scarf still moves in the wind.
- **Game over:** the player sits on a silent bell. Points, level, high score, Continue.
- **Ending:** both brothers hang up the bells in a tower, and with each one a world gets its light and its voice in the music. A short own text in two lines. Then the second quest, or after it, both brothers ring together.

Status line at 96 columns: points, chimes, level, time, lives, form of the player, run in the fallback, "Sound off" if it is off. Leave out labels first.

### Speed

A frame with all effects takes less than 10 ms at 96x41 and less than 20 ms at 200x60. The benchmark is a run at full speed with 12 enemies, 2 sparks, a broken brick, weather and a comet, in each kind of level. With 8-bit colors, the sky has one color for each band, there is no light map, and color effects are left out.

## Sound and music

Everything is made by `internal/gensounds` with the Go standard library and fixed seeds, with the notation and voices of BomberGo: 2 pulse waves, a triangle, noise, and in addition one bell voice (4 sines that don't fit together, with a long tail), which is the sound of this game. All melodies are new, see [What is ours and what isn't](#what-is-ours-and-what-isnt).

The main theme starts with a motif of 8 notes, one for each bell. Each track uses a part of it.

| Track | Tempo and key | Character | Length |
| --- | --- | --- | --- |
| `title` | 100, F major | The motif on bells, then the band | 24 bars, loop |
| `surface` | 168, G Mixolydian | A quick folk dance with a bass that hops on the off-beats. No syncopated Latin rhythm. | 48 bars, loop |
| `night` | 152, E Dorian | The dance in the dark, for the worlds 3, 6 and 7 | 48 bars, loop |
| `silent` | 120, B minor | World 8: single notes of `surface` with long rests | 32 bars, loop |
| `under` | 112, C minor | Bass riff in 7/8, drops of water | 24 bars, loop |
| `water` | 96 in 6/8, D major | A slow rowing song, no waltz in 3/4 | 32 bars, loop |
| `castle` | 144, F# Phrygian | Low bells against each other | 24 bars, loop |
| `boss` | 168, F# Phrygian | `castle` with drums and the motif backwards | 16 bars, loop |
| `comet` | 184, A major | Fast runs on all voices | 8 bars, loop |
| `ending` | 100, F major | All eight bells, one after the other, then the full theme | 48 bars, once |
| `card`, `rope`, `lost`, `over`, `hurry`, `bell1` to `bell8` | | From the motif. `bell1` has 1 voice, `bell8` has 8. | 1 to 6 seconds, once |

- **Below 100 units of time:** `hurry`, then the same track with `SetRate(1.25)`. It gets higher too, which fits.
- Effects: jump of a small and a big player, stomp, kick, shell against a wall, bump, brick breaks, drum, chime (rises within 2 seconds of the last one), power-up appears, loaf, tinder, life, hit, spark, spark ends, flue, vine, spring, skid, swim, lift rope breaks, kettle starts, spanner, burr lands, Magpie, ring of silence, Warden hit, bridge tile, splash, lever, time into points, right and wrong way in a loop, menu move, menu choose, pause.
- `SetBalance` from the column, -0.6 to 0.6. In one tick each sound plays once at most. The jump is quiet, because it is heard most often.
- Music 22,050 Hz, effects 44,100 Hz, WAV, 16 bits, mono, together less than 24 MB. The tails of the last notes go on at the start of a loop. If it is too large, shorten `surface` and `night` to 32 bars.
- Check by numbers, because nobody listens during the run: length, peak at most -1 dBFS, no jump at the loop point, the same RMS for all music tracks within 2 dB, and the generator makes the same files again.

## Code structure

The world doesn't import the engine.

| File | Content |
| --- | --- |
| `main.go` | Flags, `GameInfo` with `MinDim` 96x41 and `KeyReleases`, scenes |
| `tuning.go` | All numbers of the rules |
| `level.go`, `tiles.go` | Level files, tiles |
| `world.go`, `player.go`, `physics.go`, `blocks.go`, `items.go`, `lifts.go`, `flues.go` | The world and its rules |
| `enemy.go`, `shell.go`, `flyers.go`, `swimmers.go`, `hazards.go`, `warden.go` | Enemies |
| `quest.go` | Lives, points, order of the levels, second quest |
| `bot.go`, `control.go`, `save.go` | Bot, keys, save file |
| `view.go`, `art.go`, `enemy_art.go`, `warden_art.go`, `tile_art.go`, `colors.go`, `level_sprite.go` | Camera and drawing |
| `backdrop.go`, `weather.go`, `light.go`, `waves.go`, `scarf.go`, `effects.go`, `play_effects.go` | Background, light and effects |
| `play_scene.go`, `card_scene.go`, `title_scene.go`, `end_scene.go`, `hud.go`, `dialog.go` | Scenes |
| `audio.go`, `sounds/*.wav`, `internal/gensounds`, `palette/` | Sound, colors of the logo scene |

```go
// action is the state of the keys in a tick. The world finds new presses itself.
type action struct {
	dir                     int // -1, 0 or 1.
	jump, run, duck, climb bool
}

// newWorld returns the start of a level. The same level, seed and actions always have the same result.
func newWorld(lv *level, seed uint64, p playerState, quest int) *world

// tick moves the world forward. The events are valid until the next tick.
func (w *world) tick(in action) []event

// clone returns an independent copy, for the bot. Tiles are shared until one of them changes.
func (w *world) clone() *world
```

If the player loses a life and reaches the end in the same tick, the life is lost.

## Tests

- **Physics:** the tables in this file, in ticks and tiles. Early and late jumps, the corner of a block, skid, sliding while ducking, a run over a gap of 1 tile, ice, lifts in all directions, no tunneling through a tile at the highest speed.
- **Rules:** a small map as a string for each block, each thing to collect, each enemy with stomp, spark, shell, comet and bumped block, series of points up to the life, rope heights, bells by the last digit, springs, flues, vines, warps, currents, loops with the right and the wrong way, lever and 5 sparks for each Warden.
- **Scrolling:** never back, waking up and removal at the exact distances. The same actions give the same result in each size of the terminal.
- **Levels:** each parser error. All 32 load, and name, kind, time, length (within 15%) and kinds of enemies are as in the table of this file, which is in the test as a second copy. The rules for maps 1, 2, 5, 7 and 8 are checked by code. Rules 3 and 4 are checked with the bot, see below.
- **Always true,** after each tick of random play, 50 seeds for each level: nobody is inside of a solid tile, positions are inside of their limits, at most 2 sparks, no panic, the same result for the same seed. 5 seeds in short mode.
- **Keys:** both modes, the change between them, repeats at 33 and 90 ms, both directions held, run and jump together, a tap shorter than a frame, one jump for each press.
- **Drawing:** shapes differ in one color, contrast, no shaking at constant speed, the status line at 96 columns with the longest values, bytes per frame.
- **Save file:** missing, broken, another version, a folder without the right to write.
- **Scenes:** with a fake clock from the logo through the title, a level, a lost life, the halfway point, pause, title and continue, a flue, a castle, game over, the ending and the second quest.
- **Engine:** the new output of the writer gives the same picture as the old one for 1000 random pairs of frames, also with wide characters.
- **Sounds:** the numbers above.

### The bot

`bot.go` uses the same actions as a player. It searches forward on clones of the world (A*): each step holds one action for 6 ticks, out of walking or running to the right, standing and to the left, each with and without jump, and ducking or swimming where it makes sense. The estimate for the rest of the way is the distance divided by the highest speed. States that are nearly the same (position in 4 units, speed in 512 subs, the same enemies alive) are visited once. It plans 120 ticks, plays 30 of them, and goes back if it is stuck. It may see everything except for future random numbers: a clone for the bot gets another seed.

6 ticks for each step are about what a person can do. So a win of the bot also shows that no level needs a key at an exact tick.

- It wins all 32 levels in both quests, small at the start and without warps. The wins are in `testdata/wins` as a seed and the actions, and a fast test plays them again with the real rules. The search runs only with a flag.
- It also wins 1-1, 2-3, 3-1, 4-3 and 5-4 with the actions of the fallback alone.
- For rule 4 of the maps: from 20 random places of a random game in each level, it reaches the end or loses a life within the time. For rule 3: from each jump of the recorded wins, the landing was in the view.
- A second, worse bot decides every 15 ticks, looks 45 ticks ahead and makes a random action in 1 of 20 steps. Count how many lives it loses in each level, in 20 games. Use it to check that the levels get harder, and write the numbers into the final report.
- If the bot can't win a level, improve the bot first, and then change the map. No level may be left without a win.
- The demo on the title plays recorded wins.

## Milestones

Create the branch `gobrothers` from `main` and commit this spec first. If there are changes in the working tree that aren't from you, such as in `games/squallgo`, leave them alone and add files by name. Each milestone ends with `gofmt -l .`, `go vet ./...`, `go test ./...` and one commit. Go on with the next one without asking.

1. **Physics.** Level files, tiles, player, blocks, loaf, Clod, Roly, rope. Done when the tables for running and jumping are met and a recorded win of a first 1-1 passes.
2. **The writer of the engine,** with its tests. Then run each test of the repository, and start two other games in `tmux`.
3. **Playable early.** Keys in both modes, camera, simple drawing in the final tile size, status line, lives. Start it in `tmux`. `tmux` drops key releases, so test held keys with the context from `examples/heldkeys/main_test.go`. Measure the bytes per frame here, before the art is made.
4. **All rules.** The other enemies, things, lifts, flues, vines, water, castles, Wardens, warps, save file, second quest.
5. **Levels.** The bot, then world by world: make the 4 maps, run the checks, record the wins, look at the whole map as text, and improve it. Commit after each world.
6. **Look.** Final art, backgrounds, light, all effects and screens. Render frames at 96x41, 144x45 and 200x60 as text and as PNG files, and look at them: each world and each kind of level, each enemy, both brothers in each form and picture, each Warden, 8-bit colors, and 8 frames in a row of a run. Improve what is hard to read. Run the benchmark.
7. **Sound.** Generator, music, effects.
8. **Review and docs.** Read all code with fresh eyes. Go through all screens in `tmux` at 96x41 and a large size: play a level, lose a life, use a flue, pause, leave and continue, and quit during a boss. Check the list in [What is ours and what isn't](#what-is-ours-and-what-isnt) against art, levels, texts and music. Add the game to `README.md` like DeepGo, without pictures, and to the tables in `AGENTS.md`, with physics, own camera and scrolling as what to read it for.

The context of one session isn't enough for all of this. After each commit, update `games/gobrothers/PROGRESS.md`: what is done, what is next, numbers that were changed, open problems. Read it first when you go on after a break, and delete it in the last milestone.

If something is unclear, choose what makes running and jumping feel better and the picture easier to read, and list the choice in the final report. If a test fails because of code outside of the game, write that down and go on. Stop only for a new dependency or something that can't be undone.

## Done

- All milestones are committed on `gobrothers`, and nothing is pushed.
- Formatting, vet and tests pass, all 32 levels have recorded wins in both quests, and the benchmark and the bytes per frame are within their limits.
- Nothing outside of `games/gobrothers` has changed, except `README.md`, `AGENTS.md`, the writer in `terminal.go` with its tests, `MIGRATION.md` for it, and fixes of engine bugs.

## Final report

Changed numbers and why, lives that the worse bot lost in each level, the benchmark and the bytes per frame before and after the change of the writer, engine bugs that were fixed, choices that this spec doesn't cover, and what needs a person: how the keys feel in a terminal with key releases and in one without, if scrolling is smooth in iTerm2, kitty, Ghostty and WezTerm, how hard the levels are, how the music sounds, if a character, a level or a melody reminds of the original, if the name is fine before the game is published, and the pictures for `README.md`.
