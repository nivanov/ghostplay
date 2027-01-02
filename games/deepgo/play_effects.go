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

// This file has the light and the effects of a round. They only read the world, and have their own random
// numbers.

const (
	ribbonLife = gp.FPS / 2 // The ribbon of light behind the lantern.
	speedLife  = 12         // The speed lines of a slide.
	digitLife  = 3 * gp.FPS / 2
	heatLife   = 2 * gp.FPS // Before the edges of a fire are cold.

	flashFrames = 5 // The dark shape of a dazzled creature.
	irisFrames  = 12
	// Frames of a death: the lantern falls and breaks, then the light shrinks to a point.
	breakFrame = 9
	shrinkFrom = 12
	shrinkTo   = 40

	sonarLife = 2 * gp.FPS / 3

	slowCells = 5 // At the end of a big slide or fire, which run at half speed.
	bigChain  = 3
)

// The light. 1 leaves a color as it is.
var (
	heldAmbient = shaders.RGB{R: 0.74, G: 0.74, B: 0.80}
	awayAmbient = shaders.RGB{R: 0.35, G: 0.35, B: 0.42}
	heldLight   = shaders.RGB{R: 0.66, G: 0.50, B: 0.26} // Of the lantern in the hand.
	glowLight   = shaders.RGB{R: 0.46, G: 0.36, B: 0.24} // Around the player while the lantern is away.
	flyLight    = shaders.RGB{R: 1.05, G: 0.78, B: 0.38}
	fireLight   = shaders.RGB{R: 0.62, G: 0.30, B: 0.08}
)

const (
	maxLight   = 1.4
	thingFloor = 0.78 // The least light on things.
	airTint    = 0.085
)

const (
	sonarReach = 70 // Of the ring at its end, in columns.
	sonarWidth = 12 // Of the light behind the front of the ring, in columns.
	fullEdge   = 60 // The difference in brightness, out of 255, from which on an edge is as bright as it gets.
)

var sonarColor = shaders.RGB{R: 0.50, G: 0.88, B: 1.00}

type mark struct {
	x, y int // In characters.
	dir  dir
	heat int // Creatures of the slide.
	age  int
}

// sonar is a ring that runs from the player over the round when the lantern is back. The edges of the
// tunnels shine where it is.
type sonar struct {
	x, y float32 // Its center in characters.
	left int     // Frames until it is gone, or 0 without a ring.
}

type bigNumber struct {
	x, y int // The center and the bottom.
	text string
	heat int
	age  int
}

// look has the light and the effects of a round sprite.
type look struct {
	fx     *effects
	crumbs crumbs

	of        *world // The world that the effects are for.
	lastFrame int

	heat    [roundH][roundW]float32 // Of cells that have burned, from 1 to 0.
	still   int                     // Frames for which the player hasn't moved.
	was     pos                     // Where the player was drawn.
	flashed []int                   // Frames of the flash of each creature.
	ribbon  []mark                  // The way of the lantern.
	speed   []mark                  // The way of a slide.
	numbers []bigNumber
	sonar   sonar

	dark   float32 // How far the lantern is away, from 0 to 1.
	anger  float32 // How much the edge glows, from 0 to 1.
	shake  int     // Frames for which the picture shakes after a slab.
	ticks  int     // Frames of effects.
	opened int     // Frames since the restart.

	// Set by the scene.
	hidden   bool // The picture is black.
	won      int  // Frames since the round was won, or 0.
	paused   bool
	pauseAge int

	reveal      int // Frames of the uncovering at the start, or -1 when all can be seen.
	revealSpeed float32
	revealFar   float32
	dist        [roundH][roundW]float32

	slowFrom, slowTo int // Ticks of the world that run at half speed.

	light   shaders.LightMap
	shadows shadows
	view    gp.Rect // The camera frame of the last picture.
}

func (l *look) init() {
	l.fx, l.reveal, l.opened = newEffects(), -1, irisFrames
}

// startReveal makes the picture black, and lets the light run from the player through the tunnels.
func (s *roundSprite) startReveal() {
	w := s.world
	const far = 1e6
	for y := range roundH {
		for x := range roundW {
			s.dist[y][x] = far
		}
	}
	s.dist[w.player.at.y][w.player.at.x] = 0
	// Light is fast in tunnels and slow in the earth.
	queue := []pos{w.player.at}
	for len(queue) > 0 {
		p := queue[0]
		queue = queue[1:]
		for _, d := range allDirs {
			q := p.step(d)
			if q.x < 0 || q.y < 0 || q.x >= roundW || q.y >= roundH {
				continue
			}
			cost := float32(3)
			if w.at(q).isOpen() {
				cost = 1
			}
			if v := s.dist[p.y][p.x] + cost; v < s.dist[q.y][q.x] {
				s.dist[q.y][q.x] = v
				queue = append(queue, q)
			}
		}
	}
	s.revealFar = 0
	for y := range roundH {
		for x := range roundW {
			s.revealFar = max(s.revealFar, s.dist[y][x])
		}
	}
	s.reveal, s.revealSpeed = 0, max(s.revealFar/30, 0.5)
}

// hurryReveal uncovers the rest quickly.
func (s *roundSprite) hurryReveal() {
	if s.reveal >= 0 {
		done := float32(s.reveal) * s.revealSpeed
		s.revealSpeed *= 4
		s.reveal = int(done / s.revealSpeed)
	}
}

// advanceLook moves the effects on by one frame, if the scene has moved on.
func (s *roundSprite) advanceLook() {
	if s.of != s.world {
		s.of = s.world
		s.fx.clear()
		s.fx.wall = s.isWallAt
		s.crumbs.clear()
		s.heat = [roundH][roundW]float32{}
		s.ribbon, s.speed, s.numbers, s.sonar = nil, nil, nil, sonar{}
		s.flashed = make([]int, len(s.world.creatures))
		s.dark, s.anger, s.shake, s.slowTo = 0, 0, 0, 0
		s.lastFrame = s.frames - 1
	}
	if s.frames == s.lastFrame {
		return
	}
	s.lastFrame = s.frames
	s.ticks++
	w := s.world
	s.fx.update()
	s.opened = min(s.opened+1, irisFrames)
	s.shake = max(s.shake-1, 0)
	s.sonar.left = max(s.sonar.left-1, 0)
	if s.reveal >= 0 {
		s.reveal++
		if float32(s.reveal)*s.revealSpeed > s.revealFar+4 {
			s.reveal = -1
		}
	}
	if w.lantern.state == lanternHeld {
		s.dark = max(s.dark-0.14, 0)
	} else {
		s.dark = min(s.dark+0.14, 1)
	}
	if w.anger > 0 {
		s.anger = min(s.anger+0.05, 1)
	} else {
		s.anger = max(s.anger-0.1, 0)
	}
	for i := range s.flashed {
		s.flashed[i] = max(s.flashed[i]-1, 0)
	}
	for y := range roundH {
		for x := range roundW {
			s.heat[y][x] = max(s.heat[y][x]-1.0/heatLife, 0)
		}
	}
	px, py := s.playerPos()
	if p := (pos{px, py}); p != s.was {
		s.was, s.still = p, 0
		s.crumbs.kick(s.fx, px, py, float32(dirSteps[w.player.look].x))
	} else {
		s.still++
	}
	for i := range w.creatures {
		cr := &w.creatures[i]
		if x, y, ok := s.creaturePos(cr); ok && (cr.ticks > 0 || cr.mood == moodSliding) {
			s.crumbs.kick(s.fx, x, y, float32(dirSteps[cr.look].x))
		}
		if cr.gnaws && s.fx.chance(0.35) {
			s.spray(cr.to, 1, shaders.ToRGB(s.colors.light))
		}
	}
	s.crumbs.update(s.isWallAt)
	s.advanceTrails()
	s.ambience()
	if s.dead == breakFrame {
		s.breakLantern()
	}
}

// isWallAt reports whether there is no room for a crumb or a spark at a character.
func (s *roundSprite) isWallAt(x, y int) bool {
	return !isInRound(x, y) || !s.world.at(cellOf(x, y)).isOpen()
}

// advanceTrails grows the ways of the lantern and the slides, and lets them fade.
func (s *roundSprite) advanceTrails() {
	age := func(marks []mark, life int) []mark {
		for i := range marks {
			marks[i].age++
		}
		return slices.DeleteFunc(marks, func(m mark) bool { return m.age >= life })
	}
	s.ribbon, s.speed = age(s.ribbon, ribbonLife), age(s.speed, speedLife)
	for i := range s.numbers {
		s.numbers[i].age++
	}
	s.numbers = slices.DeleteFunc(s.numbers, func(n bigNumber) bool { return n.age >= digitLife })
	w := s.world
	if l := w.lantern; l.state == lanternFlies || l.state == lanternReturns {
		x, y := between(l.prev, l.at, min(s.clock.part, 1))
		x++
		if n := len(s.ribbon); n > 0 && s.ribbon[n-1].age == 1 {
			// Fill the way since the last frame.
			last := s.ribbon[n-1]
			for i := 1; i < 3; i++ {
				s.ribbon = append(s.ribbon, mark{x: last.x + (x-last.x)*i/3, y: last.y + (y-last.y)*i/3, age: 1})
			}
		}
		s.ribbon = append(s.ribbon, mark{x: x, y: y})
	}
	for _, sl := range w.slides {
		x, y := between(sl.prev, sl.at, min(s.clock.part, 1))
		v := dirSteps[sl.dir]
		n := len(sl.riders)
		// Behind the last rider.
		x, y = x-(n-1)*v.x*riderGap-v.x*cellW, y-(n-1)*v.y-v.y*cellH
		s.speed = append(s.speed, mark{x: x, y: y, dir: sl.dir, heat: n})
		// The earth at both sides crumbles.
		side := pos{v.y, v.x}
		for _, k := range []int{-1, 1} {
			p := pos{sl.at.x + k*side.x, sl.at.y + k*side.y}
			if w.at(p).isDiggable() && s.fx.chance(0.3) {
				s.crumbs.add(crumb{
					x:     float32(sl.at.x*cellW) + s.fx.random(0, cellW),
					y:     float32(sl.at.y*cellH) + 0.5 + 0.5*float32(k*side.y),
					vx:    s.fx.random(-0.3, 0.3) - 0.3*float32(k*side.x),
					color: s.crumbColor(),
				})
			}
		}
	}
}

// ambience makes the effects that don't come from events.
func (s *roundSprite) ambience() {
	w := s.world
	if s.ticks%18 == 0 { // Gold twinkles now and then.
		n := 0
		var at pos
		for y := range roundH {
			for x := range roundW {
				if w.cells[y][x] == cellGold {
					if n++; s.fx.random(0, float32(n)) < 1 {
						at = pos{x, y}
					}
				}
			}
		}
		if n > 0 {
			s.fx.sparkle(float32(at.x*cellW)+s.fx.random(0, cellW), float32(at.y*cellH)+s.fx.random(0, cellH), 0, goldSparks())
		}
	}
	for _, b := range w.slabs {
		if b.state != slabShakes {
			continue
		}
		for _, p := range b.cells {
			if s.isOpenAt(p.step(dirDown)) && s.fx.chance(0.45) {
				s.fx.add(particle{
					x: float32(p.x*cellW) + s.fx.random(0, cellW), y: float32((p.y + 1) * cellH), gravity: 0.02,
					life: int(s.fx.random(8, 20)), chars: "::.·", colors: []gp.Color{stoneColor, dimColor}, stops: true,
				})
			}
		}
	}
}

func goldSparks() []gp.Color { return []gp.Color{whiteColor, goldColor, goldColor} }

func (s *roundSprite) crumbColor() shaders.RGB {
	k := s.colors
	return shaders.ToRGB(k.dark).Mix(shaders.ToRGB(k.light), s.fx.random(0, 1)).Scale(1.3)
}

// spray throws n crumbs out of a cell.
func (s *roundSprite) spray(p pos, n int, color shaders.RGB) {
	for range n {
		s.crumbs.add(crumb{
			x: float32(p.x*cellW) + s.fx.random(0, cellW-0.1), y: float32(p.y*cellH) + s.fx.random(0, cellH-0.1),
			vx: s.fx.random(-0.35, 0.35), vy: s.fx.random(-0.45, 0), color: color.Scale(s.fx.random(0.8, 1.15)),
		})
	}
}

// centerOf returns the middle of a cell in characters.
func centerOf(p pos) (x, y float32) {
	return float32(p.x*cellW) + cellW/2, float32(p.y*cellH) + cellH/2
}

// pop throws particles out of a cell.
func (s *roundSprite) pop(p pos, n int, speed float32, life int, chars string, colors ...gp.Color) {
	x, y := centerOf(p)
	s.fx.burst(n, speed, particle{x: x, y: y, drag: 0.08, gravity: 0.01, life: life, chars: chars, colors: colors})
}

func (s *roundSprite) creatureColor(id int) gp.Color {
	if id < 0 || id >= len(s.world.creatures) {
		return whiteColor
	}
	return kindColors[s.world.creatures[id].kind]
}

// react starts the effects for the events of a tick.
func (s *roundSprite) react(events []event) {
	s.advanceLook()
	w := s.world
	predict := false
	for _, e := range events {
		x, y := centerOf(e.at)
		switch e.kind {
		case evDig:
			s.spray(e.at, 5, shaders.ToRGB(s.colors.light).Scale(1.1))
		case evGold:
			s.pop(e.at, 10, 0.35, 16, "$*+.", whiteColor, goldColor, goldColor)
			s.glint(e.at)
		case evRelic:
			s.pop(e.at, 30, 0.6, 30, "*+*+..", whiteColor, lanternColor, goldColor)
			s.fx.flash(x, y, 26, shaders.RGB{R: 0.9, G: 0.75, B: 0.4}, 20)
			s.fx.wave(x, y, 40, shaders.RGB{R: 0.7, G: 0.55, B: 0.25}, 22)
		case evTearWeb, evBurnWeb:
			s.pop(e.at, 8, 0.25, 14, "/\\~.", whiteColor, webColor, dimColor)
		case evThrow:
			px, py := s.playerPos()
			s.fx.flash(float32(px)+2, float32(py)+1, 14, shaders.RGB{R: 0.5, G: 0.36, B: 0.16}, 8)
		case evTurn:
			s.pop(e.at, 12, 0.45, 11, "*+·.", whiteColor, lanternColor, fireColors[2])
		case evCatch:
			px, py := s.playerPos()
			s.fx.sparkle(float32(px)+3, float32(py), 0, goldSparks())
			s.fx.flash(float32(px)+2, float32(py)+1, 10, shaders.RGB{R: 0.4, G: 0.3, B: 0.14}, 8)
			s.sonar = sonar{x: float32(px) + 2, y: float32(py) + 1, left: sonarLife}
		case evDazzle:
			if e.id < len(s.flashed) {
				s.flashed[e.id] = flashFrames
			}
			s.fx.flash(x, y, 18, shaders.RGB{R: 0.9, G: 0.85, B: 0.7}, 9)
			s.pop(e.at, 8, 0.45, 9, "*+.", whiteColor, lanternColor)
		case evKick:
			s.pop(e.at, 10, 0.4, 10, "=-·", whiteColor, lanternColor)
			predict = true
		case evTake:
			s.fx.flash(x, y, 10, shaders.RGB{R: 0.6, G: 0.45, B: 0.2}, 6)
			s.pop(e.at, 8, 0.5, 10, "*+.", whiteColor, s.creatureColor(e.id))
		case evBurst:
			s.clock.hold = 3
			hot := heatColor(e.n)
			s.fx.flash(x, y, 16+4*float32(e.n), shaders.RGB{R: 1, G: 0.85, B: 0.6}, 12)
			s.fx.wave(x, y, 24+8*float32(e.n), shaders.ToRGB(hot).Scale(0.8), 18)
			s.pop(e.at, 16+10*e.n, 0.55+0.1*float32(e.n), 26, "**+:..", whiteColor, hot, hot, fireColors[3])
			s.spray(e.at, 8+4*e.n, shaders.ToRGB(s.colors.light))
		case evWeave:
			s.pop(e.at, 5, 0.15, 10, "·.", webColor)
		case evIgnite:
			s.fx.flash(x, y, 16, shaders.RGB{R: 0.4, G: 0.55, B: 0.8}, 8)
			predict = true
		case evFire:
			s.heat[e.at.y][e.at.x] = 1
			s.fx.add(particle{
				x: x + s.fx.random(-2, 2), y: y, vx: s.fx.random(-0.1, 0.1), vy: s.fx.random(-0.3, -0.1),
				life: int(s.fx.random(10, 24)), chars: "*'·.", colors: fireColors, stops: true,
			})
		case evScorch:
			s.heat[e.at.y][e.at.x] = 1
			s.spray(e.at, 4, shaders.ToRGB(s.colors.dark))
		case evKill:
			c := s.creatureColor(e.id)
			s.fx.flash(x, y, 14, shaders.RGB{R: 0.9, G: 0.6, B: 0.3}, 9)
			s.pop(e.at, 22, 0.55, 22, "**+:..", whiteColor, c, c, fireColors[3])
		case evScore:
			if e.points > 0 {
				s.numbers = append(s.numbers, bigNumber{x: int(x), y: int(y) - 1, text: fmt.Sprint(e.points), heat: e.n})
			}
		case evPropBreaks:
			s.pop(e.at, 16, 0.5, 18, "|/-\\.", woodColor, woodColor, dimColor)
			s.spray(e.at, 5, shaders.ToRGB(woodColor))
		case evSlabLands:
			s.crumbs.jump(s.fx)
			s.shake = 6
			for i := range 8 * max(e.n, 1) {
				side := float32(i%2*2 - 1)
				s.fx.add(particle{
					x: x + side*s.fx.random(0, float32(2*e.n+2)), y: y + 0.9, vx: side * s.fx.random(0.1, 0.7),
					vy: s.fx.random(-0.2, 0.05), drag: 0.1, life: int(s.fx.random(10, 24)), chars: "oo:..",
					colors: []gp.Color{stoneColor, dimColor},
				})
			}
		case evSteal, evDrop:
			s.pop(e.at, 10, 0.35, 14, "*+.", lanternColor, filchFg)
		case evAnger:
			px, py := s.playerPos()
			s.fx.wave(float32(px)+2, float32(py)+1, 80, shaders.ToRGB(s.colors.accent).Scale(0.6), 24)
		case evExtraLife:
			px, py := s.playerPos()
			for i := range 10 {
				s.fx.add(particle{
					x: float32(px) + s.fx.random(-3, 7), y: float32(py) + 1, vy: -0.12, delay: i * 2, life: 24,
					chars: "¤¤*+.", colors: goldSparks(),
				})
			}
		case evRestart:
			s.fx.clear()
			s.ribbon, s.speed, s.numbers, s.sonar = nil, nil, nil, sonar{}
			s.heat = [roundH][roundW]float32{}
			s.opened, s.slowTo = 0, 0
		}
	}
	if predict {
		s.predictSlow(w)
	}
}

// predictSlow looks ahead whether the slide or fire that has started gets big. Then its end is slower.
func (s *roundSprite) predictSlow(w *world) {
	ahead := w.clone()
	last := 0
	for t := 1; t <= 4*ticksPerSecond && ahead.phase == phasePlays; t++ {
		for _, e := range ahead.tick(action{}) {
			if (e.kind == evBurst || e.kind == evKill) && e.n >= bigChain {
				last = t
			}
		}
	}
	if last > 0 {
		s.slowFrom, s.slowTo = w.time+last-slowCells, w.time+last
	}
}

// isSlow reports whether the next tick runs at half speed.
func (s *roundSprite) isSlow() bool { return s.world.time >= s.slowFrom && s.world.time < s.slowTo }

// glint lets a row of glints run along the gold that is next to a cell.
func (s *roundSprite) glint(from pos) {
	depth := map[pos]int{from: 0}
	queue := []pos{from}
	for len(queue) > 0 {
		p := queue[0]
		queue = queue[1:]
		for dy := -1; dy <= 1; dy++ {
			for dx := -1; dx <= 1; dx++ {
				q := pos{p.x + dx, p.y + dy}
				if _, ok := depth[q]; ok || q.x < 0 || q.y < 0 || q.x >= roundW || q.y >= roundH || s.world.at(q) != cellGold {
					continue
				}
				depth[q] = depth[p] + 1
				queue = append(queue, q)
				for i := range 2 {
					s.fx.sparkle(float32(q.x*cellW+1+i), float32(q.y*cellH+i), 3*depth[q]+i, goldSparks())
				}
			}
		}
	}
}

// heatColor returns the color of a slide with n creatures, from white to gold to red.
func heatColor(n int) gp.Color {
	return shaders.Gradient([]gp.Color{whiteColor, goldColor, fireColors[2], angryEye}, float32(n-1)/3)
}

// drawTrails draws the ribbon of light and the speed lines.
func (s *roundSprite) drawTrails() {
	gold := shaders.ToRGB(lanternColor)
	for _, m := range s.ribbon {
		a := 1 - float32(m.age)/ribbonLife
		for y := m.y; y < m.y+cellH; y++ {
			for x := m.x; x < m.x+2; x++ {
				if !isInRound(x, y) || !s.world.at(cellOf(x, y)).isOpen() {
					continue
				}
				sp := &s.buf[y][x]
				sp.bg = sp.bg.Mix(gold, a*a*0.3)
				if a > 0.3 {
					sp.bc = classGlow
				}
				if y == m.y+1 && (sp.ch == ' ' || sp.ch == '.' || sp.ch == '·') {
					ch := '·'
					if a > 0.6 {
						ch = '═'
						if d := s.world.lantern.dir; d == dirUp || d == dirDown {
							ch = '∘'
						}
					}
					sp.ch, sp.fg, sp.fc = ch, gold.Scale(0.4+0.6*a), classGlow
				}
			}
		}
	}
	for _, m := range s.speed {
		a := 1 - float32(m.age)/speedLife
		color := shaders.ToRGB(heatColor(m.heat)).Scale(0.35 + 0.65*a)
		stage := min(int((1-a)*3), 2)
		horizontal := m.dir == dirLeft || m.dir == dirRight
		for y := m.y; y < m.y+cellH; y++ {
			for x := m.x; x < m.x+cellW; x++ {
				if !isInRound(x, y) || !s.world.at(cellOf(x, y)).isOpen() {
					continue
				}
				var ch rune
				switch {
				case horizontal:
					ch = []rune("═=-")[stage]
				case x == m.x+1 || x == m.x+2:
					ch = []rune("║|¦")[stage]
				default:
					continue
				}
				s.buf.put(x, y, ch, color, classGlow)
			}
		}
	}
}

// drawDeath draws the player of a death: the lantern falls and breaks.
func (s *roundSprite) drawDeath() {
	x, y := s.playerPos()
	gold, hood := shaders.ToRGB(lanternColor), shaders.ToRGB(hoodColor)
	if s.dead < breakFrame {
		if s.dead/2%2 == 0 {
			hood = shaders.ToRGB(angryEye)
		}
		for col, ch := range []rune(` A_ `) {
			if ch != ' ' {
				s.body(x+col, y, ch, hood, classGlow)
			}
		}
		for col, ch := range []rune(`/|\ `) {
			if ch != ' ' {
				s.body(x+col, y+1, ch, hood, classGlow)
			}
		}
		fall := y + min(s.dead*s.dead/30, 1)
		s.body(x+3, fall, 'o', gold, classGlow)
		return
	}
	for col, ch := range []rune(`_A\_`) {
		s.body(x+col, y+1, ch, hood.Scale(0.8), classGlow)
	}
	if s.dead < shrinkTo {
		for col, ch := range []rune(`,\`) {
			s.body(x+4+col, y+1, ch, gold.Scale(1-float32(s.dead)/60), classGlow)
		}
	}
}

func (s *roundSprite) breakLantern() {
	x, y := s.playerPos()
	fx, fy := float32(x)+3.5, float32(y)+1.5
	s.fx.flash(fx, fy, 22, shaders.RGB{R: 1, G: 0.7, B: 0.35}, 10)
	s.fx.burst(30, 0.5, particle{
		x: fx, y: fy, vy: -0.15, gravity: 0.035, drag: 0.04, life: 26, chars: "*'`,.",
		colors: []gp.Color{whiteColor, lanternColor, fireColors[2], fireColors[3]},
	})
}

// drawEffects draws the particles, the big numbers and the lantern that rises at the end.
func (s *roundSprite) drawEffects() {
	s.fx.each(func(x, y int, ch rune, color gp.Color) {
		if isInRound(x, y) && !s.buf[y][x].isBody {
			s.buf.put(x, y, ch, shaders.ToRGB(color), classGlow)
		}
	})
	for i := range s.numbers {
		s.drawNumber(&s.numbers[i])
	}
	if s.won > 0 {
		x, y := s.risen()
		s.buf.art(lanternArt, x, y, classGlow, shaders.ToRGB(lanternColor))
	}
}

// risen returns where the lantern is after a won round.
func (s *roundSprite) risen() (x, y int) {
	x, y = s.playerPos()
	return x, max(y-min(s.won/3, 6), 0)
}

func (s *roundSprite) drawNumber(n *bigNumber) {
	w := len(n.text)*4 - 1
	x0, y0 := n.x-w/2, n.y-2-min(n.age/10, 3)
	view := s.view
	if view.Width() > 0 {
		x0 = min(max(x0, view.X+1), view.XMax()-w)
		y0 = min(max(y0, view.Y+1), view.YMax()-hudH-3)
	}
	x0, y0 = min(max(x0, 1), sceneW-w-1), min(max(y0, 0), playH-3)
	color := shaders.ToRGB(heatColor(n.heat))
	if n.age < 4 {
		color = shaders.RGB{R: 1, G: 1, B: 1}
	}
	if n.age > digitLife-12 {
		color = color.Scale(float32(digitLife-n.age) / 12)
	}
	for y := y0; y < y0+3; y++ {
		for x := x0 - 1; x <= x0+w; x++ {
			if isInRound(x, y) {
				sp := &s.buf[y][x]
				sp.bg, sp.ch, sp.bc = sp.bg.Scale(0.2), ' ', classGlow
			}
		}
	}
	for i, d := range n.text {
		for row, line := range digitArt[d-'0'] {
			for col, ch := range []rune(line) {
				if ch != ' ' {
					s.buf.put(x0+i*4+col, y0+row, ch, color.Scale(1-0.12*float32(row)), classGlow)
				}
			}
		}
	}
}

// relicGlow returns how much the relic in a cell shines, from 0 to 1. It does when light is near.
func (s *roundSprite) relicGlow(p pos) float32 {
	px, py := s.playerPos()
	lx, ly := float32(px)+2, float32(py)+1
	if l := s.world.lantern; l.state == lanternFlies || l.state == lanternReturns {
		lx, ly = centerOf(l.at)
	}
	x, y := centerOf(p)
	dx, dy := x-lx, (y-ly)*2
	near := 1 - sqrt(dx*dx+dy*dy)/28
	return max(near, 0) * (0.7 + 0.3*sin(float32(s.frames/3)*0.5))
}

// illuminate fills the light map of the whole round.
func (s *roundSprite) illuminate() {
	w := s.world
	ambient := heldAmbient.Mix(awayAmbient, s.dark)
	s.light.Reset(gp.NewRect(0, 0, gp.MustDim(sceneW, playH)), ambient)
	s.shadows.reset(w)
	for i := range w.creatures {
		if x, y, ok := s.creaturePos(&w.creatures[i]); ok {
			s.shadows.addBody(x, y)
		}
	}
	flicker := 0.95 + 0.1*noise(float32(s.ticks/3)*0.7, 3.3)
	lamp := func(x, y, radius float32, light shaders.RGB) {
		addLight(&s.light, x, y, radius, light.Scale(flicker), func(cx, cy int) float32 { return s.shadows.seen(x, y, cx, cy) })
	}
	px, py := s.playerPos()
	x, y := float32(px)+2, float32(py)+1
	switch l := w.lantern; l.state {
	case lanternHeld:
		if s.dead < breakFrame && s.won == 0 {
			lamp(x, y, 30, heldLight)
		}
	default:
		if s.dead == 0 {
			lamp(x, y, 11, glowLight)
		}
		var lx, ly int
		ok := true
		if l.state == lanternTaken {
			lx, ly, ok = s.creaturePos(&w.creatures[l.thief])
		} else {
			lx, ly = between(l.prev, l.at, min(s.clock.part, 1))
		}
		if ok {
			lamp(float32(lx)+2, float32(ly)+1, 26, flyLight)
		}
	}
	for cy := range roundH {
		for cx := range roundW {
			if w.fire[cy][cx] > 0 {
				fx, fy := centerOf(pos{cx, cy})
				addLight(&s.light, fx, fy, 12, fireLight.Scale(0.8+0.4*noise(float32(cx*7+cy), float32(s.ticks/3)*0.5)), nil)
			} else if h := s.heat[cy][cx]; h > 0.2 {
				fx, fy := centerOf(pos{cx, cy})
				addLight(&s.light, fx, fy, 7, fireLight.Scale(0.35*h), nil)
			}
		}
	}
	if s.won > 0 {
		lx, ly := s.risen()
		addLight(&s.light, float32(lx)+2, float32(ly)+1, 8+float32(s.won)*3, flyLight.Scale(min(float32(s.won)/20, 1)), nil)
	}
	s.fx.addLights(&s.light)
}

// edges finds the edges of the picture in the buffer, before the light.
func (s *roundSprite) edges() *gp.Array2D[gp.Gradient] {
	arr := gp.NewArray2D[gp.Pixel](gp.MustDim(sceneW, playH))
	for x, y := range arr.Rect().Points() {
		sp := &s.buf[y][x]
		arr.Set(x, y, gp.NewPixelBg(sp.ch, sp.fg.Color(), sp.bg.Color()))
	}
	return gp.NewImage(arr).Sobel(nil)
}

// at returns how bright the ring is at a character, from 0 to 1.
func (r sonar) at(x, y int) float32 {
	if r.left == 0 {
		return 0
	}
	left := float32(r.left) / sonarLife
	dx, dy := float32(x)+0.5-r.x, (float32(y)+0.5-r.y)*2
	behind := sonarReach*(1-left) - sqrt(dx*dx+dy*dy)
	if behind < 0 || behind > sonarWidth {
		return 0
	}
	return (1 - behind/sonarWidth) * min(2*left, 1)
}

// shade lights the picture in the buffer and draws what is in the frame to the canvas.
func (s *roundSprite) shade(c *gp.Canvas, frame gp.Rect) {
	s.view = frame
	s.illuminate()
	is8Bit := uses8Bit()
	ambient := heldAmbient.Mix(awayAmbient, s.dark)
	accent := shaders.ToRGB(s.colors.accent)

	// The picture moves by a character against the direction of a slide, and jumps when a slab lands.
	ox, oy := 0, 0
	if sl := s.world.slides; len(sl) > 0 && s.dead == 0 {
		v := dirSteps[sl[0].dir]
		ox, oy = -v.x, -v.y
	}
	if s.shake > 0 {
		oy = s.shake % 2
	}

	px, py := s.playerPos()
	irisX, irisY, iris := float32(px)+3, float32(py)+1.5, float32(-1) // Without an iris below 0.
	switch {
	case s.dead > shrinkFrom:
		t := min(float32(s.dead-shrinkFrom)/(shrinkTo-shrinkFrom), 1)
		iris = 70 * (1 - t) * (1 - t)
	case s.dead == 0 && s.opened < irisFrames:
		t := float32(s.opened) / irisFrames
		iris = 8 + 140*t*t
	}
	pulse := 0.8 + 0.2*sin(float32(s.ticks/3)*0.6)
	reach := float32(s.reveal) * s.revealSpeed
	var wx, wy int
	if s.won > 0 {
		wx, wy = s.risen()
	}
	// The pendulum of the pause hangs from the top of the frame.
	var swingX, swingY, pivotX float32
	if s.paused {
		long := float32(min(max(frame.Height()/2-10, 2), 9))
		a := 0.85 * sin(float32(s.pauseAge)*0.09)
		pivotX = float32(frame.X) + float32(frame.Width())/2
		swingX, swingY = pivotX+2*long*sin(a)*1.6, float32(frame.Y)+long*cos(a)+0.5
	}

	var edges *gp.Array2D[gp.Gradient]
	if s.sonar.left > 0 && s.dead == 0 {
		edges = s.edges()
	}

	clip := frame.Intersect(s.Rect())
	for y := clip.Y; y <= clip.YMax(); y++ {
		for x := clip.X; x <= clip.XMax(); x++ {
			sx, sy := min(max(x-ox, 0), sceneW-1), min(max(y-oy, 0), playH-1)
			sp := &s.buf[sy][sx]
			light := s.light.At(sx, sy)
			light = shaders.RGB{R: min(light.R, maxLight), G: min(light.G, maxLight), B: min(light.B, maxLight)}
			lit := func(c shaders.RGB, cl class) shaders.RGB {
				switch cl {
				case classThing:
					return c.Mul(shaders.RGB{R: max(light.R, thingFloor), G: max(light.G, thingFloor), B: max(light.B, thingFloor)})
				case classGround:
					return c.Mul(light)
				}
				return c
			}
			ch, fg, bg := sp.ch, lit(sp.fg, sp.fc), sp.bg
			if !is8Bit { // With few colors, the light would only make spots on the surfaces.
				bg = lit(bg, sp.bc)
				if sp.bc == classGround { // Even black air is a bit brighter in the light.
					over := shaders.RGB{R: max(light.R-ambient.R, 0), G: max(light.G-ambient.G, 0), B: max(light.B-ambient.B, 0)}
					bg = bg.Add(over.Scale(airTint))
				}
			}
			if edges != nil {
				if f := s.sonar.at(sx, sy); f > 0 {
					f *= min(edges.Get(sx, sy).Magnitude()/fullEdge, 1)
					fg = fg.Mix(sonarColor, f)
					if !is8Bit {
						bg = bg.Mix(sonarColor.Scale(0.5), f)
					}
				}
			}
			if s.anger > 0 {
				side := min(x-frame.X, frame.XMax()-x, 2*(y-frame.Y), 2*(frame.YMax()-hudH-y))
				if f := 1 - float32(side)/9; f > 0 {
					f = f * s.anger * pulse
					if sp.fc != classGlow { // Eyes stay red.
						fg = fg.Mix(accent, f*0.35)
					}
					if !is8Bit {
						bg = bg.Mix(accent, f*f*0.75+f*0.1)
					}
				}
			}
			if s.paused {
				dx, dy := float32(x)+0.5-swingX, (float32(y)+0.5-swingY)*2
				k := 0.17 + 0.95*max(1-sqrt(dx*dx+dy*dy)/24, 0)
				warm := shaders.RGB{R: 1, G: 0.86, B: 0.6}
				fg = fg.Scale(k).Mul(warm)
				switch {
				case !is8Bit:
					bg = bg.Scale(k).Mul(warm).Add(warm.Scale(max(k-0.17, 0) * 0.12))
				case k < 0.4: // Dark around the lantern.
					bg = shaders.RGB{}
				}
			}
			if s.won > 0 {
				dx, dy := float32(x-wx-2), float32(y-wy)*2
				f := min(max((float32(s.won)-18)*5-sqrt(dx*dx+dy*dy), 0)/60, 0.94)
				white := shaders.RGB{R: 1, G: 0.96, B: 0.86}
				fg = fg.Mix(white, f)
				switch {
				case !is8Bit:
					bg = bg.Mix(white, f)
				case f > 0.5:
					bg = white
				}
			}
			if s.reveal >= 0 {
				p := cellOf(sx, sy)
				d := s.dist[p.y][p.x] + 1.5*hash(sx, sy+77)
				switch {
				case d > reach:
					ch, fg, bg = ' ', shaders.RGB{}, shaders.RGB{}
				case reach-d < 4: // The front of the light glows.
					f := 1 - (reach-d)/4
					fg = fg.Mix(shaders.RGB{R: 1, G: 0.9, B: 0.6}, f*0.6)
					if !is8Bit {
						bg = bg.Add(shaders.RGB{R: 0.3, G: 0.2, B: 0.06}.Scale(f))
					}
				}
			}
			if iris >= 0 {
				dx, dy := float32(x)+0.5-irisX, (float32(y)+0.5-irisY)*2
				switch d := iris - sqrt(dx*dx+dy*dy); {
				case d <= 0:
					ch, fg, bg = ' ', shaders.RGB{}, shaders.RGB{}
				case d < 5:
					fg = fg.Scale(d / 5)
					if !is8Bit {
						bg = bg.Scale(d / 5)
					}
				}
			}
			if s.hidden {
				ch, fg, bg = ' ', shaders.RGB{}, shaders.RGB{}
			}
			bgColor := bg.Color()
			fgColor := bgColor // Nobody sees the color of a space, and it must not change.
			if ch != ' ' {
				fgColor = fg.Color()
			}
			c.DrawPixel(gp.NewPixelBg(ch, fgColor, bgColor), x, y, 0)
		}
	}
	if s.dead >= shrinkTo && !s.hidden { // The last point of light.
		c.DrawPixel(gp.NewPixelBg('·', lanternColor, gp.ColorBlack), int(irisX), int(irisY), 0)
	}
	if s.paused {
		s.drawPendulum(c, pivotX, float32(frame.Y), swingX, swingY)
	}
}

// drawPendulum draws the lantern of the pause on its cord.
func (s *roundSprite) drawPendulum(c *gp.Canvas, x0, y0, x1, y1 float32) {
	steps := int(y1-y0) * 2
	ch := '|'
	switch slope := (x1 - x0) / max(y1-y0, 1); {
	case slope > 0.8:
		ch = '\\'
	case slope < -0.8:
		ch = '/'
	}
	cord := hex(0x8c7a5a)
	for i := range steps {
		f := float32(i) / float32(steps)
		x, y := floor(x0+(x1-x0)*f), floor(y0+(y1-y0)*f)
		c.DrawPixel(gp.NewPixel(ch, cord), x, y, 0)
	}
	x, y := floor(x1)-2, floor(y1)
	lanternArt.draw(c, x, y, 0, solid(lanternColor))
	flame := hex(0x9c6a20) // The glass glows.
	for i, ch := range "()" {
		c.DrawPixel(gp.NewPixelBg(ch, lanternColor, flame), x+1+i, y, 0)
	}
}

// showEvents starts the sounds and effects for the events of a tick.
func (s *playScene) showEvents(events []event) {
	g := s.game
	g.snd.play(events, s.balance)
	s.round.react(events)
	for _, e := range events {
		switch e.kind {
		case evRelic:
			if !g.isEndless() && !g.isCustom && g.number <= numRounds {
				g.progress.Relics[g.number-1] = true
				g.progress.save()
			}
		case evAnger:
			g.snd.angry(true)
		case evRestart:
			g.snd.angry(false)
		}
	}
}
