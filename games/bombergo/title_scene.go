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

const (
	titleID  = "title"
	menuW    = 92
	menuRows = 7
	demoTime = 20 * gp.FPS // For one world.
)

// The rows of the menu.
const (
	rowContinue = iota
	rowNew
	rowMode
	rowWorld
	numRows
)

// titleKeys are the keys on the title screen.
var titleKeys = [][2]string{
	{"Arrows WASD", "Run"}, {"C  .", "Stop"},
	{"Space", "Place a bomb"}, {"P  R", "Pause, give up"},
	{"X  Enter", "Detonator"}, {"Ctrl-A", "Sound on, off"},
	{"Z  ,", "Throw a bomb"}, {"Esc  Q", "Menu, quit"},
}

// titleScene shows the title until the player starts or continues a game.
type titleScene struct {
	*gp.BaseScene
	objs  []gp.SceneObject
	first start
	snd   *audio
	save  *saveFile
	game  *game // The last one, or nil.

	rules  *rules // The mode that is chosen.
	world  int    // The world that is chosen, from 1.
	row    int
	calm   bool
	logo   *logo
	demo   *arenaView
	pilot  pilot
	shown  int // Frames of all arenas.
	last   time.Time
	screen gp.Rect

	fadeOut *gp.FadeOutShader
	isGone  bool // Whether a game starts.
}

// titleSprite draws the title screen and moves everything on it.
type titleSprite struct {
	*gp.CanvasSprite
	scene *titleScene
}

// Update implements [gp.SceneObject].
func (s *titleSprite) Update(ctx gp.SceneObjectContext) {
	s.CanvasSprite.Update(ctx)
	s.scene.step(ctx)
}

func newTitleScene(first start, snd *audio, save *saveFile, isCalm bool) *titleScene {
	s := &titleScene{first: first, snd: snd, save: save, rules: first.rules, world: 1, calm: isCalm, logo: newLogo("BOMBERGO")}
	s.demo = newArenaView(newDemoWorld(1, 15, 5, rand.Uint64()), isCalm)
	s.fadeOut = gp.NewFadeOutShader(gp.DurationShaderOptions{
		EntireFrame: true, Duration: fadeTime, BgPx: bgPx, OnFinish: s.open,
	})
	s.objs = []gp.SceneObject{
		&titleSprite{gp.NewCanvasSprite("screen", s.draw, nil), s},
		s.demo.sparks,
		gp.NewOffScreenSprite("shaders", []gp.Shader{&warpShader{view: s.demo}, s.fadeOut}),
		newQuitSprite(),
	}
	s.resetRow()
	s.BaseScene = gp.NewScene(titleID, gp.Dim{}, gp.NewPixelBg(' ', screenColor, screenColor), s.objs...)
	return s
}

// OnActivate implements [gp.Scene].
func (s *titleScene) OnActivate() {
	s.isGone = false
	s.logo.age = 0
	s.resetRow()
	s.snd.loopTitle()
}

// OnDeactivate implements [gp.Scene].
func (s *titleScene) OnDeactivate() { s.snd.stop(fadeTime) }

func (s *titleScene) resetRow() {
	s.row = rowNew
	if s.canContinue() {
		s.row = rowContinue
	}
}

// hasGame reports whether the player has left a game of the chosen mode that isn't over.
func (s *titleScene) hasGame() bool {
	return s.game != nil && s.game.round.rules == s.rules && s.game.scene != nil
}

// canContinue reports whether there is a game to go on with.
func (s *titleScene) canContinue() bool {
	_, ok := s.save.mode(s.rules).round(s.rules)
	return ok || s.hasGame()
}

// press handles a key.
func (s *titleScene) press(key gp.KeyboardKey) {
	if key == gp.KeyCtrlA {
		s.snd.toggle()
		s.snd.loopTitle()
		return
	}
	if s.isGone {
		return
	}
	if key == gp.KeyEnter {
		s.snd.play(s.snd.menuChoose)
		s.isGone = true
		s.fadeOut.Start()
		s.explodeLogo()
		return
	}
	d := keyDirection(key)
	switch d {
	case dirNone:
		return
	case dirUp, dirDown:
		_, by := d.delta()
		s.row = (s.row + by + numRows) % numRows
		if s.row == rowContinue && !s.canContinue() {
			s.row = (s.row + by + numRows) % numRows
		}
	default:
		by, _ := d.delta()
		s.change(by)
	}
	s.snd.play(s.snd.menuMove)
}

// change changes the mode or the world.
func (s *titleScene) change(by int) {
	switch {
	case s.first.stage > 0: // The flags have chosen both.
	case s.row == rowMode:
		if s.rules == normalRules {
			s.rules = classicRules
		} else {
			s.rules = normalRules
		}
		s.world = min(s.world, s.save.mode(s.rules).reached())
	case s.row == rowWorld:
		n := s.save.mode(s.rules).reached()
		s.world = (s.world-1+by+n)%n + 1
	}
}

// explodeLogo blows up the logo when a game starts.
func (s *titleScene) explodeLogo() {
	x0, y0 := s.logoPos()
	cx, cy := float32(x0)+float32(s.logo.w)/2, float32(y0)+logoH/2
	for range 120 {
		x, y := float32(x0)+gp.RandFloat(0, float32(s.logo.w)), float32(y0)+gp.RandFloat(0, logoH)
		s.demo.fx.Add(particles.Particle{
			X: x, Y: y, VX: (x-cx)*0.03 + gp.RandFloat(-0.4, 0.4), VY: (y-cy)*0.08 + gp.RandFloat(-0.4, 0.2), Gravity: 0.03,
			Life: int(gp.RandFloat(12, 26)), Chars: "#@*+.", Colors: fireColors, Z: fxZ,
		})
	}
	s.demo.fx.Wave(cx, cy, 90, fireLight, 3, 16)
}

// newRound returns the round that the player has chosen, unless they continue the game that they have left.
func (s *titleScene) newRound() round {
	m := s.save.mode(s.rules)
	if s.row == rowContinue {
		if r, ok := m.round(s.rules); ok {
			return r
		}
	}
	if s.first.stage > 0 {
		return newRound(s.rules, s.first.stage, powersAt(s.rules, s.first.stage))
	}
	if r, ok := m.worldRound(s.rules, s.world); ok {
		return r
	}
	return newRound(s.rules, 1, startPowers())
}

// open goes to the game.
func (s *titleScene) open(ctx gp.SceneObjectContext) {
	if s.row == rowContinue && s.hasGame() {
		ctx.SwitchScene(s.game.scene.ID())
		return
	}
	count := 0
	if s.game != nil {
		count = s.game.count // The IDs of the scenes stay different.
		if s.game.scene != nil {
			ctx.DeleteScene(s.game.scene.ID())
		}
	}
	s.game = newGame(s.newRound(), s.snd, s.save, s.calm)
	s.game.count = count
	next := s.game.next()
	ctx.AddScene(next)
	ctx.SwitchScene(next.ID())
}

// layout returns the size of the arena in tiles, and the row of the logo.
func (s *titleScene) layout() (w, h, top int) {
	w = min((s.screen.Width()-2)/tileW, arenaW)
	h = min((s.screen.Height()-logoH-menuRows-4)/tileH, arenaH)
	w, h = max(w-1+w%2, 5), max(h-1+h%2, 5)
	return w, h, max((s.screen.Height()-logoH-menuRows-h*tileH-3)/2, 0)
}

func (s *titleScene) logoPos() (x, y int) {
	_, _, top := s.layout()
	return (s.screen.Width() - s.logo.w) / 2, top
}

// newArena shows the next world.
func (s *titleScene) newArena() {
	w, h, _ := s.layout()
	s.demo.setWorld(newDemoWorld(s.shown/demoTime%numWorlds+1, w, h, rand.Uint64()))
	s.demo.sprite.intro = 0
	s.pilot = pilot{}
}

// step moves everything on the screen.
func (s *titleScene) step(ctx gp.SceneObjectContext) {
	d := s.demo
	s.screen = ctx.Canvas().Rect()
	w, h, top := s.layout()
	if d.world.w != w || d.world.h != h {
		s.newArena()
	}
	if s.shown++; s.shown%(demoTime/2) == 0 || d.world.state != statePlaying {
		s.newArena()
	}
	d.sprite.x0, d.sprite.y0 = (s.screen.Width()-w*tileW)/2, top+logoH+1
	d.sprite.clip = gp.NewRect(d.sprite.x0, d.sprite.y0, gp.MustDim(w*tileW, h*tileH))
	d.frame = d.sprite.clip
	d.sprite.intro++
	if ev, ok := ctx.KeyboardEvent(); ok {
		s.press(ev.Key)
	}

	now := ctx.FrameStart()
	delta := now.Sub(s.last)
	s.last = now
	d.update()
	d.fx.Waves().LimitShake(0) // It would also shake the screen around the arena.
	if d.sprite.intro > introDone/2 {
		d.runTicks(delta, func() move { return s.pilot.next(d.world) }, func(events []event) {
			for _, e := range events {
				d.showEffects(ctx, e)
			}
		})
	}
	if !s.isGone {
		x, y := s.logoPos()
		s.logo.update(d.fx, x, y)
	}
}

func (s *titleScene) draw(ctx gp.SceneObjectContext) {
	c, d := ctx.Canvas(), s.demo
	d.sprite.Render(ctx)
	d.light.shade(c, d.frame, mood{dim: 1})
	if x, y := s.logoPos(); !s.isGone {
		s.logo.draw(c, x, y)
	}
	y := d.frame.YMax() + 2
	x := (s.screen.Width() - menuW) / 2
	s.drawMenu(c, x, y)
	s.drawKeys(c, x+42, y)
}

func (s *titleScene) drawMenu(c *gp.Canvas, x, y int) {
	m := s.save.mode(s.rules)
	rows := [numRows][2]string{
		{"Continue", "-"}, {"New game", ""}, {"Mode", s.rules.name}, {"World", fmt.Sprintf("%d %s", s.world, looks[s.world].name)},
	}
	if s.hasGame() {
		rows[rowContinue][1] = continueText(&s.game.round)
	} else if r, ok := m.round(s.rules); ok {
		rows[rowContinue][1] = continueText(&r)
	}
	if s.first.stage > 0 {
		rows[rowNew][1] = fmt.Sprintf("Stage %d, not saved", s.first.stage)
		rows[rowWorld][1] = looks[worldOf(s.first.stage)].name
	}
	text := func(str string, fg gp.Color, dx, dy int) { c.DrawPixels(gp.StyledString(str, fg), x+dx, y+dy, dialogZ) }
	blink := 0.5 + 0.5*sin(float32(s.demo.tick)*0.2)
	for i, r := range rows {
		label, value := textColor, dimColor
		switch {
		case i == s.row:
			label, value = mix(lampColor, white, 0.5*blink), lampColor
			text([]string{"*", "+"}[s.demo.tick/4%2], shaders.Gradient(fireColors[:4], shaders.Hash(s.demo.tick/3, 1)), 0, i)
		case i == rowContinue && !s.canContinue():
			label = dimColor.Darker(0.4)
		}
		if i == s.row && (i == rowMode || i == rowWorld) && s.first.stage == 0 {
			r[1] = "< " + r[1] + " >"
		}
		text(r[0], label, 2, i)
		text(r[1], value, 13, i)
	}
	best := fmt.Sprintf("Best score %d", m.Best)
	if !s.snd.isOn() {
		best += "   Sound off"
	}
	text(best, dimColor, 2, numRows+1)
	last := "Inspired by Bomberman (1985)"
	color := dimColor
	if s.save.err != nil {
		last, color = "The game can't be saved, see the log", alarmColor
	}
	text(last, color, 2, numRows+2)
}

func continueText(r *round) string {
	where := fmt.Sprintf("Stage %d", r.stage)
	switch r.leg {
	case legBoss:
		where = bosses[worldOf(r.stage)].name
	case legBonus:
		where = "Bonus stage"
	}
	return fmt.Sprintf("%s, %d lives", where, r.lives)
}

func (s *titleScene) drawKeys(c *gp.Canvas, x, y int) {
	for i, k := range titleKeys {
		dx, dy := i%2*27, i/2
		c.DrawPixels(gp.StyledString(k[0], lampColor), x+dx, y+dy, dialogZ)
		c.DrawPixels(gp.StyledString(k[1], textColor), x+dx+12-i%2*4, y+dy, dialogZ)
	}
	help := "Up/Down: choose  Left/Right: change  Enter: start"
	if s.rules.isClassic {
		c.DrawPixels(gp.StyledString("Classic: the rules of 1985, 3 lives, no extras", dimColor), x, y+numRows+1, dialogZ)
	} else {
		c.DrawPixels(gp.StyledString("Normal: bosses, hazards, kicks and combos, 5 lives", dimColor), x, y+numRows+1, dialogZ)
	}
	c.DrawPixels(gp.StyledString(help, dimColor), x, y+numRows+2, dialogZ)
}
