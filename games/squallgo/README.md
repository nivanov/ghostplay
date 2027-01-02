# SquallGo

<img src="../../docs/media/squallgo.webp" width="100%" alt="Lightning writes the SquallGo title, then a skiff shoots creatures over a dark city and strikes the boss of the last stage, a large eye, with a bolt">

Skim the sea below a thunderstorm and shoot the weather creatures that circle its eye. Each one that bursts drops a spark. Collect sparks and send them back up as one bolt of lightning that jumps from creature to creature. A full load gives the largest bolt, pulls divers toward you, and is lost with your skiff. SquallGo has 30 stages in 5 regions and endless stages after them, 5 types of creatures, 5 bosses, 5 calms full of sparks, and music for each region.

In the root of the repository:

```sh
go run ./games/squallgo
```

[Goal and keys](../README.md#goals-and-keys). The terminal must be at least 96x40. In a larger one you see more of the sky and the sea. In a terminal that reports key releases, such as iTerm2 or kitty, you hold keys to move and fire.

<table>
<tr>
<td width="50%"><img src="../../docs/media/squallgo-bolt.webp" alt="The skiff sends its sparks up as a bolt of lightning that jumps through five creatures"></td>
<td width="50%"><img src="../../docs/media/squallgo-boss.webp" alt="The Chandelier, a boss of ice, drops icicles along red warning columns, takes its last hit and breaks apart"></td>
</tr>
<tr>
<td align="center">A full load of sparks is a bolt that jumps through five creatures</td>
<td align="center">The Chandelier, the boss of the second region, loses its last health</td>
</tr>
</table>

## How it's made

Read the code in this folder to see how to do these things in your own game:

| | |
| --- | --- |
| **Held keys** | Moving and firing at the same time with key releases, and a fallback for other terminals, in [`control.go`](control.go) |
| **Rules** | They run 60 times per second with integers only and don't need the engine. They start in [`world.go`](world.go), and the rings are in [`storm.go`](storm.go) |
| **Flight paths** | Creatures fly along smooth curves at a constant speed, in [`paths.go`](paths.go) |
| **Lightning** | A jagged line with branches that lights the clouds, the sea and the creatures, in [`lightning.go`](lightning.go) and [`light.go`](light.go) |
| **Weather** | Clouds of noise in [`sky.go`](sky.go), rain that bends in the wind in [`rain.go`](rain.go), and a sea that mirrors the lights above it in [`sea.go`](sea.go) |
| **Bosses** | Each has two phases and shows where it will hit, in [`boss.go`](boss.go) |
| **Bot** | It tries its moves on copies of the world, in [`bot.go`](bot.go). It plays on the title screen, and [a test](wins_test.go) replays a recorded win for each storm and boss |
| **Sound** | Music and effects, all made by [a program](internal/gensounds) from notes and numbers in Go files |
| **Stages** | Plain text files in [`stages`](stages). [`stage.go`](stage.go) reads and checks them |

`-stage 12` starts at stage 12. Such a game is not saved.
