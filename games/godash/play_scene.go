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
	"time"

	gp "github.com/nivanov/ghostplay"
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

// The lengths of the phases in frames.
const (
	uncoverTime = 36 // At the start of a cave. The world waits for the most of it.
	startTime   = 24
	coverTime   = 30
	timeoutTime = 60 // Before the cave closes after the time is over.
	closeTime   = 20
	bonusTicks  = 2 // From one sound to the next while the time runs down.

	fadeTime      = 400 * time.Millisecond
	urgentSeconds = 10
)

// phase is what happens in the play scene now.
type phase uint8

const (
	phaseStart phase = iota // The cells uncover.
	phasePlay               // The world moves.
	phaseBonus              // The cave is won, and the time that is left turns into points.
	phaseCover              // The cells are covered again.
	phaseTimeout
	phaseClose // The cave closes in a circle around the player.
	phaseDone
)

// game is what stays from one try to the next, because each try has its own scene.
type game struct {
	round round
	keys  control
	snd   *audio
	scene *playScene // The current one. It is nil if the player left between two caves.
	count int        // Of the scenes.
}

func newGame(set *caveSet, cave, level int, snd *audio) *game {
	return &game{round: newRound(set, cave, level), snd: snd}
}

// newScene returns the scene for the next try. The camera starts at the player there, and the size of a
// scene can't change, so a scene can't be used for a second try.
func (g *game) newScene() *playScene {
	g.count++
	g.keys.stop()
	s := newPlayScene(g, newWorld(g.round.current(), g.round.level, rand.Uint32()))
	if g.scene != nil {
		s.hud.lifeGlow = g.scene.hud.lifeGlow // An intermission starts with a new life.
	}
	g.scene = s
	return s
}

// playScene is one try to get through a cave.
type playScene struct {
	*gp.BaseScene
	*caveView
	game  *game
	label string // Of the cave.

	// input returns what the player does in the next tick.
	input func(now time.Time, w *world) action

	control  *controlSprite
	focus    *focusSprite
	hud      *hudSprite
	pauseDlg *dialogSprite
	shaders  *gp.OffScreenSprite
	fadeOut  *gp.FadeOutShader
	iris     *shaders.IrisShader

	phase     phase
	age       int // Frames since the start of the phase.
	paused    bool
	isWaiting bool // Whether the game was continued and waits for a key.
	isLeaving bool // Whether the scene fades out for the title screen.
	bonusLeft int  // Seconds that aren't counted yet.
	last      time.Time
}

func newPlayScene(g *game, w *world) *playScene {
	k := newSkin(g.round.set.scheme(g.round.cave))
	s := &playScene{
		caveView: newCaveView(w, k),
		game:     g,
		label:    g.round.set.label(g.round.cave),
		input:    g.keys.next,
		focus:    newFocusSprite(),
		iris:     newIris(),
		pauseDlg: newDialog("pause", dialogImage("PAUSE", lampColor,
			"[P]             Continue",
			"[Arrows] [WASD] Move",
			"[Shift+WASD]    Take without moving",
			"[X]             The same, before an arrow",
			"[C] [.]         Stop",
			"[Tab]           Step mode or run mode",
			"[R]             Give up: lose a life",
			"[N]             Skip: lose the cave's points",
			"[Ctrl+A]        Sound on and off",
			"[Space]         Menu",
			"[Q]             Quit",
		)),
	}
	s.control = &controlSprite{gp.NewCanvasSprite("control", nil, nil), s}
	s.hud = &hudSprite{CanvasSprite: gp.NewCanvasSprite("hud", nil, nil), scene: s, shown: s.hudValues()}
	s.fadeOut = gp.NewFadeOutShader(gp.DurationShaderOptions{
		EntireFrame: true, Duration: fadeTime, BgPx: bgPx,
		OnFinish: func(ctx gp.SceneObjectContext) { s.toTitle(ctx) },
	})
	s.shaders = gp.NewOffScreenSprite("shaders", []gp.Shader{&caveShader{scene: s}, newWaveShader(s.fx), s.iris, s.fadeOut})
	s.sprite.covered = 1
	s.focus.moveTo(s.sprite.playerPos())

	s.BaseScene = gp.NewScene(fmt.Sprintf("cave-%d", g.count), w.cave.sceneDim(), gp.NewPixelBg(' ', k.bg, k.bg), s.objects()...)
	setUpCamera(s.Camera())
	return s
}

// objects returns the objects of the scene. The control sprite is the first one, so that the others see the
// world as it is after the update.
func (s *playScene) objects() []gp.SceneObject {
	return []gp.SceneObject{newQuitSprite(), s.control, s.focus, s.sprite, s.sparks, s.hud, s.shaders, s.pauseDlg}
}

// OnActivate implements [gp.Scene]. It continues a game that the player has left.
func (s *playScene) OnActivate() {
	if !s.isLeaving {
		return
	}
	s.isLeaving = false
	s.isWaiting = true
	s.paused = false
}

// controlSprite calls the scene on each frame.
type controlSprite struct {
	*gp.CanvasSprite
	scene *playScene
}

// Update implements [gp.SceneObject].
func (s *controlSprite) Update(ctx gp.SceneObjectContext) {
	s.CanvasSprite.Update(ctx)
	s.scene.update(ctx)
}

// update handles the key of the frame and moves the game on.
func (s *playScene) update(ctx gp.SceneObjectContext) {
	now := ctx.FrameStart()
	delta := now.Sub(s.last)
	s.last = now
	s.sprite.tick++
	s.fx.Update()
	s.frame = ctx.CameraFrame()
	s.Camera().SetFocusFrameInsets(focusInsets(s.frame))
	if ev, ok := ctx.KeyboardEvent(); ok {
		s.press(ctx, ev.Key)
	}
	if !s.paused && !s.isWaiting && !s.isLeaving {
		s.advance(ctx, delta)
		s.animate(s.hud.lifeGlow > 0)
		if s.phase == phaseBonus && s.bonusLeft > 0 {
			s.showBonus()
		}
	}
	s.focus.moveTo(s.sprite.playerPos())
	s.pauseDlg.SetVisible(s.paused)
	s.loopSounds()
}

// loopSounds starts and stops the sounds that go on for a while.
func (s *playScene) loopSounds() {
	snd, w := s.game.snd, s.world
	isRunning := s.phase == phasePlay && !s.paused && !s.isWaiting && !s.isLeaving
	snd.loop(snd.amoeba, isRunning && w.amoeba == amoebaAwake, 0)
	snd.loop(snd.magic, isRunning && w.magic == magicActive, 0)
	if !s.isLeaving && s.phase != phaseDone {
		snd.loopMusic()
	}
}

func (s *playScene) setPhase(p phase) { s.phase, s.age = p, 0 }

func (s *playScene) advance(ctx gp.SceneObjectContext, delta time.Duration) {
	s.age++
	s.sprite.idle++
	switch s.phase {
	case phaseStart:
		if s.age == 1 {
			s.game.snd.play(s.game.snd.cover)
		}
		s.sprite.covered = 1 - float32(s.age)/uncoverTime
		if s.age == startTime {
			s.phase = phasePlay // age goes on.
		}
	case phasePlay:
		s.sprite.covered = max(1-float32(s.age)/uncoverTime, 0)
		s.runTick(ctx, delta)
		switch s.world.state {
		case stateWon:
			if s.sprite.progress >= 1 { // The player is in the exit.
				s.bonusLeft = s.world.secondsLeft()
				s.setPhase(phaseBonus)
			}
		case stateDied:
			s.lose()
		case stateTimeout:
			s.setPhase(phaseTimeout)
		}
	case phaseTimeout:
		s.runTick(ctx, delta)
		if s.age >= timeoutTime {
			s.lose()
		}
	case phaseBonus:
		if s.bonusLeft > 0 {
			s.countBonus()
			if s.age%bonusTicks == 0 {
				s.game.snd.play(s.game.snd.count)
			}
		} else if s.age > gp.FPS/2 {
			s.game.round.next()
			s.setPhase(phaseCover)
			s.game.snd.play(s.game.snd.cover)
		}
	case phaseCover:
		s.sprite.covered = max(s.sprite.covered, float32(s.age)/coverTime) // A skip can come before all cells are uncovered.
		if s.age > coverTime {
			s.finish(ctx)
		}
	case phaseClose:
		if s.age > closeTime {
			s.finish(ctx)
		}
	}
}

// lose ends a try without a win.
func (s *playScene) lose() {
	s.game.round.fail()
	x, y := s.sprite.playerPos()
	s.iris.Close(float32(x)+cellW/2, float32(y)+cellH/2, closeTime)
	s.setPhase(phaseClose)
}

// countBonus turns a part of the time that is left into points.
func (s *playScene) countBonus() {
	n := bonusStep(s.bonusLeft)
	s.bonusLeft -= n
	s.game.round.add(n * s.world.cave.timeValue[s.world.level])
}

// runTick runs a tick when it is time for one. The player only takes part while the cave is played.
func (s *playScene) runTick(ctx gp.SceneObjectContext, delta time.Duration) {
	seconds := s.world.secondsLeft()
	isTick := s.caveView.runTick(delta, func() action {
		if s.phase != phasePlay {
			return action{}
		}
		return s.input(s.last, s.world)
	})
	if !isTick {
		return
	}
	s.showEvents(ctx, s.world.events)
	if left := s.world.secondsLeft(); left != seconds && s.world.state == stateAlive {
		s.game.snd.playTick(left)
	}
}

// showEvents counts the points for the events of a tick, and starts their sounds and effects.
func (s *playScene) showEvents(ctx gp.SceneObjectContext, events []event) {
	s.game.snd.playEvents(events, s.isNear)
	for _, e := range events {
		if e.kind == evDiamond {
			s.game.round.add(e.n)
		}
		s.showEffects(ctx, e)
	}
}

// finish goes to the next try, or to the last screen.
func (s *playScene) finish(ctx gp.SceneObjectContext) {
	s.setPhase(phaseDone)
	g := s.game
	if g.round.isOver() {
		g.scene = nil
		g.snd.stop(0)
		end := newEndScene(g)
		ctx.AddScene(end)
		ctx.DeleteAndSwitchScene(end.ID())
		return
	}
	next := g.newScene()
	ctx.AddScene(next)
	ctx.DeleteAndSwitchScene(next.ID())
}

// leave goes back to the title screen. The player can continue there.
func (s *playScene) leave() {
	if s.isLeaving || s.phase == phaseDone {
		return
	}
	s.isLeaving = true
	s.game.keys.stop()
	s.game.snd.stop(fadeTime)
	switch s.phase { // The try is over, so what would come later has to happen now.
	case phaseTimeout:
		s.game.round.fail()
	case phaseBonus:
		for s.bonusLeft > 0 {
			s.countBonus()
		}
		s.game.round.next()
	case phasePlay:
		if s.world.state == stateWon {
			s.game.round.add(s.world.timeBonus())
			s.game.round.next()
		} else if s.world.isPlayerGone() {
			s.game.round.fail()
		}
	}
	s.fadeOut.Start()
}

// canContinue reports whether the try isn't over.
func (s *playScene) canContinue() bool {
	w := s.world
	isAlive := w.state == stateUnborn || w.state == stateAlive && !w.isPlayerGone()
	return isAlive && (s.phase == phaseStart || s.phase == phasePlay)
}

func (s *playScene) toTitle(ctx gp.SceneObjectContext) {
	if s.canContinue() {
		ctx.SwitchScene(titleID)
		return
	}
	s.game.scene = nil
	ctx.DeleteAndSwitchScene(titleID)
}

func (s *playScene) press(ctx gp.SceneObjectContext, key gp.KeyboardKey) {
	switch key {
	case gp.KeyCtrlA:
		s.game.snd.toggle()
		return
	case gp.KeySpace:
		s.leave()
		return
	}
	if s.isLeaving { // It is already decided whether the player can continue.
		return
	}
	s.isWaiting = false
	keys := &s.game.keys
	switch key {
	case gp.KeyLoP, gp.KeyUpP:
		s.paused = !s.paused
		keys.stop()
		return
	case gp.KeyTab:
		keys.toggle()
		return
	case gp.KeyLoR, gp.KeyUpR:
		s.giveUp(ctx)
		return
	case gp.KeyLoN, gp.KeyUpN:
		s.skip()
		return
	}
	if s.paused {
		return
	}
	switch key {
	case gp.KeyLoC, gp.KeyUpC, gp.KeyPeriod:
		keys.stop()
	case gp.KeyLoX, gp.KeyUpX:
		keys.snap()
	default:
		if a := keyAction(key); a.dir != dirNone {
			keys.press(a, s.last)
		}
	}
}

// keyAction returns the action for a direction key, or one without a direction.
func keyAction(key gp.KeyboardKey) action {
	switch key {
	case gp.KeyLeft, gp.KeyLoA:
		return action{dir: dirLeft}
	case gp.KeyRight, gp.KeyLoD:
		return action{dir: dirRight}
	case gp.KeyUp, gp.KeyLoW:
		return action{dir: dirUp}
	case gp.KeyDown, gp.KeyLoS:
		return action{dir: dirDown}
	case gp.KeyUpA:
		return action{dirLeft, true}
	case gp.KeyUpD:
		return action{dirRight, true}
	case gp.KeyUpW:
		return action{dirUp, true}
	case gp.KeyUpS:
		return action{dirDown, true}
	default:
		return action{}
	}
}

// giveUp ends the try. The player explodes if there is one.
func (s *playScene) giveUp(ctx gp.SceneObjectContext) {
	if s.phase != phaseStart && s.phase != phasePlay || s.world.isPlayerGone() {
		return
	}
	s.paused = false
	if s.world.state == stateUnborn || !s.world.hasPlayer() {
		s.lose()
		return
	}
	s.showEvents(ctx, s.world.giveUp())
}

// skip goes to the next cave. It does nothing after a death, which has to cost a life, and at the start of a
// cave, because N also starts a new game on the title screen and can still be held down.
func (s *playScene) skip() {
	if s.phase != phasePlay || !s.canContinue() {
		return
	}
	s.paused = false
	s.game.round.skip()
	s.setPhase(phaseCover)
	s.game.snd.play(s.game.snd.cover)
}

func (s *playScene) hudValues() hudValues {
	return hudValues{s.game.round.score, s.game.round.lives, s.world.collected}
}

// secondsShown returns the time for the status line.
func (s *playScene) secondsShown() int {
	switch {
	case s.phase == phaseBonus:
		return s.bonusLeft
	case s.phase > phaseBonus:
		return 0
	}
	return s.world.secondsLeft()
}

// isUrgent reports whether there is hardly any time left.
func (s *playScene) isUrgent() bool {
	return s.phase == phasePlay && s.world.hasStarted && s.world.state == stateAlive && s.world.secondsLeft() < urgentSeconds
}

// message returns a text for the line above the status line. It can be empty.
func (s *playScene) message() (string, gp.Color) {
	blink := gp.MixColors(lampColor.Darker(0.4), lampColor, 0.5+0.5*sin(float32(s.sprite.tick/lightTicks)*0.6))
	switch {
	case s.isWaiting:
		return "Press a key to continue", blink
	case s.phase == phaseTimeout:
		return "Time over", gp.ColorFromRGB(0xff4030)
	case s.phase == phaseStart || s.world.state == stateUnborn:
		return s.world.cave.name, lampColor
	case s.game.keys.snapNext:
		return "Take without moving: press a direction", blink
	default:
		return "", gp.Color{}
	}
}
