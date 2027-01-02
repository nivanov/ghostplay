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
	"strconv"
	"sync/atomic"
	"time"

	gp "github.com/nivanov/ghostplay"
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
	pipeW                    = 5 // Width of a pipe as drawn.

	crashTime = 40         // Frames from a crash to the dialog, if the sounds are not longer.
	popTime   = 16         // Frames for which a new point shines.
	hintTime  = 3 * gp.FPS // How long the key is shown at the start of a round.
)

// medals are for scores from the given one on, the best one first.
var medals = []struct {
	score int
	name  string
}{{30, "Platinum"}, {20, "Gold"}, {10, "Silver"}, {5, "Bronze"}}

func lostImage(score, best int) *gp.Image {
	medal := "-"
	for _, m := range medals {
		if score >= m.score {
			medal = m.name
			break
		}
	}
	title := "TRY AGAIN"
	if score == best && score > 0 {
		title = "YOUR BEST FLIGHT"
	}
	return dialogImage(title, titleColor,
		fmt.Sprintf("Score     %d", score),
		fmt.Sprintf("Best      %d", best),
		"Medal     "+medal,
		"",
		"[Enter]   Restart",
		"[Ctrl+A]  Sound on and off",
		"[Ctrl+Q]  FPS overlay",
		"[Q]       Quit",
	)
}

func scoreImage(score int) *gp.Image {
	return fonts.ANSIShadow().Render(strconv.Itoa(score), white).TrimBg()
}

// gameScene is where the bird flies.
type gameScene struct {
	*gp.BaseScene
	objs []gp.SceneObject
	snd  *audio

	frames     int64 // Frames on which the bird was updated, also in earlier rounds.
	vel, delta float32
	dead       bool
	score      int
	// fallen is set when the sounds of a crash have ended, on another goroutine, or without audio
	// right after the crash.
	fallen atomic.Bool

	pipeWidth, pipeGapHeight     int // pipeWidth is used only for collisions.
	closestPipeX, closestPipeCut int // Left side and lower end of the gap of the next pipe.

	bird    *bird
	lostSpr *lostSprite
	fadeIn  *shaders.SlideInShader

	// The rest is only there to be looked at.
	world    *world
	fx       *particles.Effects
	digits   *gp.Image
	pop      int // Frames for which the score still shines.
	best     int // Highest score since the start of the program.
	roundAge int // Frames since the start of the round.
	deadAge  int // Frames since the crash.
}

func newGameScene(snd *audio) *gameScene {
	s := &gameScene{
		snd:           snd,
		delta:         initDelta,
		pipeWidth:     pipeW,
		pipeGapHeight: 15,
		closestPipeX:  noPipeX,
		world:         newWorld(),
		fx:            particles.NewEffects(),
		digits:        scoreImage(0),
	}
	s.fadeIn = shaders.NewSlideInShader(shaders.SlideCentrifugal, gp.DurationShaderOptions{
		EntireFrame: true,
		Duration:    time.Second,
		BgPx:        gameBgPx,
		Balance:     gp.SigmoidBalance,
		AutoStart:   true,
	})

	blank := gp.NewImage(gp.NewArray2D[gp.Pixel](gp.MustDim(birdW, birdH)))
	s.bird = &bird{
		ImageSprite: gp.NewImageSprite(blank, gp.SpriteOptions{ID: "bird", X: birdX, Y: birdY, Z: birdZ}),
		scene:       s,
	}
	s.lostSpr = &lostSprite{dialogSprite: newDialog(nil), scene: s}

	s.objs = []gp.SceneObject{
		newQuitSprite(),
		gp.NewKeySprite(func(gp.SceneObjectContext) { s.toggleAudio() }, gp.KeyCtrlA),
		gp.NewCanvasSprite("world", func(ctx gp.SceneObjectContext) {
			s.world.draw(ctx.Canvas())
			s.world.drawGround(ctx.Canvas())
		}, nil),
		// The shaders are applied to the entire screen.
		gp.NewOffScreenSprite("", append(lookShaders(s.fx), newBorder(), s.fadeIn)),
		s.bird,
		gp.NewUpdateSprite(s.animate),
		s.fx.NewSprite("particles"),
		gp.NewCanvasSprite("score", s.drawScore, nil),
		s.lostSpr,
	}
	s.BaseScene = gp.NewScene("play", gp.Dim{}, gameBgPx, s.objs...)
	return s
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
// The "try again" dialog appears after the sounds of the crash, and never before the bird has fallen down.
func (s *gameScene) kill(vel float32, pipe bool) {
	s.dead = true
	if s.snd.on {
		s.stopMusic()
		fall := s.snd.fall
		s.snd.hit.PlayFunc(200*time.Millisecond, func(*gp.Sound) {
			fall.PlayFunc(0, func(*gp.Sound) { s.fallen.Store(true) })
		})
	} else {
		s.fallen.Store(true)
	}
	s.delta = initDelta
	s.vel = vel
	s.deadAge = 0
	s.bird.drop, s.bird.dropVel, s.bird.hasLanded = 0, 0, false
	if pipe {
		s.bird.SetX(s.closestPipeX - s.pipeWidth + 2)
	}
	crashEffects(s.fx, float32(s.bird.X()+birdW), float32(max(s.bird.Y(), 0))+birdH/2.0)
}

func (s *gameScene) showLost() {
	s.best = max(s.best, s.score)
	s.lostSpr.img = lostImage(s.score, s.best)
	s.lostSpr.show()
	s.bird.SetVisible(false)
	if s.snd.on {
		s.snd.lost.Play(0)
	}
}

func (s *gameScene) restart(ctx gp.SceneObjectContext) {
	if s.snd.on {
		s.snd.lost.Stop(250 * time.Millisecond)
	}
	for _, obj := range ctx.ObjectsWithAnyTag("building", "pipe") {
		ctx.DeleteObject(obj.ID())
	}

	ctx.RunNextFrame(func(gp.SceneObjectContext) { s.closestPipeX, s.closestPipeCut = noPipeX, 0 })
	s.vel = 0
	s.delta = initDelta
	s.score = 0
	s.digits = scoreImage(0)
	s.roundAge = 0
	s.fx.Clear()
	s.world.reset()

	s.lostSpr.SetVisible(false)
	s.fadeIn.Start()

	s.bird.SetXY(birdX, 10)
	s.bird.SetVisible(true)

	if s.snd.on {
		s.startMusic()
	}

	// The bird must not come to life in the middle of a frame.
	ctx.RunNextFrame(func(gp.SceneObjectContext) { s.dead = false })
}

// animate moves everything that is only there to be looked at.
func (s *gameScene) animate(ctx gp.SceneObjectContext) {
	s.fx.Update()
	s.world.update(!s.dead)
	s.pop = max(s.pop-1, 0)
	s.bird.flapAge++
	if !s.dead {
		s.roundAge++
		return
	}
	s.deadAge++
	s.bird.fall(ctx.Canvas().Height())
}

// drawScore draws the score, and the most important key at the start of a round.
func (s *gameScene) drawScore(ctx gp.SceneObjectContext) {
	c := ctx.Canvas()
	pop := float32(s.pop) / popTime
	x0 := (c.Width() - s.digits.Width()) / 2
	for x, y := range s.digits.Rect().Points() {
		px := s.digits.Pixel(x, y)
		if px.IsXRay() || px.Char == ' ' {
			continue
		}
		fg := shaders.Gradient(logoColors, float32(y)/float32(s.digits.Height()-1))
		if px.Char != '█' {
			fg = shaders.Mix(fg, blueBlack, 0.6)
		}
		c.DrawPixel(px.WithFg(shaders.Mix(fg, white, pop)), x0+x, 1+y, hudZ)
	}
	if !s.dead && s.roundAge < hintTime {
		drawCentered(c, "[Space]  Flap", c.Height()/2, min(float32(hintTime-s.roundAge)/15, 1))
	}
}

// bird is the sprite of the player. Its update also runs the game: it moves the bird, checks for
// collisions, adds the scenery and sets the difficulty.
type bird struct {
	*gp.ImageSprite
	scene *gameScene

	flapAge   int     // Frames since it has flapped.
	drop      float32 // How far it has fallen down since the crash, in rows. Its position doesn't change.
	dropVel   float32
	hasLanded bool
}

// fall lets a dead bird fall to the ground.
func (b *bird) fall(height int) {
	if b.hasLanded {
		return
	}
	b.dropVel += 0.07
	b.drop += b.dropVel
	if ground := float32(height - groundH - birdH + 1 - b.Y()); b.drop >= ground {
		b.drop = max(ground, 0)
		b.hasLanded = true
		dustEffects(b.scene.fx, float32(b.X())+birdW/2.0, float32(height-groundH))
	}
}

// Render implements [gp.SceneObject].
func (b *bird) Render(ctx gp.SceneObjectContext) {
	s, tilt := b.scene, 0
	switch {
	case s.dead:
		flash := max(1-float32(s.deadAge)/8, 0)
		drawBird(ctx.Canvas(), b.X(), b.Y()+floor(b.drop), 1, 0, true, flash)
		return
	case s.vel < 0:
		tilt = -1
	case s.vel > 7:
		tilt = 1
	}
	drawBird(ctx.Canvas(), b.X(), b.Y(), wingAt(b.flapAge), tilt, false, 0)
}

func (b *bird) Update(ctx gp.SceneObjectContext) {
	b.ImageSprite.Update(ctx)
	s := b.scene
	s.frames++
	if s.deadAge >= crashTime && s.fallen.Swap(false) {
		s.showLost()
	}
	if s.dead {
		return
	}
	if s.frames > gp.FPS { // Give it a second.
		b.fly(ctx)
	}
	b.collide(ctx.Canvas().Height())
	s.spawn(ctx)
	s.setDifficulty()
}

func (b *bird) fly(ctx gp.SceneObjectContext) {
	s := b.scene
	if ev, ok := ctx.KeyboardEvent(); ok {
		switch ev.Key {
		case gp.KeyLoW, gp.KeyUp, gp.KeySpace:
			s.vel = -jump
			s.delta = 0.6
			b.flapAge = 0
			flapEffects(s.fx, b.X(), b.Y())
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

// spawn adds buildings and pipes when there are not enough of them.
func (s *gameScene) spawn(ctx gp.SceneObjectContext) {
	w := ctx.Canvas().Width()

	exp := w/buildMaxW + buildMaxW // Enough to fill the screen.
	if n := len(ctx.ObjectsWithAnyTag("building")); n < exp {
		for i := n; i <= exp; i++ {
			ctx.AddObject(s.newBuilding(
				gp.RandInt(buildMinW, buildMaxW),
				gp.RandInt(buildMinH, buildMaxH),
				i*buildMaxW+gp.RandInt(buildGapMin, buildGapMax),
			))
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
func (s *gameScene) newBuilding(width, height, x int) gp.SceneObject {
	col := gp.Rand(buildColors)
	seed := gp.RandInt(0, 1000)
	return gp.NewCanvasSprite("", func(ctx gp.SceneObjectContext) {
		// The ground in front of it hides its lower end.
		s.world.drawBuilding(ctx.Canvas(), x, width, height, col, seed)
		if ctx.Frame()%buildSpeed == 0 && !s.dead {
			x--
			if x <= -width {
				ctx.DeleteObject(ctx.ID())
			}
		}
	}, nil, "building")
}

// newPipe returns a pair of pipes with a gap between them. It moves to the left, and adds a point
// when it passes the bird.
func (s *gameScene) newPipe(x int) gp.SceneObject {
	finished := false
	gapY := -1
	col := gp.Rand(pipeColors)
	return gp.NewCanvasSprite("", func(ctx gp.SceneObjectContext) {
		c := ctx.Canvas()
		if gapY == -1 {
			gapY = gp.RandInt(12, c.Height()-3)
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
			s.digits, s.pop = scoreImage(s.score), popTime
			s.world.setScore(s.score)
			passEffects(s.fx, x, gapY-s.pipeGapHeight, gapY, col)
			if s.snd.on {
				s.snd.pass.Play(0)
			}
		}
		if !finished && x <= s.closestPipeX {
			s.closestPipeX, s.closestPipeCut = x, gapY
		}
		s.world.drawPipes(c, x, gapY-s.pipeGapHeight, gapY, col)
	}, nil, "pipe")
}

// lostSprite is the "try again" dialog.
type lostSprite struct {
	*dialogSprite
	scene *gameScene
}

// Update implements [gp.SceneObject].
func (l *lostSprite) Update(ctx gp.SceneObjectContext) {
	l.dialogSprite.Update(ctx)
	if !l.scene.dead || !l.IsVisible() {
		return
	}
	if ctx.IsKeyPressed(gp.KeyEnter) {
		l.scene.restart(ctx)
	}
}
