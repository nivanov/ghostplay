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
	"fmt"
	"math"
	"slices"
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
	winScore  = 100
	initSpeed = 0.5   // In cells per frame.
	speedUp   = 0.002 // For each yam.
)

var (
	borderPx = ghostplay.NewPixelBg(' ', palette.C1, palette.C1)
	scorePx  = ghostplay.NewPixelBg(' ', palette.C2, palette.C2)
	bodyPx   = ghostplay.NewPixelBg(' ', palette.C3, palette.C3)
	headPx   = ghostplay.NewPixelBg(' ', palette.C4, palette.C4)

	yelps = []string{"Yam", "Tasty", "Num", "Okay", "Nice", "Right", "Bam", "Wow", "Yep", "Yes"}

	wonImg = dialogImage(`
		|**********************************
		|**                              **
		|**    YOU WON :-)               **
		|**    -----------               **
		|**                              **
		|**    [SPACE]   Continue        **
		|**    [Q]       Quit            **
		|**    [CTRL+A]  Audio On/OFF    **
		|**    [CTRL+Q]  FPS Overlay     **
		|**                              **
		|**********************************
	`)
	lostImg = dialogImage(`
		|**********************************
		|**                              **
		|**    YOU LOST :-(              **
		|**    ------------              **
		|**                              **
		|**    [SPACE]   Continue        **
		|**    [Q]       Quit            **
		|**    [CTRL+A]  Audio On/OFF    **
		|**    [CTRL+Q]  FPS Overlay     **
		|**                              **
		|**********************************
	`)
)

func dialogImage(art string) *ghostplay.Image {
	return ghostplay.ImageFromLines(ghostplay.ArtLines(art), func(ch rune, _, _ int) ghostplay.Pixel {
		switch {
		case ch == '*':
			return scorePx
		case unicode.IsLetter(ch) || ch == '/':
			return ghostplay.NewPixelBg(ch, palette.C4, blueBlack)
		default:
			return ghostplay.NewPixelBg(ch, palette.C3, blueBlack)
		}
	})
}

func scoreImage(score int) *ghostplay.Image {
	return fonts.ANSIRegular().Render(fmt.Sprintf("SCORE : %d", score), palette.C3).TrimBg()
}

// playScene is one round of the game. The title scene creates a new one for each round.
type playScene struct {
	*ghostplay.BaseScene
	snd   *audio
	score int
	over  bool // Whether the round has ended, with a win or a loss.

	snake    *snake
	yam      *ghostplay.AnimationSprite
	confetti *ghostplay.ParticleSprite
	scoreSpr *ghostplay.ImageSprite
	won      *ghostplay.CenteredImageSprite
	lost     *ghostplay.CenteredImageSprite
	fadeOut  *ghostplay.FadeOutShader
}

func newPlayScene(dim ghostplay.Dim, snd *audio) *playScene {
	s := &playScene{
		snd:  snd,
		yam:  newYam(),
		won:  newDialog(wonImg),
		lost: newDialog(lostImg),
		fadeOut: ghostplay.NewFadeOutShader(ghostplay.DurationShaderOptions{
			EntireFrame: true,
			Duration:    500 * time.Millisecond,
			BgPx:        bgPx,
			OnFinish:    func(ctx ghostplay.SceneObjectContext) { ctx.DeleteAndSwitchScene("title") },
		}),
	}
	s.confetti = ghostplay.NewParticleSprite([]ghostplay.ParticleEmitter{
		particles.NewConfettiEmitter(func() (x, y int) { return s.yam.X(), s.yam.Y() }, 11, particles.ConfettiOptions{
			MaxAge: 15,
			Colors: palette.Colors(),
			BgFg:   blueBlack,
			Char:   func(int) rune { return ghostplay.Rand([]rune("oO0Xx")) },
		}),
	}, ghostplay.ParticleSpriteOptions{})
	s.scoreSpr = ghostplay.NewImageSpriteFunc(scoreImage(0), func(c *ghostplay.Canvas) (x, y int) {
		return (c.Width() - s.scoreSpr.Image().Width()) / 2, 0
	}, ghostplay.SpriteOptions{Z: 1})

	// The field is inside the border, which is 2 columns wide and 1 row high. The score is above it.
	scoreH := s.scoreSpr.Image().Height()
	field := ghostplay.RectFromPoints(
		ghostplay.Int2{X: 2, Y: scoreH + 1}, ghostplay.Int2{X: dim.Width() - 3, Y: dim.Height() - 2},
	)
	s.snake = newSnake(s, dim, field)
	s.dropYam()

	fadeIn := shaders.NewFadeInShader(ghostplay.DurationShaderOptions{
		EntireFrame: true,
		Duration:    500 * time.Millisecond,
		BgPx:        bgPx,
		AutoStart:   true,
	})
	s.BaseScene = ghostplay.NewScene("play", dim, bgPx,
		ghostplay.NewOffScreenSprite("", []ghostplay.Shader{fadeIn, s.fadeOut}),
		newQuitSprite(),
		ghostplay.NewKeySprite(func(ghostplay.SceneObjectContext) { s.toggleAudio() }, ghostplay.KeyCtrlA),
		s.scoreSpr,
		newBorder(scoreH),
		s.snake,
		s.yam,
		s.confetti,
		s.won,
		s.lost,
	)
	return s
}

func newYam() *ghostplay.AnimationSprite {
	var imgs []*ghostplay.Image
	for _, art := range []string{"oO", "OO", "Oo", "oo"} {
		imgs = append(imgs, ghostplay.ImageFromPixels(ghostplay.StyledString(art, palette.C1)))
	}
	return ghostplay.NewAnimationSprite([]ghostplay.Animation{
		ghostplay.NewFilmStrip("yam", 150*time.Millisecond, ghostplay.LoopForward, imgs...),
	}, "yam", ghostplay.SpriteOptions{
		Shaders: []ghostplay.Shader{shaders.NewShimmerShader(shaders.ShimmerOptions{
			Colors:    palette.Colors(),
			KeyFrame:  7,
			AutoStart: true,
		})},
	})
}

// newDialog returns a hidden sprite for the end of the round. It slides in when it is shown.
func newDialog(img *ghostplay.Image) *ghostplay.CenteredImageSprite {
	slideIn := shaders.NewSlideInShader(shaders.SlideLeftToRight, ghostplay.DurationShaderOptions{
		Duration:  time.Second,
		BgPx:      bgPx,
		Balance:   ghostplay.SigmoidBalance,
		AutoStart: true,
	})
	spr := ghostplay.NewCenteredImageSprite(img, ghostplay.CenterBoth, ghostplay.SpriteOptions{
		Z:       6,
		Shaders: []ghostplay.Shader{slideIn},
	})
	spr.SetVisible(false)
	return spr
}

// newBorder returns a sprite with the background of the score and the border below it.
func newBorder(scoreH int) *ghostplay.CanvasSprite {
	return ghostplay.NewCanvasSprite("", func(ctx ghostplay.SceneObjectContext) {
		c := ctx.Canvas()
		w, h := c.Width(), c.Height()
		area := ghostplay.RectFromPoints(ghostplay.Int2{Y: scoreH}, ghostplay.Int2{X: w - 1, Y: h - 1})
		px := ghostplay.SolidPixel(borderPx)
		c.DrawRect(area, 1, px)
		for _, x := range []int{1, w - 2} { // The sides are 2 columns wide.
			c.DrawLine(ghostplay.Int2{X: x, Y: scoreH}, ghostplay.Int2{X: x, Y: h - 1}, 1, px)
		}
		c.FillRect(ghostplay.NewRect(0, 0, ghostplay.MustDim(w, scoreH)), 1, ghostplay.SolidPixel(scorePx))
	}, nil)
}

func (s *playScene) OnActivate() {
	if s.snd.on {
		s.startMusic()
	}
}

func (s *playScene) OnDeactivate() { s.stopAudio() }

func (s *playScene) startMusic() { s.snd.music.Loop(2 * time.Second) }

func (s *playScene) stopAudio() {
	for _, snd := range []*ghostplay.Sound{s.snd.music, s.snd.yam, s.snd.won, s.snd.lost} {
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

// dropYam moves the yam to a random position in the field.
func (s *playScene) dropYam() {
	f := s.snake.field
	s.yam.SetXY(ghostplay.RandInt(f.X, f.XMax()-2), ghostplay.RandInt(f.Y, f.YMax()))
}

// eatYam adds a point. It returns false if this was the last yam.
func (s *playScene) eatYam(ctx ghostplay.SceneObjectContext) bool {
	s.score++
	s.scoreSpr.SetImage(scoreImage(s.score))
	if s.snd.on {
		s.snd.yam.Replay(0)
	}

	img := fonts.Chunky().Render(ghostplay.Rand(yelps)+"!", ghostplay.Rand(palette.Colors()))
	c := ctx.Canvas()
	ctx.AddObject(ghostplay.NewBubbleSprite(img, ghostplay.BubbleOptions{
		DY:       func(ghostplay.SceneObjectContext) float32 { return -0.3 },
		BgPx:     bgPx,
		Duration: time.Second,
	}, ghostplay.SpriteOptions{
		// Make sure that it fits on the screen.
		X: min(s.yam.X(), c.Width()-img.Width()-3),
		Y: min(s.yam.Y(), c.Height()-img.Height()-2),
	}))

	won := s.score == winScore
	if won {
		s.endRound(s.won, s.snd.won)
	} else {
		s.dropYam()
	}
	// The confetti is at the new position of the yam.
	s.confetti.Reset()
	s.confetti.Resume()
	return !won
}

func (s *playScene) endRound(dialog *ghostplay.CenteredImageSprite, snd *ghostplay.Sound) {
	s.over = true
	dialog.SetVisible(true)
	s.yam.SetVisible(false)
	s.snd.music.Stop(time.Second)
	if s.snd.on {
		snd.Replay(time.Second)
	}
}

// snake is the sprite of the snake. It moves in cells that are 2 columns wide and 1 row high, so that
// they look like squares.
type snake struct {
	*ghostplay.CanvasSprite
	scene  *playScene
	field  ghostplay.Rect   // Where the snake can move, in characters.
	cells  []ghostplay.Int2 // From the head to the tail.
	x, y   float32          // Exact position of the head.
	dx, dy float32          // How far the head moves on each frame. One of them is 0.
	speed  float32
	ateYam bool // Whether the snake grows on its next step.
	dead   bool
}

// newSnake returns a snake in the center that moves right or down.
func newSnake(scene *playScene, dim ghostplay.Dim, field ghostplay.Rect) *snake {
	s := &snake{
		CanvasSprite: ghostplay.NewCanvasSprite("snake", nil, nil),
		scene:        scene,
		field:        field,
		speed:        initSpeed,
	}
	x, y := (dim.Width()-1)/2/2, (dim.Height()-1)/2
	for i := 5; i >= 0; i-- {
		s.cells = append(s.cells, ghostplay.Int2{X: x + i, Y: y})
	}
	s.x, s.y = float32(s.cells[0].X), float32(s.cells[0].Y)
	if ghostplay.CoinFlip() {
		s.dx = s.speed
	} else {
		s.dy = s.speed
	}
	return s
}

func (s *snake) Update(ctx ghostplay.SceneObjectContext) {
	s.CanvasSprite.Update(ctx)
	sc := s.scene
	switch {
	case sc.over:
		if ctx.IsKeyPressed(ghostplay.KeySpace) && !sc.fadeOut.IsActive() {
			sc.snd.won.Stop(500 * time.Millisecond)
			sc.snd.lost.Stop(500 * time.Millisecond)
			sc.fadeOut.Start()
		}
	case s.hasCrashed():
		s.dead = true
		sc.endRound(sc.lost, sc.snd.lost)
	default:
		s.move(ctx)
		s.turn(ctx)
	}
}

// hasCrashed reports whether the head is on the body or on the border.
func (s *snake) hasCrashed() bool {
	if slices.Contains(s.cells[1:], s.cells[0]) {
		return true
	}
	// x is the left column of the head. The exact position can be half a cell before the drawn one.
	x, y := round(s.x*2), round(s.y)
	return x < s.field.X-1 || x > s.field.XMax()-1 || y < s.field.Y || y > s.field.YMax()
}

func (s *snake) move(ctx ghostplay.SceneObjectContext) {
	s.x += s.dx
	s.y += s.dy
	head, yam := s.cells[0], s.scene.yam
	if d := yam.X() - head.X*2; yam.Y() == head.Y && -1 <= d && d <= 1 {
		s.speed += speedUp
		if s.scene.eatYam(ctx) {
			s.ateYam = true
		}
	}
	next := ghostplay.Int2{X: round(s.x), Y: round(s.y)}
	if next == head {
		return
	}
	if !s.ateYam {
		s.cells = s.cells[:len(s.cells)-1]
	}
	s.ateYam = false
	s.cells = slices.Insert(s.cells, 0, next)
}

// turn turns the snake if the player has pressed a key. It can't go back.
func (s *snake) turn(ctx ghostplay.SceneObjectContext) {
	ev, ok := ctx.KeyboardEvent()
	if !ok {
		return
	}
	switch ev.Key {
	case ghostplay.KeyLoW, ghostplay.KeyUp:
		if s.dy == 0 {
			s.dx, s.dy = 0, -s.speed
		}
	case ghostplay.KeyLoS, ghostplay.KeyDown:
		if s.dy == 0 {
			s.dx, s.dy = 0, s.speed
		}
	case ghostplay.KeyLoA, ghostplay.KeyLeft:
		if s.dx == 0 {
			s.dx, s.dy = -s.speed, 0
		}
	case ghostplay.KeyLoD, ghostplay.KeyRight:
		if s.dx == 0 {
			s.dx, s.dy = s.speed, 0
		}
	}
}

func (s *snake) Render(ctx ghostplay.SceneObjectContext) {
	head, body := headPx, bodyPx
	if s.dead {
		head = head.WithChar('8').WithFg(ghostplay.ColorBlack)
		body = body.WithChar('X').WithFg(ghostplay.ColorBlack)
	}
	for i, cell := range s.cells {
		px := body
		if i == 0 {
			px = head
		}
		ctx.Canvas().DrawPixels([]ghostplay.Pixel{px, px}, cell.X*2, cell.Y, 2)
	}
}

func round(f float32) int { return int(math.Round(float64(f))) }
