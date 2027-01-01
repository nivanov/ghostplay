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

// playerCenter returns the center of the player in the field.
func playerCenter(w *world) (x, y float32) {
	return float32(w.player.px) + actorW/2, float32(w.player.py) + actorH/2
}

// isWall reports whether there is a wall at a character of the field. Particles can't fly through it.
func (s *playScene) isWall(x, y int) bool {
	return x >= 0 && x < fieldW && y >= 0 && y < fieldH && s.world.cells[x/cellW][y/cellH].is(isWall)
}

// hidesDots reports whether an actor or something of the map is at a character of the field. Dots fly behind
// it, because a particle would be a hole in it: a character has room for only one of them.
func (s *playScene) hidesDots(x, y int) bool {
	if x < 0 || x >= fieldW || y < 0 || y >= fieldH {
		return false
	}
	covers := func(a *actor) bool { // The columns at the sides are mostly empty.
		return x > a.px && x < a.px+actorW-1 && y >= a.py && y < a.py+actorH
	}
	if !s.field.hidePlayer && covers(&s.world.player.actor) {
		return true
	}
	for i := range s.world.guards {
		if g := &s.world.guards[i]; g.reborn == 0 && covers(&g.actor) {
			return true
		}
	}
	switch c := s.world.cells[x/cellW][y/cellH]; c {
	case cellFloor:
		return y%cellH == 0
	case cellYam:
		return true
	default:
		return c.is(isWall | isLadder)
	}
}

// showEffects adds the effects for an event.
func (s *playScene) showEffects(e event) {
	fx := s.fx
	x, y := float32(int(e.x)*cellW)+1, float32(int(e.y)*cellH)+1 // Center of a cell.
	switch e.kind {
	case evLand:
		for range 12 {
			fx.add(particle{
				x: x + random(-1, 3), y: y + 0.6, vx: random(-0.5, 0.5), vy: random(-0.1, 0), drag: 0.08,
				life: int(random(8, 18)), chars: ":.·", colors: dustColors, z: fxZ, hit: hitEnd,
			})
		}
	case evShot:
		vx := float32(0.7)
		if int(e.x) == s.world.player.x() { // The bullet starts in the left cell of the player.
			vx = -vx
		}
		fx.flash(x, y-1, 16, shotLight, 6)
		fx.burst(9, 0.14, particle{x: x, y: y - 0.5, vx: vx, life: 8, chars: "▪*·", colors: shotColors, z: fxZ, hit: hitEnd})
	case evBrickHit:
		fx.flash(x, y, 20, shotLight, 9)
		fx.wave(x, y, 9, shotLight.scale(0.6), 0, 9)
		fx.burst(16, 0.4, particle{
			x: x, y: y, vy: -0.15, gravity: 0.04, life: 40, chars: "■▪%;,.", colors: debrisColors, z: fxZ, hit: hitBounce,
		})
		fx.burst(10, 0.12, particle{x: x, y: y, drag: 0.05, life: 26, chars: "▪:.·", colors: dustColors, z: fxZ})
	case evHoleClosed:
		fx.burst(10, 0.15, particle{x: x, y: y, drag: 0.05, life: 18, chars: ":'·", colors: debrisColors, z: fxZ})
	case evYam:
		fx.flash(x, y, 18, yamLight.scale(2), 12)
		fx.wave(x, y, 12, yamLight.scale(1.5), 0, 12)
		fx.burst(22, 0.3, particle{x: x, y: y, vy: -0.05, gravity: 0.01, drag: 0.04, life: 28, chars: "▪*+*+·", colors: goldColors, z: fxZ})
	case evGuardYam, evGuardDrop:
		fx.burst(8, 0.15, particle{x: x, y: y, life: 14, chars: "▪*·", colors: goldColors, z: fxZ})
	case evGuardKilled:
		if s.world.cells[e.x][e.y].is(isLava) {
			s.splash(x+1, y)
		}
		fx.breakArt(runRightArt[0], int(e.x)*cellW, int(e.y)*cellH, guardColors, 0.25)
		fx.burst(24, 0.4, particle{x: x + 1, y: y, drag: 0.05, life: 32, chars: "■▪*+·", colors: guardColors, z: fxZ})
		fx.flash(x+1, y, 24, guardLight.scale(3), 14)
		fx.wave(x+1, y, 18, guardLight.scale(2), 1.5, 14)
	case evDoorOpen:
		fx.flash(x+1, y, 60, doorLight, 24)
		fx.wave(x+1, y, 90, doorLight.scale(0.7), 0, 32)
		fx.burst(40, 0.6, particle{x: x + 1, y: y, vy: 0.2, drag: 0.04, life: 40, chars: "▪*+*+·", colors: doorColors, z: fxZ})
	case evLevelDone:
		fx.flash(x+1, y, 80, doorLight.add(yamLight), 28)
		fx.wave(x+1, y, 110, yamLight.scale(2.5), 2, 28)
		for _, colors := range [][]gp.Color{goldColors, doorColors, guardColors, soulColors} {
			fx.burst(24, 0.9, particle{
				x: x + 1, y: y, vy: 0.3, gravity: 0.01, drag: 0.03, life: 40, chars: "■▪*o+*·", colors: colors, z: fxZ,
			})
		}
	}
}

// splash throws lava up.
func (s *playScene) splash(x, y float32) {
	s.fx.flash(x, y, 26, lavaLight, 14)
	s.fx.burst(36, 0.35, particle{
		x: x, y: y, vy: -0.4, gravity: 0.035, life: 44, chars: "■▪o*+·", colors: emberColors, z: fxZ, hit: hitEnd,
	})
}

// explodePlayer shows a death. The parts of the player fly away, and the soul goes up.
func (s *playScene) explodePlayer() {
	fx, w := s.fx, s.world
	p := &w.player
	x, y := playerCenter(w)
	s.field.hidePlayer = true
	if w.isInLava(&p.actor) {
		s.splash(x, y)
	}
	fx.shake = 10
	fx.breakArt(actorArt(&p.actor, p.pose()), p.px, p.py, playerColors, 0.3)
	fx.burst(36, 0.6, particle{x: x, y: y, drag: 0.05, life: 36, chars: "■▪*+··", colors: playerColors, z: fxZ})
	fx.flash(x, y, 60, bloodLight, 20)
	fx.wave(x, y, 70, bloodLight, 4, 24)
	for dy, row := range fallArt.glyphs {
		for dx, ch := range []rune(row) {
			if fallArt.bg[dy][dx] != '.' { // The head.
				ch = '█'
			}
			if ch != ' ' {
				fx.add(particle{
					x: float32(p.px+dx) + 0.5, y: float32(p.py + dy), vy: -0.14, life: 42,
					chars: string(ch), colors: soulColors, z: fxZ,
				})
			}
		}
	}
}

// animate adds the effects that don't need an event.
func (s *playScene) animate() {
	fx, w := s.fx, s.world
	for x := range mapW {
		for y := range mapH {
			left, top := float32(x*cellW), float32(y*cellH)
			switch c := w.cells[x][y]; {
			case c.is(isLava) && y > 0 && !w.cells[x][y-1].is(isLava|isWall):
				if chance(0.014) {
					fx.ember(left+random(0, cellW), top)
				}
				if chance(0.0012) {
					fx.lavaBubble(left+random(0, cellW), top)
				}
			case c == cellYam && chance(0.006):
				fx.sparkle(left+random(-1, cellW+1), top+random(0, cellH), goldColors, emberZ)
			}
		}
	}
	for _, h := range w.openHoles() {
		if _, isClosing := h.closing(); isClosing && chance(0.4) {
			fx.gather(1, 2, particle{
				x: float32(int(h.x)*cellW) + 1, y: float32(int(h.y)*cellH) + 1.5,
				life: 10, chars: "·:", colors: debrisColors[1:3], z: emberZ,
			})
		}
	}
	if w.doorOpen {
		x := float32(w.doorX * cellW)
		if chance(0.4) {
			fx.sparkle(x+random(-2, 6), random(2, 6), doorColors, emberZ)
		}
		if chance(0.5) { // Sparks fly up into the door.
			y := random(4, 11)
			fx.add(particle{
				x: x + random(0, doorW), y: y, vy: -0.25, life: int(y / 0.25), chars: "·:'", colors: doorColors[:2], z: emberZ, hit: hitEnd,
			})
		}
	}
	if s.paused || s.phase != phasePlay {
		return
	}
	if w.doorOpen && fx.tick%beaconTicks == 0 { // The player can see from everywhere where to go.
		fx.wave(float32(w.doorX*cellW)+doorW/2, 1, 40, doorLight.scale(0.6), 0, 30)
	}

	for i := range w.guards {
		g := &w.guards[i]
		x, y := float32(g.px)+actorW/2, float32(g.py)+actorH/2
		switch {
		case g.reborn > 0 && w.ticks > 0:
			fx.gather(2, 5, particle{x: x, y: y, life: 10, chars: "·+*", colors: guardColors[1:3], z: fxZ})
		case g.hasYam && chance(0.2):
			fx.sparkle(x+random(-2, 2), y-random(0, 1), goldColors, emberZ)
		}
	}
	for _, b := range w.bullets {
		if b.dir == dirNone {
			continue
		}
		fx.add(particle{
			x: float32(b.x*cellW) + random(0, cellW), y: float32(b.y * cellH), life: 7, chars: "━──", colors: shotColors, z: trailZ, hit: hitEnd,
		})
	}
	p := &w.player
	switch {
	case p.falling && fx.tick%2 == 0:
		fx.add(particle{x: float32(p.px) + random(0, actorW), y: float32(p.py) - 1, life: 9, chars: "││·", colors: windColors, z: emberZ, hit: hitEnd})
	case p.px != s.lastX && !p.falling && chance(0.35):
		fx.add(particle{
			x: float32(p.px) + actorW/2 + float32(s.lastX-p.px), y: float32(p.py) + 1.5,
			vx: float32(s.lastX-p.px) * random(0.05, 0.2), vy: random(-0.06, 0), life: 12, chars: ",.·", colors: dustColors, z: emberZ, hit: hitEnd,
		})
	}
	s.lastX = p.px
}
