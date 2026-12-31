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

	gp "github.com/nivanov/ghostplay"
	"github.com/nivanov/ghostplay/games/snake/palette"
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
	borderPx = gp.NewPixelBg(' ', palette.C1, palette.C1)
	scorePx  = gp.NewPixelBg(' ', palette.C2, palette.C2)
	bodyPx   = gp.NewPixelBg(' ', palette.C3, palette.C3)
	headPx   = gp.NewPixelBg(' ', palette.C4, palette.C4)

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

func dialogImage(art string) *gp.Image {
	return gp.ImageFromLines(gp.ArtLines(art), func(ch rune, _, _ int) gp.Pixel {
		switch {
		case ch == '*':
			return scorePx
		case unicode.IsLetter(ch) || ch == '/':
			return gp.NewPixelBg(ch, palette.C4, blueBlack)
		default:
			return gp.NewPixelBg(ch, palette.C3, blueBlack)
		}
	})
}

func scoreImage(score int) *gp.Image {
	return fonts.ANSIRegular().Render(fmt.Sprintf("SCORE : %d", score), palette.C3).TrimBg()
}

// playScene is one round of the game. The title scene creates a new one for each round.
type playScene struct {
	*gp.BaseScene
	snd   *audio
	score int
	over  bool // Whether the round has ended, with a win or a loss.

	snake    *snake
	yam      *gp.AnimationSprite
	confetti *gp.ParticleSprite
	scoreSpr *gp.ImageSprite
	won      *gp.CenteredImageSprite
	lost     *gp.CenteredImageSprite
	fadeOut  *gp.FadeOutShader
}

func newPlayScene(dim gp.Dim, snd *audio) *playScene {
	s := &playScene{
		snd:  snd,
		yam:  newYam(),
		won:  newDialog(wonImg),
		lost: newDialog(lostImg),
		fadeOut: gp.NewFadeOutShader(gp.DurationShaderOptions{
			EntireFrame: true,
			Duration:    500 * time.Millisecond,
			BgPx:        bgPx,
			OnFinish:    func(ctx gp.SceneObjectContext) { ctx.DeleteAndSwitchScene("title") },
		}),
	}
	s.confetti = gp.NewParticleSprite([]gp.ParticleEmitter{
		particles.NewConfettiEmitter(func() (x, y int) { return s.yam.X(), s.yam.Y() }, 11, particles.ConfettiOptions{
			MaxAge: 15,
			Colors: palette.Colors(),
			BgFg:   blueBlack,
			Char:   func(int) rune { return gp.Rand([]rune("oO0Xx")) },
		}),
	}, gp.ParticleSpriteOptions{})
	s.scoreSpr = gp.NewImageSpriteFunc(scoreImage(0), func(c *gp.Canvas) (x, y int) {
		return (c.Width() - s.scoreSpr.Image().Width()) / 2, 0
	}, gp.SpriteOptions{Z: 1})

	// The field is inside the border, which is 2 columns wide and 1 row high. The score is above it.
	scoreH := s.scoreSpr.Image().Height()
	field := gp.RectFromPoints(
		gp.Int2{X: 2, Y: scoreH + 1}, gp.Int2{X: dim.Width() - 3, Y: dim.Height() - 2},
	)
	s.snake = newSnake(s, dim, field)
	s.dropYam()

	fadeIn := shaders.NewFadeInShader(gp.DurationShaderOptions{
		EntireFrame: true,
		Duration:    500 * time.Millisecond,
		BgPx:        bgPx,
		AutoStart:   true,
	})
	s.BaseScene = gp.NewScene("play", dim, bgPx,
		gp.NewOffScreenSprite("", []gp.Shader{fadeIn, s.fadeOut}),
		newQuitSprite(),
		gp.NewKeySprite(func(gp.SceneObjectContext) { s.toggleAudio() }, gp.KeyCtrlA),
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

func newYam() *gp.AnimationSprite {
	var imgs []*gp.Image
	for _, art := range []string{"oO", "OO", "Oo", "oo"} {
		imgs = append(imgs, gp.ImageFromPixels(gp.StyledString(art, palette.C1)))
	}
	return gp.NewAnimationSprite([]gp.Animation{
		gp.NewFilmStrip("yam", 150*time.Millisecond, gp.LoopForward, imgs...),
	}, "yam", gp.SpriteOptions{
		Shaders: []gp.Shader{shaders.NewShimmerShader(shaders.ShimmerOptions{
			Colors:    palette.Colors(),
			KeyFrame:  7,
			AutoStart: true,
		})},
	})
}

// newDialog returns a hidden sprite for the end of the round. It slides in when it is shown.
func newDialog(img *gp.Image) *gp.CenteredImageSprite {
	slideIn := shaders.NewSlideInShader(shaders.SlideLeftToRight, gp.DurationShaderOptions{
		Duration:  time.Second,
		BgPx:      bgPx,
		Balance:   gp.SigmoidBalance,
		AutoStart: true,
	})
	spr := gp.NewCenteredImageSprite(img, gp.CenterBoth, gp.SpriteOptions{
		Z:       6,
		Shaders: []gp.Shader{slideIn},
	})
	spr.SetVisible(false)
	return spr
}

// newBorder returns a sprite with the background of the score and the border below it.
func newBorder(scoreH int) *gp.CanvasSprite {
	return gp.NewCanvasSprite("", func(ctx gp.SceneObjectContext) {
		c := ctx.Canvas()
		w, h := c.Width(), c.Height()
		area := gp.RectFromPoints(gp.Int2{Y: scoreH}, gp.Int2{X: w - 1, Y: h - 1})
		px := gp.SolidPixel(borderPx)
		c.DrawRect(area, 1, px)
		for _, x := range []int{1, w - 2} { // The sides are 2 columns wide.
			c.DrawLine(gp.Int2{X: x, Y: scoreH}, gp.Int2{X: x, Y: h - 1}, 1, px)
		}
		c.FillRect(gp.NewRect(0, 0, gp.MustDim(w, scoreH)), 1, gp.SolidPixel(scorePx))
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
	for _, snd := range []*gp.Sound{s.snd.music, s.snd.yam, s.snd.won, s.snd.lost} {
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
	s.yam.SetXY(gp.RandInt(f.X, f.XMax()-2), gp.RandInt(f.Y, f.YMax()))
}

// eatYam adds a point. It returns false if this was the last yam.
func (s *playScene) eatYam(ctx gp.SceneObjectContext) bool {
	s.score++
	s.scoreSpr.SetImage(scoreImage(s.score))
	if s.snd.on {
		s.snd.yam.Replay(0)
	}

	img := fonts.Chunky().Render(gp.Rand(yelps)+"!", gp.Rand(palette.Colors()))
	c := ctx.Canvas()
	ctx.AddObject(gp.NewBubbleSprite(img, gp.BubbleOptions{
		DY:       func(gp.SceneObjectContext) float32 { return -0.3 },
		BgPx:     bgPx,
		Duration: time.Second,
	}, gp.SpriteOptions{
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

func (s *playScene) endRound(dialog *gp.CenteredImageSprite, snd *gp.Sound) {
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
	*gp.CanvasSprite
	scene  *playScene
	field  gp.Rect   // Where the snake can move, in characters.
	cells  []gp.Int2 // From the head to the tail.
	x, y   float32   // Exact position of the head.
	dx, dy float32   // How far the head moves on each frame. One of them is 0.
	speed  float32
	ateYam bool // Whether the snake grows on its next step.
	dead   bool
}

// newSnake returns a snake in the center that moves right or down.
func newSnake(scene *playScene, dim gp.Dim, field gp.Rect) *snake {
	s := &snake{
		CanvasSprite: gp.NewCanvasSprite("snake", nil, nil),
		scene:        scene,
		field:        field,
		speed:        initSpeed,
	}
	x, y := (dim.Width()-1)/2/2, (dim.Height()-1)/2
	for i := 5; i >= 0; i-- {
		s.cells = append(s.cells, gp.Int2{X: x + i, Y: y})
	}
	s.x, s.y = float32(s.cells[0].X), float32(s.cells[0].Y)
	if gp.CoinFlip() {
		s.dx = s.speed
	} else {
		s.dy = s.speed
	}
	return s
}

func (s *snake) Update(ctx gp.SceneObjectContext) {
	s.CanvasSprite.Update(ctx)
	sc := s.scene
	switch {
	case sc.over:
		if ctx.IsKeyPressed(gp.KeySpace) && !sc.fadeOut.IsActive() {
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

func (s *snake) move(ctx gp.SceneObjectContext) {
	s.x += s.dx
	s.y += s.dy
	head, yam := s.cells[0], s.scene.yam
	if d := yam.X() - head.X*2; yam.Y() == head.Y && -1 <= d && d <= 1 {
		s.speed += speedUp
		if s.scene.eatYam(ctx) {
			s.ateYam = true
		}
	}
	next := gp.Int2{X: round(s.x), Y: round(s.y)}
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
func (s *snake) turn(ctx gp.SceneObjectContext) {
	ev, ok := ctx.KeyboardEvent()
	if !ok {
		return
	}
	switch ev.Key {
	case gp.KeyLoW, gp.KeyUp:
		if s.dy == 0 {
			s.dx, s.dy = 0, -s.speed
		}
	case gp.KeyLoS, gp.KeyDown:
		if s.dy == 0 {
			s.dx, s.dy = 0, s.speed
		}
	case gp.KeyLoA, gp.KeyLeft:
		if s.dx == 0 {
			s.dx, s.dy = -s.speed, 0
		}
	case gp.KeyLoD, gp.KeyRight:
		if s.dx == 0 {
			s.dx, s.dy = s.speed, 0
		}
	}
}

func (s *snake) Render(ctx gp.SceneObjectContext) {
	head, body := headPx, bodyPx
	if s.dead {
		head = head.WithChar('8').WithFg(gp.ColorBlack)
		body = body.WithChar('X').WithFg(gp.ColorBlack)
	}
	for i, cell := range s.cells {
		px := body
		if i == 0 {
			px = head
		}
		ctx.Canvas().DrawPixels([]gp.Pixel{px, px}, cell.X*2, cell.Y, 2)
	}
}

func round(f float32) int { return int(math.Round(float64(f))) }
