<div align="center">

<img src="docs/media/hero.webp" width="100%" alt="The GhostPlay logo in ASCII art with three floating ghosts and a starry background">

**Write games that run in the terminal: sprites, shaders, particles, cameras and sound, all in Go.**

[![Go 1.27+](https://img.shields.io/badge/Go-1.27%2B-00ADD8?style=flat-square&logo=go&logoColor=white)](go.mod)
[![No cgo](https://img.shields.io/badge/cgo-not%20needed-b79cff?style=flat-square)](#requirements)
[![License: Apache 2.0](https://img.shields.io/badge/license-Apache%202.0-ff7ac6?style=flat-square)](LICENSE)

[Games](#games) · [Engine](#the-engine) · [Your first game](#write-your-first-game) · [Keys](games/README.md#goals-and-keys) · [Guide for agents](AGENTS.md)

</div>

Every picture on this page is a grid of colored characters that the engine draws 30 times per second. Click a game to see more of it and how it's made.

## Games

```sh
git clone https://github.com/nivanov/ghostplay.git
cd ghostplay
go run ./games/gobrothers
```

Make the terminal at least 96x41 first, and turn the sound up.

<table>
<tr>
<td width="50%" valign="top">
<a href="games/gobrothers/README.md"><img src="docs/media/gobrothers.webp" width="100%" alt="The GoBrothers title, then Pip collects chimes, jumps between rooftop lifts and pulls a lever to drop an icy bridge beneath a Warden"></a>
<br><b><a href="games/gobrothers/README.md">GoBrothers</a></b><br>
Run and jump through 32 levels in 8 worlds to recover the stolen bells. Inspired by Super Mario Bros. (1985).
<br><code>go run ./games/gobrothers</code>
</td>
<td width="50%" valign="top">
<a href="games/squallgo/README.md"><img src="docs/media/squallgo.webp" width="100%" alt="Lightning writes the SquallGo title, then a skiff shoots creatures over a dark city and strikes the boss of the last stage, a large eye, with a bolt"></a>
<br><b><a href="games/squallgo/README.md">SquallGo</a></b><br>
Shoot the creatures of a thunderstorm and turn their sparks into chain lightning. 30 stages with 5 bosses, then endless ones.
<br><code>go run ./games/squallgo</code>
</td>
</tr>
<tr>
<td width="50%" valign="top">
<a href="games/yamdigger/README.md"><img src="docs/media/yamdigger.webp" width="100%" alt="The Yam Digger title explodes, a cave with lakes of lava opens, and the player climbs, takes yams and shoots bricks while two guards follow"></a>
<br><b><a href="games/yamdigger/README.md">Yam Digger</a></b><br>
Take the yams, shoot through brick walls and run from two guards in caves full of lava. 20 levels.
<br><code>go run ./games/yamdigger</code>
</td>
<td width="50%" valign="top">
<a href="games/godash/README.md"><img src="docs/media/godash.webp" width="100%" alt="The GoDash title explodes, a blue cave uncovers, and the player digs to a butterfly, drops a boulder on it and collects the diamonds that it turns into"></a>
<br><b><a href="games/godash/README.md">GoDash</a></b><br>
Dig for diamonds below falling boulders, and get out before the time is up. 40 caves.
<br><code>go run ./games/godash</code>
</td>
</tr>
<tr>
<td width="50%" valign="top">
<a href="games/bombergo/README.md"><img src="docs/media/bombergo.webp" width="100%" alt="The BomberGo title lights up and explodes, bricks fall into a foundry, and the player runs through it and blows up enemies with bombs"></a>
<br><b><a href="games/bombergo/README.md">BomberGo</a></b><br>
Blow up a maze of bricks with chains of bombs. 50 stages in 5 worlds, each with a boss.
<br><code>go run ./games/bombergo</code>
</td>
<td width="50%" valign="top">
<a href="games/deepgo/README.md"><img src="docs/media/deepgo.webp" width="100%" alt="A lamplighter digs the name DeepGo into the earth and light fills it, then a red round uncovers, and the player kicks three creatures down a tunnel twice, for 1500 points each time"></a>
<br><b><a href="games/deepgo/README.md">DeepGo</a></b><br>
Dazzle creatures with your lantern and kick them down dark tunnels. 24 rounds, then endless ones.
<br><code>go run ./games/deepgo</code>
</td>
</tr>
</table>

And four small ones:

<table>
<tr>
<td width="25%" align="center"><a href="games/bird"><img src="docs/media/bird.webp" width="100%" alt="Ascii Bird: a bird flies between pipes over a city while the night turns into dawn"></a><br><b><a href="games/bird">Bird</a></b></td>
<td width="25%" align="center"><a href="games/snake"><img src="docs/media/snake.webp" width="100%" alt="Ascii Snake: a glowing snake chases yams, and sparks fly when it eats one"></a><br><b><a href="games/snake">Snake</a></b></td>
<td width="25%" align="center"><a href="games/pong"><img src="docs/media/pong.webp" width="100%" alt="Ascii Pong: two paddles, a ball with a tail of light and a boost that sets it on fire"></a><br><b><a href="games/pong">Pong</a></b></td>
<td width="25%" align="center"><a href="games/macarena"><img src="docs/media/macarena.webp" width="100%" alt="ASCII Macarena: five stick figures dance in spotlights below a mirror ball, with an equalizer behind them"></a><br><b><a href="games/macarena">Macarena</a></b></td>
</tr>
</table>

All ten have sound. The [goals, keys and terminal sizes](games/README.md#goals-and-keys) are in one table.

## The engine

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

The module also has [277 FIGlet fonts](prefabs/fonts), [68 images and 16 animations](prefabs/images), and ready-made [shaders](prefabs/shaders), [particles](prefabs/particles) and [intro scenes](prefabs/scenes), so you can start without drawing anything. Each folder in [`examples`](examples) is a small program for one part of the engine.

## Write your first game

<img src="docs/media/hello.webp" width="640" alt="A ghost moves below the sparkling word BOO and throws confetti">

This ghost moves with the arrow keys and throws confetti on <kbd>Space</kbd>. It is one file:

```sh
mkdir boo && cd boo
go mod init boo
go get github.com/nivanov/ghostplay
```

<details>
<summary><b>Show main.go</b></summary>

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

</details>

Save it as `main.go` and start it with `go run .`

A game is a list of **scenes**, and a scene has **objects**. On each frame the engine calls `Update` on every object of the current scene, and then `Render`. Most objects are ready-made sprites, and you embed one to add your own behavior. **Shaders** run after an object is drawn and change the characters on the screen.

Next, read [`games/snake`](games/snake), which is small. To browse the API, run `go doc -all github.com/nivanov/ghostplay | less`.

## Requirements

- Go 1.27 or newer. You don't need a C compiler, because GhostPlay builds without cgo on macOS, Linux and Windows.
- A terminal with 24-bit color. If yours has only 256 colors, set `GHOSTPLAY_FORCE_8BIT_COLOR=true`.
- An audio device is optional. Without one the games run silently.

GhostPlay is a Go port of CosPlay, a [game engine for Scala 3](https://cosplayengine.com).

## License

[Apache 2.0](LICENSE). Copyright (C) 2027 Rowan Games, Inc.
