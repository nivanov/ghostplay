<div align="center">

<img src="docs/media/hero.webp" width="100%" alt="The GhostPlay logo in ASCII art with three floating ghosts and a starry background">

**Write games that run in the terminal: sprites, shaders, particles, cameras and sound, all in Go.**

[![Go 1.27+](https://img.shields.io/badge/Go-1.27%2B-00ADD8?style=flat-square&logo=go&logoColor=white)](go.mod)
[![No cgo](https://img.shields.io/badge/cgo-not%20needed-b79cff?style=flat-square)](#requirements)
[![License: Apache 2.0](https://img.shields.io/badge/license-Apache%202.0-ff7ac6?style=flat-square)](LICENSE)

[Yam Digger](#yam-digger-a-complete-game) · [GoDash](#godash-a-complete-game) · [BomberGo](#bombergo-a-complete-game) · [DeepGo](#deepgo-a-complete-game) · [More games](#play-more-games) · [Examples](#explore-the-examples) · [Your first game](#write-your-first-game) · [What's in the engine](#whats-in-the-engine)

</div>

Everything on this page was recorded from a running GhostPlay program, including the banner. Each picture is a grid of colored characters that the engine draws 30 times per second.

Four complete games come with the engine: [Yam Digger](#yam-digger-a-complete-game), a chase through caves full of lava, [GoDash](#godash-a-complete-game), a hunt for diamonds below falling boulders, [BomberGo](#bombergo-a-complete-game), a maze of bricks to blow up, and [DeepGo](#deepgo-a-complete-game), a fight in dark tunnels with a lantern as the only weapon.

## Yam Digger: a complete game

<img src="docs/media/yamdigger.webp" width="100%" alt="The Yam Digger title explodes, a cave with lakes of lava opens, and the player climbs, takes yams and shoots bricks while two guards follow">

Take 3 out of 4 yams, shoot your way through brick walls, stay out of the lava, and get to the exit before two guards get to you. Yam Digger has 20 levels, music and sound effects, a menu, a pause screen, scores and lives. You can build it for macOS, Linux and Windows with one command.

```sh
git clone https://github.com/nivanov/ghostplay.git
cd ghostplay
go run ./games/yamdigger
```

Make the terminal at least 100x34 first, and turn the sound up.

<table>
<tr>
<td width="50%"><img src="docs/media/yamdigger-bricks.webp" alt="The player shoots bricks, which break into pieces and light up the cave"></td>
<td width="50%"><img src="docs/media/yamdigger-exit.webp" alt="The player takes a yam, the exit opens with a green glow, and the next level appears"></td>
</tr>
<tr>
<td align="center">Bricks break into pieces, and each shot lights up the cave</td>
<td align="center">Enough yams open the exit to the next level</td>
</tr>
</table>

### How it's made

Read the code in [`games/yamdigger`](games/yamdigger) to see how to do these things in your own game:

| | |
| --- | --- |
| **Light** | The player, guards, yams, shots, door and lava all light the cave around them, in 24-bit color. It is a custom shader in [`light.go`](games/yamdigger/light.go) |
| **Effects** | Embers, sparks, flying bricks, shock waves and screen shake, in [`effects.go`](games/yamdigger/effects.go) and [`light.go`](games/yamdigger/light.go) |
| **Lava** | It has waves, and flows out when you shoot the bricks that hold it. The rules are in [`lava.go`](games/yamdigger/lava.go) |
| **Guards** | They chase the player and can carry yams away, in [`guard.go`](games/yamdigger/guard.go) |
| **Sound** | A title theme, a music loop and 11 other sounds, in [`audio.go`](games/yamdigger/audio.go) |
| **Levels** | 5 warm-up maps, from easy to harder, and 15 maps from LAND, a game from 1986. They are plain text files in [`levels`](games/yamdigger/levels) |

`-level 6` starts at the first LAND map. To play your own `.map` files, use `-levels <folder>`.

### Package it for players

```sh
./games/yamdigger/packaging/package.sh 1.0.0
```

This builds six archives of about 9 MB each: macOS, Linux and Windows, for both Intel/AMD and ARM processors. Each one has a single executable with all maps and sounds inside, instructions for the player, and the licenses. Players don't need Go, and you don't need a C compiler.

The [packaging guide](games/yamdigger/packaging/README.md) also explains how to publish the archives on GitHub, how to sign the macOS version, and how to use the script for your own game.

## GoDash: a complete game

<img src="docs/media/godash.webp" width="100%" alt="The GoDash title explodes, a blue cave uncovers, and the player digs to a butterfly, drops a boulder on it and collects the diamonds that it turns into">

Dig through the dirt, collect enough diamonds, and get to the exit before the time runs out. Every boulder you dig free can fall on you, or on a butterfly, which explodes into diamonds. GoDash has 40 caves with 5 difficulty levels each, music and sound effects, a menu with a map of each cave, a pause screen, scores and lives. It is inspired by Boulder Dash, a game from 1984. You can build it for macOS, Linux and Windows with one command.

In the `ghostplay` folder that you cloned above:

```sh
go run ./games/godash
```

The terminal must be at least 80x24. A larger one shows more of the cave.

<table>
<tr>
<td width="50%"><img src="docs/media/godash-magic.webp" alt="Boulders fall into a glowing magic wall and come out below it as diamonds"></td>
<td width="50%"><img src="docs/media/godash-exit.webp" alt="The player runs past a heap of diamonds into the green exit, the time that is left turns into points, and the next cave appears"></td>
</tr>
<tr>
<td align="center">A magic wall turns falling boulders into diamonds</td>
<td align="center">At the exit, the time that is left turns into points</td>
</tr>
</table>

### How GoDash is made

Read the code in [`games/godash`](games/godash) to see how to do these things in your own game:

| | |
| --- | --- |
| **Camera** | The caves are larger than the screen, and the engine's camera follows the player, in [`camera.go`](games/godash/camera.go) |
| **Rules** | Boulders, flies, amoeba, slime and magic walls follow the rules of the 1984 game. They are in [`world.go`](games/godash/world.go), separate from the drawing, and [a test](games/godash/replay_test.go) checks them with 201 recorded games |
| **Light** | The player, diamonds, flies, amoeba, magic walls, explosions and the open exit all light the cave, in [`light.go`](games/godash/light.go) |
| **Effects** | Sparks, explosions, shock waves, and a circle that closes around the player, in [`play_effects.go`](games/godash/play_effects.go), [`effects.go`](games/godash/effects.go) and [`light.go`](games/godash/light.go) |
| **Controls** | A tap is exactly one step, and holding a key keeps the player moving, although a terminal doesn't report when a key is released. See [`control.go`](games/godash/control.go) |
| **Sound** | A title theme, a music loop and 19 other sounds, in [`audio.go`](games/godash/audio.go) |
| **Caves** | Text files in the BDCFF format, in [`caves`](games/godash/caves). [`bdcff.go`](games/godash/bdcff.go) reads them |

`-cave C -level 2` starts at cave C on level 2. To play your own cave file, use `-caves <file>`.

### Package GoDash for players

```sh
./games/godash/packaging/package.sh 1.0.0
```

This builds six archives of about 10 MB each: macOS, Linux and Windows, for both Intel/AMD and ARM processors. Each one has a single executable with all caves and sounds inside. The [GoDash packaging guide](games/godash/packaging/README.md) also says what to check about the caves before you publish them.

## BomberGo: a complete game

<img src="docs/media/bombergo.webp" width="100%" alt="The BomberGo title lights up and explodes, bricks fall into a foundry, and the player runs through it and blows up enemies with bombs">

Place a bomb, get out of its way, and find the exit that is hidden under one of the bricks. A bomb that is hit by an explosion explodes too, so you can build chains of up to 10. BomberGo has 50 stages in 5 worlds, 8 types of enemies, 8 power-ups, and music for each world. It is inspired by Bomberman, a game from 1985. You can build it for macOS, Linux and Windows with one command.

There are two modes. Classic has the rules of 1985. Normal has more lives, a boss at the end of each world, a hazard in each world such as conveyor belts or ice, bombs that you can kick and throw, and points for chains.

In the `ghostplay` folder that you cloned above:

```sh
go run ./games/bombergo
```

The terminal must be at least 96x32. A larger one shows more of the arena.

<table>
<tr>
<td width="50%"><img src="docs/media/bombergo-chain.webp" alt="The player lays a line of bombs in a neon city and sets off the first one, and the explosions run through all ten"></td>
<td width="50%"><img src="docs/media/bombergo-boss.webp" alt="Thornmaw, a pink plant with teeth, takes its last hit and explodes, all bricks burn, and coins rain on the player"></td>
</tr>
<tr>
<td align="center">One bomb sets off the next, in a chain of 10</td>
<td align="center">Thornmaw, the boss of the first world, loses its last health</td>
</tr>
</table>

### How BomberGo is made

Read the code in [`games/bombergo`](games/bombergo) to see how to do these things in your own game:

| | |
| --- | --- |
| **Rules** | They run 60 times per second and don't need the engine. The rules of 1985 start in [`world.go`](games/bombergo/world.go), and the numbers of the extras are in [`tuning.go`](games/bombergo/tuning.go) |
| **Bots** | [A test](games/bombergo/bot_test.go) has a bot that looks ahead and wins stages and boss fights. Its wins are recorded, and each test run plays them again |
| **Shadows** | Bombs, flames, enemies and the player light the arena, and pillars and bricks throw soft shadows, in [`light.go`](games/bombergo/light.go) |
| **Fire** | Explosions heat up a field of small cells, and the heat rises, spreads and cools down, in [`fire.go`](games/bombergo/fire.go) |
| **Waves** | Blast waves and hot air bend the picture. It is a shader in [`warp.go`](games/bombergo/warp.go) |
| **Bosses** | 5 bosses, each with its own attack and a warning before it, in [`boss.go`](games/bombergo/boss.go) and [`boss_art.go`](games/bombergo/boss_art.go) |
| **Controls** | One key press starts a run that goes on until the way is blocked, and a turn can be pressed early. See [`control.go`](games/bombergo/control.go) |
| **Music** | All 15 tracks and jingles are notes in Go files, and [a program](games/bombergo/internal/gensounds) turns them into sound with the voices of an 8-bit console |

`-stage 12 -mode classic` starts at stage 12 in Classic. `-calm` turns off shaking and flashes.

### Package BomberGo for players

```sh
./games/bombergo/packaging/package.sh 1.0.0
```

This builds six archives of about 20 MB each: macOS, Linux and Windows, for both Intel/AMD and ARM processors. Each one has a single executable with all music and sounds inside. The [BomberGo packaging guide](games/bombergo/packaging/README.md) also says what to decide before you publish them.

## DeepGo: a complete game

<img src="docs/media/deepgo.webp" width="100%" alt="A lamplighter digs the name DeepGo into the earth and light fills it, then a red round uncovers, and the player kicks three creatures down a tunnel twice, for 1500 points each time">

Dig through the earth, dazzle creatures with your lantern, and kick them down the tunnel, so that they take others with them. While the lantern is away, you stand in the dark and can't throw again. DeepGo has 24 rounds in 4 regions and endless rounds after them, 4 types of creatures, gas that burns, heavy slabs to drop, a hidden relic in each round, and music for each region. You can build it for macOS, Linux and Windows with one command.

In the `ghostplay` folder that you cloned above:

```sh
go run ./games/deepgo
```

The terminal must be at least 80x24. At 120x42 you see the whole round.

<table>
<tr>
<td width="50%"><img src="docs/media/deepgo-fire.webp" alt="The lantern lights a column of gas, the fire burns two props, and two slabs fall on four creatures for 6000 points"></td>
<td width="50%"><img src="docs/media/deepgo-filch.webp" alt="A Filch takes the lantern on its way back and the cave gets dark, then the player touches the Filch, has the lantern again and kicks the Filch into another creature"></td>
</tr>
<tr>
<td align="center">One throw lights the gas and drops two slabs on four creatures</td>
<td align="center">A Filch takes the lantern, and the player gets it back</td>
</tr>
</table>

### How DeepGo is made

Read the code in [`games/deepgo`](games/deepgo) to see how to do these things in your own game:

| | |
| --- | --- |
| **Rules** | They run 15 times per second and don't need the engine. They start in [`world.go`](games/deepgo/world.go), and gas, fire and slabs are in [`hazard.go`](games/deepgo/hazard.go) |
| **Shadows** | The light of the lantern stops at earth and rock, and creatures throw shadows, in [`shadow.go`](games/deepgo/shadow.go) |
| **Effects** | The lantern leaves a ribbon of light, kicked creatures leave speed lines, and the end of a big chain runs at half speed, in [`play_effects.go`](games/deepgo/play_effects.go) |
| **Crumbs** | Digging throws up to 400 crumbs, which fall, pile up and are kicked aside, in [`crumbs.go`](games/deepgo/crumbs.go) |
| **Bot** | It tries its plans on copies of the world and takes the best one, in [`bot.go`](games/deepgo/bot.go). It plays on the title screen, and [a test](games/deepgo/wins_test.go) replays a recorded win for each of the 24 rounds |
| **Endless rounds** | They are made from a seed, and the bot tries each one before you get it, in [`generate.go`](games/deepgo/generate.go) |
| **Sound** | 7 pieces of music and 26 other sounds, all made by [a program](games/deepgo/internal/gensounds) from notes and numbers in Go files |
| **Rounds** | Plain text files in [`rounds`](games/deepgo/rounds). [`round.go`](games/deepgo/round.go) reads and checks them |

`-round 7` starts at round 7. To play your own rounds, use `-rounds <folder>`. `-seed 42` always gives the same endless rounds.

### Package DeepGo for players

```sh
./games/deepgo/packaging/package.sh 1.0.0
```

This builds six archives of about 10 MB each: macOS, Linux and Windows, for both Intel/AMD and ARM processors. Each one has a single executable with all rounds, music and sounds inside. The [DeepGo packaging guide](games/deepgo/packaging/README.md) has the details.

## Play more games - in your terminal...

<table>
<tr>
<td width="50%"><img src="docs/media/bird.webp" alt="Ascii Bird: a bird flies between pipes over a city while the night turns into dawn"></td>
<td width="50%"><img src="docs/media/snake.webp" alt="Ascii Snake: a glowing snake chases yams, and sparks fly when it eats one"></td>
</tr>
<tr>
<td align="center"><b>Bird</b><br><code>go run ./games/bird</code></td>
<td align="center"><b>Snake</b><br><code>go run ./games/snake</code></td>
</tr>
<tr>
<td><img src="docs/media/pong.webp" alt="Ascii Pong: two paddles, a ball with a tail of light and a boost that sets it on fire"></td>
<td><img src="docs/media/macarena.webp" alt="ASCII Macarena: five stick figures dance in spotlights below a mirror ball, with an equalizer behind them"></td>
</tr>
<tr>
<td align="center"><b>Pong</b><br><code>go run ./games/pong</code></td>
<td align="center"><b>Macarena</b><br><code>go run ./games/macarena</code></td>
</tr>
</table>

All of them have sound too. These are the goals and keys of all eight games:

| Game | Goal | Keys | Terminal size |
| --- | --- | --- | --- |
| Yam Digger | Take 3 out of 4 yams in 20 levels, shoot holes in brick walls and run from two guards | <kbd>Enter</kbd> start, arrows or <kbd>W</kbd> <kbd>A</kbd> <kbd>S</kbd> <kbd>D</kbd> run and climb, <kbd>Z</kbd> <kbd>X</kbd> shoot left and right, <kbd>C</kbd> stop, <kbd>N</kbd> skip the level and lose points, <kbd>P</kbd> pause, <kbd>Space</kbd> menu to continue or start a new game | 100x34 |
| GoDash | Dig through 40 caves, collect diamonds and get to the exit, before a boulder or a firefly gets you. Inspired by Boulder Dash (1984) | <kbd>Enter</kbd> start, arrows or <kbd>W</kbd> <kbd>A</kbd> <kbd>S</kbd> <kbd>D</kbd> move, <kbd>Shift</kbd> with <kbd>W</kbd> <kbd>A</kbd> <kbd>S</kbd> <kbd>D</kbd> or <kbd>X</kbd> before an arrow take without moving, <kbd>Tab</kbd> run mode, <kbd>C</kbd> stop, <kbd>R</kbd> give up a life, <kbd>N</kbd> next cave without the points of this one, <kbd>P</kbd> pause, <kbd>Space</kbd> menu | 80x24, larger shows more of the cave |
| BomberGo | Blow up bricks and enemies in 50 stages, find the exit and beat 5 bosses. Inspired by Bomberman (1985) | <kbd>Enter</kbd> start, arrows or <kbd>W</kbd> <kbd>A</kbd> <kbd>S</kbd> <kbd>D</kbd> run, <kbd>C</kbd> stop, <kbd>Space</kbd> bomb, <kbd>X</kbd> detonator, <kbd>Z</kbd> throw, <kbd>R</kbd> give up a life, <kbd>N</kbd> skip the stage, <kbd>P</kbd> pause, <kbd>Esc</kbd> menu | 96x32, larger shows more of the arena |
| DeepGo | Dig through the earth, dazzle creatures with your lantern and kick them down the tunnel, so that they take others with them. 24 rounds, then endless ones | <kbd>Enter</kbd> start, arrows or <kbd>W</kbd> <kbd>A</kbd> <kbd>S</kbd> <kbd>D</kbd> move and dig, <kbd>Z</kbd> throw the lantern, <kbd>C</kbd> stop, <kbd>R</kbd> give up a life, <kbd>P</kbd> pause, <kbd>Space</kbd> title, <kbd>N</kbd> new game, <kbd>E</kbd> endless mode after round 6 | 80x24, 120x42 shows the whole round |
| Bird | Fly between the pipes | <kbd>Space</kbd> start and flap, <kbd>Enter</kbd> try again | 120x40 |
| Snake | Eat 100 yams without biting yourself or the border | <kbd>Enter</kbd> start, arrows or <kbd>W</kbd> <kbd>A</kbd> <kbd>S</kbd> <kbd>D</kbd> turn | 80x24 |
| Pong | Get 10 points before the computer does | <kbd>Enter</kbd> start, <kbd>Space</kbd> serve, <kbd>↑</kbd> <kbd>↓</kbd> or <kbd>W</kbd> <kbd>S</kbd> move | 80x24 |
| Macarena | Get everybody dancing | <kbd>1</kbd> to <kbd>5</kbd> start and stop a dancer | 100x23 |

<kbd>Q</kbd> quits every game. <kbd>Ctrl</kbd>+<kbd>A</kbd> turns the sound on and off.

> [!TIP]
> Press <kbd>Ctrl</kbd>+<kbd>Q</kbd> in any game or example to see the frame rate, and <kbd>F12</kbd> to save the screen as a [REXPaint](https://www.gridsagegames.com/rexpaint/) `.xp` file.

## Explore the examples

There are 18 small programs in [`examples/`](examples). Each one is about one part of the engine, and is a good place to copy code from.

<table>
<tr>
<td width="50%"><img src="docs/media/camera.webp" alt="A UFO flies past palm trees and mountains while the camera follows it"></td>
<td width="50%"><img src="docs/media/video.webp" alt="An ASCII video of a tunnel that changes colors with the music"></td>
</tr>
<tr>
<td align="center">A camera that follows a UFO, with parallax mountains<br><code>go run ./examples/camera</code></td>
<td align="center">ASCII video with colors that follow the music<br><code>go run ./examples/video</code></td>
</tr>
<tr>
<td><img src="docs/media/particle.webp" alt="A TNT barrel explodes into colored characters"></td>
<td><img src="docs/media/canvas.webp" alt="Filled shapes, a circle with a rotating radius, flickering text and a panel"></td>
</tr>
<tr>
<td align="center">Particles. Press <kbd>Space</kbd> to blow up the TNT<br><code>go run ./examples/particle</code></td>
<td align="center">Lines, fills, circles, text and borders on a canvas<br><code>go run ./examples/canvas</code></td>
</tr>
<tr>
<td><img src="docs/media/shader.webp" alt="A lamp moves around and lights up the dots of the background"></td>
<td><img src="docs/media/slideshader.webp" alt="A block of characters slides in and out in different directions"></td>
</tr>
<tr>
<td align="center">A lamp with a custom light shader<br><code>go run ./examples/shader</code></td>
<td align="center">Slide transitions in 13 directions<br><code>go run ./examples/slideshader</code></td>
</tr>
</table>

<details>
<summary><b>The other 12 examples</b></summary>
<br>

| Command | What you see | Terminal size |
| --- | --- | --- |
| `go run ./examples/animation` | A player that walks around with synchronized step sounds | 100x40 |
| `go run ./examples/dialog` | A yes/no question, a login form and a confirmation | 100x40 |
| `go run ./examples/fonts` | Multi-line text and a FIGlet font with three kinds of spacing | 100x36 |
| `go run ./examples/heldkeys` | A ship that moves while a key is held, in terminals that report key releases | 80x24 |
| `go run ./examples/imagecarousel` | The built-in images, one at a time | 100x45 |
| `go run ./examples/imageformats` | Images from code, REXPaint files, text files and markup | 100x42 |
| `go run ./examples/layout` | Panels that are placed relative to each other | 100x40 |
| `go run ./examples/listbox` | A file chooser | 100x40 |
| `go run ./examples/preview alien` | Any built-in image, animation or video. Run it without a name for the list | depends on the image |
| `go run ./examples/sound` | A small music player | 85x11 |
| `go run ./examples/textinput` | A login panel with a username and a password | 100x40 |
| `go run ./examples/tilemapper` | A level that is built from a tile map | 80x42 |

</details>

The six examples with pictures need up to 100x50 characters. If something is cut off, make the window bigger or the font smaller.

## Write your first game

```sh
mkdir boo && cd boo
go mod init boo
go get github.com/nivanov/ghostplay
```

Save this as `main.go`. It is a complete program: a ghost that moves with the arrow keys, a sparkling title, and confetti on <kbd>Space</kbd>.

<img src="docs/media/hello.webp" width="640" alt="A ghost moves below the sparkling word BOO and throws confetti">

```go
package main

import (
	"log"

	gp "github.com/nivanov/ghostplay"
	"github.com/nivanov/ghostplay/prefabs/fonts"
	"github.com/nivanov/ghostplay/prefabs/particles"
	"github.com/nivanov/ghostplay/prefabs/shaders"
)

var (
	bgPx   = gp.NewPixelBg(' ', gp.ColorBlack, gp.ColorFromRGB(0x12101f))
	colors = []gp.Color{gp.ColorCyan1, gp.ColorHotPink, gp.ColorGold1}

	ghostImg = gp.ImageFromLines(gp.ArtLines(`
		| .---.
		|/ o o \
		||  O  |
		||     |
		|'^v^v^'
	`), func(ch rune, _, _ int) gp.Pixel { return gp.NewPixel(ch, gp.ColorWhite) }).TrimBg()
)

// ghost is a sprite that the player moves with the arrow keys.
type ghost struct{ *gp.ImageSprite }

func (g ghost) Update(ctx gp.SceneObjectContext) {
	ev, _ := ctx.KeyboardEvent()
	switch ev.Key {
	case gp.KeyLeft:
		g.SetX(g.X() - 2)
	case gp.KeyRight:
		g.SetX(g.X() + 2)
	case gp.KeyUp:
		g.SetY(g.Y() - 1)
	case gp.KeyDown:
		g.SetY(g.Y() + 1)
	}
}

func main() {
	eng, err := gp.NewEngine(gp.NewGameInfo("Boo"))
	if err != nil {
		log.Fatal(err)
	}
	defer eng.Close() // Restores the terminal.

	title := gp.NewCenteredImageSprite(
		fonts.ANSIShadow().Render("BOO!", gp.ColorHotPink).TrimBg(), gp.CenterHor,
		gp.SpriteOptions{Y: 2, Shaders: []gp.Shader{
			shaders.NewSparkleShader(shaders.SparkleOptions{Colors: colors, AutoStart: true}),
		}},
	)
	player := ghost{gp.NewImageSprite(ghostImg, gp.SpriteOptions{X: 36, Y: 13, Z: 1})}
	confetti := gp.NewParticleSprite([]gp.ParticleEmitter{
		particles.NewConfettiEmitter(
			func() (x, y int) { return player.Rect().CenterX(), player.Rect().CenterY() },
			12, // Particles per frame.
			particles.ConfettiOptions{
				MaxAge: 20, Colors: colors, BgFg: gp.ColorBlack,
				Char: func(int) rune { return gp.RandSymbol() },
			},
		),
	}, gp.ParticleSpriteOptions{})

	err = eng.StartGame(gp.NewScene("play", gp.MustDim(80, 24), bgPx,
		title, player, confetti,
		gp.NewKeySprite(func(gp.SceneObjectContext) { confetti.Reset(); confetti.Resume() }, gp.KeySpace),
		gp.NewKeySprite(gp.SceneObjectContext.ExitGame, gp.KeyLoQ, gp.KeyCtrlC),
	))
	if err != nil {
		log.Print(err)
	}
}
```

```sh
go run .
```

How the parts fit together:

- A game is a list of **scenes**, such as a title screen and a level. One is played at a time.
- A scene has **scene objects**. On each frame the engine calls `Update` on every object, and then `Render`. Most objects are ready-made sprites, and you embed one to add your own behavior, like `ghost` above.
- **Shaders** run after an object is drawn and change the characters on the screen. Attach one to a sprite, or to an off-screen sprite to change the whole frame.

When you want to see a whole game, start with [`games/snake`](games/snake), which is small, and then read [`games/yamdigger`](games/yamdigger), [`games/godash`](games/godash), [`games/bombergo`](games/bombergo) or [`games/deepgo`](games/deepgo). To browse the API, run `go doc -all github.com/nivanov/ghostplay | less`.

## What's in the engine

| | |
| --- | --- |
| **Graphics** | 24-bit color, a canvas with z-order, lines, shapes, fills, antialiasing and borders |
| **Sprites** | Images, labels, animations, videos, particles, speech bubbles, text inputs, list boxes and panels |
| **Shaders** | Fade, slide, shimmer, sparkle, flashlight, border, star streak and beat, plus your own |
| **Scenes** | Scene switching, collision detection, keyboard focus, layouts and tile maps |
| **Camera** | Scenes bigger than the screen, and a camera that follows any object |
| **Sound** | WAV, MP3, OGG and FLAC, many at once, with fades, loops, volume, balance and speed |
| **Keyboard** | Key presses in every terminal. Held keys and key releases are optional, in terminals with the [Kitty keyboard protocol](https://sw.kovidgoyal.net/kitty/keyboard-protocol/), such as iTerm2 and kitty |
| **Images** | REXPaint `.xp` and `.csv`, plain text, or art in your Go code |
| **Debugging** | A log file for each game in `~/.ghostplay`, an FPS overlay and screenshots |

These assets are in the module, so you can start without drawing anything:

- **277 FIGlet fonts** in [`prefabs/fonts`](prefabs/fonts)
- **68 images and 16 animations** in [`prefabs/images`](prefabs/images)
- **Shaders, confetti, a video and intro scenes** in the other folders of [`prefabs`](prefabs)

## Requirements

- Go 1.27 or newer. You don't need a C compiler, because GhostPlay builds without cgo on macOS, Linux and Windows.
- A terminal with 24-bit color. If yours has only 256 colors, set `GHOSTPLAY_FORCE_8BIT_COLOR=true`.
- An audio device is optional. Without one the games run silently.

## Development

```sh
gofmt -l .
go vet ./...
go test ./...
```

GhostPlay is a Go port of CosPlay, a [game engine for Scala 3](https://cosplayengine.com). 

## License

[Apache 2.0](LICENSE). Copyright (C) 2027 Rowan Games, Inc.
