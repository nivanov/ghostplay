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

// The title: the name in letters of bells, a demo, the eight bells, the choice
// of a world and a quest, and the keys of the mode that is active.

const gameName = "GOBROTHERS"

type titleScene struct {
	*screen
	demo demo
}

func newTitleScene(g *game) *titleScene {
	s := &titleScene{demo: demo{g: g}}
	s.screen = newScreen(g, "title", s.update, s.draw)
	return s
}

// quests is the number of quests that can be chosen.
func (g *game) quests() int {
	if g.save.Won || g.second {
		return 2
	}
	return 1
}

// reached is the highest world that can be chosen.
func (g *game) reached() int { return g.save.Worlds[g.quest-1] }

// freeBells is the number of worlds whose bell was freed.
func (g *game) freeBells() int {
	if g.save.Won {
		return numWorlds
	}
	return g.save.Worlds[0] - 1
}

func (s *titleScene) update(ctx gp.SceneObjectContext, key gp.KeyboardKey) {
	g := s.g
	if s.age == 0 {
		g.audio.jingle("")
		g.world = min(max(g.world, 1), g.reached())
	}
	g.audio.music(trackTitle, false)
	s.demo.step()
	move := func(d int) {
		if w := min(max(g.world+d, 1), g.reached()); w != g.world {
			g.world = w
			g.audio.playEvents([]event{{kind: evMenuMove}}, 0)
		}
	}
	start := false
	switch key {
	case gp.KeyLeft, gp.KeyLoA, gp.KeyUpA:
		move(-1)
	case gp.KeyRight, gp.KeyLoD, gp.KeyUpD:
		move(1)
	case gp.KeyLoT, gp.KeyUpT:
		if g.quests() == 2 {
			g.quest = 3 - g.quest
			g.world = min(g.world, g.reached())
			g.audio.playEvents([]event{{kind: evMenuMove}}, 0)
		}
	case gp.KeyEnter:
		if !s.menuKeys() {
			break
		}
		g.audio.playEvents([]event{{kind: evMenuChoose}}, 0)
		if g.c != nil {
			g.play.resume()
			switchTo(ctx, g.play.screen)
			return
		}
		start = true
	case gp.KeyLoN, gp.KeyUpN:
		start = s.menuKeys() && g.c != nil
	}
	if start && g.begin(g.quest, stage{g.world, 1}) {
		switchTo(ctx, g.play.screen)
	}
}

const (
	titleRows = 41 // Of the smallest terminal.
	demoMin   = 14 // Rows of the demo there.
	demoMax   = 30 // Rows of the demo at most.
)

func (s *titleScene) draw(ctx gp.SceneObjectContext, p *painter) {
	g := s.g
	drawNight(p, p.h*2)

	// A wider terminal has a frame around the demo, which takes a row above and
	// below it.
	frame := 0
	if p.w > logicalW {
		frame = 1
	}
	spare := max(p.h-titleRows-2*frame, 0)
	demoH := min(demoMin+spare, demoMax)
	top := max(spare-(demoH-demoMin), 0) / 2
	drawBellName(p, (top+1)*2, s.age)

	dx, dy := (p.w-logicalW)/2, top+12+frame
	if dx > 0 {
		p.fill(dx-2, dy*2-2, logicalW+4, demoH*2+4, colorGold.Darker(0.5))
		p.fill(dx-1, dy*2-1, logicalW+2, demoH*2+2, colorDark)
	}
	s.demo.draw(p, dx, dy, demoH)

	y := dy + demoH + frame + 1
	s.drawBells(p, y)

	choice := fmt.Sprintf("World < %d >", g.world)
	if g.quests() == 2 {
		name := "first"
		if g.quest == 2 {
			name = "second"
		}
		choice += fmt.Sprintf("     [T] Quest: %s", name)
	}
	choice += fmt.Sprintf("     High score %d", g.save.HighScore)
	p.center(y+5, choice, colorText)

	enter := "[Enter] Start"
	if g.c != nil {
		enter = fmt.Sprintf("[Enter] Continue %s   [N] New game", g.c.at.id())
	}
	c := colorGold
	if s.age/20%4 == 3 {
		c = colorGold.Darker(0.5)
	}
	p.center(y+6, enter, c)

	for i, l := range titleKeys(ctx.HasKeyReleases()) {
		p.center(y+8+i, l, colorText)
	}
	p.center(y+13, "Inspired by Super Mario Bros. (1985)", colorDim)
}

// titleKeys are the keys of the mode that is active, in at most 4 lines.
func titleKeys(releases bool) []string {
	const menu = "[P] Pause   [Esc] Title   [Ctrl-A] Sound   [Q] Quit"
	if releases {
		return []string{
			"[Left/Right] or [A/D] Move   [Z/K/Space] Jump, swim   [X/J] Run, spark",
			"[Down/S] Duck, enter a flue   [Up/W] Climb",
			menu,
		}
	}
	return []string{
		"[Left/Right] Walk on   [Down] Stop, duck or enter   [Up] Climb",
		"[Space/Z/K] Jump   [C] Short jump   [X] Run on and off, spark",
		menu,
		"To hold keys down, use kitty, Ghostty, WezTerm or iTerm2.",
	}
}

// drawBells draws the eight bells with their worlds in the rows from y on. Free
// bells have the color of their world.
func (s *titleScene) drawBells(p *painter, y int) {
	g := s.g
	const step = 10
	x0 := (p.w - (numWorlds*step - 3)) / 2
	for i := range numWorlds {
		x, metal := x0+i*step, colorIron
		if i < g.freeBells() {
			metal = worldThemes[i].accent
		}
		drawBell7(p, x, y*2, metal)
		label, c := fmt.Sprint(i+1), colorDim.Darker(0.3)
		if i < g.reached() {
			c = colorText
		}
		if i+1 == g.world {
			label, c = "<"+label+">", colorGold
		}
		p.text(x+3-len(label)/2, y+3, label, c)
	}
}

// drawBell7 draws a bell that is 7 dots wide and 6 high.
func drawBell7(p *painter, x, y int, metal gp.Color) {
	p.sprite(x, y, []string{
		"   y   ",
		"  lgg  ",
		" lgggs ",
		" lgggs ",
		"lgggggs",
		"   d   ",
	}, map[rune]gp.Color{
		'y': colorDim, 'l': metal.Lighter(0.35), 'g': metal, 's': metal.Darker(0.25), 'd': colorDim,
	}, false, false)
}

// drawBellName draws the name in letters that are made of bells, with the upper
// edge on dot row y. After age frames the letters swing one after the other.
func drawBellName(p *painter, y, age int) {
	gap := 2 // Between letters, and twice between the words, more if there is room.
	if p.w >= 112 {
		gap = 4
	}
	// The bells of a letter overlap, except in the O: its hole would be a slit.
	pitchOf := func(r rune) int {
		if r == 'O' {
			return 3
		}
		return 2
	}
	width := gap // Between the words.
	for _, r := range gameName {
		width += 2*pitchOf(r) + 3 + gap
	}
	x := (p.w - (width - gap)) / 2
	for i, r := range gameName {
		swing := 0
		if t := age - i*5; t > 0 && t < 60 {
			swing = int(math.Round(1.4 * math.Sin(float64(t)*0.3) * math.Exp(-float64(t)/22)))
		}
		pitch := pitchOf(r)
		for row := range glyphH {
			for col := range glyphW {
				// A square O: a round one looks like a zero with a stroke.
				if glyphDot(r, col, row) || r == 'O' && col != 1 && (row == 0 || row == glyphH-1) {
					drawBell3(p, x+col*pitch, y+row*4, swing)
				}
			}
		}
		x += 2*pitch + 3 + gap
		if i == 1 {
			x += gap
		}
	}
}

// drawBell3 draws a bell that is 3 dots wide and 4 high. Its lower part swings
// by a number of dots.
func drawBell3(p *painter, x, y, swing int) {
	light, metal, shade := colorGold.Lighter(0.55), colorGold, colorGold.Darker(0.3)
	p.dot(x+1, y, shade)
	p.dot(x+swing/2, y+1, light)
	p.dot(x+1+swing/2, y+1, metal)
	p.dot(x+2+swing/2, y+1, shade)
	p.dot(x+swing/2, y+2, light)
	p.dot(x+1+swing/2, y+2, metal)
	p.dot(x+2+swing/2, y+2, shade)
	for i := range 3 {
		p.dot(x+i+swing, y+3, shade)
	}
}

// drawNight fills the picture down to dot row bottom with the bands of an
// evening sky.
func drawNight(p *painter, bottom int) {
	th := worldThemes[2]
	// Whole rows of characters, so that text on the sky has one background.
	for y := 0; y < bottom; y += 2 {
		band := y * skyBands / max(bottom, 1)
		p.fill(0, y, p.w, 2, mix(th.skyTop, th.skyLow, band, skyBands-1))
	}
}
