# BomberGo

A single-player terminal game for GhostPlay, and a remake of the 1985 NES game Bomberman. The player blows up bricks and enemies with bombs, finds the exit that is hidden under a brick, and gets through 50 stages in 5 worlds. The game name is `bombergo`, spelled BomberGo. The code goes in `games/bombergo`, and it is started with `go run ./games/bombergo`.

BomberGo is a part of the GhostPlay source and has to show the best that the engine can do in a terminal: camera, particles, light, shaders, game mechanics and sound. Read `CLAUDE.md`, then `games/godash/spec.md` and the code of `games/godash` and `games/yamdigger` before you start. They are the reference for structure, code style and quality. Don't copy their visual effects: BomberGo has its own, see [Light and effects](#light-and-effects).

## Decisions

From the user, on 2026-12-31:

| Topic | Decision |
| --- | --- |
| Name and place | `bombergo`, spelled BomberGo, in `games/bombergo` |
| Quality | State of the art for a terminal game, in looks, mechanics and effects. Own effects, not copies of those in Yam Digger and GoDash. |
| Rules | Those of the NES game, plus extras: 5 boss fights, one hazard per world, kicking and throwing bombs, and a combo system |
| Modes | Classic is exactly the 1985 game with the new looks: 3 lives, 4 power-ups are lost on a death, no extras. Normal has all extras, 5 lives, and keeps all power-ups after a death. |
| Movement keys | A key starts a run that goes on until the way is blocked, another direction or the stop key. A bomb doesn't interrupt it. A turn that is pressed early is taken at the next opening. |
| Tile size | 6x3 characters. The camera scrolls both ways. |
| Look | Five worlds of 10 stages, each with its own colors, tiles, particles and light |
| Music and sounds | A new chiptune score in the style of 1985, written as note data and synthesized by a Go program. No melodies from the original. |
| Progress | A save file with the highest stage, the power-ups and the best score. The title screen has Continue and a choice of the worlds that were reached. |

Proposed while this spec was written. **The user has not confirmed these yet.** Unless the user changes them, implement them as written.

| Topic | Proposal | Why |
| --- | --- | --- |
| Smallest terminal | 96x32 | 16x10 tiles. The original showed 16x13. |
| Names in the game | Own names for enemies and bonus items. The word Bomberman appears only as "Inspired by Bomberman (1985)" on the title screen and in the docs. | The original names and characters belong to Konami |
| Details of the bosses, hazards, kick, throw and combos | As in [Extras of the Normal mode](#extras-of-the-normal-mode) | The user chose the extras, and the numbers are a first draft. They are constants in one file, so that they can be tuned after the first play test. |
| Keys | Space is the bomb and Esc is the menu | In the other games Space is the menu, but here the bomb needs the largest key |
| Run | All milestones without a stop. The user plays the game at the end. | As for GoDash |
| Git | Local branch `bombergo`, one commit per milestone, no push | As for GoDash |
| Engine | Only bug fixes, each with a test and listed in the final report. Work around missing features in `games/bombergo`. | As for GoDash |

## Sources

- **The rules:** the disassembled NES game, <https://github.com/picosonic/bomberman-nes> (commit `7fbe678`, file `bman.asm`, and `bonuses.asm` for the secret bonuses). The tables in this spec are generated from it and are the same in <https://github.com/emu-russia/bomberman-nes>. If something is unclear, this code is right, and not a wiki.
- Background: <https://en.wikipedia.org/wiki/Bomberman_(1985_video_game)>, a [recorded play-through](https://www.youtube.com/watch?v=CZ9Pu9Usk5o), and a [JavaScript clone](https://github.com/danielcspaiva/Bomberman-Clone) with simpler rules. The clone has no chain reactions and no original stages, so it isn't a reference for the rules.

Neither disassembly has a license, and the game belongs to Konami. Use only the facts in this spec. Don't copy or translate code, graphics, texts or note data. Don't open the tune data in `bman.asm` or `sound.asm`, and don't use the sprites from [Spriters Resource](https://www.spriters-resource.com/snes/sbomber5) or the music from [KHInsider](https://downloads.khinsider.com/bomberman). They were in the first version of this spec, and the decision for own art and a new score replaces them.

Some guides on the web differ from the code. The code is right about these: any bomb that explodes by its fuse or by another bomb counts for the bonus of the Famicom item, and an enemy that can pass bricks still can't pass the brick with the exit or the power-up.

## Scope

In the first version: both modes, 50 stages, 9 bonus stages, 5 bosses, title, play, pause, game over and ending screens, music and sounds, the save file, and packaging.

Not in the first version: multiplayer or battle mode, stage editor, gamepads, replays in the game, a demo mode, passwords, online scores.

## Rules of the 1985 game

These rules are for both modes. [Extras of the Normal mode](#extras-of-the-normal-mode) are only added to them.

### Grid, positions and ticks

- An arena is 31 columns by 13 rows of tiles. Row 0 and column 0 are at the top left. The border is solid, and so is each tile with an even column and an even row (the pillars). That leaves 249 floor tiles.
- A tile is 16x16 units. The position of an actor is its tile `x, y` and the offset `u, v` in it, from 0 to 15. The center is 8, 8. "Its tile" always means `x, y`, also when a part of the actor is over the next one.
- The world changes only in ticks, 60 per second. The engine has 30 frames per second, so there are 2 ticks per frame. `playScene` adds up the time since the last frame, runs at most 4 ticks in one frame, and drops the rest.
- `n` is the number of the tick, from 0 at the start of a stage. Below, "every 4th tick" means `n%4 == 0`.

Each tick has this order: player, bomb fuses and explosions, enemies, time, secret bonus, check for death, check for the exit. In every 4th tick, the flames go one step further after that and hit things. In a bonus stage this is every 2nd tick.

### Tiles

| Tile | Player | Enemies | Flame |
| --- | --- | --- | --- |
| Floor | free | free | goes on |
| Solid | blocked | blocked | stops |
| Brick | blocked, free with Wall pass | blocked, free for types 5, 6 and 8 | stops, and the brick burns |
| Brick with the exit or the power-up | as a brick | blocked for all types | stops, and the exit or the power-up is there at once |
| Bomb | blocked, free with Bomb pass | blocked for all types | stops, and the bomb explodes in the next tick |
| Exit, power-up | free | free | stops, see [Exit and power-up](#exit-and-power-up) |

Only the next tile is checked. So an actor can always leave the tile that it is on, for example after the player has placed a bomb there.

### A new stage

1. Solid tiles as above.
2. A brick with the exit, a brick with the power-up, and then `50 + 2*stage` normal bricks, each on a random free floor tile.
3. The player is at 1, 1. Nothing is ever placed at a tile with `x < 3` and `y < 3`, so 1,1, 2,1 and 1,2 are free.
4. The enemies of the stage, each on a random free tile with `x >= 5`, looking in a random direction.

After a death, the stage is made again with new random numbers.

### Player

- The speed is 1 unit per tick, but every 4th tick is left out without the Speed power-up. That is 45 units per second (2.8 tiles), and 60 (3.75 tiles) with it.
- **Move in a direction:** if the player hasn't reached the center of the tile in that direction, they go 1 unit. If they have, the next tile is checked. If it is free, the player goes 1 unit, and at the same time 1 unit towards the center line of the other axis. If it is blocked, nothing changes. This rounds the corners, and the player needs no exact position for a turn.
- **Bomb:** goes on the player's tile if that is plain floor and a bomb is left. The player starts with 1 bomb, and the maximum is 10.
- **Death:** a flame or an enemy on the player's tile. The world goes on for 128 ticks, but the player can't do anything.

The keys give the move for each tick, see [From keys to moves](#from-keys-to-moves).

### Bombs and flames

- A fuse is 160 ticks (2.7 seconds). With the Detonator it stands still, and the key explodes the oldest bomb. (The original goes by the number of the place in memory, which is nearly always the same. This is the only wanted difference.)
- The range is 1 tile at the start and 5 at most.
- An explosion fills the center and the 4 arms at the first flame step after it, all at once. Each flame burns for 8 steps, which are 32 ticks, or 16 in a bonus stage.
- An arm stops at the first tile that isn't plain floor. That tile is hit, and what is behind it is safe. No flame burns on the tile of an open exit, a power-up, or a brick that hid one of them, so an actor there survives. A brick burns for 7 steps, blocks like a brick during that time, and kills what is on its tile. Then it is floor.
- A bomb that is hit explodes in the next tick. It has no arm back to where the flame came from. A row of bombs therefore goes off one after the other, 4 ticks apart.
- Flames kill in each step in which they burn: the player if they are on the same tile, and enemies in the same way.

### Exit and power-up

- The player leaves the stage at the exact center of the exit when no living enemy is left. The player gets 1 life more.
- If a flame hits the open exit, or a power-up that lies free, enemies come out until there are 10 again. Their type is that of the power-up of the stage, see the table. They wait for 30 ticks. The power-up is gone after that, and the exit stays.
- A power-up is taken at the exact center of its tile and gives 1000 points.

| No. | Power-up | Effect | After a death in Classic |
| --- | --- | --- | --- |
| 1 | Bomb | 1 bomb more, up to 10 | stays |
| 2 | Flame | Range 1 tile more, up to 5 | stays |
| 3 | Speed | 60 units per second in place of 45 | stays |
| 4 | Wall pass | The player walks through bricks | lost |
| 5 | Detonator | Bombs wait for the key | lost |
| 6 | Bomb pass | The player walks through bombs | lost |
| 7 | Flame pass | Flames don't kill the player | lost |
| 8 | Mystery | Nothing kills the player for 2040 ticks (34 seconds) | ends |

### Time

A stage has 200 units of time, and one unit is 64 ticks, so 213 seconds. At 0, all enemies disappear and 10 enemies of type 8 come, on random free tiles. They wait for 30 ticks. The stage goes on without a time.

### Enemies

There are 10 places for enemies. An enemy that is killed keeps its place for 250 ticks, for its death and the points, but no longer counts as living.

| Type | Name | Points | Units per second | Moves in ticks | Passes bricks | Sees the player |
| --- | --- | --- | --- | --- | --- | --- |
| 1 | Puff | 100 | 30 | `n%2 != 0` | no | rarely, in its row and column |
| 2 | Drip | 200 | 45 | `n%4 != 0` | no | often, only in its column |
| 3 | Keg | 400 | 45 | `n%4 != 0` | no | often, only in its row |
| 4 | Grin | 800 | 60 | all | no | mostly, in its row and column |
| 5 | Gloop | 1000 | 15 | `n%4 == 0` | yes | mostly, in its row and column |
| 6 | Wisp | 2000 | 30 | `n%2 != 0` | yes | rarely, in its row and column |
| 7 | Fang | 4000 | 60 | all | no | always, in its row and column |
| 8 | Spark | 8000 | 60 | all | yes | always, in its row and column |

"Sees" ignores walls. **Moving** is the same as for the player: 1 unit, with the correction to the center line. In the following, "look" means: if the player is alive and in the same column, turn up or down towards them. Then, if they are in the same row, turn left or right. On the same tile both apply, and the second one wins with left for an equal position.

**Types 1 to 6, wanderers.** Each has a counter `look` from 0 to 255 and a counter `left`, both 0 at the start. In each tick in which it moves:

1. `look` goes down by 1, and from 0 to 255. If it is now below the limit, look. The limit is 20 for types 1 and 6, 150 for types 2 and 3, and 200 for types 4 and 5. Type 2 only looks in its column and type 3 only in its row.
2. If `left` is 0, set it to 32, 64, 96 or 128 and choose a direction, both at random. It doesn't move in this tick.
3. Otherwise `left` goes down by 1, and the enemy moves. If the way is blocked by a solid tile or a brick, `left` is 0. If it is blocked by a bomb or by the brick with the exit or power-up, it turns around, `look` is 0 and `left` is 96.

**Types 7 and 8, hunters.** Each has a counter `blind`, a counter `steps` and a hand, right or left. At the start they are 0, 0 and right. In each tick:

1. If `blind` is above 0, it goes down by 1, and if it is 0 then, the tick is over. If `blind` was 0 before, look.
2. If the hunter is at the exact center of a tile and the tile on the side of its hand is free, it turns there, changes the hand and sets `steps` to 0. The right hand is on the right in walking direction.
3. `steps` goes up by 1, and from 255 to 0. If it is 31 or more, the hand changes.
4. It moves. If the way is blocked by a solid tile or a brick, it turns: right, up, left, down, right. If it is blocked by a bomb or by the brick with the exit or power-up, it turns around and `blind` is 96.

These rules were checked with a prototype. A player stands still at a random place with `x < 12`, and an enemy starts more than 8 tiles away. The table has the results for 200 tries of 60 seconds each. Use it as a statistical test, with a tolerance of 12 percentage points.

| Type | Reaches the player without bricks | Reaches the player in stage 1 |
| --- | --- | --- |
| 1 | 27% | 3% |
| 2 | 52% | 4% |
| 3 | 76% | 8% |
| 4 | 86% | 8% |
| 5 | 52% | 53% |
| 6 | 35% | 34% |
| 7 | 73%, half of them within 6 seconds | 4% |
| 8 | 69%, half of them within 6 seconds | 60% |

### Points

A kill gives the points in the table. More kills in a short time give more: a window of 60 ticks starts with the first kill, and later kills don't make it longer. The points of the kill number `k` in it, from 0, are at the position `type + k` of this list, counted from 1, and never beyond its end:

```
100 200 400 800 1000 2000 4000 8000 10000 20000 40000 80000 100000 200000 400000 800000
```

For example, 3 enemies of type 1 at once give 100 + 200 + 400. Count the points at the moment of the kill. The order of kills in the same step is that of the places of the enemies.

### Stages

The numbers in columns 1 to 8 are how many enemies of that type there are. The last column is the power-up, and its number is also the type of the enemies that come out of the exit.

| Stage | 1 | 2 | 3 | 4 | 5 | 6 | 7 | 8 | Sum | Power-up |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| 1 | 6 | | | | | | | | 6 | 2 Flame |
| 2 | 3 | 3 | | | | | | | 6 | 1 Bomb |
| 3 | 2 | 2 | 2 | | | | | | 6 | 5 Detonator |
| 4 | 1 | 1 | 2 | 2 | | | | | 6 | 3 Speed |
| 5 | | 4 | 3 | | | | | | 7 | 1 Bomb |
| 6 | | 2 | 3 | 2 | | | | | 7 | 1 Bomb |
| 7 | | 2 | 3 | | 2 | | | | 7 | 2 Flame |
| 8 | | 1 | 2 | 4 | | | | | 7 | 5 Detonator |
| 9 | | 1 | 1 | 4 | | 1 | | | 7 | 6 Bomb pass |
| 10 | | 1 | 1 | 1 | 1 | 3 | | | 7 | 4 Wall pass |
| 11 | | 1 | 2 | 3 | 1 | 1 | | | 8 | 1 Bomb |
| 12 | | 1 | 1 | 1 | 1 | 4 | | | 8 | 1 Bomb |
| 13 | | | 3 | 3 | | 2 | | | 8 | 5 Detonator |
| 14 | | | | | 7 | | 1 | | 8 | 6 Bomb pass |
| 15 | | | 1 | 3 | | 3 | 1 | | 8 | 2 Flame |
| 16 | | | | 3 | | 4 | 1 | | 8 | 4 Wall pass |
| 17 | | | 5 | | | 2 | 1 | | 8 | 1 Bomb |
| 18 | 3 | 3 | | | | | 2 | | 8 | 6 Bomb pass |
| 19 | 1 | 1 | 3 | | 1 | | 2 | | 8 | 1 Bomb |
| 20 | | 1 | 1 | 1 | 1 | 2 | 2 | | 8 | 5 Detonator |
| 21 | | | | | 3 | 4 | 2 | | 9 | 6 Bomb pass |
| 22 | | | 4 | 3 | | 1 | 1 | | 9 | 5 Detonator |
| 23 | | | 2 | 2 | 2 | 2 | 1 | | 9 | 1 Bomb |
| 24 | | | 1 | 1 | 2 | 4 | 1 | | 9 | 5 Detonator |
| 25 | | 2 | 1 | 1 | 2 | 2 | 1 | | 9 | 6 Bomb pass |
| 26 | 1 | 1 | 1 | 1 | 2 | 2 | 1 | | 9 | 8 Mystery |
| 27 | 1 | 1 | | | 1 | 5 | 1 | | 9 | 2 Flame |
| 28 | | 1 | 3 | 3 | | 1 | 1 | | 9 | 1 Bomb |
| 29 | | | | | 5 | 2 | 2 | | 9 | 5 Detonator |
| 30 | | | 3 | 2 | 2 | 1 | 1 | | 9 | 7 Flame pass |
| 31 | | 2 | 2 | 2 | 2 | 2 | | | 10 | 4 Wall pass |
| 32 | | 1 | 1 | 3 | | 4 | 1 | | 10 | 1 Bomb |
| 33 | | | 2 | 2 | 1 | 3 | 2 | | 10 | 5 Detonator |
| 34 | | | 2 | 3 | | 3 | 2 | | 10 | 8 Mystery |
| 35 | | | 2 | 1 | 1 | 3 | 2 | | 9 | 6 Bomb pass |
| 36 | | | 2 | 2 | | 3 | 3 | | 10 | 7 Flame pass |
| 37 | | | 2 | 1 | 1 | 3 | 3 | | 10 | 5 Detonator |
| 38 | | | 2 | 2 | | 3 | 3 | | 10 | 2 Flame |
| 39 | | | 1 | 1 | 2 | 2 | 4 | | 10 | 4 Wall pass |
| 40 | | | 1 | 2 | | 3 | 4 | | 10 | 8 Mystery |
| 41 | | | 1 | 1 | 1 | 3 | 4 | | 10 | 5 Detonator |
| 42 | | | | 1 | 1 | 3 | 5 | | 10 | 4 Wall pass |
| 43 | | | | 1 | 1 | 2 | 6 | | 10 | 6 Bomb pass |
| 44 | | | | 1 | 1 | 2 | 6 | | 10 | 5 Detonator |
| 45 | | | | | 2 | 2 | 6 | | 10 | 8 Mystery |
| 46 | | | | | 2 | 2 | 6 | | 10 | 4 Wall pass |
| 47 | | | | | 2 | 2 | 6 | | 10 | 6 Bomb pass |
| 48 | | | | | 1 | 2 | 6 | 1 | 10 | 5 Detonator |
| 49 | | | | | 2 | 1 | 6 | 1 | 10 | 7 Flame pass |
| 50 | | | | | 2 | 1 | 5 | 2 | 10 | 8 Mystery |

### Bonus stages

- They come after stages 5, 10, 15 and so on up to 45, so there are 9. The enemies are of type 1 in the first one, type 2 in the second, up to type 8 in the 8th and 9th.
- There are no bricks, no exit and no power-up. There are always 10 enemies: a new one comes on a random free tile when a place gets free, and waits for 30 ticks.
- The player can't be killed. After 30 units of time the next stage follows, without a new life.

### Secret bonus

Each stage has one of 6 secret items. It depends on `stage%8`: 0 to 5 are the items below, 6 is item 0, and 7 is item 1. When its condition is met, the item appears on a random free tile for 512 ticks. The player takes it by going there. This happens once per stage at most.

| No. | Name | Points | Condition |
| --- | --- | --- | --- |
| 0 | Target | 10,000 | The player is at the center of the exit and has killed no enemy |
| 1 | Mask | 20,000 | All enemies are dead. After that, the player visits all 4 corners, without leaving the outermost ring of floor tiles in between. |
| 2 | Founder | 10,000,000 | All enemies are dead, and no normal brick was destroyed |
| 3 | Console | 500,000 | 248 bombs exploded by their fuse or by another bomb. The Detonator key doesn't count. |
| 4 | Soda | 30,000 | The player was at the center of the exit, and after that walks for 992 ticks without a stop |
| 5 | Wrecker | 20,000,000 | No enemy was killed, all normal bricks are destroyed, and the open exit was hit by exactly 3 flames |

A walk without a stop: ticks in which the player has a direction, also when the way is blocked. The center of the exit sets the counter to 0.

### Lives and the order of the game

- Classic starts with 3 lives and Normal with 5. The player gets 1 more after each stage, up to 99.
- After stage `s`: the boss if `s%10 == 0` (only Normal), then the bonus stage if `s%5 == 0` and `s < 50`, then stage `s+1`. After stage 50, or after its boss in Normal, comes the ending.
- Without a life the game is over. Continue on the title screen starts the same stage again with new lives and 0 points.

## Extras of the Normal mode

Classic must not run any of this code: `rules.isClassic` turns it off in one place. The extras use their own random numbers, so that a seed gives the same arena and the same enemies in both modes.

All numbers here are in `tuning.go`.

### Kick

- From stage 6 on, a normal brick hides the Kick power-up if the player doesn't have it yet. It gives 1000 points. A flame destroys it, but no enemies come out of it. It is in the next stage again.
- A player with Kick who runs against a bomb pushes it if the tile behind it is free. The bomb slides at 2 units per tick until the next tile isn't plain floor or has an enemy or the player on it, and stops at the center of the last tile. Its fuse goes on.
- If the bomb can't slide, it blocks, or the player walks through it with Bomb pass.
- A sliding bomb is on the tile where its center is. When a flame hits that tile, it explodes there.

### Throw

- From stage 12 on, a normal brick hides the Throw power-up in the same way.
- The key takes the bomb on the player's tile, or if there is none, the one on the next tile in the direction in which the player looks. It flies 3 tiles in that direction in 24 ticks, over everything. If it can't land there, it bounces on by 1 tile in 8 ticks, until it gets to plain floor. If there is none before the border, the throw isn't possible, and a sound says so.
- The fuse stands still during the flight, and flames don't reach the bomb. It can land on an enemy, which is then stunned for 120 ticks.

### Hazards

Each world has one, from its 2nd stage on, and in world 1 from the 3rd, so that the player can first learn the rest. Hazards are never at `x < 5` and `y < 5`, under the exit or a power-up, or in a bonus stage. They are on the floor, and a brick on top of one hides it.

| World | Hazard | Rule | Amount |
| --- | --- | --- | --- |
| 1 | Dry grass | A flame sets it on fire. Fire goes over to the 4 grass tiles next to it after 12 ticks, burns for 48 ticks and leaves plain floor. It kills like a flame and explodes bombs, but does nothing to bricks, the exit or power-ups. | 3 to 5 patches of 6 to 10 tiles |
| 2 | Conveyor belts | They move the player by 1 unit every 4th tick, and bombs by 1 unit every 2nd tick, if the next tile is free. Enemies walk on them as usual. | 3 to 5 pieces of 7 to 11 tiles in odd rows |
| 3 | Ice | On ice, a stop or a turn only works at the center of the next tile. Kicked bombs slide at 3 units per tick. | 35% of the floor, in patches |
| 4 | Portals | A player or a sliding bomb that gets to the center of one, or passes it, goes on from the center of the other one, in the same direction. A flame that gets to one goes on from the other one with the rest of its range. The way back works after leaving the tile. A bomb on the other portal blocks it. | 2 pairs, at least 10 tiles apart |
| 5 | Cracked floor | 30 ticks after the player leaves it or a flame hits it, it breaks as soon as nobody and no bomb is on it. The hole blocks everything that can't pass bricks, but not flames. After 600 ticks the floor is back. | 25 tiles |

### Bosses

A boss fight has its own arena: 17x11 tiles with border and pillars as usual, and 16 bricks. If the player has fewer than 3 bombs or a range below 2, bricks hide the missing Bomb and Flame power-ups. The player starts at 1, 1, and the boss in the center.

- A boss is 3x3 tiles, floats over everything, and moves at 30 units per second. Its position is the center tile.
- It loses 1 health if a flame is on one of its 9 tiles, and can't be hurt for 90 ticks after that. It kills the player on the tile in its center and the 4 tiles next to it.
- It repeats this: move for 180 ticks, warn for 60 ticks, attack, rest for 90 ticks. It doesn't move while it warns and attacks. From half of its health on, it moves for 120 ticks, warns for 45 and rests for 60.
- All tiles of an attack pulse in red during the warning. An attack kills like a flame, also with bombs and bricks, for 32 ticks if nothing else is said. Flame pass doesn't help against it.
- **Fairness:** when a warning starts, there must be a safe tile that the player can get to before it ends, with their speed and with the bricks and bombs as they are. If there is none, the boss chooses another target, and after 10 tries it only moves. A test checks this with random positions.
- After a death, the fight starts again, but the boss keeps the health that it has. At time 0 (200 units), the boss stays in the fast phase.
- A win gives `10000 * world` points and 1 life, and all bricks burn down.

| World | Boss | Health | Movement | Attack |
| --- | --- | --- | --- | --- |
| 1 | Thornmaw, a carnivorous plant | 3 | Slowly towards the player | Roots break out of the whole row and column in which the player was at the start of the warning |
| 2 | Slagjaw, a blast furnace | 4 | Along the border | Spits 3 lumps of slag, one at the player and two at random. Where they land, bombs with range 2 explode after 120 ticks. Belts change their direction with each attack. |
| 3 | Permafrost, an ice golem | 5 | Along rows and columns to the player | A ray, 3 tiles wide, in the direction of the player up to the border, for 60 ticks. The floor there becomes ice. |
| 4 | Surge, a transformer | 6 | Jumps between 4 places, with a flash 30 ticks before | A ring that grows from it by 1 tile every 8 ticks. Two opposite quarters are free, and the warning shows which. |
| 5 | The Hollow, an eye in the void | 8 | Slowly towards the player, and jumps at each lost quarter of its health | The 4 attacks above, one after the other. The floor of each attack breaks for 600 ticks. |

### Combos

- A chain is all bombs that explode because of the same first bomb. It ends when none of its flames burns anymore.
- With `b` bombs and `e` kills in the chain it gives `100*b*b + 200*b*e` points if `b` is 2 or more. This is added to the points of the kills.
- The chain has a number that grows in the arena while it goes on: `CHAIN x4`. With 3, 5, 7 and 10 bombs there are four levels of effects, see below.

## Save file

- One JSON file: `bombergo.json` in the folder `ghostplay` in `os.UserConfigDir()`. The flag `-save <file>` uses another one, and all tests use a file in `t.TempDir()`.
- It has a version, and for each mode: the best score, the current game (stage, or the boss after it, lives, score, power-ups), and for each world that was reached the power-ups at that time. A world that is chosen on the title screen starts with these, 0 points and new lives.
- It is written at the start of each stage and boss fight, and when the game is over: first into a temporary file in the same folder, then renamed.
- Continue starts the stage from the beginning.
- A missing file is a new start. A file that can't be read or has another version is renamed to `bombergo.json.bad`, and the game starts new. Values outside of their limits are the same as a broken file. If writing fails, there is a line in the log and a short message on the title screen, and the game goes on.
- A game that was started with `-stage` is never saved.

## Controls

Terminals report key presses but no key releases, and the engine passes on only the last key of each frame.

| Key | Action |
| --- | --- |
| Arrow keys, or W A S D | Run |
| C, or `.` | Stop |
| Space | Place a bomb |
| X, or Enter | Detonator |
| Z, or `,` | Throw |
| P | Pause and continue |
| R | Give up: lose a life and restart the stage |
| N | Skip the stage, boss fight or bonus stage. It costs no life and gives none, and the points stay. The power-ups of a skipped stage count as taken. It does nothing during a death, and a key that is held down skips only once. |
| Esc | Back to the title screen. There, Continue goes on in the same place, and the stage waits for a key. A dialog says so. If the player left during the start of a stage, the rest of the camera flight and of the falling bricks is left out. |
| Ctrl-A | Sound on and off |
| Q, Ctrl-C | Quit, as in the other games |

The engine uses Ctrl-Q and F12. Small and capital letters do the same.

### From keys to moves

`control.go` has no clock and no engine in it. It gets key events and the world, and returns the move for a tick, so that all cases can be tested.

- It keeps the direction of the run and, if there is one, the wanted turn.
- A direction key while the player stands: the run starts if the way is free. If not, the player only looks there, and the key is forgotten.
- A direction key during a run: the opposite direction works at once. For a turn, the next tile in that direction is checked in each tick. While it is blocked, the run goes on. As soon as it is free, the turn becomes the run. Another direction key replaces the wanted turn, and the same key as the run deletes it.
- When the way of the run is blocked, the player walks to the center of the tile. If a turn is still wanted, it is tried there once more. Then the player stands, and everything is forgotten.
- Stop works at once, also between two tiles. It deletes the run and the wanted turn.
- A bomb, the Detonator and a throw don't change the run. They are kept until the next tick.
- Everything is forgotten after a death, at the start of a stage and in the menu. A pause keeps the run.

## From graphics to ASCII

### Size and camera

- Use the constants `tileW = 6` and `tileH = 3` everywhere. The arena is 186x39 characters, and a boss arena 102x33.
- An actor is drawn at the column `round((16*x + u - 8) * 6 / 16)` and the row `round((16*y + v - 8) * 3 / 16)`.
- `GameInfo.MinDim` is 96x32: 30 rows for the arena, 1 row for a line and 1 for the status.
- The play scene uses `gp.Camera` for all scrolling, in the same way as GoDash. Read the section "Camera" in `games/godash/spec.md` and `games/godash/camera.go`: one scene for each try, 2 more rows at the bottom of the scene, an invisible object that is tracked and never deleted, status line and dialogs relative to `ctx.CameraFrame()` in `Render`, and shaders that only calculate the visible part. Don't write a second camera.
- The focus frame is a quarter of the visible area on each side, and 2 more rows at the bottom. Panning goes on to the center, with 2 columns and 1 row per frame.
- A new stage starts with a short flight of the camera: from the far right end to the player in 1.2 seconds. Any key ends it. The camera tracks another position of the same invisible object for this. The world waits during that time.
- In a boss fight, the tracked position is between the player and the boss, but the player is always visible.

### Sprites

First draft. All of them are 6x3. Spaces are transparent for actors. Improve them when you see them in color, but keep the outlines different, so that each type can be recognized without its color.

```
player down   up         right A    right B    bomb A     bomb B
 ▄██▄         ▄██▄       ▄██▄       ▄██▄         ,*        .'
(█••█)       (████)      ██•█)      ██•█)      ▟██▙      ▗████▖
 ▟▀▀▙         ▟▀▀▙       ▟▀▙▖       ▗▛▜        ▜██▛      ▝████▘

1 Puff    2 Drip    3 Keg     4 Grin    5 Gloop   6 Wisp    7 Fang    8 Spark
 .--.       /\      .====.     .--.      .~~.      .~~.     /\__/\     _/\_
( oo )     (oo)     |>oo<|    /^  ^\    (o  o)    { oo }    |>  <|    <_$$_>
 `~~'     (_~~_)    '===='    \_▽▽_/    ~^~~^~     )/\(      \VV/       \/

pillar    brick     exit      power-up
┌────┐    ▄▄▄ ▄▄    ╔════╗    ┌────┐
│▒▒▒▒│    ▄ ▄▄▄     ║ >> ║    │ ** │
└────┘    ▄▄▄ ▄▄    ╚════╝    └────┘
```

- The player is an own figure: a small bomb technician with a round helmet, a lamp on it and a scarf. The scarf moves behind them in a run. No white suit with a pink ball, so that it isn't the original character.
- Each actor has at least 2 frames per direction, a frame for standing, and an own death. Enemies also have a frame for "sees the player" and one for "stunned". The eyes look in the direction in which they move.
- A bomb gets larger and smaller 4 times in its fuse, faster at the end. The fuse gets shorter, and its spark goes along it. With the Detonator it has a red lamp in place of the fuse.
- Each power-up has an own symbol and color, and the same one is in the status line.
- A boss is 18x9 characters with at least 4 frames, and it is damaged visibly at half of its health.
- The characters of actors have a contrast ratio of at least 3 to every floor that they can be on (WCAG formula). Test this for all worlds, also with 8-bit colors.

### Worlds

All colors are in `colors.go`. These are the main ones, and the rest are mixed from them.

| World | Stages | Floor | Pillar | Brick | Light | Always in the air |
| --- | --- | --- | --- | --- | --- | --- |
| 1 Overgrown garden | 1 to 10 | `#16301C` | `#8A9A86`, moss | `#A85A32` | Warm evening sun from the left, `#FFD9A0` | Pollen, fireflies, leaves in the wind of an explosion |
| 2 Foundry | 11 to 20 | `#241A18` | `#6E6A72`, rivets | `#7A4A3A` | Glow of molten metal from below, `#FF7A2A` | Embers, steam out of the pillars |
| 3 Frozen lab | 21 to 30 | `#12283A` | `#9CC4DC`, ice | `#5C86A8` | Cold, `#BFE6FF`, with an aurora that moves over the floor | Snow, breath of the player |
| 4 Neon city | 31 to 40 | `#120E22` | `#3A3460`, neon edges | `#5A2E72` | Signs in `#FF3CAC` and `#2CE6F0` that flicker | Rain with small splashes, reflections on the floor |
| 5 The void | 41 to 50 | `#0A0812` | `#4A4458`, floating stones | `#34304A` | Violet, `#9A6CFF`, with pulses | Stars in 3 layers below the floor, which move at different speeds with the camera |

- Floor tiles have a weak checkerboard pattern of 4%, so that distances can be seen.
- The first stage of a world starts with a title card with the name of the world.
- With 8-bit colors the floor is one plain color per world. The bricks, pillars and flames must stay different from each other.

### Light and effects

These are the effects that BomberGo shows and the other games don't. They are the most important part of the look:

1. **Shadows.** A light doesn't go through pillars and bricks. Calculate for each light which tiles it can reach, with rays on the 31x13 tiles, and make the edges soft. An explosion throws the shadows of the pillars across the arena. The other games have only round lights without shadows.
2. **Real fire.** Flames aren't fixed sprites. A heat field with 1 value per character gets heat from the flame tiles, rises, cools down and is moved by noise. The color goes from white over yellow and orange to dark red, and then to smoke. Draw it with `░▒▓█` and `▀▄`. The look never lies about the rules: a tile that kills always has a bright core, and heat outside of it is at most dark orange.
3. **Hot air.** A shader moves the characters above hot tiles by up to 1 column in slow waves.
4. **Blast wave.** A ring runs over the arena. It bends the picture, blows leaves, snow and rain away, and makes grass and the scarf move.
5. **Traces.** Explosions leave soot on the floor, and burnt bricks leave rubble. Both stay until the end of the stage. In world 3 there are puddles, and in world 4 the soot glows for 2 seconds.
6. **Reflections.** On ice and on the wet floor of world 4, actors, bombs and flames are mirrored in the row below, darker and with small waves.
7. **Fuses as light.** Each bomb is a small light that flickers faster shortly before it explodes. The arena can be read from the light alone.

Everything else:

| Event | How it looks |
| --- | --- |
| Start of a stage | The bricks fall from above, in a wave from the player to the right, with dust. The player drops in with a rope. |
| Bomb placed | A short squeeze, a puff of dust, sparks |
| Explosion | White flash for 1 frame, light with shadows, blast wave, sparks that bounce, smoke. The picture shakes by the range, at most 2 columns. |
| Brick burns | It glows from the inside, cracks, and breaks into pieces in the direction away from the bomb |
| Chain, levels 1 to 4 | The number grows and changes its color. Level 2: the edge of the picture glows. Level 3: the world stands still for 3 frames at each explosion, and all colors get stronger. Level 4: a pillar of fire from the first bomb, confetti, and the whole arena in white and black for 2 frames. |
| Enemy killed | An own death for each type: Puff bursts, Drip splashes, Keg breaks into staves, Grin turns around, Gloop melts, Wisp fades up, Fang falls apart, Spark discharges to the next pillar. The points move up. |
| Last enemy killed | Light runs from there to the exit if that is visible, and otherwise a wave over the whole arena. An arrow at the edge shows the way to an exit that is out of view. |
| Exit found | A shaft of light, green when it is open and red when it is locked |
| Power-up taken | The symbol flies into the status line, and a ring in its color |
| Mystery | The player shines in changing colors with a trail of 4 copies. It flickers in the last 3 seconds. |
| Exit hit by a flame | The door shakes, dark smoke, and the enemies jump out |
| Less than 30 units of time | The time blinks, the light gets redder, and the music is 1.12 times as fast |
| Time over | A siren light goes over the arena twice, then the Sparks strike down as lightning |
| Player dies | Slow motion for 0.5 seconds, the helmet flies off, a circle of light closes around it |
| Stage won | The player spins and jumps into the exit. All colors run into it. |
| Boss | Comes with its shadow first, then the name on a card. Each hit: white for 2 frames, pieces fly off. At the end 8 explosions one after the other, slow motion, then rain of gold. |
| Pause | The arena in gray with a slow scan line. The dialog has all keys. |

- The effects use their own random numbers and never change the world. Slow motion and stops only change how fast `playScene` runs ticks, and never lose a key.
- `-calm` turns off shaking, white flashes and stops, for players who don't like them or who are sensitive to flashing light. Without it, there are also never more than 3 flashes of the whole screen per second.

### Status line and screens

- **Status line:** time, score, lives, stage, living enemies, and the power-ups as symbols: bombs that are left of all, range, and the others only if the player has them. Then "Sound off" and "[Esc] - Menu". It has to fit into 96 columns with the longest values, so leave out labels first. A number that changes glows for 20 frames. In a boss fight, the line above it is the health of the boss.
- **Logo scene:** `scenes.NewFadeShimmerLogoScene` with an own copy of `palette`, as in GoDash.
- **Title:** the logo BOMBERGO in a font of `prefabs/fonts`. Fuses burn along the letters, one after the other, and each letter explodes into its final color. Below it, a small arena with the real rules plays by itself. It changes the world every 20 seconds and shows all effects. The menu: Continue, New game, Mode, World, and the keys. Up and Down choose, Left and Right change, Enter starts. World has only those that were reached.
- **Game over:** the arena burnt out and dark, the lamp of the helmet flickers, score, best score, and "Continue" or "Menu".
- **Ending:** the void breaks up, and all 5 worlds pass by. The player walks through them, takes off the helmet and sits down in the garden, with fireworks. Write an own short text, and don't use the one of the original.
- **Bonus stage:** a card with "Bonus stage" and the enemy, and the points at the end.

### Speed

- A frame with all lights, shadows, fire and effects takes less than 10 ms at 186x41 on the computer of the user. Write a benchmark with 10 bombs of range 5 that explode in one chain, for each world.
- The engine sends only changed characters to the terminal. So lights and the heat field change at most 15 times per second, colors have 64 steps per channel, and what moves in the air covers at most 3% of the characters.
- A tick doesn't allocate memory.

## Code structure

The simulation doesn't import the engine, so it can be tested without a terminal. Follow `CLAUDE.md`: license header, logo comment, the alias `gp`, no new dependencies.

| File | Content |
| --- | --- |
| `main.go` | Flags `-stage`, `-mode`, `-save`, `-calm`, `GameInfo`, the scenes |
| `rules.go`, `tuning.go` | The two modes, the tables of the 1985 game, and the numbers of the extras |
| `arena.go` | Tiles, and how a stage is made |
| `world.go` | The world, the tick, time, exit, points |
| `player.go`, `bomb.go`, `enemy.go`, `secret.go` | The rules of these |
| `carry.go`, `hazard.go`, `boss.go`, `combo.go` | The extras: kick and throw, hazards, bosses, chains |
| `round.go` | Score, lives, power-ups, and the order of stages, bosses and bonus stages |
| `save.go` | The save file |
| `control.go` | From key events to moves |
| `camera.go` | The tracked object, the focus frame, the flight at the start |
| `art.go`, `boss_art.go`, `colors.go` | Images, worlds and colors |
| `arena_sprite.go` | Draws the world |
| `light.go`, `fire.go`, `play_effects.go`, `ambient.go` | Shadows, the heat field, the effects for events, and what is in the air. Particles and waves are from `prefabs/particles` and `prefabs/shaders` |
| `play_scene.go`, `title_scene.go`, `card_scene.go`, `end_scene.go`, `hud.go`, `dialog.go` | Scenes, status line and dialogs |
| `audio.go`, `sounds/*.wav` | Sounds |
| `internal/gensounds` | The program that makes music and sounds |
| `palette/`, `packaging/` | As in GoDash |

```go
// newWorld returns the start of a stage. The same rules, stage, power-ups, seed and moves always have the
// same result.
func newWorld(r *rules, stage int, p powers, seed uint64) *world

// tick moves the world forward by one tick. The events are for sounds, effects and the score. They are
// valid until the next tick.
func (w *world) tick(in move) []event
```

- Use `math/rand/v2` with PCG. There are 3 generators: the arena and the enemies, the extras, and the effects. The numbers of the NES aren't needed.
- Bonus stages and boss fights are also worlds, with other rules for the start and the end.

## Music and sounds

`games/godash/internal/gensounds` is the model for the program. It writes the same files each time.

- **Voices as in 1985:** 2 pulse waves with a duty of 12.5, 25 or 50%, a triangle for the bass, and noise for drums. Use volume envelopes, vibrato, fast arpeggios in place of chords, slides, and a short echo on the second pulse voice. Better than the original: a soft low-pass filter against sharp overtones. Pulse waves need band-limited steps (PolyBLEP), because naive ones have audible aliasing.
- **Notes as text:** each track is a Go file with patterns such as `"C5:2 E5:1 G5:1 -:4"` for each voice and an order of the patterns. A test checks that all voices of a track have the same length.
- **Loops:** the length is a whole number of bars. Echo and release at the end go on at the start, so that nothing clicks. The jump from the last to the first sample is not larger than the largest one inside the track.
- **Format:** WAV, mono, 16 bits, 44100 Hz for sounds and 22050 Hz for music. All files together have less than 24 MB, because they are in the repository and in the executable. The lengths below need about 20 MB. Peak at most -1 dBFS, and the music tracks have the same RMS within 2 dB.
- **An own score:** write new melodies. If you recognize a theme from any Bomberman game in one, change it.

| Track | Tempo and key | Character | Length |
| --- | --- | --- | --- |
| `title` | 132, A minor to C major | A fuse as the drum pattern, then the main theme, 6 to 8 notes that can be remembered | 24 bars, loop |
| `world1` | 124, G major | Light, playful, bouncing bass | 24 bars, loop |
| `world2` | 116, D minor | Heavy, hammer blows on 2 and 4 | 24 bars, loop |
| `world3` | 108, E minor, Dorian | Sparse, long echo, bells | 24 bars, loop |
| `world4` | 140, F# minor | Synthwave, arpeggios in sixteenths | 24 bars, loop |
| `world5` | 100, C minor, Phrygian | Uneasy, a slow pulse, the main theme in pieces | 24 bars, loop |
| `boss` | 160, C minor | Driving, chromatic bass, the main theme in the middle | 24 bars, loop |
| `bonus` | 168, C major | Fast and happy | 16 bars, loop |
| `mystery` | 176, E major | Short, sparkling | 8 bars, loop |
| `stage_start`, `stage_won`, `boss_won`, `died`, `game_over` | | Jingles from the main theme | 1.5 to 5 seconds, once |
| `ending` | 96, C major | The main theme, slow, then full | 24 bars, once |

Sounds: step (2), bomb placed, fuse (loop, quiet), explosion (3 sizes, by the range), brick breaks, enemy killed (8 variants by the rate), all enemies dead, exit found, power-up taken, special power-up taken, kick, bomb lands, throw isn't possible, detonator, each hazard (fire, belt, ice, portal, floor breaks), chain levels 1 to 4 (each higher), warning, boss hit, boss attack (5), secret bonus appears, secret bonus taken, time is short, time over, menu move, menu choose, pause.

- In one tick, each sound plays once at most. The volume of explosions gets lower with the distance from the camera frame, and `SetBalance` follows the position on the screen.
- Music goes on from one try to the next. In a pause it is at 30% of the volume. An explosion with range 4 or more makes it quieter for 0.2 seconds.

## Tests

- **Tables:** the sum of the enemies in each stage is that of the table, at most 10. A second copy of the table is in the test as text, taken from this file.
- **New stage:** for 1000 seeds and stages 1 and 50: the number of bricks, 1 exit, 1 power-up, the free corner, enemies at `x >= 5`, and the same arena in both modes.
- **Player:** units per second with and without Speed, corners from both sides, each tile of the table with each power-up, leaving a bomb.
- **Bombs:** fuse 160 ticks, flames 32 ticks, a brick 28 ticks, range 1 to 5, what stops an arm, a chain of 10 bombs with the ticks of each explosion, the missing arm, the Detonator and its order.
- **Enemies:** each rule with small maps and fixed numbers, the speeds, and the statistics above.
- **Exit, time, points, secrets:** each row of their tables, the end of the 60 ticks for kills, and the end of the list of points.
- **Order of the game:** both modes from stage 1 to the ending, with the bonus stages and bosses.
- **Classic is pure:** play 10,000 random ticks in each world in Classic, and check that no event or tile of the extras appears.
- **Extras:** each rule of kick, throw, the 5 hazards, the bosses and the chains. The fairness of the attacks for 1000 random states per boss.
- **Always true,** checked after each tick of random play, 100 seeds for all 50 stages and both modes: no actor on a solid tile, not more than 10 enemies and 10 bombs, offsets from 0 to 15, no panic, the same result for the same seed.
- **Keys:** all cases in [From keys to moves](#from-keys-to-moves), and a repeated key at 33 and 90 ms.
- **Save file:** write and read, missing, broken, another version, values outside of their limits, a folder without the right to write.
- **Drawing:** the canvas for a small world, actors between two tiles, the status line at 96 columns with the longest values, contrast in all worlds.
- **Camera:** the player in each corner at 96x32, 120x40, 186x50 and 220x60 is visible and not behind the status line.
- **Shadows and fire:** no light behind a pillar, and each tile that kills has a bright core.
- **Sounds:** all files load, have the right length, don't clip, and the generator makes the same files again.
- **Scenes:** with a fake clock from the logo through the title, a stage, a death, a pause, the menu, Continue, a bonus stage, a boss, game over and the ending.

### Bots

A bot in a `_test.go` file proves that the game can be won. It sees the world, knows the ticks of all flames, and searches for a way to a safe tile before it places a bomb. It gets the power-ups that a player has at that stage who took all of them before.

- It wins stages 1, 5, 11, 21, 31, 41 and 50 in both modes, and all 5 boss fights with 3 bombs, range 2 and no other power-ups. 3 seeds for each, each with the usual lives.
- The wins are recorded in `testdata/wins` as a seed and the moves, and a fast test plays them again. The search only runs with a flag.
- If the bot can't win a boss fight, change the numbers in `tuning.go`. If it can't win a stage in Classic after a real effort, don't change the rules: skip it with the reason, and list it in the final report.

## Milestones

Create the branch `bombergo` from `main` first, and commit this spec. If there are changes in the working tree that aren't from you, leave them alone and never add them to a commit: use `git add` only with your own paths. Each milestone ends with `gofmt -l .`, `go vet ./...`, `go test ./...` and one commit. Continue with the next one without asking.

1. **Rules of 1985.** World, arena, player, bombs, enemies, exit, points, secrets, bonus stages, and the bot for Classic. Done when the tests for these pass. Don't start with the looks before that.
2. **Playable.** Keys, camera, simple drawing, status line, order of the stages, lives, save file. Done when a recorded win runs through the play scene.
3. **Extras.** Kick, throw, hazards, chains and bosses, with their tests and bots.
4. **Look.** Final art, the 5 worlds, shadows, fire and all effects, title, cards, pause, game over and ending. Check frames at 96x32, 120x40 and 186x50, as text and as pictures. Look at each world with a chain of bombs, each enemy, each boss in each phase, and 8-bit colors. Improve what is hard to read, and run the benchmark.
5. **Music and sounds.** The generator, all tracks and sounds.
6. **Docs and packaging.** `packaging/` as in GoDash with `PLAY.txt` and `package.sh`, and the game in `README.md`: a section as for GoDash without pictures, the tables, and the numbers of games in the text.
7. **Review.** Read all of the code once more with fresh eyes. Start the real game in `tmux`, at 96x32 and at a large size: go through all screens, play a stage, die, kick a bomb, pause, leave and continue, and quit during a boss fight. Fix what you find.

If something is unclear on the way, choose the behavior of the disassembled code for the rules of 1985, and of GoDash for everything else, and list the choice in the final report. Don't stop to ask, except for a new dependency or something that can't be undone.

## Done

- All milestones are committed on the branch `bombergo`, and nothing is pushed.
- `gofmt -l .` prints nothing, and `go vet ./...` and `go test ./...` pass.
- The bot wins are recorded, and the only exceptions are Classic stages with a reason.
- The benchmark is below 10 ms per frame in all worlds.
- Nothing outside of `games/bombergo` has changed, except `README.md` and fixes of engine bugs.
- `MIGRATION.md` doesn't change, because the game isn't ported from Scala.

## Final report

- Results of the bots and of the benchmark.
- Engine bugs that were fixed.
- Choices that this spec doesn't cover, and all numbers of the extras that were changed.
- What needs a person: how the keys feel, how hard the bosses are, how the music sounds and if a melody reminds of a known one, the pictures for `README.md`, and if the name BomberGo is fine before the game is published.
