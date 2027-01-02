# Yam Digger

<img src="../../docs/media/yamdigger.webp" width="100%" alt="The Yam Digger title explodes, a cave with lakes of lava opens, and the player climbs, takes yams and shoots bricks while two guards follow">

Take 3 out of 4 yams, shoot your way through brick walls, stay out of the lava, and get to the exit before two guards get to you. Yam Digger has 20 levels, music and sound effects, a menu, a pause screen, scores and lives. You can build it for macOS, Linux and Windows with one command.

```sh
git clone https://github.com/nivanov/ghostplay.git
cd ghostplay
go run ./games/yamdigger
```

[Goal and keys](../README.md#goals-and-keys). Make the terminal at least 100x34 first, and turn the sound up.

<table>
<tr>
<td width="50%"><img src="../../docs/media/yamdigger-bricks.webp" alt="The player shoots bricks, which break into pieces and light up the cave"></td>
<td width="50%"><img src="../../docs/media/yamdigger-exit.webp" alt="The player takes a yam, the exit opens with a green glow, and the next level appears"></td>
</tr>
<tr>
<td align="center">Bricks break into pieces, and each shot lights up the cave</td>
<td align="center">Enough yams open the exit to the next level</td>
</tr>
</table>

## How it's made

Read the code in this folder to see how to do these things in your own game:

| | |
| --- | --- |
| **Light** | The player, guards, yams, shots, door and lava all light the cave around them, in 24-bit color. It is a custom shader in [`light.go`](light.go) |
| **Effects** | Embers, sparks, flying bricks, shock waves and screen shake, in [`effects.go`](effects.go) and [`light.go`](light.go) |
| **Lava** | It has waves, and flows out when you shoot the bricks that hold it. The rules are in [`lava.go`](lava.go) |
| **Guards** | They chase the player and can carry yams away, in [`guard.go`](guard.go) |
| **Sound** | A title theme, a music loop and 11 other sounds, in [`audio.go`](audio.go) |
| **Levels** | 5 warm-up maps, from easy to harder, and 15 maps from LAND, a game from 1986. They are plain text files in [`levels`](levels) |

`-level 6` starts at the first LAND map. To play your own `.map` files, use `-levels <folder>`.

## Package it for players

```sh
./games/yamdigger/packaging/package.sh 1.0.0
```

This builds six archives of about 9 MB each: macOS, Linux and Windows, for both Intel/AMD and ARM processors. Each one has a single executable with all maps and sounds inside, instructions for the player, and the licenses. Players don't need Go, and you don't need a C compiler.

The [packaging guide](packaging/README.md) also explains how to publish the archives on GitHub, how to sign the macOS version, and how to use the script for your own game.
