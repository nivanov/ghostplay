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

const titleID = "title"

// The times of the name on the title screen, in frames.
const (
	digFrames  = 3 * gp.FPS
	fillFrames = 3 * gp.FPS / 2
)

// endlessAfter is the made round that has to be won before the endless rounds can be chosen on the title.
const endlessAfter = 6

// titleScene shows the name until the player starts or continues a game.
type titleScene struct {
	*gp.BaseScene
	game *game
	objs []gp.SceneObject
	demo *demo
	fx   *effects
	age  int // Frames since the first start of the title.

	layout titleLayout
	name   *burrow
}

// titleSprite draws the title screen and moves everything on it.
type titleSprite struct {
	*gp.CanvasSprite
	scene *titleScene
}

// Update implements [gp.SceneObject].
func (s *titleSprite) Update(ctx gp.SceneObjectContext) {
	s.CanvasSprite.Update(ctx)
	s.scene.update()
}

func newTitleScene(g *game) *titleScene {
	s := &titleScene{game: g, demo: newDemo(g.rounds), fx: newEffects()}
	s.objs = []gp.SceneObject{
		&titleSprite{gp.NewCanvasSprite("screen", s.draw, nil), s},
		newQuitSprite(g),
		gp.NewKeySprite(func(ctx gp.SceneObjectContext) { s.start(ctx, false) }, gp.KeyEnter),
		gp.NewKeySprite(func(ctx gp.SceneObjectContext) { s.start(ctx, true) }, gp.KeyLoN, gp.KeyUpN),
		gp.NewKeySprite(s.endless, gp.KeyLoE, gp.KeyUpE),
		gp.NewKeySprite(func(gp.SceneObjectContext) { g.snd.toggle() }, gp.KeyCtrlA),
	}
	s.BaseScene = gp.NewScene(titleID, gp.Dim{}, gp.NewPixelBg(' ', textColor, gp.ColorBlack), s.objs...)
	return s
}

// OnActivate implements [gp.Scene].
func (s *titleScene) OnActivate() {
	s.game.snd.pause(false)
	s.game.snd.angry(false)
	s.game.snd.music(musicTitle)
}

// start continues the game, or starts a new one.
func (s *titleScene) start(ctx gp.SceneObjectContext, isNew bool) {
	g := s.game
	if g.scene != nil && !isNew {
		ctx.SwitchScene(g.scene.ID())
		return
	}
	s.drop(ctx)
	s.play(ctx, g.newScene())
}

// hasEndless reports whether the endless rounds can be chosen.
func (s *titleScene) hasEndless() bool { return s.game.progress.BestRound >= endlessAfter }

// endless starts a new game with the first endless round.
func (s *titleScene) endless(ctx gp.SceneObjectContext) {
	if !s.hasEndless() {
		return
	}
	s.drop(ctx)
	g := s.game
	g.number, g.score, g.lives = len(g.rounds)+1, 0, 0
	s.play(ctx, g.roundScene())
}

// drop deletes the game that was left.
func (s *titleScene) drop(ctx gp.SceneObjectContext) {
	if g := s.game; g.scene != nil {
		g.record()
		ctx.DeleteScene(g.scene.ID())
		g.scene = nil
	}
}

func (s *titleScene) play(ctx gp.SceneObjectContext, next *playScene) {
	ctx.AddScene(next)
	ctx.SwitchScene(next.ID())
}

// digging returns how much of the name is dug and filled with light, in half rows of its tunnels.
func (s *titleScene) digging() (dug, lit float32) {
	if s.name == nil {
		return 0, 0
	}
	dug = s.name.len * min(float32(s.age)/digFrames, 1)
	if s.age > digFrames {
		f := min(float32(s.age-digFrames)/fillFrames, 1)
		lit = (s.name.len + 6) * f
		dug = farAway / 2
	}
	return dug, lit
}

func (s *titleScene) update() {
	s.age++
	s.demo.update()
	s.fx.update()
	if s.name == nil || s.age > digFrames {
		return
	}
	dug, _ := s.digging()
	p, dx, dy := s.name.head(dug)
	if s.age%3 == 0 {
		s.fx.burst(3, 0.35, particle{
			x: p.x - 2*dx, y: p.y/2 - dy, gravity: 0.04, life: 20, chars: "*:..",
			colors: []gp.Color{hex(0xc89860), hex(0x6e4e32)},
		})
	}
}

func (s *titleScene) draw(ctx gp.SceneObjectContext) {
	c := ctx.Canvas()
	if w, h := c.Width(), c.Height(); s.name == nil || s.layout.w != w || s.layout.h != h {
		s.layout = layoutTitle(w, h)
		s.name = nameBurrow(s.layout)
	}
	l := s.layout
	dug, lit := s.digging()
	drawCut(c, l, s.name, s.age, dug, lit)
	s.demo.draw(ctx, c, l.demo)
	s.drawMenu(c, l)
	s.fx.draw(c, fxZ)
	if s.age <= digFrames {
		p, dx, _ := s.name.head(dug)
		drawDigger(c, p, dx, s.age)
	}
}

// drawMenu draws the dark band with the keys, the best results and the relics.
func (s *titleScene) drawMenu(c *gp.Canvas, l titleLayout) {
	band, edge := shaders.ToRGB(hex(0x141012)), shaders.ToRGB(hex(0x2b2a2e))
	m := l.menu
	for y := m.Y; y <= m.YMax(); y++ {
		for x := range l.w {
			switch {
			case y == m.Y:
				c.DrawPixel(gp.NewPixelBg('▄', band.Color(), edge.Color()), x, y, 0)
			case y == m.YMax():
				c.DrawPixel(gp.NewPixelBg('▀', band.Color(), edge.Color()), x, y, 0)
			default:
				c.DrawPixel(gp.NewPixelBg(' ', textColor, band.Color()), x, y, 0)
			}
		}
	}
	g := s.game
	keys := keyHelp([2]string{"Enter", "Start"})
	if g.scene != nil {
		keys = keyHelp([2]string{"Enter", "Continue"}, [2]string{"N", "New game"})
	}
	keys = append(keys, span{"   ", textColor})
	if s.hasEndless() {
		keys = append(keys, keyHelp([2]string{"E", "Endless"})...)
	} else {
		keys = append(keys, span{fmt.Sprintf("[E] Endless: win round %d", endlessAfter), dimColor})
	}
	keys = append(append(keys, span{"   ", textColor}), keyHelp([2]string{"Q", "Quit"})...)
	y := m.Y + 1
	centered(c, 0, l.w, y, keys...)

	p := g.progress
	best := "-"
	if p.BestRound > 0 {
		best = fmt.Sprint(p.BestRound)
	}
	results := []span{
		{"High score ", dimColor}, {fmt.Sprint(p.HighScore), lanternColor},
		{"      Best round ", dimColor}, {best, lanternColor},
	}
	if !g.snd.isOn() {
		results = append(results, span{"      Sound off", scarfColor})
	}
	centered(c, 0, l.w, y+1, results...)
	centered(c, 0, l.w, y+2, relicSpans(p)...)
	if l.hasHelp {
		centered(c, 0, l.w, y+3, span{"Arrows WASD move and dig    Z X throw the lantern    C stop    P pause", dimColor})
	}
}

// relicSpans returns the 24 places of the relics, in the colors of the regions.
func relicSpans(p *progress) []span {
	spans := []span{{"Relics ", dimColor}}
	for i, found := range p.Relics {
		if i%6 == 0 {
			spans = append(spans, span{" ", dimColor})
		}
		mark := span{"· ", hex(0x6a6670)}
		if found {
			mark = span{"◆ ", colorsOf(i/6 + 1).accent}
		}
		spans = append(spans, mark)
	}
	return spans
}
