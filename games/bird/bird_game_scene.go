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
	"strconv"
	"sync/atomic"
	"time"
	"unicode"

	"github.com/nivanov/ghostplay"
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
	birdX, birdY = 15, 5
	birdW, birdH = 5, 3
	jump         = 5
	gravity      = 0.2
	initDelta    = 0.4
	noPipeX      = 60 // Value of closestPipeX when no pipe is ahead.

	buildMinW, buildMaxW     = 4, 10
	buildMinH, buildMaxH     = 6, 13
	buildGapMin, buildGapMax = -4, 4
	buildSpeed               = 7 // Buildings move one column each buildSpeed frames.
	grassSpeed               = 3
	brickW, brickH           = 5, 3
	pipeW                    = 5 // Width of a pipe as drawn.
)

var (
	// The grays from 3 to 7 with more blue.
	buildColors = []ghostplay.Color{
		ghostplay.NewColor(51, 51, 86),
		ghostplay.NewColor(68, 68, 103),
		ghostplay.NewColor(85, 85, 120),
		ghostplay.NewColor(102, 102, 137),
		ghostplay.NewColor(119, 119, 154),
	}
	sparkleColors = []ghostplay.Color{
		ghostplay.ColorDarkGreen, ghostplay.ColorDarkOrange, ghostplay.ColorDarkGoldenRod,
		ghostplay.ColorBlue, ghostplay.ColorRed,
	}

	pipeBg = ghostplay.ColorFromRGB(0x4C338F)
	pipePx = ghostplay.NewPixelBg('|', pipeBg, pipeBg)
	wallPx = ghostplay.NewPixelBg(' ', ghostplay.ColorBlack, ghostplay.ColorGray6)
	// The tag marks the windows for the sparkle shader.
	winPx = ghostplay.NewPixelBg('.', ghostplay.ColorX11AntiqueWhite, ghostplay.ColorGray6).WithTag(1)

	birdImg = ghostplay.ImageFromLines(ghostplay.ArtLines(`
		| \\
		|( ^)>
		| //
		| //
		|( -)>
		| \\
	`), func(ch rune, _, _ int) ghostplay.Pixel {
		if ch == '^' || ch == '-' {
			return ghostplay.NewPixel(ch, c1)
		}
		return ghostplay.NewPixel(ch, c4)
	})

	brickImg = ghostplay.ImageFromLines(ghostplay.ArtLines(`
		|^^"^^
		|___[_
		|_[___
	`), func(ch rune, _, _ int) ghostplay.Pixel {
		switch ch {
		case '^':
			return ghostplay.NewPixelBg('^', ghostplay.ColorDarkGreen, ghostplay.ColorGreenYellow)
		case '"':
			return ghostplay.NewPixelBg('@', ghostplay.ColorGray3, ghostplay.ColorGreenYellow)
		case '{':
			return ghostplay.NewPixelBg('[', ghostplay.ColorSandyBrown, ghostplay.ColorDarkOrange3)
		case '-':
			return ghostplay.NewPixelBg('_', ghostplay.ColorDarkOrange3, ghostplay.ColorDarkOrange3)
		default:
			return ghostplay.NewPixelBg(ch, ghostplay.ColorMaroon, ghostplay.ColorDarkOrange3)
		}
	})

	lostFrame = ghostplay.ColorFromRGB(0xF360F6)
	lostImg   = ghostplay.ImageFromLines(ghostplay.ArtLines(`
		|**********************************
		|**                              **
		|**    TRY AGAIN :-)             **
		|**    -------------             **
		|**                              **
		|**    [ENTER]   Restart         **
		|**    [Q]       Quit            **
		|**                              **
		|**    [CTRL+A]  Audio On/OFF    **
		|**    [CTRL+Q]  FPS Overlay     **
		|**                              **
		|**********************************
	`), func(ch rune, _, _ int) ghostplay.Pixel {
		switch {
		case ch == '*':
			return ghostplay.NewPixelBg(' ', lostFrame, lostFrame)
		case unicode.IsLetter(ch) || ch == '/':
			return ghostplay.NewPixelBg(ch, c4, blueBlack)
		default:
			return ghostplay.NewPixelBg(ch, c3, blueBlack)
		}
	})
)

func scoreImage(score int) *ghostplay.Image {
	return fonts.Big().Render(strconv.Itoa(score), c1).TrimBg()
}

// gameScene is where the bird flies.
type gameScene struct {
	*ghostplay.BaseScene
	snd *audio

	frames     int64 // Frames on which the bird was updated, also in earlier rounds.
	vel, delta float32
	dead       bool
	score      int
	// fallen is set when the sounds of a crash have ended, on another goroutine, or without audio
	// right after the crash.
	fallen atomic.Bool

	pipeWidth, pipeGapHeight     int // pipeWidth is used only for collisions.
	closestPipeX, closestPipeCut int // Left side and lower end of the gap of the next pipe.

	bird     *bird
	scoreSpr *ghostplay.ImageSprite
	lostSpr  *lostSprite
	confetti *ghostplay.ParticleSprite
	sparkle  *sparkleShader
	fadeIn   *shaders.SlideInShader
	lostIn   *shaders.SlideInShader
}

func newGameScene(snd *audio) (*gameScene, error) {
	frames, err := birdImg.Split(birdW, birdH)
	if err != nil {
		return nil, err
	}
	s := &gameScene{
		snd:           snd,
		delta:         initDelta,
		pipeWidth:     pipeW,
		pipeGapHeight: 15,
		closestPipeX:  noPipeX,
		sparkle:       &sparkleShader{sparkles: map[string][]sparkle{}},
	}
	slide := func(dir shaders.SlideDirection, entireFrame bool) *shaders.SlideInShader {
		return shaders.NewSlideInShader(dir, ghostplay.DurationShaderOptions{
			EntireFrame: entireFrame,
			Duration:    time.Second,
			BgPx:        gameBgPx,
			Balance:     ghostplay.SigmoidBalance,
			AutoStart:   true,
		})
	}
	s.fadeIn = slide(shaders.SlideCentrifugal, true)
	s.lostIn = slide(shaders.SlideLeftToRight, false)

	s.bird = &bird{
		AnimationSprite: ghostplay.NewAnimationSprite([]ghostplay.Animation{
			ghostplay.NewFilmStrip("ani", 100*time.Millisecond, ghostplay.LoopForward, frames...),
		}, "ani", ghostplay.SpriteOptions{ID: "bird", X: birdX, Y: birdY, Z: 10}),
		scene: s,
	}
	s.scoreSpr = ghostplay.NewImageSpriteFunc(scoreImage(0), func(c *ghostplay.Canvas) (x, y int) {
		return c.Width()/2 - 3, 0
	}, ghostplay.SpriteOptions{ID: "score", Z: 1})
	s.lostSpr = &lostSprite{
		ImageSprite: ghostplay.NewImageSprite(lostImg, ghostplay.SpriteOptions{
			Z:       3,
			Shaders: []ghostplay.Shader{s.lostIn, newBorder(false, 3)},
		}),
		scene: s,
	}
	s.lostSpr.SetVisible(false)

	colors := sceneColors()
	for i, c := range colors {
		colors[i] = c.TransformHSB(1, 1.2, 1)
	}
	s.confetti = ghostplay.NewParticleSprite([]ghostplay.ParticleEmitter{
		particles.NewConfettiEmitter(func() (x, y int) {
			r := s.scoreSpr.Rect()
			return r.CenterX(), r.CenterY()
		}, 11, particles.ConfettiOptions{
			MaxAge: 15,
			Colors: colors,
			BgFg:   origBlue,
			Char:   func(int) rune { return ghostplay.Rand([]rune("oO0Xx")) },
		}),
	}, ghostplay.ParticleSpriteOptions{})

	s.BaseScene = ghostplay.NewScene("play", ghostplay.Dim{}, gameBgPx,
		newQuitSprite(),
		ghostplay.NewKeySprite(func(ghostplay.SceneObjectContext) { s.toggleAudio() }, ghostplay.KeyCtrlA),
		// The shaders are applied to the entire screen.
		ghostplay.NewOffScreenSprite("", []ghostplay.Shader{s.fadeIn, newBorder(true, 5), newStars(-0.3, 1)}),
		s.bird,
		s.scoreSpr,
		s.lostSpr,
		s.confetti,
	)
	return s, nil
}

func (s *gameScene) OnActivate() {
	if s.snd.on {
		s.startMusic()
	}
}

func (s *gameScene) OnDeactivate() {
	if s.snd.on {
		s.stopMusic()
	}
}

func (s *gameScene) startMusic() { s.snd.playBg.Loop(2 * time.Second) }
func (s *gameScene) stopMusic()  { s.snd.playBg.Stop(500 * time.Millisecond) }

func (s *gameScene) toggleAudio() {
	s.snd.on = !s.snd.on
	if s.snd.on {
		s.startMusic()
	} else {
		s.stopMusic()
	}
}

// kill ends the round. The bird gets the vertical velocity vel. If it hit a pipe, it is moved to
// the pipe.
//
// The "try again" dialog appears after the sounds of the crash, or on the next frame without audio.
func (s *gameScene) kill(vel float32, pipe bool) {
	s.dead = true
	if s.snd.on {
		s.stopMusic()
		fall := s.snd.fall
		s.snd.hit.PlayFunc(200*time.Millisecond, func(*ghostplay.Sound) {
			fall.PlayFunc(0, func(*ghostplay.Sound) { s.fallen.Store(true) })
		})
	} else {
		s.fallen.Store(true)
	}
	s.delta = initDelta
	s.vel = vel
	if pipe {
		s.bird.SetX(s.closestPipeX - s.pipeWidth + 2)
	}
}

func (s *gameScene) showLost() {
	s.lostSpr.SetVisible(true)
	s.lostIn.Start()
	s.bird.SetVisible(false)
	if s.snd.on {
		s.snd.lost.Play(0)
	}
}

func (s *gameScene) restart(ctx ghostplay.SceneObjectContext) {
	if s.snd.on {
		s.snd.lost.Stop(250 * time.Millisecond)
	}
	for _, obj := range ctx.ObjectsWithAnyTag("building", "grass", "pipe") {
		ctx.DeleteObject(obj.ID())
	}

	ctx.RunNextFrame(func(ghostplay.SceneObjectContext) { s.closestPipeX, s.closestPipeCut = noPipeX, 0 })
	s.vel = 0
	s.delta = initDelta
	s.score = 0
	s.scoreSpr.SetImage(scoreImage(0))

	s.lostSpr.SetVisible(false)
	s.fadeIn.Start()

	s.bird.SetXY(birdX, 10)
	s.bird.SetVisible(true)

	if s.snd.on {
		s.startMusic()
	}

	// The bird must not come to life in the middle of a frame.
	ctx.RunNextFrame(func(ghostplay.SceneObjectContext) { s.dead = false })
}

// bird is the sprite of the player. Its update also runs the game: it moves the bird, checks for
// collisions, adds the scenery and sets the difficulty.
type bird struct {
	*ghostplay.AnimationSprite
	scene *gameScene
}

func (b *bird) Update(ctx ghostplay.SceneObjectContext) {
	b.AnimationSprite.Update(ctx)
	s := b.scene
	s.frames++
	if s.fallen.Swap(false) {
		s.showLost()
	}
	if s.dead {
		return
	}
	if s.frames > ghostplay.FPS { // Give it a second.
		b.fly(ctx)
	}
	b.collide(ctx.Canvas().Height())
	s.spawn(ctx)
	s.setDifficulty()
}

func (b *bird) fly(ctx ghostplay.SceneObjectContext) {
	s := b.scene
	if ev, ok := ctx.KeyboardEvent(); ok {
		switch ev.Key {
		case ghostplay.KeyLoW, ghostplay.KeyUp, ghostplay.KeySpace:
			s.vel = -jump
			s.delta = 0.6
		}
	}
	s.vel += s.delta
	if s.vel <= 0 {
		b.SetY(b.Y() - 1)
		s.vel++
	} else {
		b.SetY(b.Y() + int(float32(gravity*s.vel)))
		s.delta += 0.001
	}
}

// collide kills the bird if it touches a pipe or leaves the screen of the given height.
func (b *bird) collide(height int) {
	s := b.scene
	x, y := b.X(), b.Y()
	atPipe := x+birdW >= s.closestPipeX && x <= s.closestPipeX+s.pipeWidth-1
	switch {
	case y+birdH >= s.closestPipeCut && atPipe: // Bottom pipe.
		s.kill(0, true)
	case y <= s.closestPipeCut-s.pipeGapHeight && atPipe: // Top pipe.
		s.kill(0, true)
	case y <= 0:
		s.kill(5, false)
	case y >= height:
		s.kill(0, false)
	}
}

// spawn adds buildings, grass and pipes when there are not enough of them.
func (s *gameScene) spawn(ctx ghostplay.SceneObjectContext) {
	w, h := ctx.Canvas().Width(), ctx.Canvas().Height()

	exp := w/buildMaxW + buildMaxW // Enough to fill the screen.
	if n := len(ctx.ObjectsWithAnyTag("building")); n < exp {
		for i := n; i <= exp; i++ {
			ctx.AddObject(s.newBuilding(
				ghostplay.RandInt(buildMinW, buildMaxW),
				ghostplay.RandInt(buildMinH, buildMaxH),
				i*buildMaxW+ghostplay.RandInt(buildGapMin, buildGapMax),
			))
		}
	}

	exp = w/brickW + 1
	if n := len(ctx.ObjectsWithAnyTag("grass")); n < exp {
		for i := n; i <= exp; i++ {
			ctx.AddObject(s.newGrass(i*brickW, h-brickH))
		}
	}

	spacing := w / 2
	exp = w / spacing * 2
	if n := len(ctx.ObjectsWithAnyTag("pipe")); n < exp {
		for i := n; i <= exp; i++ {
			ctx.AddObject(s.newPipe(w + spacing*i))
		}
	}
}

// setDifficulty makes the pipes harder to pass at some scores.
func (s *gameScene) setDifficulty() {
	switch s.score {
	case 0:
		s.pipeWidth, s.pipeGapHeight = 5, 15
	case 5:
		s.pipeWidth, s.pipeGapHeight = 6, 13
	case 10:
		s.pipeWidth, s.pipeGapHeight = 10, 10
	case 15:
		s.pipeWidth, s.pipeGapHeight = 13, 7
	}
}

// newBuilding returns a building that stands at the bottom of the screen and moves to the left.
func (s *gameScene) newBuilding(width, height, x int) ghostplay.SceneObject {
	col := ghostplay.Rand(buildColors)
	wall := ghostplay.SolidPixel(wallPx.WithBg(col))
	win := ghostplay.SolidPixel(winPx.WithBg(col))
	return ghostplay.NewCanvasSprite("", func(ctx ghostplay.SceneObjectContext) {
		c := ctx.Canvas()
		y := c.Height() - height
		// The building ends above the grass, which would be hidden by it otherwise.
		bottom := c.Height() - brickH - 1
		for _, wx := range []int{x, x + width} {
			c.DrawLine(ghostplay.Int2{X: wx, Y: y}, ghostplay.Int2{X: wx, Y: bottom}, 1, wall)
		}
		for wy := y; wy <= min(y+height, bottom); wy++ {
			c.DrawLine(ghostplay.Int2{X: x + 1, Y: wy}, ghostplay.Int2{X: x + width - 1, Y: wy}, 1, win)
		}
		if ctx.Frame()%buildSpeed == 0 && !s.dead {
			x--
			if x <= -width {
				ctx.DeleteObject(ctx.ID())
			}
		}
	}, []ghostplay.Shader{s.sparkle}, "building")
}

// newPipe returns a pair of pipes with a gap between them. It moves to the left, and adds a point
// when it passes the bird.
func (s *gameScene) newPipe(x int) ghostplay.SceneObject {
	finished := false
	gapY := -1
	col := ghostplay.Rand(ghostplay.ColorsX11All).Darker(0.5)
	return ghostplay.NewCanvasSprite("", func(ctx ghostplay.SceneObjectContext) {
		c := ctx.Canvas()
		if gapY == -1 {
			gapY = ghostplay.RandInt(12, c.Height()-3)
		}
		if !s.dead {
			x--
		}
		if x+pipeW <= 0 {
			ctx.DeleteObject(ctx.ID())
		}
		if !finished && x <= s.bird.X() {
			finished = true
			s.closestPipeX, s.closestPipeCut = noPipeX, 0
			s.score++
			s.scoreSpr.SetImage(scoreImage(s.score))
			s.confetti.Reset()
			s.confetti.Resume()
			if s.snd.on {
				s.snd.pass.Play(0)
			}
		}
		if !finished && x <= s.closestPipeX {
			s.closestPipeX, s.closestPipeCut = x, gapY
		}
		for a := range pipeW - 1 {
			bg := col.Lighter(float32(a) / 20)
			px := ghostplay.SolidPixel(pipePx.WithFg(bg.Darker(0.3)).WithBg(bg))
			px1 := x + a
			c.DrawLine(ghostplay.Int2{X: px1, Y: gapY}, ghostplay.Int2{X: px1, Y: c.Height()}, 2, px)
			c.DrawLine(ghostplay.Int2{X: px1, Y: gapY - s.pipeGapHeight}, ghostplay.Int2{X: px1}, 2, px)
		}
	}, nil, "pipe")
}

// grass is a piece of the ground that moves to the left.
type grass struct {
	*ghostplay.ImageSprite
	scene *gameScene
}

func (s *gameScene) newGrass(x, y int) *grass {
	return &grass{
		ImageSprite: ghostplay.NewImageSprite(brickImg, ghostplay.SpriteOptions{
			X: x, Y: y, Z: 1, Tags: []string{"grass"},
		}),
		scene: s,
	}
}

func (g *grass) Update(ctx ghostplay.SceneObjectContext) {
	g.ImageSprite.Update(ctx)
	if ctx.Frame()%grassSpeed == 0 && !g.scene.dead {
		g.SetX(g.X() - 1)
		if g.X() <= -brickW {
			ctx.DeleteObject(ctx.ID())
		}
	}
	g.SetY(ctx.Canvas().Height() - brickH)
}

// lostSprite is the "try again" dialog.
type lostSprite struct {
	*ghostplay.ImageSprite
	scene *gameScene
}

func (l *lostSprite) Update(ctx ghostplay.SceneObjectContext) {
	if !l.scene.dead || !l.IsVisible() {
		return
	}
	c := ctx.Canvas()
	l.SetXY(c.Width()/2-lostImg.Width()/2, c.Height()/2-lostImg.Height()/2)
	if ctx.IsKeyPressed(ghostplay.KeyEnter) {
		l.scene.restart(ctx)
	}
}

type sparkle struct {
	x, y   int
	fg, bg ghostplay.Color
}

// sparkleShader lights up some windows of the buildings in random colors.
type sparkleShader struct {
	sparkles map[string][]sparkle // By ID of the building.
}

// Render implements [ghostplay.Shader].
func (sh *sparkleShader) Render(ctx ghostplay.SceneObjectContext, objRect ghostplay.Rect, inCamera bool) {
	if !ctx.IsVisible() || !inCamera {
		return
	}
	canv := ctx.Canvas()
	if ctx.Frame()%buildSpeed == 0 {
		clear(sh.sparkles)
	}
	set := sh.sparkles[ctx.ID()]
	if len(set) == 0 {
		for y := objRect.Y; y <= objRect.YMax(); y++ {
			for x := objRect.X; x <= objRect.XMax(); x++ {
				if !canv.Rect().Contains(x, y) {
					continue
				}
				px := canv.ZPixel(x, y).Px
				if px.Tag == 1 && ghostplay.RandFloat(0, 1) < 0.02 {
					bg, _ := px.Bg()
					set = append(set, sparkle{x, y, ghostplay.Rand(sparkleColors), bg})
				}
			}
		}
		sh.sparkles[ctx.ID()] = set
	}
	for _, s := range set {
		canv.DrawPixel(ghostplay.NewPixelBg('.', s.fg, s.bg), s.x, s.y, 1)
	}
}
