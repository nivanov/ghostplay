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
	"strings"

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

// The limits of what an explosion chain can start, so that the arena stays clear and fast.
const (
	maxSparks    = 300 // Live particles, beyond which sparks and smoke are left out.
	maxParticles = 420 // The same for what tells the player something.
	maxFlashes   = 5   // Each flash has soft shadows, which take time.
	maxWaves     = 5
	maxAnims     = 48
	whiteGap     = 10 // Frames between 2 white flashes: at most 3 in a second.
)

// extraFx is the state of the effects that particles, flashes and waves can't show. Its own overlay draws
// most of it after the light, so that it stays clear in the dark.
type extraFx struct {
	world      *world // Of the state. Another one starts from scratch.
	hasOverlay bool

	live, air []*particles.LiveParticle // Particles of events, and what is always in the air.
	anims     []*anim
	later     []delayed

	white, lastWhite int // Frames of the white flash that are left, and when the last one started.
	big              int // Frames for which the picture shakes by 2 columns.

	chain    chainLabel
	pillared int            // The first bomb of the chain that already has its pillar of fire, plus 1.
	lastKill int            // Cell of the last dead enemy.
	flamed   [maxCells]bool // Where there were flames in the last frame.
	puddle   [maxCells]bool // Molten ice.
	ghosts   [4]ghost       // Old places of a player with Mystery, the newest one first.
	intro    int            // The last frame of the start of the stage for which there is dust.
}

// chainLabel is the number that grows in the arena while a chain goes on.
type chainLabel struct {
	cell, n, level, age, points int
}

// anim is a short animation that is drawn over the arena. It starts when its age is 0.
type anim struct {
	age, life int
	draw      func(p painter, age int)
}

// delayed is something that happens some frames later.
type delayed struct {
	in int
	f  func()
}

// extras returns the state of the current world.
func (v *arenaView) extras() *extraFx {
	x := &v.extra
	if x.world != v.world {
		*x = extraFx{world: v.world, hasOverlay: x.hasOverlay, lastWhite: -whiteGap, lastKill: -1}
	}
	return x
}

// airZ is where the particles are: the light falls on them as on the floor around them, and the fire of a tile
// that kills covers them.
const airZ = itemZ

// emit runs add, which adds particles, if there is room for them.
func (v *arenaView) emit(limit int, add func()) {
	x := v.extras()
	room := limit - len(x.live)
	if room <= 0 {
		return
	}
	x.live = append(x.live, v.fx.AddAtMost(room, add)...)
}

func (v *arenaView) scatter(n int, speed float32, p particles.Particle) {
	v.emit(maxSparks, func() { v.fx.Burst(n, speed, p) })
}

// burstOf is scatter for what has to be seen even in a large chain.
func (v *arenaView) burstOf(n int, speed float32, p particles.Particle) {
	v.emit(maxParticles, func() { v.fx.Burst(n, speed, p) })
}

func (v *arenaView) flash(x, y, radius float32, light shaders.RGB, life int) {
	if v.fx.NumFlashes() < maxFlashes {
		v.fx.Flash(x, y, radius, light, life)
	}
}

func (v *arenaView) ring(x, y, radius float32, light shaders.RGB, push float32, life int) {
	if v.fx.Waves().Len() < maxWaves {
		v.fx.Wave(x, y, radius, light, push, life)
	}
}

func (v *arenaView) shake(frames int) {
	if !v.isCalm {
		v.fx.Shake(frames)
	}
}

func (v *arenaView) play(delay, life int, draw func(p painter, age int)) {
	if x := v.extras(); len(x.anims) < maxAnims {
		x.anims = append(x.anims, &anim{age: -delay, life: life, draw: draw})
	}
}

func (v *arenaView) after(frames int, f func()) {
	x := v.extras()
	x.later = append(x.later, delayed{frames, f})
}

// advanceEffects moves the animations and delayed effects on by one frame.
func (v *arenaView) advanceEffects() {
	x := v.extras()
	x.big = max(x.big-1, 0)
	for _, a := range x.anims {
		a.age++
	}
	x.anims = slices.DeleteFunc(x.anims, func(a *anim) bool { return a.age >= a.life })
	due := x.later
	x.later = nil
	for _, d := range due {
		if d.in--; d.in <= 0 {
			d.f()
		} else {
			x.later = append(x.later, d)
		}
	}
	if x.chain.n > 0 {
		if x.chain.age++; x.chain.age > 2*chainTime || x.chain.points > 0 && x.chain.age > chainTime {
			x.chain = chainLabel{}
		}
	}
}

// showEffects adds the effects for an event. Without ctx, what needs the overlay only shows if it is
// already there.
func (v *arenaView) showEffects(ctx gp.SceneObjectContext, e event) {
	ex := v.extras()
	if ctx != nil && !ex.hasOverlay {
		ex.hasOverlay = true
		ctx.AddObject(gp.NewOffScreenSprite("arena-overlay", []gp.Shader{&overlayShader{v}}))
	}
	w := v.world
	x, y := v.center(e.cell)

	switch e.kind { // These can be seen from everywhere.
	case evTimeShort:
		v.ring(x, y, 120, alarmLight.Scale(0.5), 0, 30)
		v.flash(x, y, 90, alarmLight.Scale(0.6), 24)
		return
	case evTimeOver:
		v.showSiren()
		return
	case evAllDead:
		v.showLastEnemy()
		return
	case evBossDead:
		v.showBossDeath(e)
		return
	case evChain:
		v.showChain(e)
		return
	case evChainEnd:
		ex.chain = chainLabel{cell: e.cell, n: max(ex.chain.n, 2), level: int(e.typ), points: e.n}
		return
	case evBeltsTurn:
		for i, g := range w.extras.ground {
			if (g == groundBeltLeft || g == groundBeltRight) && v.isNear(i) && i%3 == 0 {
				bx, by := v.center(i)
				v.scatter(2, 0.3, particles.Particle{X: bx, Y: by, Gravity: 0.03, Life: 16, Chars: "*+.", Colors: []gp.Color{white, lampColor, hex(0x80601c)}, Z: airZ})
			}
		}
		return
	}
	if !v.isNear(e.cell) {
		return
	}
	dust := func(x, y float32, n int, speed float32) {
		v.scatter(n, speed, particles.Particle{
			X: x, Y: y, VY: -0.05, Drag: 0.12, Life: 18, Chars: "::..", Z: airZ,
			Colors: []gp.Color{mix(v.look.floor[0], white, 0.55), mix(v.look.floor[0], white, 0.25)},
		})
	}
	stars := func(x, y float32, n int, speed float32, c gp.Color) {
		v.scatter(n, speed, particles.Particle{X: x, Y: y, Drag: 0.07, Life: 22, Chars: "*+*+.", Colors: []gp.Color{white, c, c.Darker(0.5)}, Z: airZ})
	}

	switch e.kind {
	case evStep:
		if w.player.walked/8%2 == 0 {
			px, py := v.actorCenter(w.player.place)
			dx, dy := w.player.dir.delta()
			dust(px-float32(dx)*2.5, py+1.2-float32(dy), 1, 0.1)
		}
	case evBomb:
		dust(x, y+1.2, 8, 0.35)
		stars(x+1, y-1, 4, 0.3, lampColor)
		v.play(0, 5, func(p painter, age int) { // The squeeze.
			px, py := floor(x)-tileW/2, floor(y)
			if d := age / 2; d < 2 {
				p.text(">", textColor, px-1+d, py)
				p.text("<", textColor, px+tileW-d, py)
			}
		})
	case evDetonator:
		v.ring(x, y, 12, alarmLight, 0, 8)
		stars(x, y, 6, 0.3, alarmColor)
	case evExplosion:
		v.showExplosion(x, y, e.n)
	case evBrick:
		d := w.burnDir[e.cell]
		dx, dy := d.delta()
		v.scatter(5, 0.25, particles.Particle{
			X: x - float32(dx)*2, Y: y - float32(dy), Gravity: -0.008, Life: 24, Chars: "*'..",
			Colors: fireColors[1:], Z: airZ,
		})
	case evBrickGone:
		v.showBrickGone(e.cell, x, y)
	case evExitFound:
		v.flash(x, y, 34, openLight.Add(shaders.RGB{R: 0.4, G: 0.4, B: 0.4}), 20)
		v.ring(x, y, 22, openLight.Scale(0.8), 0, 20)
		c := alarmColor
		if w.numLiving() == 0 {
			c = openColor
		}
		stars(x, y, 16, 0.45, c)
	case evExitHit:
		v.showExitHit(e.cell, x, y)
	case evPowerFound:
		c := powerColors[e.n]
		v.flash(x, y, 24, shaders.ToRGB(c), 14)
		v.ring(x, y, 14, shaders.ToRGB(c).Scale(0.7), 0, 14)
		stars(x, y, 14, 0.4, c)
	case evPowerHit:
		v.scatter(14, 0.4, particles.Particle{X: x, Y: y, Gravity: 0.03, Life: 24, Chars: "#%:.", Colors: []gp.Color{powerColors[e.n], powerColors[e.n].Darker(0.6)}, Z: airZ, Wall: particles.BounceOffWall})
	case evPowerTaken:
		v.showTaken(power(e.n), x, y)
	case evKill:
		ex.lastKill = e.cell
		v.showKill(e)
	case evPlayerDied:
		v.showPlayerDeath()
	case evEnemy:
		c := enemyColors[e.typ]
		if e.typ == typeSpark && w.timeLeft == 0 && w.kind == kindStage {
			v.showBolt(e.cell, 36+e.cell%9*4) // After the siren, one after the other.
			return
		}
		v.emit(maxParticles, func() {
			v.fx.Gather(10, 4, particles.Particle{X: x, Y: y, Life: 18, Chars: "..+*", Colors: []gp.Color{c.Darker(0.5), c, white}, Z: airZ})
		})
		v.flash(x, y, 16, shaders.ToRGB(c).Scale(0.7), 16)
	case evSecret:
		v.emit(maxParticles, func() {
			v.fx.Gather(30, 7, particles.Particle{X: x, Y: y, Life: 30, Chars: ".+*+*", Colors: []gp.Color{lampColor, white}, Z: airZ})
		})
		v.flash(x, y, 26, shaders.RGB{R: 1, G: 0.85, B: 0.4}, 30)
	case evSecretTaken:
		v.flash(x, y, 40, shaders.RGB{R: 1.2, G: 1, B: 0.4}, 20)
		v.ring(x, y, 26, shaders.RGB{R: 0.9, G: 0.7, B: 0.2}, 0, 18)
		v.confetti(x, y, 40)
		v.showPoints(x, y, e.n, lampColor, 0)
	case evSecretGone:
		dust(x, y, 12, 0.3)
	case evMysteryEnds:
		stars(x, y, 20, 0.4, powerColors[powerMystery])
		v.ring(x, y, 16, shaders.ToRGB(powerColors[powerMystery]).Scale(0.6), 0, 14)
	case evWon:
		v.flash(x, y, 90, openLight.Add(lampLight), 30)
		v.ring(x, y, 80, openLight.Scale(0.6), 1.5, 30)
		for _, c := range []gp.Color{openColor, lampColor, scarfColor, suitColor} { // All colors run into the exit.
			v.emit(maxParticles, func() {
				v.fx.Gather(24, 14, particles.Particle{X: x, Y: y, Life: 34, Chars: ".+*@", Colors: []gp.Color{c, c, white}, Z: airZ})
			})
		}
	case evKick:
		dx, dy := e.dir.delta()
		v.scatter(7, 0.2, particles.Particle{X: x - float32(dx)*2, Y: y + 1, VX: float32(-dx) * 0.4, VY: float32(-dy) * 0.2, Drag: 0.12, Life: 16, Chars: "=-..", Colors: []gp.Color{white, dimColor}, Z: airZ})
		stars(x-float32(dx)*3, y, 3, 0.2, lampColor)
	case evBombStops:
		dust(x, y+1.2, 6, 0.3)
	case evThrow:
		dust(x, y+1, 8, 0.3)
		v.ring(x, y, 9, shaders.RGB{R: 0.35, G: 0.35, B: 0.4}, 0, 8)
	case evNoThrow:
		v.play(0, 18, func(p painter, age int) {
			p.label(" X ", white, alarmColor, floor(x)-1+age/2%2, floor(y)-2)
		})
	case evLand:
		n := 6
		if e.n == 1 {
			n = 14
			v.ring(x, y+1, 10, shaders.RGB{R: 0.3, G: 0.3, B: 0.3}, 0.6, 8)
		}
		dust(x, y+1.2, n, 0.45)
	case evStun:
		v.showStun(e)
	case evFire:
		v.scatter(4, 0.15, particles.Particle{X: x, Y: y, VY: -0.2, Life: 24, Chars: "*'..", Colors: fireColors[1:], Z: airZ})
	case evBelt:
		stars(x, y+1, 3, 0.2, lampColor)
	case evIce:
		dx, dy := w.player.dir.delta()
		px, py := v.actorCenter(w.player.place)
		v.scatter(9, 0.25, particles.Particle{X: px, Y: py + 1.2, VX: float32(-dx) * 0.3, VY: float32(-dy)*0.15 - 0.05, Gravity: 0.015, Life: 18, Chars: "*':.", Colors: []gp.Color{white, hex(0xbfe6ff), hex(0x5c86a8)}, Z: airZ})
	case evPortal:
		for _, cell := range []int{e.cell, e.n} {
			light := portalLight(w, cell)
			px, py := v.center(cell)
			v.flash(px, py, 20, light, 14)
			v.ring(px, py, 13, light.Scale(0.8), 1, 12)
			stars(px, py, 10, 0.35, light.Color())
		}
	case evCrack:
		v.scatter(6, 0.2, particles.Particle{X: x, Y: y, Gravity: 0.02, Life: 18, Chars: "'`,.", Colors: []gp.Color{hex(0xb8a8ff), hex(0x5a4f86)}, Z: airZ})
	case evHole:
		v.emit(maxSparks, func() { // The pieces fall in.
			v.fx.Gather(14, 2.5, particles.Particle{X: x, Y: y, Life: 16, Chars: "#%:.", Colors: []gp.Color{hex(0xb8a8ff), hex(0x5a4f86), hex(0x1a1030)}, Z: airZ})
		})
		dust(x, y, 6, 0.4)
	case evHoleClosed:
		stars(x, y, 6, 0.2, hex(0x9a6cff))
	case evBossWarns:
		v.flash(x, y, 60, alarmLight.Scale(0.8), 24)
		v.ring(x, y, 34, alarmLight.Scale(0.5), 0, 22)
	case evBossAttacks:
		v.showAttack(e, x, y)
	case evSlag:
		v.flash(x, y, 20, fireLight.Scale(1.2), 14)
		v.shake(5)
		v.scatter(14, 0.5, particles.Particle{X: x, Y: y, VY: -0.2, Gravity: 0.035, Life: 24, Chars: "@o*..", Colors: fireColors[1:], Z: airZ, Wall: particles.BounceOffWall})
		dust(x, y+1, 6, 0.4)
	case evBossHit:
		v.flash(x, y, 70, flashLight, 12)
		v.ring(x, y, 50, shaders.RGB{R: 1, G: 0.8, B: 0.6}, 2.5, 18)
		v.shake(10)
		v.burstOf(40, 0.9, particles.Particle{X: x, Y: y, VY: -0.2, Gravity: 0.035, Life: 36, Chars: "#%@*:.", Colors: []gp.Color{white, v.look.accent, v.look.accent.Darker(0.6)}, Z: airZ})
	case evBossFlash:
		for i := range 3 {
			v.after(1+i*8, func() {
				v.flash(x, y, 24, coldLight, 6)
				v.emit(maxParticles, func() {
					v.fx.Gather(10, 5, particles.Particle{X: x, Y: y, Life: 8, Chars: ".+*", Colors: []gp.Color{coldLight.Color(), white}, Z: airZ})
				})
			})
		}
	case evBossJumps:
		v.flash(x, y, 50, coldLight.Scale(1.4), 12)
		v.ring(x, y, 36, coldLight, 2, 16)
		v.shake(6)
		dust(x, y+3, 24, 0.8)
		stars(x, y, 24, 0.8, coldLight.Color())
	}
}

// showExplosion is the effect of one bomb. The fire itself and its soot follow the flames.
func (v *arenaView) showExplosion(x, y float32, reach int) {
	ex := v.extras()
	r := float32(min(reach, 5))
	v.flash(x, y, 30+7*r, flashLight.Scale(0.7), 11)
	v.ring(x, y, 15+7*r, fireLight.Scale(0.7), 1+0.25*r, 14)
	v.scatter(6+2*reach, 0.75, particles.Particle{
		X: x, Y: y, VY: -0.1, Gravity: 0.025, Drag: 0.03, Life: 24, Chars: "**+'..", Colors: fireColors[:4], Z: airZ, Wall: particles.BounceOffWall,
	})
	v.scatter(3+reach/2, 0.2, particles.Particle{
		X: x, Y: y - 0.5, VY: -0.14, Drag: 0.04, Sway: 0.08, Life: 40, Chars: "%%::..", Colors: smokeColors, Z: airZ,
	})
	v.fire.add(x-float32(v.sprite.x0), y-float32(v.sprite.y0), maxOutside)
	v.shake(3 + 2*int(r))
	if v.isCalm {
		return
	}
	if reach >= 3 {
		ex.big = max(ex.big, 2*int(r))
	}
	if v.tick-ex.lastWhite >= whiteGap {
		ex.white, ex.lastWhite = 1, v.tick
	}
}

// showBrickGone lets the pieces of a brick fly away from the bomb.
func (v *arenaView) showBrickGone(cell int, x, y float32) {
	dx, dy := v.world.burnDir[cell].delta()
	k := v.look
	v.marks.rubble[cell] = 1
	v.scatter(12, 0.3, particles.Particle{
		X: x, Y: y, VX: float32(dx) * 0.7, VY: float32(dy)*0.35 - 0.15, Gravity: 0.025, Drag: 0.04, Life: 24,
		Chars: "##=%:.", Colors: []gp.Color{k.brick.Lighter(0.35), k.brick, k.brick.Darker(0.4)}, Z: airZ,
	})
	v.scatter(4, 0.15, particles.Particle{X: x, Y: y, VY: -0.08, Drag: 0.05, Life: 30, Chars: ":..", Colors: smokeColors, Z: airZ})
}

func (v *arenaView) confetti(x, y float32, n int) {
	for _, c := range chainColors[1:] {
		v.burstOf(n/4, 1.1, particles.Particle{
			X: x, Y: y, VY: -0.45, Gravity: 0.022, Drag: 0.06, Sway: 0.2, Life: 50, Chars: "=~=~+'",
			Colors: []gp.Color{c, c, c.Darker(0.4)}, Z: airZ,
		})
	}
}

// showPoints lets points move up.
func (v *arenaView) showPoints(x, y float32, points int, color gp.Color, delay int) {
	text := fmt.Sprintf("+%d", points)
	v.play(delay, 45, func(p painter, age int) {
		c := mix(white, color, min(float32(age)/10, 1))
		if age > 32 {
			c = c.Darker(float32(age-32) / 20)
		}
		p.text(text, c, floor(x)-len(text)/2, floor(y)-1-min(age, 24)/6)
	})
}

// showChain lets the number of a chain grow. From level 3 on, the world stands still for a moment, and
// level 4 adds a pillar of fire and confetti.
func (v *arenaView) showChain(e event) {
	ex, level := v.extras(), int(e.typ)
	ex.chain = chainLabel{cell: e.cell, n: e.n, level: level}
	if level >= 3 && !v.isCalm {
		v.stop = xrayTime
	}
	if level < 4 || ex.pillared == e.cell+1 {
		return
	}
	ex.pillared = e.cell + 1
	x, y := v.center(e.cell)
	v.flash(x, y, 90, flashLight, 24)
	v.shake(14)
	v.confetti(x, y-4, 100)
	v.emit(maxParticles, func() {
		for range 30 {
			v.fx.Add(particles.Particle{
				X: x + gp.RandFloat(-3, 3), Y: y + gp.RandFloat(-2, 1), VY: gp.RandFloat(-1.1, -0.4), Sway: 0.15, Life: int(gp.RandFloat(14, 30)),
				Chars: "^*+'.", Colors: fireColors[:4], Z: airZ,
			})
		}
	})
	v.play(0, 40, func(p painter, age int) {
		height := min(age*3, 28)
		fade := 1 - float32(max(age-20, 0))/20
		for hy := range height {
			half := 2 + rounded(1.5*shaders.Noise(float32(hy)*0.3-float32(age)*0.9, 3))
			for dx := -half; dx <= half; dx++ {
				edge := float32(abs(dx)) / float32(half+1)
				n := shaders.Noise(float32(dx)*0.6+x, float32(hy)*0.35-float32(age)*0.8)
				col := shaders.Gradient(fireColors, edge*0.7+0.5*n+float32(hy)/80-0.1)
				p.dot(floor(x)+dx, floor(y)*2+2-hy, col, fade*(0.95-0.4*edge))
			}
		}
	})
}

func (v *arenaView) showExitHit(cell int, x, y float32) {
	v.flash(x, y, 30, alarmLight, 20)
	v.ring(x, y, 20, alarmLight.Scale(0.6), 1.5, 16)
	v.shake(6)
	v.burstOf(30, 0.35, particles.Particle{X: x, Y: y, VY: -0.15, Drag: 0.04, Life: 44, Chars: "@%%::.", Colors: []gp.Color{hex(0x8a3040), hex(0x3a2a38), hex(0x241c28)}, Z: airZ})
	w := v.world
	v.play(0, 24, func(p painter, age int) { // The door shakes.
		tx, ty := w.xy(cell)
		exitArt.draw(p.c, p.area, v.sprite.x0+tx*tileW+2*(age/2%2)-1, v.sprite.y0+ty*tileH, fxZ,
			artPalette{'d': hex(0xb8b0a0), 'a': mix(hex(0x5a1c1c), alarmColor, float32(age/3%2))}, nil)
	})
}

// showTaken lets the symbol of a power-up fly into the status line.
func (v *arenaView) showTaken(up power, x, y float32) {
	color, symbol := powerColors[up], powerSymbols[up]
	v.flash(x, y, 30, shaders.ToRGB(color), 16)
	v.ring(x, y, 18, shaders.ToRGB(color), 0.8, 16)
	v.burstOf(16, 0.5, particles.Particle{X: x, Y: y, Drag: 0.08, Life: 20, Chars: "*+*+.", Colors: []gp.Color{white, color}, Z: airZ})
	const frames = 28
	var toX, toY int
	v.play(0, frames+8, func(p painter, age int) {
		if toY == 0 { // The status line shows the symbol now, so it is the target.
			toX, toY = p.find(symbol)
		}
		t := min(float32(age)/frames, 1)
		t = t * t * (3 - 2*t)
		px := rounded(x + (float32(toX+1)-x)*t)
		py := rounded(y + (float32(toY)-y)*t - 6*sin(3.14*t))
		if age >= frames { // It arrives.
			d := age - frames
			p.hud("*", mix(white, color, float32(d)/8), toX-1-d/2, toY)
			p.hud("*", mix(white, color, float32(d)/8), toX+2+d/2, toY)
			return
		}
		p.hud("["+symbol+"]", mix(white, color, 0.4+0.6*t), px-2, py)
		v.fx.Add(particles.Particle{X: float32(px), Y: float32(py), Life: 7, Chars: "+..", Colors: []gp.Color{color, color.Darker(0.5)}, Z: airZ})
	})
}

func (v *arenaView) showStun(e event) {
	w := v.world
	v.play(0, stunTicks*gp.FPS/ticksPerSecond, func(p painter, age int) {
		for i := range w.enemies {
			if en := &w.enemies[i]; en.isLiving() && en.typ == e.typ && en.stun > 0 {
				x, y := v.actorCenter(en.place)
				for k := range 3 {
					a := float32(age)*0.25 + float32(k)*2.09
					col := lampColor
					if sin(a) < 0 {
						col = col.Darker(0.35)
					}
					p.text("*", col, floor(x+3*cos(a)), floor(y-1.5+0.7*sin(a)))
				}
			}
		}
	})
}

// showLastEnemy lets light run from the last enemy to the exit, or a wave over the arena.
func (v *arenaView) showLastEnemy() {
	ex, w := v.extras(), v.world
	from := ex.lastKill
	if from < 0 {
		from = w.cellOf(w.player.place)
	}
	x, y := v.center(from)
	cell := w.exitCell()
	if cell < 0 || !v.isNear(cell) {
		v.ring(x, y, float32(w.w*tileW), openLight.Scale(0.9), 1.5, 40)
		v.flash(x, y, 50, openLight, 20)
		return
	}
	tx, ty := v.center(cell)
	const frames = 22
	v.play(8, frames, func(p painter, age int) {
		for k := range 24 {
			t := (float32(age) - float32(k)*0.35) / (frames - 4)
			if t < 0 || t > 1 {
				continue
			}
			t = t * t * (3 - 2*t)
			px, py := x+(tx-x)*t, y+(ty-y)*t-3*sin(3.14*t)
			c := mix(white, openColor, min(float32(k)/5, 1)).Darker(float32(k) / 34)
			p.dot(floor(px), floor(py*2), c, 1-float32(k)/28)
			p.dot(floor(px)+1, floor(py*2), c, 1-float32(k)/24)
			if k < 3 {
				p.dot(floor(px), floor(py*2)+1, c, 0.9)
				p.dot(floor(px)+1, floor(py*2)-1, c, 0.9)
			}
		}
		if age%4 == 0 {
			t := float32(age) / frames
			v.flash(x+(tx-x)*t, y+(ty-y)*t, 18, openLight.Scale(0.8), 8)
		}
	})
	v.after(8+frames, func() {
		v.ring(tx, ty, 30, openLight, 1.5, 20)
		v.flash(tx, ty, 44, openLight, 24)
		v.burstOf(24, 0.6, particles.Particle{X: tx, Y: ty, Drag: 0.07, Life: 28, Chars: "*+*+.", Colors: []gp.Color{white, openColor, openColor.Darker(0.5)}, Z: airZ})
	})
}

// showSiren lets a red light go over the arena twice.
func (v *arenaView) showSiren() {
	const sweep = 18
	v.play(0, 2*sweep, func(p painter, age int) {
		a := p.area
		mid := a.X - 12 + (a.Width()+24)*(age%sweep)/sweep
		for x := max(mid-12, a.X); x <= min(mid+12, a.XMax()); x++ {
			part := 0.6 * (1 - float32(abs(x-mid))/13)
			for y := a.Y; y <= a.YMax(); y++ {
				p.tint(x, y, alarmColor, part)
			}
		}
	})
}

// showBolt lets lightning strike a tile.
func (v *arenaView) showBolt(cell, delay int) {
	x, y := v.center(cell)
	v.play(delay, 12, func(p painter, age int) {
		p.bolt(floor(x), p.area.Y, floor(x), floor(y), age/2+cell, mix(white, enemyColors[typeSpark], min(float32(age)/6, 1)), 1-float32(age)/14)
	})
	v.after(delay, func() {
		v.flash(x, y, 46, shaders.RGB{R: 1.3, G: 1.2, B: 0.6}, 12)
		v.ring(x, y, 16, shaders.RGB{R: 0.9, G: 0.8, B: 0.3}, 1.5, 12)
		v.shake(7)
		v.burstOf(16, 0.7, particles.Particle{X: x, Y: y + 1, Gravity: 0.03, Life: 22, Chars: "*+'.", Colors: []gp.Color{white, enemyColors[typeSpark], hex(0x806010)}, Z: airZ, Wall: particles.BounceOffWall})
		v.marks.burn(x-float32(v.sprite.x0), y-float32(v.sprite.y0), 3, 0.6)
	})
}

func (v *arenaView) showAttack(e event, x, y float32) {
	w := v.world
	v.shake(12)
	v.flash(x, y, 60, alarmLight, 14)
	v.ring(x, y, 60, v.look.light.Scale(0.6), 1.5, 22)
	c := []gp.Color{white, v.look.accent, v.look.accent.Darker(0.6)}
	switch attack(e.n) {
	case attackRoots:
		c = []gp.Color{hex(0xc8f56a), hex(0x4f8f3c), hex(0x5a3a20)}
	case attackRay:
		c = []gp.Color{white, hex(0xbfe6ff), hex(0x5c86a8)}
	}
	for i := range w.w * w.h {
		if w.extras.aim[i] > 0 && v.isNear(i) && i%2 == 0 {
			px, py := v.center(i)
			v.scatter(2, 0.4, particles.Particle{X: px, Y: py + 1, VY: -0.3, Gravity: 0.025, Life: 20, Chars: "^*:.", Colors: c, Z: airZ})
		}
	}
}

// showBossDeath is 8 explosions one after the other, slow motion at the end, and a rain of gold.
func (v *arenaView) showBossDeath(e event) {
	x, y := v.center(e.cell)
	v.ring(x, y, 40, flashLight, 2, 20)
	for i := range 8 {
		v.after(2+i*7, func() {
			a := float32(i) * 2.4
			px, py := x+7*cos(a), y+3.5*sin(a)
			v.showExplosion(px, py, 2+i/3)
			v.burstOf(10, 0.9, particles.Particle{X: px, Y: py, VY: -0.2, Gravity: 0.03, Life: 34, Chars: "#%@*:.", Colors: []gp.Color{white, v.look.accent, v.look.accent.Darker(0.6)}, Z: airZ})
			v.play(0, 14, func(p painter, age int) { p.burstDisk(px, py, age) })
		})
	}
	v.after(50, func() { v.slow = 36 })
	v.after(68, func() {
		v.flash(x, y, 150, flashLight, 30)
		v.ring(x, y, 110, shaders.RGB{R: 1, G: 0.8, B: 0.3}, 3, 34)
		v.shake(18)
		v.confetti(x, y, 80)
	})
	v.showPoints(x, y, e.n, lampColor, 72)
	for i := range 45 {
		v.after(72+i*2, func() {
			f := v.frame
			v.emit(maxSparks, func() {
				for range 4 {
					v.fx.Add(particles.Particle{
						X: float32(f.X) + gp.RandFloat(0, float32(f.Width())), Y: float32(f.Y) + gp.RandFloat(-1, 2), VY: gp.RandFloat(0.35, 0.8), Sway: 0.06,
						Life: int(gp.RandFloat(30, 60)), Chars: "$o$o*", Colors: []gp.Color{white, lampColor, hex(0xffb52e), hex(0xc88a10)}, Z: airZ,
					})
				}
			})
		})
	}
}

// showPlayerDeath slows the world down, and lets the helmet fly off.
func (v *arenaView) showPlayerDeath() {
	w := v.world
	x, y := v.actorCenter(w.player.place)
	v.slow = gp.FPS / 2
	v.flash(x, y, 40, alarmLight, 24)
	v.ring(x, y, 34, alarmLight.Scale(0.8), 2.5, 26)
	v.shake(12)
	v.burstOf(30, 0.6, particles.Particle{X: x, Y: y, Gravity: 0.02, Drag: 0.04, Life: 36, Chars: "@*o+..", Colors: []gp.Color{white, suitColor, scarfColor.Darker(0.3)}, Z: airZ, Wall: particles.BounceOffWall})
	side := float32(1)
	if w.player.dir == dirRight { // It flies to where they came from.
		side = -1
	}
	pal := playerPalette()
	v.play(0, 70, func(p painter, age int) {
		t := float32(age)
		hy := -1.1*t + 0.035*t*t // In half rows.
		if hy > 3 {              // It bounces once, and stays.
			u := min(t-34.1, 14)
			hy = 3 - 0.45*u + 0.035*u*u
		}
		px, py := x+side*0.22*min(t, 48), y*2+hy
		turn := 0
		if age < 46 {
			turn = age / 4 % 4
		}
		for row, s := range playerDown[0].dots[:3] {
			for col := range tileW {
				c, ok := pal[s[col]]
				if !ok || s[col] == 'f' {
					continue
				}
				dx, dy := col, row
				if turn == 1 || turn == 2 {
					dy = 2 - row
				}
				if turn >= 2 {
					dx = tileW - 1 - col
				}
				p.dot(floor(px)-3+dx, floor(py)-1+dy, c, 1)
			}
		}
	})
}

// showKill starts the death of an enemy, which is its own for each type, and the points.
func (v *arenaView) showKill(e event) {
	w := v.world
	x, y := v.center(e.cell)
	for i := range w.enemies {
		if en := &w.enemies[i]; en.typ == e.typ && en.dead > 0 && w.cellOf(en.place) == e.cell {
			x, y = v.actorCenter(en.place)
		}
	}
	color := enemyColors[e.typ]
	pal := enemyPalette(e.typ)
	a := enemyArt[e.typ][0]
	if e.dir == dirLeft {
		a = a.mirrored()
	}
	v.flash(x, y, 22, shaders.ToRGB(color), 14)
	v.showPoints(x, y-1, e.n, lampColor, 10)

	// dots draws the dots of the picture. move gets one relative to the center, in columns and half rows.
	dots := func(p painter, alpha float32, move func(dx, dy float32) (float32, float32, gp.Color, bool), eyes bool) {
		for row, s := range a.dots {
			for col := range tileW {
				c, ok := pal[s[col]]
				if !ok {
					continue
				}
				if eyes && row == 2 && (col == 1 || col == 4) {
					c = ink
				}
				dx, dy, tint, show := move(float32(col)-2.5, float32(row)-2.5)
				if !show {
					continue
				}
				if tint != (gp.Color{}) {
					c = mix(c, tint, 0.6)
				}
				p.dot(rounded(x+dx-0.5), rounded(y*2+dy-0.5), c, alpha)
			}
		}
	}
	fade := func(age, from, to int) float32 { return 1 - max(float32(age-from), 0)/float32(to-from) }
	spray := func(n int, speed float32, p particles.Particle) {
		p.X, p.Y, p.Z = x, y, airZ
		v.burstOf(n, speed, p)
	}
	bright := []gp.Color{color.Lighter(0.6), color, color.Darker(0.4)}
	var draw func(p painter, age int)

	switch e.typ {
	case typePuff: // It swells and bursts.
		v.after(7, func() {
			v.ring(x, y, 15, shaders.ToRGB(color).Scale(0.9), 1.2, 12)
			spray(30, 0.75, particles.Particle{Drag: 0.1, Life: 24, Chars: "O*o+..", Colors: bright})
		})
		draw = func(p painter, age int) {
			grow := 1 + 0.07*float32(age)
			if age > 6 {
				grow = 1.4 + 0.3*float32(age-6)
			}
			dots(p, fade(age, 7, 18), func(dx, dy float32) (float32, float32, gp.Color, bool) {
				tint := gp.Color{}
				if age > 3 && age < 8 {
					tint = white
				}
				return dx * grow, dy * grow, tint, true
			}, age < 4)
		}
	case typeDrip: // It splashes.
		spray(22, 0.6, particles.Particle{VY: -0.45, Gravity: 0.045, Life: 26, Chars: "o:'..", Colors: bright, Wall: particles.BounceOffWall})
		draw = func(p painter, age int) {
			flat, wide := max(1-float32(age)/8, 0.12), 1+float32(min(age, 16))/9
			dots(p, fade(age, 18, 34), func(dx, dy float32) (float32, float32, gp.Color, bool) {
				return dx * wide, 2.5 - (2.5-dy)*flat, gp.Color{}, true
			}, false)
		}
	case typeKeg: // It breaks into staves.
		spray(16, 0.6, particles.Particle{VY: -0.3, Gravity: 0.04, Life: 34, Chars: "|/-\\|/", Colors: []gp.Color{color.Lighter(0.3), color, color.Darker(0.5)}, Wall: particles.BounceOffWall})
		draw = func(p painter, age int) {
			t := float32(age)
			dots(p, fade(age, 16, 26), func(dx, dy float32) (float32, float32, gp.Color, bool) {
				side := dx * 0.16
				return dx + side*t + dy*side*t*0.12, min(dy+t*t*0.022*(1.3-abs32(side))-t*0.2*(1-abs32(side)), 3.5), gp.Color{}, true
			}, false)
		}
	case typeGrin: // It turns around, faster and faster.
		v.after(20, func() { spray(18, 0.5, particles.Particle{Drag: 0.08, Life: 20, Chars: "^v^v..", Colors: bright}) })
		draw = func(p painter, age int) {
			turn := cos(float32(age) * (0.35 + float32(age)*0.012))
			size := fade(age, 16, 24)
			dots(p, 1, func(dx, dy float32) (float32, float32, gp.Color, bool) {
				tint := gp.Color{}
				if turn < 0 {
					tint = color.Darker(0.6)
				}
				return dx * turn * size, dy*size - float32(min(age, 16))*0.2, tint, true
			}, turn > 0.5)
		}
	case typeGloop: // It melts.
		spray(8, 0.2, particles.Particle{VY: 0.1, Gravity: 0.02, Life: 30, Chars: "o,..", Colors: bright, Wall: particles.EndAtWall})
		draw = func(p painter, age int) {
			dots(p, fade(age, 28, 44), func(dx, dy float32) (float32, float32, gp.Color, bool) {
				drop := float32(age) * (0.1 + 0.18*shaders.Hash(int(dx+9), 5))
				to := min(dy+drop, 2.5)
				if to >= 2.5 {
					dx *= 1 + float32(age)/28
				}
				return dx, to, gp.Color{}, true
			}, age < 8)
		}
	case typeWisp: // It fades up.
		spray(14, 0.2, particles.Particle{VY: -0.2, Sway: 0.2, Life: 40, Chars: ".*+..", Colors: bright})
		draw = func(p painter, age int) {
			dots(p, 0.9*fade(age, 0, 40), func(dx, dy float32) (float32, float32, gp.Color, bool) {
				wave := sin(float32(age)*0.3+dy) * float32(age) * 0.05
				return dx*(1-float32(age)/90) + wave, dy - float32(age)*0.28*(1+0.04*(2.5-dy)), gp.Color{}, true
			}, age < 20)
		}
	case typeFang: // It falls apart.
		spray(14, 0.5, particles.Particle{Gravity: 0.035, Life: 26, Chars: "vw',.", Colors: []gp.Color{white, color, color.Darker(0.5)}, Wall: particles.BounceOffWall})
		draw = func(p painter, age int) {
			t := float32(age)
			dots(p, fade(age, 20, 34), func(dx, dy float32) (float32, float32, gp.Color, bool) {
				sx, sy := float32(1), float32(1)
				if dx < 0 {
					sx = -1
				}
				if dy < 0 {
					sy = -1
				}
				up := 0.45 - 0.15*sy
				return dx + sx*min(t, 18)*0.17, min(dy+t*t*0.02-t*up, 3+dy*0.3), gp.Color{}, true
			}, false)
		}
	case typeSpark: // It discharges into the next pillar.
		px, py := v.nearestPillar(e.cell)
		v.flash(px, py, 24, shaders.RGB{R: 1.2, G: 1.1, B: 0.4}, 16)
		spray(12, 0.6, particles.Particle{Drag: 0.1, Life: 14, Chars: "*+'.", Colors: bright})
		v.after(6, func() {
			v.burstOf(14, 0.6, particles.Particle{X: px, Y: py, Gravity: 0.03, Life: 20, Chars: "*+'.", Colors: bright, Z: airZ})
		})
		draw = func(p painter, age int) {
			dots(p, fade(age, 4, 14), func(dx, dy float32) (float32, float32, gp.Color, bool) {
				tint := gp.Color{}
				if age/2%2 == 0 {
					tint = white
				}
				shrink := fade(age, 0, 16)
				return dx * shrink, dy * shrink, tint, true
			}, false)
			if age < 18 && age%5 != 4 {
				col := mix(white, color, min(float32(age)/10, 1))
				p.bolt(floor(x), floor(y), floor(px), floor(py), age/2, col, 1)
				p.bolt(floor(x), floor(y)-1, floor(px), floor(py), age/2+40, color, 0.7)
			}
		}
	}
	if draw != nil {
		v.play(0, 44, draw)
	}
}

func abs32(f float32) float32 { return max(f, -f) }

// nearestPillar returns the center of the solid tile inside the border that is closest to a tile, or of the
// border if there is no other one.
func (v *arenaView) nearestPillar(cell int) (x, y float32) {
	w := v.world
	best, dist := 0, 1000
	for i := range w.w * w.h {
		if d := w.distance(i, cell); w.tiles[i] == tileSolid && d > 0 && d < dist && !w.isBorder(i) {
			best, dist = i, d
		}
	}
	return v.center(best)
}

// overlayShader draws what belongs on top of the lit arena.
type overlayShader struct{ view *arenaView }

// Render implements [gp.Shader].
func (s *overlayShader) Render(ctx gp.SceneObjectContext, _ gp.Rect, _ bool) {
	v := s.view
	ex := v.extras()
	p := painter{ctx.Canvas(), arenaRect(ctx.CameraFrame()), ctx.CameraFrame()}
	v.drawPuddles(p)
	v.drawShaft(p)
	if ex.big > 0 && v.fx.Waves().IsShaking() && !v.isCalm { // Before the texts, which would tear apart.
		p.shake(v.fx.Tick(), v.isFire)
	}
	for _, a := range ex.anims {
		if a.age >= 0 {
			a.draw(p, a.age)
		}
	}
	v.drawChain(p)
	if ex.white > 0 {
		ex.white--
		if ex.chain.level >= 4 && ex.chain.age < 2 {
			return // The scene already turns the arena white.
		}
		for y := p.area.Y; y <= p.area.YMax(); y++ {
			for x := p.area.X; x <= p.area.XMax(); x++ {
				p.tint(x, y, white, 0.55)
			}
		}
	}
}

// painter draws on the finished picture of the arena. It never touches the status line or what is above it.
type painter struct {
	c     *gp.Canvas
	area  gp.Rect // Of the arena.
	frame gp.Rect
}

// open returns a character that can be painted. Black ones belong to a closed iris or a faded scene.
func (p painter) open(x, y int) (gp.ZPixel, gp.Color, bool) {
	if !p.area.Contains(x, y) {
		return gp.ZPixel{}, gp.Color{}, false
	}
	zpx := p.c.ZPixel(x, y)
	bg, _ := zpx.Px.Bg()
	return zpx, bg, zpx.Z < hudZ && !(zpx.Px.Char == ' ' && bg == gp.ColorBlack)
}

func steps(c gp.Color) gp.Color { return shaders.ToRGB(c).Color() }

// dot paints the upper or lower half of a character. y counts half rows.
func (p painter) dot(x, y int, color gp.Color, alpha float32) {
	row := floorDiv(y, 2)
	zpx, bg, ok := p.open(x, row)
	if !ok || alpha <= 0.02 {
		return
	}
	top, bottom := bg, bg
	switch zpx.Px.Char {
	case '▀':
		top = zpx.Px.Fg
	case '▄':
		bottom = zpx.Px.Fg
	case '█':
		top, bottom = zpx.Px.Fg, zpx.Px.Fg
	}
	if y == 2*row {
		top = steps(mix(top, color, min(alpha, 1)))
	} else {
		bottom = steps(mix(bottom, color, min(alpha, 1)))
	}
	p.c.DrawPixel(gp.NewPixelBg('▀', top, bottom), x, row, max(zpx.Z, fxZ))
}

// text writes characters over the picture and keeps the background.
func (p painter) text(s string, fg gp.Color, x, y int) {
	for _, ch := range s {
		if zpx, bg, ok := p.open(x, y); ok && ch != ' ' {
			p.c.DrawPixel(gp.NewPixelBg(ch, steps(fg), bg), x, y, max(zpx.Z, bubbleZ))
		}
		x++
	}
}

// label writes characters with their own background.
func (p painter) label(s string, fg, bg gp.Color, x, y int) {
	for _, ch := range s {
		if zpx, _, ok := p.open(x, y); ok {
			p.c.DrawPixel(gp.NewPixelBg(ch, steps(fg), steps(bg)), x, y, max(zpx.Z, bubbleZ))
		}
		x++
	}
}

// hud writes characters that may go over the status line.
func (p painter) hud(s string, fg gp.Color, x, y int) {
	for _, ch := range s {
		if p.frame.Contains(x, y) && p.c.ZPixel(x, y).Z < dialogZ {
			p.c.DrawPixel(gp.NewPixelBg(ch, steps(fg), gp.ColorBlack), x, y, hudZ)
		}
		x++
	}
}

// find returns where a text is in the status line, or its middle.
func (p painter) find(s string) (x, y int) {
	y = p.frame.YMax()
	var line strings.Builder
	for x := p.frame.X; x <= p.frame.XMax(); x++ {
		ch := p.c.ZPixel(x, y).Px.Char
		if ch > 127 {
			ch = ' '
		}
		line.WriteRune(ch)
	}
	if i := strings.Index(line.String(), s); i >= 0 {
		return p.frame.X + i, y
	}
	return p.frame.X + p.frame.Width()/2, y
}

// tint mixes a color into a character.
func (p painter) tint(x, y int, color gp.Color, part float32) {
	if zpx, bg, ok := p.open(x, y); ok && part > 0 {
		p.c.DrawPixel(zpx.Px.WithFg(steps(mix(zpx.Px.Fg, color, part))).WithBg(steps(mix(bg, color, part))), x, y, zpx.Z)
	}
}

// bolt draws lightning from one character to another one.
func (p painter) bolt(x0, y0, x1, y1, seed int, color gp.Color, alpha float32) {
	n := max(abs(x1-x0), 2*abs(y1-y0), 1)
	lastX, lastY := x0, y0
	for i := 1; i <= n; i++ {
		t := float32(i) / float32(n)
		jitter := 5 * sin(3.14*t) * (shaders.Noise(float32(i)*0.35, float32(seed)*3.7) - 0.5)
		x, y := float32(x0)+float32(x1-x0)*t, float32(y0)+float32(y1-y0)*t
		if abs(x1-x0) > 2*abs(y1-y0) {
			y += jitter / 2
		} else {
			x += 2 * jitter
		}
		nx, ny := rounded(x), rounded(y)
		ch := "|"
		switch {
		case ny == lastY:
			ch = "-"
		case nx > lastX == (ny > lastY) && nx != lastX:
			ch = "\\"
		case nx != lastX:
			ch = "/"
		}
		for cx := min(lastX, nx); cx <= max(lastX, nx); cx++ {
			if zpx, bg, ok := p.open(cx, ny); ok {
				p.c.DrawPixel(gp.NewPixelBg(rune(ch[0]), steps(mix(bg, color, alpha)), steps(mix(bg, color, 0.3*alpha))), cx, ny, max(zpx.Z, fxZ))
			}
		}
		lastX, lastY = nx, ny
	}
}

// burstDisk is one explosion of a dying boss: a ball of light that opens into a ring.
func (p painter) burstDisk(x, y float32, age int) {
	r := 2 + 0.6*float32(age)
	hole := r * float32(age-3) / 11
	for hy := floor(y*2 - r); hy <= floor(y*2+r); hy++ {
		for cx := floor(x - r); cx <= floor(x+r); cx++ {
			dx, dy := float32(cx)+0.5-x, float32(hy)+0.5-y*2
			if d := sqrt(dx*dx+dy*dy) + 2*(shaders.Hash(cx, hy)-0.5); d <= r && d >= hole {
				p.dot(cx, hy, shaders.Gradient(fireColors, d/r*0.6+float32(age)/28), 1-float32(age)/15)
			}
		}
	}
}

// shake moves the picture one more column in the direction of the shaking.
func (p painter) shake(tick int, isFixed func(x, y int) bool) {
	for y := p.area.Y; y <= p.area.YMax(); y++ {
		d := floor(3*shaders.Hash(y-p.area.Y, tick/2)) - 1
		if d == 0 {
			continue
		}
		x, end := p.area.XMax(), p.area.X
		if d < 0 {
			x, end = end, x
		}
		for ; x != end; x -= d {
			if from := p.c.ZPixel(x-d, y); from.Z < hudZ && !(isFixed(x, y) && !isFixed(x-d, y)) && p.c.ZPixel(x, y).Z < hudZ {
				p.c.DrawPixel(from.Px, x, y, p.c.ZPixel(x, y).Z)
			}
		}
	}
}

// The digits of the large number of a chain, 3x5 dots each. The last one is the x.
var bigDigits = [...][5]string{
	{"###", "#.#", "#.#", "#.#", "###"}, {".#.", "##.", ".#.", ".#.", "###"}, {"###", "..#", "###", "#..", "###"},
	{"###", "..#", ".##", "..#", "###"}, {"#.#", "#.#", "###", "..#", "..#"}, {"###", "#..", "###", "..#", "###"},
	{"###", "#..", "###", "#.#", "###"}, {"###", "..#", "..#", ".#.", ".#."}, {"###", "#.#", "###", "#.#", "###"},
	{"###", "#.#", "###", "..#", "###"}, {"...", "#.#", ".#.", "#.#", "..."},
}

// big writes a number with an x in front of it in large digits. y counts half rows.
func (p painter) big(n, x, y int, color func(row int) gp.Color) {
	glyphs := []int{10}
	for _, d := range fmt.Sprint(n) {
		glyphs = append(glyphs, int(d-'0'))
	}
	for i, g := range glyphs {
		for row, s := range bigDigits[g] {
			for col, ch := range s {
				if ch != '#' {
					continue
				}
				for k := range 2 { // Dots are 2 columns wide, so that they look square.
					p.dot(x+i*7+2*col+k, y+row, color(row), 1)
				}
			}
		}
	}
}

// drawChain writes the number of a chain above its first bomb. It gets larger and changes its color.
func (v *arenaView) drawChain(p painter) {
	l := v.extras().chain
	if l.n < 2 {
		return
	}
	x, y := v.center(l.cell)
	level := min(l.level, len(chainColors)-1)
	color := chainColors[level]
	if l.level >= 4 {
		color = gp.ColorFromHSB(float32(v.tick%24)/24, 0.55, 1)
	}
	if l.age < 3 {
		color = white
	}
	text := fmt.Sprintf("CHAIN x%d", l.n)
	big := level >= 2 && l.points == 0
	width, height := len(text)+2, 1
	if big {
		width, height = 7*(len(fmt.Sprint(l.n))+1), 4
	}
	// It stays in view, also when the first bomb is out of it.
	left := min(max(floor(x)-width/2, p.area.X+1), p.area.XMax()-width)
	rise := min(l.age, 6) / 3
	top := min(max(floor(y)-1-height-rise, p.area.Y), p.area.YMax()-height-1)
	switch {
	case l.points > 0:
		points := fmt.Sprintf(" CHAIN x%d  +%d ", l.n, l.points)
		p.label(points, color, ink, min(max(floor(x)-len(points)/2, p.area.X), p.area.XMax()-len(points)), top-l.age/10)
	case big:
		title := " C H A I N "
		p.label(title, ink, color, left+(width-len(title))/2, top)
		for row := 1; row < height; row++ { // A dark plate, so that the digits are clear over any fire.
			p.label(strings.Repeat(" ", width+1), ink, ink, left-1, top+row)
		}
		p.big(l.n, left, 2*(top+1), func(row int) gp.Color { return mix(white, color, 0.35+float32(row)*0.25) })
	case level == 1:
		p.label(" "+text+" ", ink, color, left, top)
	default:
		p.label(" "+text+" ", color, ink, left, top)
	}
}
