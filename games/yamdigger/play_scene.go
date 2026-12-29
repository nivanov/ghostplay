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
	"math/rand/v2"
	"strings"
	"time"

	"github.com/nivanov/ghostplay"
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

// speeds are the speeds that the player can choose, in ticks per second.
var speeds = []int{11, 14, 18, 23}

const (
	normalSpeed = 2 // Index in speeds.
	maxKeys     = 2 // How many keys can wait for a tick.

	blinkTime = 500 * time.Millisecond // How long the player blinks after a death.
	blinks    = 3
	fadeTime  = 500 * time.Millisecond
)

// phase is what happens in the play scene now.
type phase uint8

const (
	phaseReady  phase = iota // Waits for the first key of the level.
	phasePlay                // The world moves.
	phaseDying               // The player blinks.
	phaseFading              // The level, or at the end the whole scene, fades out.
	phaseOver                // Shows the dialog after a win or a loss.
)

// playScene is one game, from the first level to a win or a loss. The title scene creates a new one for
// each game.
type playScene struct {
	*ghostplay.BaseScene
	levels []*level
	snd    *audio
	rng    *rand.Rand
	round  round
	world  *world
	number int // Number of the level that is shown, from 1.

	control  *controlSprite
	field    *fieldSprite
	effects  *ghostplay.OffScreenSprite // Has the shaders.
	pauseDlg *ghostplay.CenteredImageSprite
	endDlg   *ghostplay.CenteredImageSprite

	fadeIn    *shaders.FadeInShader
	fadeOut   *ghostplay.FadeOutShader
	shimmer   *shaders.ShimmerShader                 // On the open door.
	afterFade func(ctx ghostplay.SceneObjectContext) // Called when fadeOut is finished.

	phase          phase
	paused         bool
	isLeaving      bool // Whether the fade is for the whole scene.
	speed          int  // Index in speeds.
	keys           []action
	last           time.Time // Start of the last frame.
	elapsed        time.Duration
	diedAt         time.Time
	fieldX, fieldY int // Position of the field on the canvas.
}

// newPlayScene returns a game that starts with the level that has the index first.
func newPlayScene(levels []*level, first int, snd *audio) *playScene {
	s := &playScene{
		levels: levels,
		snd:    snd,
		rng:    rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64())),
		round:  newRound(first),
		speed:  normalSpeed,
		field:  newFieldSprite(),
		endDlg: newDialog(dialogImage("", textColor)),
		pauseDlg: newDialog(dialogImage("PAUSE", yamPx.Fg,
			"[P]        Continue",
			"[R]        Give up: lose a life",
			"[+] [-]    Speed",
			"[CTRL+A]   Sound on and off",
			"[Q]        Quit",
		)),
	}
	s.control = &controlSprite{ghostplay.NewCanvasSprite("hud", s.drawHUD, nil), s}

	skipHUD := func(_ ghostplay.ZPixel, _, y int) bool { return !s.isLeaving && y >= s.fieldY+fieldH }
	s.fadeIn = shaders.NewFadeInShader(ghostplay.DurationShaderOptions{
		EntireFrame: true, Duration: fadeTime, BgPx: bgPx, Skip: skipHUD,
	})
	s.fadeOut = ghostplay.NewFadeOutShader(ghostplay.DurationShaderOptions{
		EntireFrame: true, Duration: fadeTime, BgPx: bgPx, Skip: skipHUD,
		OnFinish: func(ctx ghostplay.SceneObjectContext) { s.afterFade(ctx) },
	})
	s.shimmer = shaders.NewShimmerShader(shaders.ShimmerOptions{
		EntireFrame: true,
		Colors:      shimmerColor,
		KeyFrame:    2,
		Duration:    time.Second,
		Skip: func(_ ghostplay.ZPixel, x, y int) bool {
			x -= s.fieldX + s.world.doorX*cellW
			y -= s.fieldY
			return x < 0 || x >= 2*cellW || y < 0 || y >= cellH
		},
	})
	s.effects = ghostplay.NewOffScreenSprite("effects", []ghostplay.Shader{s.shimmer, s.fadeIn, s.fadeOut})

	s.startLevel()
	s.BaseScene = ghostplay.NewScene("play", ghostplay.Dim{}, bgPx,
		newQuitSprite(), s.control, s.field, s.effects, s.pauseDlg, s.endDlg)
	return s
}

// OnDeactivate implements [ghostplay.Scene].
func (s *playScene) OnDeactivate() { s.snd.stop(0) }

// controlSprite calls the scene on each frame and draws the HUD.
type controlSprite struct {
	*ghostplay.CanvasSprite
	scene *playScene
}

// Update implements [ghostplay.SceneObject].
func (s *controlSprite) Update(ctx ghostplay.SceneObjectContext) {
	s.CanvasSprite.Update(ctx)
	s.scene.update(ctx)
}

func (s *playScene) startLevel() {
	s.world = newWorld(s.levels[s.round.level], s.rng)
	s.number = s.round.level + 1
	s.field.world = s.world
	s.phase = phaseReady
	s.keys = nil
	s.elapsed = 0
	s.shimmer.Stop()
	s.fadeIn.Start()
}

// update handles the key of the frame and moves the game on.
func (s *playScene) update(ctx ghostplay.SceneObjectContext) {
	s.fieldX, s.fieldY = fieldOrigin(ctx.Canvas())
	now := ctx.FrameStart()
	delta := now.Sub(s.last)
	s.last = now
	if ev, ok := ctx.KeyboardEvent(); ok {
		s.press(ev.Key)
	}
	switch s.phase {
	case phasePlay:
		if !s.paused {
			s.advance(ctx, delta)
		}
	case phaseDying:
		t := now.Sub(s.diedAt)
		s.field.hidePlayer = t < blinkTime && t*2*blinks/blinkTime%2 == 0
		if t >= blinkTime {
			s.fadeOutThen(s.afterDeath)
		}
	}
	s.pauseDlg.SetVisible(s.paused)
	// In all other phases the player doesn't fall anymore, or not yet.
	s.snd.loopFall(s.phase == phasePlay && !s.paused && s.world.player.falling)
}

// advance runs a tick when it is time for one. It never runs more than one, so that the game doesn't
// jump after a slow frame.
func (s *playScene) advance(ctx ghostplay.SceneObjectContext, delta time.Duration) {
	period := time.Second / time.Duration(speeds[s.speed])
	s.elapsed = min(s.elapsed+delta, period+ghostplay.FrameTime)
	if s.elapsed < period {
		return
	}
	s.elapsed -= period
	in := actNone
	if len(s.keys) > 0 {
		in, s.keys = s.keys[0], s.keys[1:]
	}
	events := s.world.tick(in)
	s.round.add(events)
	for _, e := range events {
		s.show(ctx, e)
	}
	switch s.world.state {
	case stateWon:
		s.fadeOutThen(s.afterWin)
	case stateDied:
		s.die()
	}
}

// show starts the sound and the effects for an event.
func (s *playScene) show(ctx ghostplay.SceneObjectContext, e event) {
	s.snd.playEvent(e.kind)
	switch e.kind {
	case evYam:
		img := ghostplay.ImageFromPixels(ghostplay.StyledString(fmt.Sprintf("+%d", e.points()), yamPx.Fg))
		ctx.AddObject(ghostplay.NewBubbleSprite(img, ghostplay.BubbleOptions{
			DY:       func(ghostplay.SceneObjectContext) float32 { return -0.1 },
			BgPx:     bgPx,
			Duration: time.Second,
		}, ghostplay.SpriteOptions{
			X: s.fieldX + int(e.x)*cellW - 1,
			Y: s.fieldY + int(e.y)*cellH - 1,
			Z: bubbleZ,
		}))
	case evDoorOpen:
		s.shimmer.Start()
	}
}

func (s *playScene) press(key ghostplay.KeyboardKey) {
	if key == ghostplay.KeyCtrlA {
		s.snd.toggle()
		return
	}
	if s.phase == phaseOver {
		if key == ghostplay.KeySpace || key == ghostplay.KeyEnter {
			s.isLeaving = true
			s.snd.stop(fadeTime)
			s.fadeOutThen(func(ctx ghostplay.SceneObjectContext) { ctx.DeleteAndSwitchScene("title") })
		}
		return
	}
	switch key {
	case ghostplay.KeyPlus, ghostplay.KeyEqual:
		s.speed = min(s.speed+1, len(speeds)-1)
		return
	case ghostplay.KeyMinus:
		s.speed = max(s.speed-1, 0)
		return
	}
	if s.phase != phaseReady && s.phase != phasePlay {
		return
	}
	switch key {
	case ghostplay.KeyLoP, ghostplay.KeyUpP:
		s.paused = !s.paused
		return
	case ghostplay.KeyLoR, ghostplay.KeyUpR:
		if s.phase == phasePlay { // Before that, there is nothing to restart.
			s.snd.playEvent(evPlayerDied)
			s.die()
		}
		return
	}
	in := keyAction(key)
	if in == actNone || s.paused || in == actStop && s.phase == phaseReady {
		return
	}
	s.phase = phasePlay
	s.addKey(in)
}

// addKey keeps a key for the next ticks, because a frame is shorter than a tick. A key that is held down
// is repeated by the terminal, and counts only once.
func (s *playScene) addKey(in action) {
	n := len(s.keys)
	switch {
	case n > 0 && s.keys[n-1] == in:
	case n == maxKeys:
		s.keys[n-1] = in
	default:
		s.keys = append(s.keys, in)
	}
}

// keyAction returns the action for a key, or actNone.
func keyAction(key ghostplay.KeyboardKey) action {
	switch key {
	case ghostplay.KeyLeft, ghostplay.KeyLoA, ghostplay.KeyUpA:
		return actLeft
	case ghostplay.KeyRight, ghostplay.KeyLoD, ghostplay.KeyUpD:
		return actRight
	case ghostplay.KeyUp, ghostplay.KeyLoW, ghostplay.KeyUpW:
		return actUp
	case ghostplay.KeyDown, ghostplay.KeyLoS, ghostplay.KeyUpS:
		return actDown
	case ghostplay.KeyLoZ, ghostplay.KeyUpZ, ghostplay.KeyComma:
		return actShootLeft
	case ghostplay.KeyLoX, ghostplay.KeyUpX, ghostplay.KeyPeriod:
		return actShootRight
	case ghostplay.KeySpace:
		return actStop
	default:
		return actNone
	}
}

// die takes a life, after a death or when the player gives up.
func (s *playScene) die() {
	s.round.loseLife()
	s.paused = false
	s.phase = phaseDying
	s.diedAt = s.last
}

func (s *playScene) fadeOutThen(f func(ctx ghostplay.SceneObjectContext)) {
	s.phase = phaseFading
	s.afterFade = f
	s.fadeOut.Start()
}

func (s *playScene) afterDeath(ghostplay.SceneObjectContext) {
	if s.round.lives > 0 {
		s.startLevel()
	} else {
		s.snd.play(s.snd.lost)
		s.end("GAME OVER", lostColor)
	}
}

func (s *playScene) afterWin(ghostplay.SceneObjectContext) {
	if s.round.level < len(s.levels) {
		s.startLevel()
	} else {
		s.snd.play(s.snd.won)
		s.end("YOU WIN!", openDoorPx.Fg)
	}
}

// end shows the last dialog in place of the level.
func (s *playScene) end(title string, color ghostplay.Color) {
	s.phase = phaseOver
	s.field.SetVisible(false)
	s.endDlg.SetImage(dialogImage(title, color,
		fmt.Sprintf("Score      %06d", s.round.score),
		fmt.Sprintf("Level      %d of %d", s.number, len(s.levels)),
		"",
		"[SPACE]    Title screen",
		"[CTRL+A]   Sound on and off",
		"[Q]        Quit",
	))
	s.endDlg.SetVisible(true)
}

func (s *playScene) drawHUD(ctx ghostplay.SceneObjectContext) {
	c := ctx.Canvas()
	x, y := fieldOrigin(c)
	y += fieldH
	c.DrawPixels(ghostplay.StyledString(strings.Repeat("-", fieldW), solidPx.Fg), x, y, 0)
	if s.phase == phaseReady {
		text := fmt.Sprintf(" Level %d: press a direction or shooting key to start ", s.number)
		c.DrawPixels(ghostplay.StyledString(text, keyColor), x+(fieldW-len(text))/2, y, 0)
	}
	text := fmt.Sprintf("Score %06d     Yams %3d     Lives %3d     Level %2d/%d     Speed %d/%d",
		s.round.score, s.world.yamsLeft, s.round.lives, s.number, len(s.levels), s.speed+1, len(speeds))
	c.DrawPixels(ghostplay.StyledString(text, playerPx.Fg), x+1, y+1, 0)
	if !s.snd.on {
		const off = "Sound off"
		c.DrawPixels(ghostplay.StyledString(off, solidPx.Fg), x+fieldW-len(off)-1, y+1, 0)
	}
}
