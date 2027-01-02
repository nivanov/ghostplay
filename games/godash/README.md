# GoDash

<img src="../../docs/media/godash.webp" width="100%" alt="The GoDash title explodes, a blue cave uncovers, and the player digs to a butterfly, drops a boulder on it and collects the diamonds that it turns into">

Dig through the dirt, collect enough diamonds, and get to the exit before the time runs out. Every boulder you dig free can fall on you, or on a butterfly, which explodes into diamonds. GoDash has 40 caves with 5 difficulty levels each, music and sound effects, a menu with a map of each cave, a pause screen, scores and lives. It is inspired by Boulder Dash, a game from 1984. You can build it for macOS, Linux and Windows with one command.

In the root of the repository:

```sh
go run ./games/godash
```

[Goal and keys](../README.md#goals-and-keys). The terminal must be at least 80x24. A larger one shows more of the cave.

<table>
<tr>
<td width="50%"><img src="../../docs/media/godash-magic.webp" alt="Boulders fall into a glowing magic wall and come out below it as diamonds"></td>
<td width="50%"><img src="../../docs/media/godash-exit.webp" alt="The player runs past a heap of diamonds into the green exit, the time that is left turns into points, and the next cave appears"></td>
</tr>
<tr>
<td align="center">A magic wall turns falling boulders into diamonds</td>
<td align="center">At the exit, the time that is left turns into points</td>
</tr>
</table>

## How it's made

Read the code in this folder to see how to do these things in your own game:

| | |
| --- | --- |
| **Camera** | The caves are larger than the screen, and the engine's camera follows the player, in [`camera.go`](camera.go) |
| **Rules** | Boulders, flies, amoeba, slime and magic walls follow the rules of the 1984 game. They are in [`world.go`](world.go), separate from the drawing, and [a test](replay_test.go) checks them with 201 recorded games |
| **Light** | The player, diamonds, flies, amoeba, magic walls, explosions and the open exit all light the cave, in [`light.go`](light.go) |
| **Effects** | Sparks, explosions, shock waves, and a circle that closes around the player, in [`play_effects.go`](play_effects.go) and [`light.go`](light.go), with [`prefabs/particles`](../../prefabs/particles) and [`prefabs/shaders`](../../prefabs/shaders) |
| **Controls** | A tap is exactly one step, and holding a key keeps the player moving, although a terminal doesn't report when a key is released. See [`control.go`](control.go) |
| **Sound** | A title theme, a music loop and 19 other sounds, in [`audio.go`](audio.go) |
| **Caves** | Text files in the BDCFF format, in [`caves`](caves). [`bdcff.go`](bdcff.go) reads them |

`-cave C -level 2` starts at cave C on level 2. To play your own cave file, use `-caves <file>`.

## Package it for players

```sh
./games/godash/packaging/package.sh 1.0.0
```

This builds six archives of about 10 MB each: macOS, Linux and Windows, for both Intel/AMD and ARM processors. Each one has a single executable with all caves and sounds inside. The [GoDash packaging guide](packaging/README.md) also says what to check about the caves before you publish them.
