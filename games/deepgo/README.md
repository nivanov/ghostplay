# DeepGo

<img src="../../docs/media/deepgo.webp" width="100%" alt="A lamplighter digs the name DeepGo into the earth and light fills it, then a red round uncovers, and the player kicks three creatures down a tunnel twice, for 1500 points each time">

Dig through the earth, dazzle creatures with your lantern, and kick them down the tunnel, so that they take others with them. While the lantern is away, you stand in the dark and can't throw again. DeepGo has 24 rounds in 4 regions and endless rounds after them, 4 types of creatures, gas that burns, heavy slabs to drop, a hidden relic in each round, and music for each region. You can build it for macOS, Linux and Windows with one command.

In the root of the repository:

```sh
go run ./games/deepgo
```

[Goal and keys](../README.md#goals-and-keys). The terminal must be at least 80x24. At 120x42 you see the whole round.

<table>
<tr>
<td width="50%"><img src="../../docs/media/deepgo-fire.webp" alt="The lantern lights a column of gas, the fire burns two props, and two slabs fall on four creatures for 6000 points"></td>
<td width="50%"><img src="../../docs/media/deepgo-filch.webp" alt="A Filch takes the lantern on its way back and the cave gets dark, then the player touches the Filch, has the lantern again and kicks the Filch into another creature"></td>
</tr>
<tr>
<td align="center">One throw lights the gas and drops two slabs on four creatures</td>
<td align="center">A Filch takes the lantern, and the player gets it back</td>
</tr>
</table>

## How it's made

Read the code in this folder to see how to do these things in your own game:

| | |
| --- | --- |
| **Rules** | They run 15 times per second and don't need the engine. They start in [`world.go`](world.go), and gas, fire and slabs are in [`hazard.go`](hazard.go) |
| **Shadows** | The light of the lantern stops at earth and rock, and creatures throw shadows, in [`shadow.go`](shadow.go) |
| **Effects** | The lantern leaves a ribbon of light, kicked creatures leave speed lines, and the end of a big chain runs at half speed, in [`play_effects.go`](play_effects.go) |
| **Crumbs** | Digging throws up to 400 crumbs, which fall, pile up and are kicked aside, in [`crumbs.go`](crumbs.go) |
| **Bot** | It tries its plans on copies of the world and takes the best one, in [`bot.go`](bot.go). It plays on the title screen, and [a test](wins_test.go) replays a recorded win for each of the 24 rounds |
| **Endless rounds** | They are made from a seed, and the bot tries each one before you get it, in [`generate.go`](generate.go) |
| **Sound** | 7 pieces of music and 26 other sounds, all made by [a program](internal/gensounds) from notes and numbers in Go files |
| **Rounds** | Plain text files in [`rounds`](rounds). [`round.go`](round.go) reads and checks them |

`-round 7` starts at round 7. To play your own rounds, use `-rounds <folder>`. `-seed 42` always gives the same endless rounds.

## Package it for players

```sh
./games/deepgo/packaging/package.sh 1.0.0
```

This builds six archives of about 10 MB each: macOS, Linux and Windows, for both Intel/AMD and ARM processors. Each one has a single executable with all rounds, music and sounds inside. The [DeepGo packaging guide](packaging/README.md) has the details.
