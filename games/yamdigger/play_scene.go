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

// speeds are the speeds that the player can choose, in ticks per second.
var speeds = []int{11, 14, 18, 23}

const (
	normalSpeed = 2 // Index in speeds.
	maxKeys     = 2 // How many keys can wait for a tick.

	deathTime = 900 * time.Millisecond // How long the effects of a death are shown before the fade.
	winTime   = 400 * time.Millisecond // The same for the end of a level.
	fadeTime  = 500 * time.Millisecond
	irisTime  = 700 * time.Millisecond // At the start of a level.
	skipPause = time.Second            // A skip key that comes sooner after the last one is held down.
	popTime   = 20                     // Frames for which a number in the HUD glows after a change.
)

// phase is what happens in the play scene now.
type phase uint8

const (
	phaseReady  phase = iota // Waits for the first key of the level.
	phasePlay                // The world moves.
	phaseDying               // The player explodes.
	phaseWon                 // The player is in the door.
	phaseFading              // The level, or at the end the whole scene, fades out.
	phaseOver                // Shows the dialog after a win or a loss.
)

// playScene is one game, from the first level to a win or a loss. The title scene creates a new one for
// each game, and can also continue one that the player has left.
type playScene struct {
	*gp.BaseScene
	levels []*level
	snd    *audio
	rng    *rand.Rand
	round  round
	world  *world
	number int // Number of the level that is shown, from 1.

	control  *controlSprite
	field    *fieldSprite
	end      *endSprite // Behind endDlg.
	fx       *effects
	sparks   *gp.ParticleSprite // Shows fx.
	shaders  *gp.OffScreenSprite
	pauseDlg *gp.CenteredImageSprite
	endDlg   *gp.CenteredImageSprite

	fadeIn     *shaders.FadeInShader
	fadeOut    *gp.FadeOutShader
	iris       *shaders.IrisShader
	isNewLevel bool                            // The effects of its start are still to come.
	afterFade  func(ctx gp.SceneObjectContext) // Called when fadeOut is finished.

	phase          phase
	paused         bool
	isLeaving      bool  // Whether the fade is for the whole scene. Stays true until the game is continued.
	leftPhase      phase // The phase in which the player left.
	speed          int   // Index in speeds.
	keys           []action
	last           time.Time // Start of the last frame.
	elapsed        time.Duration
	skipKeyAt      time.Time // When the last key for skipping a level came.
	endedAt        time.Time // When the player died or was in the door.
	shown          round     // What the HUD has shown before.
	scorePop       int       // Frames for which the score still glows.
	livesPop       int
	lastX          int // Column of the player on the last frame.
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
		fx:     newEffects(),
		endDlg: newDialog(dialogImage("", textColor)),
		pauseDlg: newDialog(dialogImage("PAUSE", yamPx.Fg,
			"[P]        Continue",
			"[R]        Give up: lose a life",
			"[N]        Skip level: lose points",
			"[+] [-]    Speed",
			"[CTRL+A]   Sound on and off",
			"[SPACE]    Menu",
			"[Q]        Quit",
		)),
	}
	s.control = &controlSprite{gp.NewCanvasSprite("hud", s.drawHUD, nil), s}

	skipHUD := func(_ gp.ZPixel, _, y int) bool { return !s.isLeaving && y >= s.fieldY+fieldH }
	s.fadeIn = shaders.NewFadeInShader(gp.DurationShaderOptions{
		EntireFrame: true, Duration: fadeTime, BgPx: bgPx, Skip: skipHUD,
	})
	s.fadeOut = gp.NewFadeOutShader(gp.DurationShaderOptions{
		EntireFrame: true, Duration: fadeTime, BgPx: bgPx, Skip: skipHUD,
		OnFinish: func(ctx gp.SceneObjectContext) { s.afterFade(ctx) },
	})
	s.shown = s.round
	s.fx.wall, s.fx.hides = s.isWall, s.hidesDots
	s.sparks = s.fx.NewSprite("particles")
	s.iris = shaders.NewIrisShader(shaders.IrisOptions{
		BgPx: bgPx, EdgeFg: lavaLight.Color(), EdgeBg: lavaLight.Color(),
		Area: func(gp.Rect) gp.Rect { return s.fx.area },
		Skip: func(zpx gp.ZPixel, _, _ int) bool { return zpx.Z == dialogZ },
	})
	s.end = newEndSprite(s.fx)
	s.shaders = gp.NewOffScreenSprite("shaders", []gp.Shader{
		&fieldShader{scene: s}, s.fx.newWaveShader(), s.iris, s.fadeIn, s.fadeOut,
	})

	s.startLevel()
	s.BaseScene = gp.NewScene("play", gp.Dim{}, bgPx,
		newQuitSprite(), s.control, s.field, s.end, s.sparks, s.shaders, s.pauseDlg, s.endDlg)
	return s
}

// OnActivate implements [gp.Scene]. It continues a game that the player has left. The world waits
// for a key, as at the start of a level.
func (s *playScene) OnActivate() {
	if !s.isLeaving { // A new game.
		return
	}
	s.isLeaving = false
	s.paused = false
	if s.leftPhase != phaseReady && s.leftPhase != phasePlay { // The level was over.
		s.startLevel()
		return
	}
	s.phase = phaseReady
	s.keys = nil
	s.fadeIn.Start()
}

// OnDeactivate implements [gp.Scene].
func (s *playScene) OnDeactivate() { s.snd.stop(0) }

// controlSprite calls the scene on each frame and draws the HUD.
type controlSprite struct {
	*gp.CanvasSprite
	scene *playScene
}

// Update implements [gp.SceneObject].
func (s *controlSprite) Update(ctx gp.SceneObjectContext) {
	s.CanvasSprite.Update(ctx)
	s.scene.update(ctx)
}

// startLevel starts the current level. After a death in it, the yams that are gone stay gone.
func (s *playScene) startLevel() {
	l := s.levels[s.round.level]
	if isRetry := s.world != nil && s.number == s.round.level+1; isRetry {
		s.world = s.world.restart(l, s.rng)
	} else {
		s.world = newWorld(l, s.rng)
	}
	s.number = s.round.level + 1
	s.field.world = s.world
	s.field.rim = rimColor(s.number)
	s.phase = phaseReady
	s.keys = nil
	s.elapsed = 0
	s.field.hidePlayer = false
	s.lastX = s.world.player.px
	s.fx.clear()
	s.isNewLevel = true
	s.fadeIn.Start()
}

// update handles the key of the frame and moves the game on.
func (s *playScene) update(ctx gp.SceneObjectContext) {
	c := ctx.Canvas()
	s.fieldX, s.fieldY = fieldOrigin(c)
	if s.phase == phaseOver {
		s.fx.area = c.Rect()
	} else {
		s.fx.area = gp.NewRect(s.fieldX, s.fieldY, gp.MustDim(fieldW, fieldH))
	}
	s.fx.update()
	if s.isNewLevel { // Not earlier, because the place of the field was unknown.
		s.isNewLevel = false
		x, y := playerCenter(s.world)
		s.fx.gather(30, 9, particles.Particle{X: x, Y: y, Life: 22, Chars: "·+*", Colors: soulColors[:3], Z: fxZ})
		x, y = s.fx.onScreen(x, y)
		s.iris.Open(x, y, int(irisTime/gp.FrameTime))
	}
	now := ctx.FrameStart()
	delta := now.Sub(s.last)
	s.last = now
	if ev, ok := ctx.KeyboardEvent(); ok {
		s.press(ev.Key)
	}
	switch s.phase {
	case phasePlay:
		if !s.paused {
			s.advance(delta)
		}
	case phaseDying:
		if now.Sub(s.endedAt) >= deathTime {
			s.fadeOutThen(s.afterDeath)
		}
	case phaseWon:
		if now.Sub(s.endedAt) >= winTime {
			s.fadeOutThen(s.afterWin)
		}
	}
	if s.phase == phaseOver {
		s.end.animate()
	} else {
		s.animate()
	}
	s.updatePops()
	s.pauseDlg.SetVisible(s.paused)
	if !s.isLeaving {
		s.snd.loopMusic()
	}
	// In all other phases the player doesn't fall anymore, or not yet.
	s.snd.loopFall(s.phase == phasePlay && !s.paused && s.world.player.falling)
}

// advance runs a tick when it is time for one. It never runs more than one, so that the game doesn't
// jump after a slow frame.
func (s *playScene) advance(delta time.Duration) {
	period := time.Second / time.Duration(speeds[s.speed])
	s.elapsed = min(s.elapsed+delta, period+gp.FrameTime)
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
		s.show(e)
	}
	switch s.world.state {
	case stateWon:
		s.phase = phaseWon
		s.endedAt = s.last
	case stateDied:
		s.die()
	}
}

// show starts the sound and the effects for an event.
func (s *playScene) show(e event) {
	s.snd.playEvent(e.kind)
	s.showEffects(e)
	if e.kind == evYam {
		s.fx.label(fmt.Sprintf("+%d", e.points()), int(e.x)*cellW-1, int(e.y)*cellH-1)
	}
}

func (s *playScene) press(key gp.KeyboardKey) {
	if key == gp.KeyCtrlA {
		s.snd.toggle()
		return
	}
	if key == gp.KeySpace {
		s.leave()
		return
	}
	if s.phase == phaseOver {
		if key == gp.KeyEnter {
			s.leave()
		}
		return
	}
	switch key {
	case gp.KeyPlus, gp.KeyEqual:
		s.speed = min(s.speed+1, len(speeds)-1)
		return
	case gp.KeyMinus:
		s.speed = max(s.speed-1, 0)
		return
	}
	isSkip := false
	if key == gp.KeyLoN || key == gp.KeyUpN {
		// Also during a fade, so that a key that is held down doesn't skip the next level too.
		isSkip = s.last.Sub(s.skipKeyAt) >= skipPause
		s.skipKeyAt = s.last
	}
	if s.phase != phaseReady && s.phase != phasePlay {
		return
	}
	if isSkip {
		s.skipLevel()
		return
	}
	switch key {
	case gp.KeyLoP, gp.KeyUpP:
		s.paused = !s.paused
		return
	case gp.KeyLoR, gp.KeyUpR:
		if s.phase == phasePlay || s.world.ticks > 0 { // Before that, there is nothing to restart.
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
func keyAction(key gp.KeyboardKey) action {
	switch key {
	case gp.KeyLeft, gp.KeyLoA, gp.KeyUpA:
		return actLeft
	case gp.KeyRight, gp.KeyLoD, gp.KeyUpD:
		return actRight
	case gp.KeyUp, gp.KeyLoW, gp.KeyUpW:
		return actUp
	case gp.KeyDown, gp.KeyLoS, gp.KeyUpS:
		return actDown
	case gp.KeyLoZ, gp.KeyUpZ, gp.KeyComma:
		return actShootLeft
	case gp.KeyLoX, gp.KeyUpX, gp.KeyPeriod:
		return actShootRight
	case gp.KeyLoC, gp.KeyUpC:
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
	s.endedAt = s.last
	s.explodePlayer()
}

// skipLevel goes to the next level for a loss of points. The last level can't be skipped, because that
// would win the game.
func (s *playScene) skipLevel() {
	if s.round.level+1 >= len(s.levels) {
		return
	}
	s.round.skipLevel()
	s.paused = false
	s.fadeOutThen(func(gp.SceneObjectContext) { s.startLevel() })
}

// isFinished reports whether the game is won or lost, also before the end screen is shown.
func (s *playScene) isFinished() bool { return s.round.lives == 0 || s.round.level >= len(s.levels) }

// leave goes back to the title screen. The game can be continued there if it isn't finished.
func (s *playScene) leave() {
	if s.isLeaving {
		return
	}
	s.isLeaving = true
	s.leftPhase = s.phase
	s.snd.stop(fadeTime)
	toTitle := func(ctx gp.SceneObjectContext) {
		if s.isFinished() {
			ctx.DeleteAndSwitchScene("title")
		} else {
			ctx.SwitchScene("title")
		}
	}
	if s.phase == phaseFading { // The level is already half dark, so don't start the fade again.
		s.afterFade = toTitle
		return
	}
	s.fadeOutThen(toTitle)
}

func (s *playScene) fadeOutThen(f func(ctx gp.SceneObjectContext)) {
	s.phase = phaseFading
	s.afterFade = f
	s.fadeOut.Start()
	if !s.isLeaving {
		x, y := s.fx.onScreen(playerCenter(s.world))
		s.iris.Close(x, y, int(fadeTime/gp.FrameTime))
	}
}

func (s *playScene) afterDeath(gp.SceneObjectContext) {
	if s.round.lives > 0 {
		s.startLevel()
	} else {
		s.snd.play(s.snd.lost)
		s.showEnd(false)
	}
}

func (s *playScene) afterWin(gp.SceneObjectContext) {
	if s.round.level < len(s.levels) {
		s.startLevel()
	} else {
		s.snd.play(s.snd.won)
		s.showEnd(true)
	}
}

// showEnd shows the end screen and the last dialog in place of the level.
func (s *playScene) showEnd(isWon bool) {
	s.phase = phaseOver
	s.snd.music.Stop(fadeTime) // It starts again after the win or game over sound.
	s.field.SetVisible(false)
	s.fx.clear()
	s.fx.wall, s.fx.hides = nil, nil
	s.iris.Stop()
	s.end.show(isWon)
	title, color := "GAME OVER", lostColor
	if isWon {
		title, color = "YOU WIN!", openDoorPx.Fg
	}
	s.endDlg.SetImage(dialogImage(title, color,
		fmt.Sprintf("Score      %06d", s.round.score),
		fmt.Sprintf("Level      %d of %d", s.number, len(s.levels)),
		"",
		"[SPACE]    Menu",
		"[CTRL+A]   Sound on and off",
		"[Q]        Quit",
	))
	s.endDlg.SetVisible(true)
}

// updatePops lets the score and the lives glow when they change.
func (s *playScene) updatePops() {
	s.scorePop, s.livesPop = max(s.scorePop-1, 0), max(s.livesPop-1, 0)
	if s.round.score != s.shown.score {
		s.scorePop = popTime
	}
	if s.round.lives != s.shown.lives {
		s.livesPop = popTime
	}
	s.shown = s.round
}

func (s *playScene) drawHUD(ctx gp.SceneObjectContext) {
	c := ctx.Canvas()
	x, y := fieldOrigin(c)
	y += fieldH
	type part struct {
		label, value string
		color        gp.Color
	}
	// drawLine draws the status line in the center below the field.
	drawLine := func(z int, parts ...part) {
		const gap = 4 // So narrow that all parts fit on the line.
		if !s.snd.on {
			parts = append(parts, part{"", "Sound off", labelPx.Fg})
		}
		w := gap * (len(parts) - 1)
		for _, p := range parts {
			w += len(p.label) + len(p.value)
		}
		px := x + (fieldW-w)/2
		for _, p := range parts {
			c.DrawPixels(gp.StyledString(p.label, labelPx.Fg), px, y+1, z)
			px += len(p.label)
			c.DrawPixels(gp.StyledString(p.value, p.color), px, y+1, z)
			px += len(p.value) + gap
		}
	}
	if s.phase == phaseOver { // The dialog has the score.
		drawLine(bubbleZ)
		return
	}
	tick := s.fx.Tick() / lightTicks
	for i := range fieldW { // A glow runs along the line.
		glow := 0.5 + 0.5*sin(float32(i)*0.12-float32(tick)*0.25)
		c.DrawPixel(gp.NewPixel('━', gp.MixColors(hudLineColor, keyColor, glow*glow)), x+i, y, 0)
	}
	if s.phase == phaseReady {
		verb := "start"
		if s.world.ticks > 0 {
			verb = "continue"
		}
		text := fmt.Sprintf(" Level %d: press a direction or shooting key to %s ", s.number, verb)
		color := gp.MixColors(keyColor, playerPx.Fg, 0.5+0.5*sin(float32(tick)*0.6))
		c.DrawPixels(gp.StyledString(text, color), x+(fieldW-len(text))/2, y, 0)
	}
	pop := func(px gp.Pixel, color gp.Color, left int) gp.Color {
		return gp.MixColors(px.Fg, color, float32(left)/popTime)
	}
	drawLine(0,
		part{"Score ", fmt.Sprintf("%06d", s.round.score), pop(playerPx, yamPx.Fg, s.scorePop)},
		part{"Yams ", fmt.Sprintf("%2d/%d", s.world.yamsGone(), s.world.yamsForDoor()), pop(yamCountPx, playerPx.Fg, s.scorePop)},
		part{"Lives ", fmt.Sprintf("%3d", s.round.lives), pop(playerPx, lostColor, s.livesPop)},
		part{"Level ", fmt.Sprintf("%2d/%d", s.number, len(s.levels)), playerPx.Fg},
		part{"Speed ", fmt.Sprintf("%d/%d", s.speed+1, len(speeds)), playerPx.Fg},
		part{"", "Space - Menu", keyColor},
	)
}
