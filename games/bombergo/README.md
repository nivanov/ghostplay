# BomberGo

<img src="../../docs/media/bombergo.webp" width="100%" alt="The BomberGo title lights up and explodes, bricks fall into a foundry, and the player runs through it and blows up enemies with bombs">

Place a bomb, get out of its way, and find the exit that is hidden under one of the bricks. A bomb that is hit by an explosion explodes too, so you can build chains of up to 10. BomberGo has 50 stages in 5 worlds, 8 types of enemies, 8 power-ups, and music for each world. It is inspired by Bomberman, a game from 1985. You can build it for macOS, Linux and Windows with one command.

There are two modes. Classic has the rules of 1985. Normal has more lives, a boss at the end of each world, a hazard in each world such as conveyor belts or ice, bombs that you can kick and throw, and points for chains.

In the root of the repository:

```sh
go run ./games/bombergo
```

[Goal and keys](../README.md#goals-and-keys). The terminal must be at least 96x32. A larger one shows more of the arena.

<table>
<tr>
<td width="50%"><img src="../../docs/media/bombergo-chain.webp" alt="The player lays a line of bombs in a neon city and sets off the first one, and the explosions run through all ten"></td>
<td width="50%"><img src="../../docs/media/bombergo-boss.webp" alt="Thornmaw, a pink plant with teeth, takes its last hit and explodes, all bricks burn, and coins rain on the player"></td>
</tr>
<tr>
<td align="center">One bomb sets off the next, in a chain of 10</td>
<td align="center">Thornmaw, the boss of the first world, loses its last health</td>
</tr>
</table>

## How it's made

Read the code in this folder to see how to do these things in your own game:

| | |
| --- | --- |
| **Rules** | They run 60 times per second and don't need the engine. The rules of 1985 start in [`world.go`](world.go), and the numbers of the extras are in [`tuning.go`](tuning.go) |
| **Bots** | [A test](bot_test.go) has a bot that looks ahead and wins stages and boss fights. Its wins are recorded, and each test run plays them again |
| **Shadows** | Bombs, flames, enemies and the player light the arena, and pillars and bricks throw soft shadows, in [`light.go`](light.go) |
| **Fire** | Explosions heat up a field of small cells, and the heat rises, spreads and cools down, in [`fire.go`](fire.go) |
| **Waves** | Blast waves and hot air bend the picture. It is a shader in [`warp.go`](warp.go) |
| **Bosses** | 5 bosses, each with its own attack and a warning before it, in [`boss.go`](boss.go) and [`boss_art.go`](boss_art.go) |
| **Controls** | One key press starts a run that goes on until the way is blocked, and a turn can be pressed early. See [`control.go`](control.go) |
| **Music** | All 15 tracks and jingles are notes in Go files, and [a program](internal/gensounds) turns them into sound with the voices of an 8-bit console |

`-stage 12 -mode classic` starts at stage 12 in Classic. `-calm` turns off shaking and flashes.

## Package it for players

```sh
./games/bombergo/packaging/package.sh 1.0.0
```

This builds six archives of about 20 MB each: macOS, Linux and Windows, for both Intel/AMD and ARM processors. Each one has a single executable with all music and sounds inside. The [BomberGo packaging guide](packaging/README.md) also says what to decide before you publish them.
