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
	"strings"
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

const (
	skyTurn = 4 * gp.FPS // Of each of the five skies after a win.
	sunRise = 5 * skyTurn
)

// rainbow has the colors of the bands, from outside to inside.
var rainbow = [...]gp.Color{rgbHex(0xFFB45E), rgbHex(0xFFD25E), rgbHex(0x7CE8B5), rgbHex(0x5CB8FF), rgbHex(0xB79BFF)}

// endScene is the screen after the last life, or after the last stage.
type endScene struct {
	*gp.BaseScene
	objs []gp.SceneObject
	game *game
	look *stormLook
	isWon,
	isEndless bool

	score, number, region int
	carry                 skiffState

	age  int
	size [2]int // Of the last frame, for the letters.
}

func newGameOverScene(g *game, p *playScene) *endScene { return newEndScene(g, p, false) }

func newWinScene(g *game, p *playScene) *endScene { return newEndScene(g, p, true) }

func newEndScene(g *game, p *playScene, isWon bool) *endScene {
	s := &endScene{game: g, isWon: isWon, isEndless: p.isEndless, score: p.w.score, number: p.number,
		region: p.st.region, carry: p.w.carry()}
	kind := "over"
	if isWon {
		kind = "win"
		s.look = newStormLook(1)
	} else {
		s.look = newStormLook(s.region)
	}
	s.objs = newSceneObjects(s.update, s.draw, s.look.shaders())
	s.BaseScene = newBaseScene(g.sceneID(kind), s.objs)
	return s
}

// OnActivate implements [gp.Scene].
func (s *endScene) OnActivate() {
	s.game.keys.resetKeys(time.Now())
	s.game.snd.setPaused(false)
	s.game.snd.overload(false)
	if s.isWon {
		s.game.snd.music(trackEnding)
		return
	}
	s.game.snd.music(trackNone)
	s.game.snd.music(jingleOver)
}

// restart returns the stage that Enter starts: endless after a win, or else the
// first stage of the region, with 3 lives and 0 points.
func (s *endScene) restart() (number int, endless bool, carry skiffState) {
	switch {
	case s.isWon:
		return 1, true, s.carry
	case s.isEndless:
		return 1, true, skiffState{}
	}
	return (s.region-1)*stagesPerRegion + 1, false, skiffState{}
}

func (s *endScene) update(ctx gp.SceneObjectContext) {
	s.age++
	g := s.game
	if ev, ok := ctx.KeyboardEvent(); ok && !g.commonKey(ctx, ev.Key) && s.age > sceneQuiet {
		switch ev.Key {
		case gp.KeyEnter:
			n, endless, carry := s.restart()
			p, err := newPlayScene(g, n, endless, carry)
			if err != nil {
				g.log.Warnf("continue: %v", err)
				break
			}
			g.snd.menuChoose()
			g.play = p
			ctx.AddScene(p)
			ctx.DeleteAndSwitchScene(p.ID())
			return
		case gp.KeyEsc:
			ctx.DeleteAndSwitchScene(titleID)
			return
		}
	}
	c := ctx.Canvas()
	view := newFieldView(c.Width(), c.Height())
	k := s.look
	if size := [2]int{c.Width(), c.Height()}; size != s.size {
		s.size = size
		name, cw := "GAME OVER", 6
		if s.isWon {
			name, cw = "THE STORM IS OVER", 4
		}
		k.script = newBoltScript(name, view.x0+fieldCols/2, view.y0+3, cw, 6, 2*gp.FPS)
	}
	if s.isWon {
		k.sky.blendTo(min(s.age/skyTurn+1, saveRegions), skyTurn/2)
	}
	k.update(c.Width(), c.Height())
	if s.isWon {
		x, y := s.sun(view)
		k.light(skyLight{x, y, 34, shaders.ToRGB(colBrass), 0.45})
	}
	k.rain.drops = k.rain.drops[:0] // The storm is gone.
	g.snd.update(ctx.FrameStart())
}

// sun returns where the sun is, as it rises out of the sea.
func (s *endScene) sun(view fieldView) (x, y float32) {
	up := min(float32(s.age)/sunRise, 1)
	return float32(view.x0 + fieldCols/2), float32(view.water()) + 3 - up*13
}

func (s *endScene) draw(ctx gp.SceneObjectContext) {
	c := ctx.Canvas()
	s.look.drawBack(c)
	view := newFieldView(c.Width(), c.Height())
	cx := view.x0 + fieldCols/2
	stageName := fmt.Sprintf("Stage %d", s.number)
	if s.isEndless {
		stageName = fmt.Sprintf("Endless stage %d", s.number)
	}
	var lines []string
	row := view.y0 + 14
	if s.isWon {
		s.drawSun(c, view)
		s.drawRainbow(c, view)
		lines = []string{fmt.Sprintf("Score %d     High score %d", s.score, s.game.save.HighScore),
			"Enter  endless mode     Esc  title"}
		row = view.water() + 1
	} else {
		bob := s.age / 20 % 2
		drawSkiff(c, cx, 2*view.water()-2+bob, zSkiff, skiffLook{})
		next, endless, _ := s.restart()
		at := fmt.Sprintf("stage %d", next)
		if endless {
			at = "endless stage 1"
		}
		lines = []string{fmt.Sprintf("Score %d     %s     High score %d", s.score, stageName, s.game.save.HighScore),
			"Enter  continue at " + at + "     Esc  title"}
	}
	s.look.drawFront(c)
	for i, line := range lines {
		scCentered(c, cx, row+2*i, zHUD, " "+strings.TrimSpace(line)+" ", []gp.Color{colBrass, colSpark}[i])
	}
}

// drawSun draws the sun with 2 dots per character.
func (s *endScene) drawSun(c *gp.Canvas, view fieldView) {
	x, y := s.sun(view)
	const r = 9
	for dy := -r; dy <= r; dy++ {
		dotY := 2*int(y) + dy
		for dx := -r; dx <= r; dx++ {
			if dx*dx+dy*dy <= r*r && dotY < 2*view.water() && dotY >= 0 {
				putDot(c, int(x)+dx, dotY, zClouds, blend(rgbHex(0xFFF6B0), rgbHex(0xFF9A4D), float32(dx*dx+dy*dy)/(r*r)))
			}
		}
	}
}

// drawRainbow draws the bow with the creatures on it as a small crowd.
func (s *endScene) drawRainbow(c *gp.Canvas, view fieldView) {
	cx, base := view.x0+fieldCols/2, 2*view.water()
	grown := min(float64(s.age)/float64(skyTurn), 1)
	const rx, ry = 44, 38
	// Each dot takes the band that it lies in, so that the bow has no holes. The
	// z-index keeps the lights of the sky off it, which would box its top.
	inside := func(x, y, band int) bool {
		a, b := float64(rx-2*band)+0.5, float64(ry-2*band)+0.5
		return float64(x*x)/(a*a)+float64(y*y)/(b*b) <= 1
	}
	for y := 0; y <= ry; y++ {
		for x := -rx; x <= rx; x++ {
			if 1-math.Atan2(float64(y), float64(x))/math.Pi > grown {
				continue
			}
			for band, col := range rainbow {
				if inside(x, y, band) && !inside(x, y, band+1) {
					putDot(c, cx+x, base-y-1, skyTopZ, blend(col, colBlack, 0.2))
				}
			}
		}
	}
	if grown < 1 {
		return
	}
	crowd := [...]creatureKind{drizzlet, murk, gustling, drizzlet, stormcrown, hailback, drizzlet, gustling, drizzlet}
	for i, kind := range crowd {
		x, y := arcAt(0.1+0.1*float64(i), rx, ry)
		hop := 0
		if (s.age/10+i*3)%7 == 0 {
			hop = 2
		}
		drawCreature(c, kind, (s.age/15+i)%6, cx+x, base-y-creatureH[kind]/2-1-hop, skyTopZ+1,
			creatureLook{look: 0, tick: s.age, points: 5})
	}
}

// arcAt returns a point of the upper half of an ellipse, from its left end at
// t = 0 to its right end at t = 1.
func arcAt(t, rx, ry float64) (x, y int) {
	a := math.Pi * (1 - t)
	return int(math.Round(rx * math.Cos(a))), int(math.Round(ry * math.Sin(a)))
}
