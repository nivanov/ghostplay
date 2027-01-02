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
	"github.com/nivanov/ghostplay/prefabs/particles"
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
			fx.add(particles.Particle{
				X: x + gp.RandFloat(-1, 3), Y: y + 0.6, VX: gp.RandFloat(-0.5, 0.5), VY: gp.RandFloat(-0.1, 0), Drag: 0.08,
				Life: int(gp.RandFloat(8, 18)), Chars: ":.·", Colors: dustColors, Z: fxZ, Wall: particles.EndAtWall,
			})
		}
	case evShot:
		vx := float32(0.7)
		if int(e.x) == s.world.player.x() { // The bullet starts in the left cell of the player.
			vx = -vx
		}
		fx.flash(x, y-1, 16, shotLight, 6)
		fx.burst(9, 0.14, particles.Particle{X: x, Y: y - 0.5, VX: vx, Life: 8, Chars: "▪*·", Colors: shotColors, Z: fxZ, Wall: particles.EndAtWall})
	case evBrickHit:
		fx.flash(x, y, 20, shotLight, 9)
		fx.wave(x, y, 9, shotLight.Scale(0.6), 0, 9)
		fx.burst(16, 0.4, particles.Particle{
			X: x, Y: y, VY: -0.15, Gravity: 0.04, Life: 40, Chars: "■▪%;,.", Colors: debrisColors, Z: fxZ, Wall: particles.BounceOffWall,
		})
		fx.burst(10, 0.12, particles.Particle{X: x, Y: y, Drag: 0.05, Life: 26, Chars: "▪:.·", Colors: dustColors, Z: fxZ})
	case evHoleClosed:
		fx.burst(10, 0.15, particles.Particle{X: x, Y: y, Drag: 0.05, Life: 18, Chars: ":'·", Colors: debrisColors, Z: fxZ})
	case evYam:
		fx.flash(x, y, 18, yamLight.Scale(2), 12)
		fx.wave(x, y, 12, yamLight.Scale(1.5), 0, 12)
		fx.burst(22, 0.3, particles.Particle{X: x, Y: y, VY: -0.05, Gravity: 0.01, Drag: 0.04, Life: 28, Chars: "▪*+*+·", Colors: goldColors, Z: fxZ})
	case evGuardYam, evGuardDrop:
		fx.burst(8, 0.15, particles.Particle{X: x, Y: y, Life: 14, Chars: "▪*·", Colors: goldColors, Z: fxZ})
	case evGuardKilled:
		if s.world.cells[e.x][e.y].is(isLava) {
			s.splash(x+1, y)
		}
		fx.breakArt(runRightArt[0], int(e.x)*cellW, int(e.y)*cellH, guardColors, 0.25)
		fx.burst(24, 0.4, particles.Particle{X: x + 1, Y: y, Drag: 0.05, Life: 32, Chars: "■▪*+·", Colors: guardColors, Z: fxZ})
		fx.flash(x+1, y, 24, guardLight.Scale(3), 14)
		fx.wave(x+1, y, 18, guardLight.Scale(2), 1.5, 14)
	case evDoorOpen:
		fx.flash(x+1, y, 60, doorLight, 24)
		fx.wave(x+1, y, 90, doorLight.Scale(0.7), 0, 32)
		fx.burst(40, 0.6, particles.Particle{X: x + 1, Y: y, VY: 0.2, Drag: 0.04, Life: 40, Chars: "▪*+*+·", Colors: doorColors, Z: fxZ})
	case evLevelDone:
		fx.flash(x+1, y, 80, doorLight.Add(yamLight), 28)
		fx.wave(x+1, y, 110, yamLight.Scale(2.5), 2, 28)
		for _, colors := range [][]gp.Color{goldColors, doorColors, guardColors, soulColors} {
			fx.burst(24, 0.9, particles.Particle{
				X: x + 1, Y: y, VY: 0.3, Gravity: 0.01, Drag: 0.03, Life: 40, Chars: "■▪*o+*·", Colors: colors, Z: fxZ,
			})
		}
	}
}

// splash throws lava up.
func (s *playScene) splash(x, y float32) {
	s.fx.flash(x, y, 26, lavaLight, 14)
	s.fx.burst(36, 0.35, particles.Particle{
		X: x, Y: y, VY: -0.4, Gravity: 0.035, Life: 44, Chars: "■▪o*+·", Colors: emberColors, Z: fxZ, Wall: particles.EndAtWall,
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
	fx.Shake(10)
	fx.breakArt(actorArt(&p.actor, p.pose()), p.px, p.py, playerColors, 0.3)
	fx.burst(36, 0.6, particles.Particle{X: x, Y: y, Drag: 0.05, Life: 36, Chars: "■▪*+··", Colors: playerColors, Z: fxZ})
	fx.flash(x, y, 60, bloodLight, 20)
	fx.wave(x, y, 70, bloodLight, 4, 24)
	for dy, row := range fallArt.glyphs {
		for dx, ch := range []rune(row) {
			if fallArt.bg[dy][dx] != '.' { // The head.
				ch = '█'
			}
			if ch != ' ' {
				fx.add(particles.Particle{
					X: float32(p.px+dx) + 0.5, Y: float32(p.py + dy), VY: -0.14, Life: 42,
					Chars: string(ch), Colors: soulColors, Z: fxZ,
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
					fx.ember(left+gp.RandFloat(0, cellW), top)
				}
				if chance(0.0012) {
					fx.lavaBubble(left+gp.RandFloat(0, cellW), top)
				}
			case c == cellYam && chance(0.006):
				fx.sparkle(left+gp.RandFloat(-1, cellW+1), top+gp.RandFloat(0, cellH), goldColors, emberZ)
			}
		}
	}
	for _, h := range w.openHoles() {
		if _, isClosing := h.closing(); isClosing && chance(0.4) {
			fx.gather(1, 2, particles.Particle{
				X: float32(int(h.x)*cellW) + 1, Y: float32(int(h.y)*cellH) + 1.5,
				Life: 10, Chars: "·:", Colors: debrisColors[1:3], Z: emberZ,
			})
		}
	}
	if w.doorOpen {
		x := float32(w.doorX * cellW)
		if chance(0.4) {
			fx.sparkle(x+gp.RandFloat(-2, 6), gp.RandFloat(2, 6), doorColors, emberZ)
		}
		if chance(0.5) { // Sparks fly up into the door.
			y := gp.RandFloat(4, 11)
			fx.add(particles.Particle{
				X: x + gp.RandFloat(0, doorW), Y: y, VY: -0.25, Life: int(y / 0.25), Chars: "·:'", Colors: doorColors[:2], Z: emberZ, Wall: particles.EndAtWall,
			})
		}
	}
	if s.paused || s.phase != phasePlay {
		return
	}
	if w.doorOpen && fx.Tick()%beaconTicks == 0 { // The player can see from everywhere where to go.
		fx.wave(float32(w.doorX*cellW)+doorW/2, 1, 40, doorLight.Scale(0.6), 0, 30)
	}

	for i := range w.guards {
		g := &w.guards[i]
		x, y := float32(g.px)+actorW/2, float32(g.py)+actorH/2
		switch {
		case g.reborn > 0 && w.ticks > 0:
			fx.gather(2, 5, particles.Particle{X: x, Y: y, Life: 10, Chars: "·+*", Colors: guardColors[1:3], Z: fxZ})
		case g.hasYam && chance(0.2):
			fx.sparkle(x+gp.RandFloat(-2, 2), y-gp.RandFloat(0, 1), goldColors, emberZ)
		}
	}
	for _, b := range w.bullets {
		if b.dir == dirNone {
			continue
		}
		fx.add(particles.Particle{
			X: float32(b.x*cellW) + gp.RandFloat(0, cellW), Y: float32(b.y * cellH), Life: 7, Chars: "━──", Colors: shotColors, Z: trailZ, Wall: particles.EndAtWall,
		})
	}
	p := &w.player
	switch {
	case p.falling && fx.Tick()%2 == 0:
		fx.add(particles.Particle{X: float32(p.px) + gp.RandFloat(0, actorW), Y: float32(p.py) - 1, Life: 9, Chars: "││·", Colors: windColors, Z: emberZ, Wall: particles.EndAtWall})
	case p.px != s.lastX && !p.falling && chance(0.35):
		fx.add(particles.Particle{
			X: float32(p.px) + actorW/2 + float32(s.lastX-p.px), Y: float32(p.py) + 1.5,
			VX: float32(s.lastX-p.px) * gp.RandFloat(0.05, 0.2), VY: gp.RandFloat(-0.06, 0), Life: 12, Chars: ",.·", Colors: dustColors, Z: emberZ, Wall: particles.EndAtWall,
		})
	}
	s.lastX = p.px
}
