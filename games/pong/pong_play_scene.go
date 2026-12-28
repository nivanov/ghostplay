/*
 * Licensed to the Apache Software Foundation (ASF) under one or more
 * contributor license agreements.  See the NOTICE file distributed with
 * this work for additional information regarding copyright ownership.
 * The ASF licenses this file to You under the Apache License, Version 2.0
 * (the "License"); you may not use this file except in compliance with
 * the License.  You may obtain a copy of the License at
 *
 *      https://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package main

import (
	"math"
	"math/rand/v2"
	"runtime"
	"strconv"
	"time"
	"unicode"

	"github.com/nivanov/ghostplay"
	"github.com/nivanov/ghostplay/games/palette"
	"github.com/nivanov/ghostplay/prefabs/fonts"
	"github.com/nivanov/ghostplay/prefabs/particles"
	"github.com/nivanov/ghostplay/prefabs/shaders"
)

/*
   ______________              ___________________
   __  ____/__  /________________  /___  __ \__  /_____ _____  __
   _  / __ __  __ \  __ \_  ___/  __/_  /_/ /_  /_  __ `/_  / / /
   / /_/ / _  / / / /_/ /(__  )/ /_ _  ____/_  / / /_/ /_  /_/ /
   \____/  /_/ /_/\____//____/ \__/ /_/     /_/  \__,_/ _\__, /
                                                        /____/

                    2D ASCII GAME ENGINE FOR GO
                     (C) 2027 Rowan Games, Inc.
                        All rights reserved.
*/

const (
	winScore       = 10
	playerSpeed    = 1.2 // In rows per frame, while a key is held down.
	playerStep     = 1.0 // In rows, for a single key press.
	boostFactor    = 1.5
	npcReactChance = 0.95 // How often the computer moves its paddle.
	boostZ         = 10
)

// speeds are the speeds of the ball and of the paddle of the computer. Both get faster with each
// point of the player.
type speeds struct{ ball, npc float64 }

var (
	initSpeeds = speeds{ball: 0.9, npc: 0.7}
	speedUp    = speeds{ball: 0.05, npc: 0.06}
)

func init() {
	if runtime.GOOS == "windows" {
		initSpeeds = speeds{ball: 0.8, npc: 0.6}
		speedUp = speeds{ball: 0.045, npc: 0.045}
	}
}

var (
	ballImg = ghostplay.ImageFromLines([]string{
		" _ ",
		"(_)",
	}, func(ch rune, _, _ int) ghostplay.Pixel { return ghostplay.NewPixel(ch, palette.C1) }).TrimBg()

	serveImg = dialogImage(`
		|+------------------------------+
		||                              |
		||    PLAYER 1 READY            |
		||    ==============            |
		||                              |
		||    [SPACE]   Serve Ball      |
		||    [CTRL&A]  Audio On/Off    |
		||    [CTRL&Q]  FPS Overlay     |
		||    [Q]       Quit            |
		||                              |
		|+______________________________+
	`)
	lostImg = dialogImage(`
		|+------------------------------+
		||                              |
		||    YOU LOST :-(              |
		||    ============              |
		||                              |
		||    [SPACE]   Continue        |
		||    [CTRL&A]  Audio On/Off    |
		||    [CTRL&Q]  FPS Overlay     |
		||    [Q]       Quit            |
		||                              |
		|+______________________________+
	`)
	wonImg = dialogImage(`
		|+------------------------------+
		||                              |
		||    YOU WON 8-)               |
		||    ===========               |
		||                              |
		||    [SPACE]   Continue        |
		||    [CTRL&A]  Audio On/Off    |
		||    [CTRL&Q]  FPS Overlay     |
		||    [Q]       Quit            |
		||                              |
		|+______________________________+
	`)
)

// dialogImage returns the image of a dialog. A '+' is a corner, and a '&' is drawn as a '+' in the
// color of the text.
func dialogImage(art string) *ghostplay.Image {
	return ghostplay.ImageFromLines(ghostplay.ArtLines(art), func(ch rune, _, _ int) ghostplay.Pixel {
		switch {
		case unicode.IsLetter(ch):
			return ghostplay.NewPixel(ch, palette.C4)
		case ch == '+':
			return ghostplay.NewPixel(ch, palette.C1)
		case ch == '&':
			return ghostplay.NewPixel('+', palette.C4)
		default:
			return ghostplay.NewPixel(ch, palette.C2)
		}
	}).TrimBg()
}

func scoreImage(score int) *ghostplay.Image {
	return fonts.Big().Render(strconv.Itoa(score), palette.C4).TrimBg()
}

// playScene is the game. It starts over each time it is activated.
type playScene struct {
	*ghostplay.BaseScene
	snd     *audio
	speeds  speeds
	playing bool // Whether the ball is moving. If not, the player has to serve, or the game is over.
	over    bool

	player, npc      *paddle
	ball             *ball
	boost            *ghostplay.ImageSprite // Announces a boost.
	serve, won, lost *dialog
}

func newPlayScene(snd *audio) *playScene {
	s := &playScene{
		snd:   snd,
		serve: newDialog(serveImg),
		won:   newDialog(wonImg),
		lost:  newDialog(lostImg),
	}
	s.player = newPaddle(s, "player", palette.C5, playerMove, func(c *ghostplay.Canvas, img *ghostplay.Image) int {
		return (c.Width() - img.Width()) / 4
	})
	s.npc = newPaddle(s, "npc", palette.C3, s.npcMove, func(c *ghostplay.Canvas, img *ghostplay.Image) int {
		return c.Width() - img.Width() - (c.Width()/4 - 1)
	})
	s.ball = newBall(s)

	boostImg := fonts.Rectangles().Render("boost", palette.C1).TrimBg()
	s.boost = ghostplay.NewImageSpriteFunc(boostImg, func(c *ghostplay.Canvas) (x, y int) {
		return (c.Width() - boostImg.Width()) / 2, c.Height() - boostImg.Height() - 2
	}, ghostplay.SpriteOptions{
		ID: "boost",
		Z:  boostZ,
		Shaders: []ghostplay.Shader{shaders.NewShimmerShader(shaders.ShimmerOptions{
			Colors:    palette.Colors(),
			KeyFrame:  2,
			AutoStart: true,
			Skip: func(zpx ghostplay.ZPixel, _, _ int) bool {
				return zpx.Z != boostZ || zpx.Px.Char == bgPx.Char || zpx.Px.Char == ' '
			},
		})},
	})

	net := ghostplay.NewCanvasSprite("net", func(ctx ghostplay.SceneObjectContext) {
		c := ctx.Canvas()
		x := c.Width() / 2
		px := ghostplay.SolidPixel(ghostplay.NewPixel('|', palette.C2))
		c.DrawLine(ghostplay.Int2{X: x}, ghostplay.Int2{X: x, Y: c.Height() - 1}, 5, px)
	}, nil)
	fadeIn := shaders.NewFadeInShader(ghostplay.DurationShaderOptions{
		EntireFrame: true,
		Duration:    time.Second,
		BgPx:        bgPx,
		AutoStart:   true,
	})
	s.BaseScene = ghostplay.NewScene("play", ghostplay.Dim{}, bgPx,
		newQuitSprite(),
		ghostplay.NewKeySprite(func(ghostplay.SceneObjectContext) { s.toggleAudio() }, ghostplay.KeyCtrlA),
		s.player.scoreSpr,
		s.npc.scoreSpr,
		s.player.confetti,
		s.npc.confetti,
		net,
		s.npc,
		s.player,
		s.ball,
		s.boost,
		ghostplay.NewUpdateSprite(s.control),
		s.serve,
		s.lost,
		s.won,
		ghostplay.NewOffScreenSprite("", []ghostplay.Shader{fadeIn}),
	)
	return s
}

func (s *playScene) OnActivate() {
	s.playing, s.over = false, false
	s.speeds = initSpeeds
	s.player.setScore(0)
	s.npc.setScore(0)
	s.setBoost(false)
	for _, d := range []*dialog{s.serve, s.won, s.lost} {
		d.SetVisible(false)
	}
	if s.snd.on {
		s.startMusic()
	}
}

func (s *playScene) OnDeactivate() { s.stopAudio() }

func (s *playScene) startMusic() { s.snd.music.Loop(2 * time.Second) }

func (s *playScene) stopAudio() {
	a := s.snd
	for _, snd := range []*ghostplay.Sound{a.music, a.paddle, a.wall, a.miss, a.boost, a.won, a.lost} {
		snd.Stop(0)
	}
}

func (s *playScene) toggleAudio() {
	s.snd.on = !s.snd.on
	if s.snd.on {
		s.startMusic()
	} else {
		s.stopAudio()
	}
}

// control waits for Space while the ball is not moving.
func (s *playScene) control(ctx ghostplay.SceneObjectContext) {
	space := ctx.IsKeyPressed(ghostplay.KeySpace)
	switch {
	case s.playing:
	case s.over:
		if space {
			ctx.SwitchScene("title")
		}
	default:
		// This is done on each frame, because the size of the terminal can change.
		c := ctx.Canvas()
		y := c.Height()/2 - s.player.Image().Height()/2
		s.player.moveTo(0, y)
		s.npc.moveTo(c.Width()-s.npc.Image().Width(), y)
		s.ball.moveTo(c.Width()-s.npc.Image().Width()-ballImg.Width()-3, c.Height()/2)
		s.serve.show()
		if space {
			s.serve.SetVisible(false)
			s.ball.angle = randServeAngle()
			s.playing = true
			s.snd.play(s.snd.paddle)
		}
	}
}

// setBoost turns the boost of the ball on or off.
func (s *playScene) setBoost(on bool) {
	s.ball.boost.active = on
	s.boost.SetVisible(on)
	if on {
		s.snd.play(s.snd.boost)
	} else {
		s.snd.boost.Stop(0)
	}
}

// addPoint gives a point to p, which is the player or the computer.
func (s *playScene) addPoint(p *paddle) {
	s.playing = false
	s.setBoost(false)
	s.snd.play(s.snd.miss)
	p.setScore(p.score + 1)
	p.confetti.Reset()
	p.confetti.Resume()
	if p == s.player {
		s.speeds.ball += speedUp.ball
		s.speeds.npc += speedUp.npc
	}
	if p.score < winScore {
		return
	}

	s.over = true
	dialog, snd := s.lost, s.snd.lost
	if p == s.player {
		dialog, snd = s.won, s.snd.won
	}
	dialog.show()
	s.snd.music.Stop(500 * time.Millisecond)
	if s.snd.on {
		snd.Replay(3 * time.Second)
	}
}

// playerMove returns how many rows the player moves the paddle on this frame.
func playerMove(ctx ghostplay.SceneObjectContext) float64 {
	ev, ok := ctx.KeyboardEvent()
	if !ok {
		return 0
	}
	dy := playerStep
	if ev.IsRepeated() {
		dy = playerSpeed
	}
	switch ev.Key {
	case ghostplay.KeyLoW, ghostplay.KeyUp:
		return -dy
	case ghostplay.KeyLoS, ghostplay.KeyDown:
		return dy
	default:
		return 0
	}
}

// npcMove returns how many rows the computer moves its paddle on this frame. It follows the ball, but
// sometimes it is too slow.
func (s *playScene) npcMove(ghostplay.SceneObjectContext) float64 {
	if rand.Float64() >= npcReactChance {
		return 0
	}
	ballY := float64(s.ball.Y())
	switch {
	case s.npc.y > ballY:
		return -s.speeds.npc
	case s.npc.y+float64(s.npc.Image().Height()/2) < ballY:
		return s.speeds.npc
	default:
		return 0
	}
}

// paddle is the paddle of the player or of the computer, with its score.
type paddle struct {
	*ghostplay.ImageSprite
	scene *playScene
	y     float64                                        // Exact position.
	move  func(ctx ghostplay.SceneObjectContext) float64 // Returns how many rows it moves.
	flash *paddleShader

	score    int
	scoreSpr *ghostplay.ImageSprite
	confetti *ghostplay.ParticleSprite // For a new point.
}

// newPaddle returns a paddle. scoreX returns the x-coordinate of its score.
func newPaddle(
	scene *playScene, id string, color ghostplay.Color, move func(ghostplay.SceneObjectContext) float64,
	scoreX func(*ghostplay.Canvas, *ghostplay.Image) int,
) *paddle {
	px := ghostplay.NewPixelBg(' ', ghostplay.ColorBlack, color)
	img := ghostplay.ImageFromLines([]string{"X", "X", "X", "X", "X"}, func(rune, int, int) ghostplay.Pixel { return px })
	p := &paddle{scene: scene, move: move, flash: &paddleShader{}}
	p.ImageSprite = ghostplay.NewImageSprite(img, ghostplay.SpriteOptions{
		ID:      id,
		Shaders: []ghostplay.Shader{p.flash},
	})
	p.scoreSpr = ghostplay.NewImageSpriteFunc(scoreImage(0), func(c *ghostplay.Canvas) (x, y int) {
		return scoreX(c, p.scoreSpr.Image()), 0
	}, ghostplay.SpriteOptions{})
	p.confetti = ghostplay.NewParticleSprite([]ghostplay.ParticleEmitter{
		particles.NewConfettiEmitter(func() (x, y int) {
			r := p.scoreSpr.Rect()
			return r.CenterX(), r.Height() / 2
		}, 11, particles.ConfettiOptions{
			MaxAge: 15,
			Colors: palette.Colors(),
			BgFg:   bgPx.Fg,
			Char:   func(int) rune { return ghostplay.RandDigit() },
			Z:      1,
		}),
	}, ghostplay.ParticleSpriteOptions{})
	return p
}

func (p *paddle) setScore(score int) {
	p.score = score
	p.scoreSpr.SetImage(scoreImage(score))
}

func (p *paddle) Update(ctx ghostplay.SceneObjectContext) {
	c, img := ctx.Canvas(), p.Image()
	if p == p.scene.npc {
		p.SetX(c.Width() - img.Width()) // The size of the terminal can change.
	}
	if p.scene.playing {
		p.y = min(max(p.y+p.move(ctx), 0), float64(c.Height()-img.Height()))
		p.SetY(round(p.y))
	}
}

func (p *paddle) moveTo(x, y int) {
	p.SetXY(x, y)
	p.y = float64(y)
}

// hits reports whether the paddle is at the height of a ball at y.
func (p *paddle) hits(y float64) bool {
	return y > float64(p.Y()-ballImg.Height()) && y < float64(p.Y()+p.Image().Height())
}

// hitsWithEdge reports whether the paddle hits a ball at y with its upper or lower end.
func (p *paddle) hitsWithEdge(y float64) bool {
	top, bottom := p.Y()-ballImg.Height(), p.Y()+p.Image().Height()
	switch round(y) {
	case top, top + 1, bottom - 1, bottom:
		return true
	}
	return false
}

// ball is the sprite of the ball.
type ball struct {
	*ghostplay.ImageSprite
	scene *playScene
	x, y  float64 // Exact position. It can be outside the screen.
	angle int     // Direction in degrees. 0 is to the right and 90 is up.
	boost *ballBoostShader
}

func newBall(scene *playScene) *ball {
	b := &ball{scene: scene, boost: &ballBoostShader{}}
	light := shaders.NewFlashlightShader(shaders.FlashlightOptions{
		Radius:    6,
		AutoStart: true,
		Skip:      func(zpx ghostplay.ZPixel, _, _ int) bool { return zpx.Px.Char != bgPx.Char },
	})
	b.ImageSprite = ghostplay.NewImageSprite(ballImg, ghostplay.SpriteOptions{
		ID:      "ball",
		Z:       1,
		Shaders: []ghostplay.Shader{b.boost, light},
	})
	return b
}

// randServeAngle returns a direction to the left, up or down.
func randServeAngle() int {
	if ghostplay.CoinFlip() {
		return ghostplay.RandInt(135, 160)
	}
	return ghostplay.RandInt(200, 225)
}

func (b *ball) moveTo(x, y int) {
	b.SetXY(x, y)
	b.x, b.y = float64(x), float64(y)
}

func (b *ball) Update(ctx ghostplay.SceneObjectContext) {
	s := b.scene
	if !s.playing {
		return
	}
	c := ctx.Canvas()
	w, h := float64(c.Width()), float64(c.Height())
	speed := w / h * 1.1 * s.speeds.ball
	if b.boost.active {
		speed *= boostFactor
	}
	sin, cos := math.Sincos(float64(b.angle) * math.Pi / 180)
	dx, dy := cos*speed, -sin*speed*0.7
	b.x += dx
	b.y += dy

	xMax, yMax := w-float64(ballImg.Width()), h-float64(ballImg.Height())
	paddleW := float64(s.player.Image().Width())
	switch {
	case b.x < 1 && s.player.hits(b.y):
		b.bounceOff(ctx, s.player, paddleW)
	case b.x > xMax-1 && s.npc.hits(b.y):
		b.bounceOff(ctx, s.npc, xMax-paddleW-2)
	case b.y < 0 && dy < 0 || b.y > yMax && dy > 0:
		b.angle = -b.angle
		s.snd.play(s.snd.wall)
	case b.x < 0:
		s.addPoint(s.npc)
	case b.x > w-1:
		s.addPoint(s.player)
	}
	b.SetXY(round(min(max(b.x, 0), xMax)), round(min(max(b.y, 0), yMax)))
}

// bounceOff sends the ball back from p. x is its new position.
func (b *ball) bounceOff(ctx ghostplay.SceneObjectContext, p *paddle, x float64) {
	b.x = x
	b.angle = 180 - b.angle + ghostplay.RandInt(-5, 5)
	b.scene.setBoost(p.hitsWithEdge(b.y))
	b.scene.snd.play(b.scene.snd.paddle)
	p.flash.start(ctx)
}

// dialog is a text in the center that slides in when it is shown. It is hidden at first.
type dialog struct {
	*ghostplay.CenteredImageSprite
	slideIn *shaders.SlideInShader
}

func newDialog(img *ghostplay.Image) *dialog {
	d := &dialog{slideIn: shaders.NewSlideInShader(shaders.SlideCentrifugal, ghostplay.DurationShaderOptions{
		Duration: 500 * time.Millisecond,
		BgPx:     bgPx,
		Balance:  ghostplay.SigmoidBalance,
	})}
	d.CenteredImageSprite = ghostplay.NewCenteredImageSprite(img, ghostplay.CenterBoth, ghostplay.SpriteOptions{
		Z:       6,
		Shaders: []ghostplay.Shader{d.slideIn},
	})
	d.SetVisible(false)
	return d
}

// show does nothing if the dialog is already visible.
func (d *dialog) show() {
	if !d.IsVisible() {
		d.slideIn.Start()
		d.SetVisible(true)
	}
}

func round(f float64) int { return int(math.Round(f)) }
