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
	wonTime      = 60 // The player jumps into the exit.
	bonusEndTime = 90 // The points of a bonus stage are shown.
	deadTime     = 24 // After the ticks of the death.

	fadeTime  = 400 * time.Millisecond
	skipPause = time.Second // A skip key that comes sooner after the last one is held down.
)

// phase is what happens in the play scene now.
type phase uint8

const (
	phaseIntro phase = iota // The camera flies to the player, and the bricks fall.
	phasePlay               // The world moves.
	phaseWon
	phaseDead
	phaseSkipped
	phaseDone
)

// game is what stays from one try to the next, because each try has its own scene.
type game struct {
	round  round
	snd    *audio
	save   *saveFile // It has no file if nothing should be saved.
	isCalm bool
	scene  *playScene // The current one. It is nil if the player left between two tries.
	count  int        // Of the scenes.
	carded string     // The ID of the last title card.
	keys   control

	skipKeyAt time.Time // When the last key for skipping a stage came.
}

func newGame(r round, snd *audio, save *saveFile, isCalm bool) *game {
	return &game{round: r, snd: snd, save: save, isCalm: isCalm}
}

// next returns the scene that comes now: a card, the next try, or the last screen.
func (g *game) next() gp.Scene {
	g.scene = nil
	switch {
	case g.round.isOver():
		return newOverScene(g)
	case g.round.leg == legEnding:
		g.save.finish(&g.round)
		return newEndingScene(g)
	}
	g.save.start(&g.round)
	if card := g.card(); card != nil {
		return card
	}
	return g.newScene()
}

// newScene returns the scene for the next try. The camera starts at the player there, and the size of a scene
// can't change, so a scene can't be used for a second try.
func (g *game) newScene() *playScene {
	g.count++
	g.keys.reset()
	g.scene = newPlayScene(g, g.round.newWorld(rand.Uint64()))
	return g.scene
}

// playScene is one try to get through a stage.
type playScene struct {
	*gp.BaseScene
	*arenaView
	game *game

	// input returns what the player does in the next tick.
	input func(w *world) move

	control  *controlSprite
	focus    *focusSprite
	hud      *hudSprite
	pauseDlg *dialogSprite
	waitDlg  *dialogSprite
	shaders  *gp.OffScreenSprite
	fadeOut  *gp.FadeOutShader
	iris     *shaders.IrisShader

	phase     phase
	age       int // Frames since the start of the phase.
	flight    int // Frames that are left of the flight of the camera.
	paused    bool
	isWaiting bool // Whether the game was continued and waits for a key.
	isLeaving bool // Whether the scene fades out for the title screen.
	last      time.Time
	points    int // That the world has already added to the score.
	gray      float32
	comboAge  int // Frames since the last bomb of a chain.
	combo     event
}

func newPlayScene(g *game, w *world) *playScene {
	s := &playScene{
		arenaView: newArenaView(w, g.isCalm),
		game:      g,
		input:     g.keys.next,
		focus:     newFocusSprite(),
		iris:      newIris(),
		comboAge:  1000,
		pauseDlg: newDialog("pause", dialogImage("PAUSE", lampColor,
			"[P]              Continue",
			"[Arrows] [WASD]  Run until the way is blocked",
			"[C] [.]          Stop",
			"[Space]          Place a bomb",
			"[X] [Enter]      Detonator",
			"[Z] [,]          Throw a bomb",
			"[R]              Give up: lose a life",
			"[N]              Skip this stage",
			"[Ctrl+A]         Sound on and off",
			"[Esc]            Menu",
			"[Q]              Quit",
		)),
		waitDlg: newDialog("wait", dialogImage("READY?", lampColor,
			"Press any key to go on",
			"[Esc]            Menu",
		)),
	}
	s.control = &controlSprite{gp.NewCanvasSprite("control", nil, nil), s}
	s.hud = newHUD(s)
	s.fadeOut = gp.NewFadeOutShader(gp.DurationShaderOptions{
		EntireFrame: true, Duration: fadeTime, BgPx: bgPx,
		OnFinish: func(ctx gp.SceneObjectContext) { s.toTitle(ctx) },
	})
	s.shaders = gp.NewOffScreenSprite("shaders", []gp.Shader{&arenaShader{scene: s}, &warpShader{view: s.arenaView}, s.iris, s.fadeOut})
	if w.kind == kindStage {
		s.flight = flightTime
	}
	s.moveFocus()

	floor := s.look.floor[0]
	s.BaseScene = gp.NewScene(fmt.Sprintf("stage-%d", g.count), sceneDim(w), gp.NewPixelBg(' ', floor, floor), s.objects()...)
	setUpCamera(s.Camera())
	return s
}

// objects returns the objects of the scene. The control sprite is the first one, so that the others see the
// world as it is after the update.
func (s *playScene) objects() []gp.SceneObject {
	return []gp.SceneObject{newQuitSprite(), s.control, s.focus, s.sprite, s.sparks, s.hud, s.shaders, s.pauseDlg, s.waitDlg}
}

// OnActivate implements [gp.Scene]. It continues a game that the player has left. The rest of the intro is left
// out, because the game would wait with the camera in flight and the bricks in the air.
func (s *playScene) OnActivate() {
	if !s.isLeaving {
		return
	}
	s.isLeaving, s.isWaiting, s.paused = false, true, false
	if s.phase == phaseIntro {
		s.flight, s.sprite.intro = 0, introDone
		s.setPhase(phasePlay)
	}
}

// controlSprite calls the scene on each frame.
type controlSprite struct {
	*gp.CanvasSprite
	scene *playScene
}

// Update implements [gp.SceneObject].
func (s *controlSprite) Update(ctx gp.SceneObjectContext) {
	s.CanvasSprite.Update(ctx)
	s.scene.step(ctx)
}

// isStill reports whether the world waits for the player.
func (s *playScene) isStill() bool { return s.paused || s.isWaiting || s.isLeaving }

// step handles the key of the frame and moves the game on.
func (s *playScene) step(ctx gp.SceneObjectContext) {
	now := ctx.FrameStart()
	delta := now.Sub(s.last)
	s.last = now
	s.frame = ctx.CameraFrame()
	if ev, ok := ctx.KeyboardEvent(); ok {
		s.press(ev.Key)
	}
	s.update()
	if !s.isStill() {
		s.comboAge++
		s.advance(ctx, delta)
	}
	s.moveFocus()
	s.pauseDlg.SetVisible(s.paused)
	s.waitDlg.SetVisible(s.isWaiting)
	s.loopSounds()
}

// moveFocus moves the invisible object that the camera follows.
func (s *playScene) moveFocus() {
	x, y := s.sprite.actorPos(s.world.player.place)
	if b := &s.world.extras.boss; b.world > 0 { // Between the player and the boss.
		bx, by := s.sprite.actorPos(b.place)
		x, y = (3*x+bx)/4, (3*y+by)/4
	}
	step := float32(panStep)
	if s.flight > 0 {
		x = s.world.w*tileW - tileW - (s.world.w*tileW-x)*(flightTime-s.flight)/flightTime
		step = 4 * panStep
	}
	s.focus.moveTo(x, y)
	if s.BaseScene != nil {
		cam := s.Camera()
		cam.SetFocusFrameInsets(focusInsets(s.frame))
		cam.SetPanningStepX(step)
		cam.SetPanningStepY(step / 2)
	}
}

func (s *playScene) setPhase(p phase) { s.phase, s.age = p, 0 }

func (s *playScene) advance(ctx gp.SceneObjectContext, delta time.Duration) {
	s.age++
	switch s.phase {
	case phaseIntro:
		if s.flight > 0 {
			s.flight--
		} else {
			s.sprite.intro++
		}
		if s.age == 1 {
			s.game.snd.playJingle(s.game.snd.stageStart)
		}
		if s.sprite.intro >= introDone {
			s.setPhase(phasePlay)
		}
	case phasePlay:
		s.runTicks(delta, func() move { return s.input(s.world) }, func(events []event) { s.showEvents(ctx, events) })
		switch s.world.state {
		case stateWon:
			s.win()
		case stateDied:
			x, y := s.actorCenter(s.world.player.place)
			s.iris.Close(x, y, deadTime)
			s.game.round.lose(s.world)
			if s.game.round.isOver() {
				s.game.save.over(&s.game.round)
			}
			s.setPhase(phaseDead)
		}
	case phaseWon:
		if s.age >= s.wonTime() {
			s.finish(ctx)
		} else if s.age == s.wonTime()-20 && s.world.kind == kindStage {
			x, y := s.actorCenter(s.world.player.place)
			s.iris.Close(x, y, 18)
		}
	case phaseDead, phaseSkipped:
		if s.age > deadTime {
			s.finish(ctx)
		}
	}
}

func (s *playScene) wonTime() int {
	if s.world.kind == kindBonus {
		return bonusEndTime
	}
	return wonTime
}

// win ends the try with a win.
func (s *playScene) win() {
	s.sprite.wave = true
	s.game.round.win(s.world)
	s.setPhase(phaseWon)
}

// skip goes on to what comes after this stage, boss fight or bonus stage. It does nothing when the try is
// already decided: a death has to cost a life.
func (s *playScene) skip() {
	if !s.canContinue() || s.world.state != statePlaying || s.world.isDying() || s.world.isBossDying() {
		return
	}
	s.paused = false
	s.game.keys.reset()
	s.game.round.skip(s.world)
	x, y := s.actorCenter(s.world.player.place)
	s.iris.Close(x, y, deadTime)
	s.setPhase(phaseSkipped)
}

// showEvents starts the sounds and effects for the events of a tick, and counts the points.
func (s *playScene) showEvents(ctx gp.SceneObjectContext, events []event) {
	s.game.round.add(s.world.points - s.points)
	s.points = s.world.points
	s.game.snd.playEvents(events, s.arenaView)
	for _, e := range events {
		if e.kind == evChain {
			s.combo, s.comboAge = e, 0
		}
		s.showEffects(ctx, e)
	}
}

// loopSounds keeps the music and the loops of the scene going.
func (s *playScene) loopSounds() {
	if s.isLeaving || s.phase == phaseDone {
		return
	}
	s.game.snd.update(s)
}

// finish goes to the next try, or to the last screen.
func (s *playScene) finish(ctx gp.SceneObjectContext) {
	s.setPhase(phaseDone)
	next := s.game.next()
	ctx.AddScene(next)
	ctx.DeleteAndSwitchScene(next.ID())
}

// leave goes back to the title screen. The player can continue there.
func (s *playScene) leave() {
	if s.isLeaving || s.phase == phaseDone {
		return
	}
	s.isLeaving = true
	s.game.keys.reset()
	s.game.snd.stop(fadeTime)
	switch { // The try is over, so what would come later has to happen now.
	case s.phase == phasePlay && s.world.isBossDying():
		s.world.state = stateWon
		s.win()
	case s.phase == phasePlay && s.world.isDying():
		s.game.round.lose(s.world)
		s.setPhase(phaseDead)
		if s.game.round.isOver() {
			s.game.save.over(&s.game.round)
		}
	}
	s.fadeOut.Start()
}

// canContinue reports whether the try isn't over.
func (s *playScene) canContinue() bool { return s.phase == phaseIntro || s.phase == phasePlay }

func (s *playScene) toTitle(ctx gp.SceneObjectContext) {
	if s.canContinue() {
		ctx.SwitchScene(titleID)
		return
	}
	if s.game.round.leg == legEnding { // Nobody should miss that.
		s.finish(ctx)
		return
	}
	s.game.scene = nil
	if g := s.game; !g.round.isOver() {
		g.save.start(&g.round)
	}
	ctx.DeleteAndSwitchScene(titleID)
}

func (s *playScene) press(key gp.KeyboardKey) {
	switch key {
	case gp.KeyCtrlA:
		s.game.snd.toggle()
		return
	case gp.KeyEsc:
		s.leave()
		return
	}
	isSkip := false
	if key == gp.KeyLoN || key == gp.KeyUpN {
		// Also when the stage is over, so that a key that is held down doesn't skip the next one too.
		isSkip = s.last.Sub(s.game.skipKeyAt) >= skipPause
		s.game.skipKeyAt = s.last
	}
	if s.isLeaving { // It is already decided whether the player can continue.
		return
	}
	if s.phase == phaseIntro && !s.isStill() {
		s.flight = 0
	}
	s.isWaiting = false
	if isSkip {
		s.skip()
		return
	}
	keys := &s.game.keys
	switch key {
	case gp.KeyLoP, gp.KeyUpP:
		if s.phase == phasePlay || s.phase == phaseIntro {
			s.paused = !s.paused
			s.game.snd.play(s.game.snd.pause)
		}
		return
	case gp.KeyLoR, gp.KeyUpR:
		if s.phase == phasePlay && !s.world.isDying() && !s.world.isBossDying() {
			s.paused = false
			s.show(s.world.giveUp())
		}
		return
	}
	if s.paused || s.phase != phasePlay || s.world.isDying() {
		return
	}
	switch key {
	case gp.KeyLoC, gp.KeyUpC, gp.KeyPeriod:
		keys.stop()
	case gp.KeySpace:
		keys.bomb = true
	case gp.KeyLoX, gp.KeyUpX, gp.KeyEnter:
		keys.detonate = true
	case gp.KeyLoZ, gp.KeyUpZ, gp.KeyComma:
		keys.throw = true
	default:
		if d := keyDirection(key); d != dirNone {
			keys.press(d, s.world)
		}
	}
}

// show is showEvents for events that come outside of a tick.
func (s *playScene) show(events []event) {
	s.game.keys.reset()
	s.game.snd.playEvents(events, s.arenaView)
	for _, e := range events {
		s.showEffects(nil, e)
	}
}

// keyDirection returns the direction of a key, or dirNone.
func keyDirection(key gp.KeyboardKey) direction {
	switch key {
	case gp.KeyLeft, gp.KeyLoA, gp.KeyUpA:
		return dirLeft
	case gp.KeyRight, gp.KeyLoD, gp.KeyUpD:
		return dirRight
	case gp.KeyUp, gp.KeyLoW, gp.KeyUpW:
		return dirUp
	case gp.KeyDown, gp.KeyLoS, gp.KeyUpS:
		return dirDown
	default:
		return dirNone
	}
}

// isUrgent reports whether there is hardly any time left.
func (s *playScene) isUrgent() bool {
	return s.phase == phasePlay && s.world.kind != kindBonus && s.world.timeLeft < shortTime && s.world.timeLeft > 0
}

// message returns a text for the line above the status line. It can be empty.
func (s *playScene) message() (string, gp.Color) {
	blink := mix(lampColor.Darker(0.4), lampColor, 0.5+0.5*sin(float32(s.tick/lightTicks)*0.4))
	w := s.world
	switch {
	case s.isWaiting:
		return "Press a key to continue", blink
	case s.phase == phaseIntro && w.kind == kindStage:
		return fmt.Sprintf("Stage %d - %s", w.stage, s.look.name), s.look.accent
	case s.phase == phaseWon && w.kind == kindBonus:
		return fmt.Sprintf("Bonus: %d points", w.points), lampColor
	case w.kind == kindStage && w.timeLeft == 0:
		return "Time over", alarmColor
	case w.kind == kindStage && w.isCleared && s.phase == phasePlay && !w.hasExit():
		return "All enemies are gone. Find the exit.", openColor
	default:
		return "", gp.Color{}
	}
}

// hasExit reports whether the exit isn't hidden anymore.
func (w *world) hasExit() bool { return w.exitCell() >= 0 }

func (w *world) exitCell() int {
	for i := range w.w * w.h {
		if w.tiles[i] == tileExit {
			return i
		}
	}
	return -1
}

// exitArrow returns an arrow at the edge of the frame that points to an open exit out of view.
func (s *playScene) exitArrow(frame gp.Rect) (x, y int, text string, ok bool) {
	if s.phase != phasePlay || s.world.numLiving() > 0 {
		return 0, 0, "", false
	}
	cell := s.world.exitCell()
	if cell < 0 || s.world.kind != kindStage {
		return 0, 0, "", false
	}
	area := arenaRect(frame)
	cx, cy := s.center(cell)
	x, y = int(cx), int(cy)
	if area.Contains(x, y) {
		return 0, 0, "", false
	}
	text = " EXIT > "
	switch {
	case x < area.X:
		text = " < EXIT "
	case x > area.XMax():
	case y < area.Y:
		text = " ^ EXIT "
	default:
		text = " v EXIT "
	}
	x = min(max(x-len(text)/2, area.X), area.XMax()+1-len(text))
	return x, min(max(y, area.Y), area.YMax()), text, true
}

// arenaShader lights the arena of a play scene.
type arenaShader struct{ scene *playScene }

// Render implements [gp.Shader].
func (s *arenaShader) Render(ctx gp.SceneObjectContext, _ gp.Rect, _ bool) {
	c, area := ctx.Canvas(), arenaRect(ctx.CameraFrame())
	s.scene.light.shade(c, area, s.scene.mood())
	if s.scene.isXRay() {
		drawOutlines(c, area, shaders.ToRGB(chainColors[len(chainColors)-1]))
	}
	if s.scene.gray > 0 { // A slow line goes over the picture.
		y := area.Y + s.scene.tick/4%area.Height()
		for x := area.X; x <= area.XMax(); x++ {
			zpx := c.ZPixel(x, y)
			bg, _ := zpx.Px.Bg()
			c.DrawPixel(zpx.Px.WithFg(mix(zpx.Px.Fg, white, 0.3*s.scene.gray)).WithBg(mix(bg, white, 0.14*s.scene.gray)), x, y, zpx.Z)
		}
	}
}

// chainTime is how long the look of a chain stays after its last bomb, in frames.
const chainTime = 40

// mood returns how the picture looks now.
func (s *playScene) mood() mood {
	if s.paused || s.isWaiting {
		s.gray = min(s.gray+0.15, 1)
	} else {
		s.gray = max(s.gray-0.15, 0)
	}
	md := mood{dim: 1 - 0.45*s.gray, gray: 0.9 * s.gray}
	if s.isUrgent() {
		md.alarm = 0.55 + 0.45*sin(float32(s.tick/2)*0.4)
	}
	if left := 1 - float32(s.comboAge)/chainTime; left > 0 {
		if level := int(s.combo.typ); level >= 2 {
			md.edge = shaders.ToRGB(chainColors[level]).Scale(0.5 * left)
			if level >= 3 {
				md.vivid = 0.5 * left
			}
		}
	}
	if b := &s.world.extras.boss; b.dying > 0 {
		md.vivid = max(md.vivid, 0.3)
	}
	return md
}

// xrayTime is for how many frames the biggest chain shows only outlines. The world stands still for as long.
const xrayTime = 3

// isXRay reports whether the picture is only outlines, which is the flash of the biggest chain.
func (s *playScene) isXRay() bool {
	return int(s.combo.typ) >= len(chainLevels) && s.comboAge < xrayTime && !s.isCalm && !s.isStill()
}

// chainColors are the colors of the number of a chain, by its level.
var chainColors = [...]gp.Color{textColor, lampColor, fireColors[2], hex(0xff5a8c), hex(0x8cf0ff)}
