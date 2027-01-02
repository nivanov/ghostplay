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
	"slices"
	"time"

	gp "github.com/nivanov/ghostplay"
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

// titleScript is the number of frames in which lightning writes the name.
const titleScript = 2 * gp.FPS

// titleScene has the name in lightning, the menu, and the bot that plays below.
type titleScene struct {
	*gp.BaseScene
	objs []gp.SceneObject
	game *game
	look *stormLook

	region  int // Where Enter starts.
	keyWait int
	size    [2]int // Of the last frame, for the letters.

	demo   *world
	bot    *bot
	demos  int        // Demo stages that were started.
	behind []gp.Pixel // The scene without the demo, see drawDemo.
	stop   int        // Frames until the next demo stage.
}

func newTitleScene(g *game) *titleScene {
	s := &titleScene{game: g, region: 1}
	s.look = newStormLook(1)
	s.objs = newSceneObjects(s.update, s.draw, s.look.shaders())
	s.BaseScene = newBaseScene(titleID, s.objs)
	return s
}

// OnActivate implements [gp.Scene].
func (s *titleScene) OnActivate() {
	s.keyWait = sceneQuiet
	s.game.keys.resetKeys(time.Now())
	s.game.snd.setPaused(false)
	s.game.snd.overload(false) // The game that was left may hum.
	s.game.snd.music(trackTitle)
}

func (s *titleScene) update(ctx gp.SceneObjectContext) {
	now := ctx.FrameStart()
	if s.keyWait > 0 {
		s.keyWait--
	}
	// The mode of the keys is known after their first release or repeat.
	s.game.keys.frame(now, readKeys(ctx))
	if ev, ok := ctx.KeyboardEvent(); ok {
		s.press(ctx, ev.Key)
	}
	c := ctx.Canvas()
	view := newFieldView(c.Width(), c.Height())
	if size := [2]int{c.Width(), c.Height()}; size != s.size {
		s.size = size
		s.look.script = newBoltScript("SQUALLGO", view.x0+fieldCols/2, view.y0+2, 8, 7, titleScript)
	}
	s.runDemo(view)
	s.look.update(c.Width(), c.Height())
	if s.demo != nil {
		worldLights(s.look, view, s.demo)
	}
	s.game.snd.play(nil, nil)
	s.game.snd.update(now)
}

func (s *titleScene) press(ctx gp.SceneObjectContext, key gp.KeyboardKey) {
	g := s.game
	if g.commonKey(ctx, key) || s.keyWait > 0 {
		return
	}
	switch key {
	case gp.KeyEnter:
		if g.play != nil {
			g.snd.menuChoose()
			ctx.SwitchScene(g.play.ID())
			return
		}
		s.newGame(ctx)
	case gp.KeyLoN, gp.KeyUpN:
		if g.play != nil {
			s.newGame(ctx)
		}
	case gp.KeyLoR, gp.KeyUpR:
		if g.save.BestRegion > 1 {
			g.snd.menuMove()
			s.region = s.region%g.save.BestRegion + 1
			s.look.sky.blendTo(s.region, gp.FPS)
			s.demo, s.stop = nil, 0
		}
	case gp.KeyLoE, gp.KeyUpE:
		if g.save.endlessOpen() {
			s.start(ctx, 1, true)
		}
	}
}

// newGame starts at the chosen region, or at the stage of -stage.
func (s *titleScene) newGame(ctx gp.SceneObjectContext) {
	n := (s.region-1)*stagesPerRegion + 1
	if s.game.first > 0 && s.region == 1 {
		n = s.game.first
	}
	s.start(ctx, n, false)
}

func (s *titleScene) start(ctx gp.SceneObjectContext, number int, endless bool) {
	g := s.game
	p, err := newPlayScene(g, number, endless, skiffState{})
	if err != nil {
		g.log.Warnf("stage %d: %v", number, err)
		return
	}
	g.snd.menuChoose()
	if g.play != nil {
		g.play.keep()
		ctx.DeleteScene(g.play.ID())
	}
	g.play = p
	ctx.AddScene(p)
	ctx.SwitchScene(p.ID())
}

// runDemo moves the game of the bot on by one frame. Its stages are the storms of
// the chosen region.
func (s *titleScene) runDemo(view fieldView) {
	if s.stop > 0 {
		if s.stop--; s.stop == 0 {
			s.demo = nil
		}
	}
	if s.demo == nil {
		storms := [...]int{2, 4, 5, 1}
		n := (s.region-1)*stagesPerRegion + storms[s.demos%len(storms)]
		s.demos++
		st, err := s.game.load(n)
		if err != nil {
			return
		}
		s.demo = newWorld(st, s.game.stageSeed(n, false)+uint64(s.demos), skiffState{})
		s.bot = newBot(s.game.seed + uint64(s.demos))
		s.look.fx.clear()
		s.look.fx.clearWreck()
	}
	w, k := s.demo, s.look
	for range ticksPerFrame {
		for _, e := range w.tick(s.bot.act(w)) {
			x, y := view.dot(float32(e.x), float32(e.y))
			switch e.kind {
			case evKill:
				k.fx.burst(e.creature, x, y)
			case evSpark:
				k.fx.sparkCaught(x, y)
			case evSkiffLost:
				k.fx.wreck(x, y)
			case evSkiffNew:
				k.fx.clearWreck()
			}
		}
	}
	mx, my := view.pos(vec{w.skiff.x, toFix(mastY)})
	k.fx.mast(mx, my, w.overloaded && w.skiff.alive)
	if b := w.bolt; b != nil && !b.done {
		k.strike(boltPoints(view, b))
	} else {
		k.bolt.end()
	}
	if s.stop == 0 && (w.phase == phWon || w.phase == phOver) {
		s.stop = 2 * gp.FPS
	}
}

// titleDots is the height of the field under the letters, in dots. The demo is
// only seen below it.
const titleDots = 22

// belowTitle returns a copy of a world without what would cross the letters. It
// is only for drawing.
func belowTitle(w *world) *world {
	v := *w
	high := toFix(titleDots)
	v.creatures = slices.DeleteFunc(slices.Clone(w.creatures), func(c creature) bool { return c.pos.y < high })
	v.fogs = slices.DeleteFunc(slices.Clone(w.fogs), func(b fogBank) bool { return b.pos.y < high })
	v.sparks = slices.DeleteFunc(slices.Clone(w.sparks), func(p spark) bool { return p.pos.y < high })
	v.shots = slices.DeleteFunc(slices.Clone(w.shots), func(p shot) bool { return p.pos.y < high })
	return &v
}

// keyLines returns the keys of the mode that is active.
func keyLines(held bool) []string {
	if held {
		return []string{
			"Left/Right or A/D  move     Space  fire     X, Up, W  bolt",
			"P  pause     Esc  title     Ctrl-A  sound     Q  quit",
		}
	}
	return []string{
		"Left/Right or A/D  start moving     Down/S  stop",
		"Space  fire on/off                  X, Up, W  bolt",
		"P  pause     Esc  title     Ctrl-A  sound     Q  quit",
	}
}

// menu returns the choices and the records.
func (s *titleScene) menu() (choices []string, record string) {
	g := s.game
	switch {
	case g.play != nil:
		choices = append(choices, "Enter  continue", "N  new game")
	case g.first > 0 && s.region == 1:
		choices = append(choices, fmt.Sprintf("Enter  start at stage %d", g.first))
	default:
		choices = append(choices, "Enter  start")
	}
	if g.save.BestRegion > 1 {
		choices = append(choices, fmt.Sprintf("R  region %d: %s", s.region, regionNames[s.region-1]))
	}
	if g.save.endlessOpen() {
		choices = append(choices, "E  endless")
	}
	record = fmt.Sprintf("High score %d", g.save.HighScore)
	if g.save.BestEndless > 0 {
		record += fmt.Sprintf("     Best endless stage %d", g.save.BestEndless)
	}
	if !g.snd.isOn() {
		record += "     Sound off"
	}
	return choices, record
}

func (s *titleScene) draw(ctx gp.SceneObjectContext) {
	c := ctx.Canvas()
	s.look.drawBack(c)
	x, y := fieldOrigin(c.Width(), c.Height())
	if s.demo != nil {
		s.drawDemo(c, x, y)
	}
	s.look.drawFront(c)
	cx, row := x+fieldCols/2, y+25
	choices, record := s.menu()
	for _, line := range choices {
		scCentered(c, cx, row, zHUD, " "+line+" ", colSpark)
		row += 2
	}
	scCentered(c, cx, row, zHUD, " "+record+" ", colBrass)
	row = y + fieldRows - 2
	for _, line := range keyLines(s.game.keys.held()) {
		scCentered(c, cx, row, zHUD, " "+line+" ", dialogText)
		row++
	}
}

// drawDemo draws the things of the demo and takes most of their light: each dot
// that it paints is mixed with the dot of the sky or sea that was there.
func (s *titleScene) drawDemo(c *gp.Canvas, x, y int) {
	s.behind = s.behind[:0]
	for row := range c.Height() {
		for col := range c.Width() {
			s.behind = append(s.behind, c.ZPixel(col, row).Px)
		}
	}
	drawField(c, belowTitle(s.demo), x, y)
	const dim = 0.6
	for i, before := range s.behind {
		col, row := i%c.Width(), i/c.Width()
		at := c.ZPixel(col, row)
		if at.Px == before {
			continue
		}
		top, bottom, _, _ := halves(at.Px)
		oldTop, oldBottom, _, _ := halves(before)
		px := at.Px
		switch px.Char {
		case ' ', '▀', '▄', '█': // Two dots.
			px = gp.NewPixelBg('▀', blend(top, oldTop, dim), blend(bottom, oldBottom, dim))
		default:
			bg, _ := px.Bg()
			px = px.WithFg(blend(px.Fg, oldTop, dim)).WithBg(blend(bg, oldTop, dim))
		}
		c.DrawPixel(px, col, row, at.Z)
	}
}
