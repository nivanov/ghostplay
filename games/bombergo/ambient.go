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
	"slices"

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
	airShare   = 0.012 // Part of the characters of the frame that the air of a world covers.
	ghostEvery = 4     // Frames between the copies of a player with Mystery.
)

// ghost is a copy of the player that stays behind.
type ghost struct {
	x, y int
	a    art
	set  bool
}

// animate adds what happens without an event. It is called on each frame.
func (v *arenaView) animate() {
	v.advanceEffects()
	ex := v.extras()
	isDead := func(p *particles.LiveParticle) bool { return !p.IsAlive() }
	ex.live = slices.DeleteFunc(ex.live, isDead)
	ex.air = slices.DeleteFunc(ex.air, isDead)
	v.landBricks()
	v.followFlames()
	v.blowAway()
	v.animatePlayer()
	v.animateFuses()
	v.fillAir()
}

// landBricks raises dust where the bricks land at the start of a stage.
func (v *arenaView) landBricks() {
	ex, w, intro := v.extras(), v.world, v.sprite.intro
	if intro == ex.intro || intro >= introDone {
		return
	}
	ex.intro = intro
	for i := range w.w * w.h {
		x, y := w.xy(i)
		isBrick := w.tiles[i] == tileBrick || w.tiles[i] == tileExitBrick || w.tiles[i] == tilePowerBrick
		if !isBrick || intro-x-y/2 != fallTime || !v.isNear(i) {
			continue
		}
		cx, cy := v.center(i)
		for _, side := range []float32{-1, 1} {
			v.scatter(1, 0.1, particles.Particle{
				X: cx + 3*side, Y: cy + 1.2, VX: 0.3 * side, VY: -0.08, Drag: 0.1, Life: 16, Chars: "::..", Z: airZ,
				Colors: []gp.Color{mix(v.look.floor[0], white, 0.55), mix(v.look.floor[0], white, 0.25)},
			})
		}
	}
}

// followFlames leaves soot where there are flames, so that it has their shape, and puddles of molten ice.
func (v *arenaView) followFlames() {
	ex, w := v.extras(), v.world
	for i := range w.w * w.h {
		isHot := w.flames[i] > 0
		if isHot == ex.flamed[i] {
			continue
		}
		ex.flamed[i] = isHot
		if !isHot {
			ex.puddle[i] = v.look.world == 3 && w.tiles[i] == tileFloor
			continue
		}
		x, y := w.xy(i)
		v.marks.burn(float32(x*tileW)+tileW/2, float32(y*tileH)+tileH/2.0, 3.9, 0.55)
		v.marks.fresh[i] = v.tick
	}
}

// blowAway lets the waves of explosions push everything that is in the air.
func (v *arenaView) blowAway() {
	ex := v.extras()
	for w := range v.fx.Waves().All() {
		if w.Push <= 0 {
			continue
		}
		for _, p := range ex.air {
			x, y := p.Pos()
			dx, dy := x-w.X, (y-w.Y)*2
			if d := sqrt(dx*dx + dy*dy); d > 0 && abs32(d-w.Front) < 4 {
				force := 0.16 * w.Push
				p.Push(force*dx/d, force*dy/d/2)
			}
		}
	}
}

// gust returns the direction in which a wave blows at a position of the arena: -1 to the left, 1 to the right, or
// 0 if there is none.
func (v *arenaView) gust(x, y int) float32 {
	for w := range v.fx.Waves().All() {
		dx, dy := float32(x+v.sprite.x0)-w.X, (float32(y+v.sprite.y0)-w.Y)*2
		if w.Push > 0 && abs32(sqrt(dx*dx+dy*dy)-w.Front) < 8 {
			return float32(sign(floor(dx)))
		}
	}
	return 0
}

// animatePlayer keeps the copies behind a player with Mystery, and lets their breath show in the cold.
func (v *arenaView) animatePlayer() {
	ex, w, s := v.extras(), v.world, v.sprite
	p := &w.player
	if v.tick%ghostEvery == 0 {
		copy(ex.ghosts[1:], ex.ghosts[:])
		ex.ghosts[0] = ghost{}
		if w.powers.Mystery > 0 && !w.isDying() {
			x, y := s.actorPos(p.place)
			ex.ghosts[0] = ghost{x, y, s.playerArt(), true}
		}
	}
	if !s.playerShown() || w.isDying() {
		return
	}
	x, y := v.actorCenter(p.place)
	if w.powers.Mystery > 0 && v.tick%5 == 0 {
		c := gp.ColorFromHSB(float32(v.tick%60)/60, 0.6, 1)
		v.scatter(1, 0.1, particles.Particle{X: x + gp.RandFloat(-3, 3), Y: y + gp.RandFloat(-1, 1.5), VY: -0.06, Life: 18, Chars: "+*+.", Colors: []gp.Color{white, c}, Z: airZ})
	}
	if v.look.world == 3 && v.tick%50 < 9 && v.tick%3 == 0 {
		dx, _ := p.dir.delta()
		v.scatter(1, 0.04, particles.Particle{
			X: x + 3.2*float32(dx), Y: y - 0.4, VX: 0.18 * float32(dx), VY: -0.07, Drag: 0.08, Life: 24, Chars: "oOo..",
			Colors: []gp.Color{hex(0xe6f7ff), hex(0x7a9ab8)}, Z: airZ,
		})
	}
}

// drawGhosts draws the trail of a player with Mystery, the oldest copy first.
func (s *arenaSprite) drawGhosts(c *gp.Canvas) {
	v := s.view
	if v.world.powers.Mystery == 0 {
		return
	}
	ghosts := &v.extras().ghosts
	x, y := s.actorPos(v.world.player.place)
	for i := len(ghosts) - 1; i >= 0; i-- {
		g := &ghosts[i]
		if !g.set || g.x == x && g.y == y {
			continue
		}
		hue := gp.ColorFromHSB(float32((v.tick+(i+1)*9)%48)/48, 0.85, 1)
		fade := 0.2 + 0.13*float32(i)
		g.a.draw(c, s.clip, g.x, g.y, dustZ, playerPalette(), func(gp.Color) gp.Color { return mix(hue, v.look.floor[0], fade) })
	}
}

// animateFuses lets sparks fly off the fuses.
func (v *arenaView) animateFuses() {
	w := v.world
	for i := range w.bombs {
		b := &w.bombs[i]
		if b.state != bombLies || w.powers.Detonator && !b.slag || !chance(0.2) || !v.isNear(w.cellOf(b.place)) {
			continue
		}
		x, y := v.sprite.bombCenter(b)
		x += float32(min(b.fuse*3/fuseTicks, 2)) - 0.5
		v.scatter(1, 0.25, particles.Particle{X: x, Y: y - 1, VY: -0.15, Gravity: 0.03, Life: 11, Chars: "+'.", Colors: fireColors[:4], Z: airZ})
	}
}

// fillAir keeps the air of the world filled.
func (v *arenaView) fillAir() {
	ex, f := v.extras(), v.frame
	if f.IsEmpty() {
		return
	}
	want := int(airShare * float32(f.Width()*f.Height()))
	for range min(want-len(ex.air), 1+want/30) {
		p, ok := v.airParticle()
		if !ok {
			continue
		}
		p.Z = airZ
		ex.air = append(ex.air, v.fx.Add(p))
	}
}

// airParticle returns one of the things that are in the air of the world.
func (v *arenaView) airParticle() (particles.Particle, bool) {
	f := v.frame
	x := float32(f.X) + gp.RandFloat(0, float32(f.Width()))
	y := float32(f.Y) + gp.RandFloat(0, float32(f.Height()-hudH))
	life := func(a, b float32) int { return int(gp.RandFloat(a, b)) }
	colors := func(c ...int) []gp.Color {
		cs := make([]gp.Color, len(c))
		for i, rgb := range c {
			cs[i] = hex(rgb)
		}
		return cs
	}
	kind := gp.RandFloat(0, 1)
	switch v.look.world {
	case 1:
		switch {
		case kind < 0.5: // Pollen.
			return particles.Particle{X: x, Y: y, VX: gp.RandFloat(0.01, 0.06), VY: gp.RandFloat(-0.02, 0.02), Sway: 0.05, Life: life(60, 140), Chars: ".", Colors: colors(0x6a7a40, 0xe8d890, 0xe8d890, 0x6a7a40)}, true
		case kind < 0.75: // A firefly, which glows now and then.
			return particles.Particle{X: x, Y: y, VY: gp.RandFloat(-0.03, 0.03), Sway: 0.18, Life: life(70, 150), Chars: "..**..  ..**..", Colors: colors(0x608030, 0xd8ff70, 0x608030, 0xd8ff70, 0x405020)}, true
		}
		return particles.Particle{X: x, Y: y - 3, VX: gp.RandFloat(0.05, 0.14), VY: gp.RandFloat(0.05, 0.1), Sway: 0.22, Life: life(60, 130), Chars: []string{",'`'", "`,',"}[int(kind*99)%2], Colors: colors(0x7ab040, 0x9a9a38, 0xa86a28)}, true
	case 2:
		if kind < 0.7 { // Embers.
			return particles.Particle{X: x, Y: y + 2, VX: gp.RandFloat(-0.04, 0.04), VY: gp.RandFloat(-0.2, -0.07), Sway: 0.12, Life: life(30, 80), Chars: "''..", Colors: colors(0xffc060, 0xff7a2a, 0x8a2a10)}, true
		}
		return v.steam()
	case 3: // Snow.
		return particles.Particle{X: x, Y: y - 2, VX: gp.RandFloat(-0.03, 0.03), VY: gp.RandFloat(0.05, 0.16), Sway: 0.12, Life: life(60, 130), Chars: []string{"*", ".", ".", "+"}[int(kind*4)%4], Colors: colors(0xe6f7ff, 0xbfe6ff, 0x6a90b0)}, true
	case 4: // Rain, which splashes where it ends.
		p := particles.Particle{X: x, Y: y - 6, VX: -0.22, VY: gp.RandFloat(0.8, 1.15), Life: life(5, 12), Chars: "/", Colors: colors(0x7a8ac8, 0x5a6aa8)}
		if kind < 0.5 {
			p.OnEnd = func(x, y float32) {
				v.fx.Add(particles.Particle{X: x, Y: y, Life: 5, Chars: "v_", Colors: colors(0x9ac8f0, 0x3a5a80), Z: airZ})
			}
		}
		return p, true
	}
	return particles.Particle{ // Sparks that drift in the void.
		X: x, Y: y, VX: gp.RandFloat(-0.05, 0.05), VY: gp.RandFloat(-0.06, 0.02), Sway: 0.07, Life: life(60, 140),
		Chars: []string{"..++..", "......"}[int(kind*2)%2], Colors: colors(0x302060, 0x9a6cff, 0xff6ad5, 0x302060),
	}, true
}

// steam comes out of the top of a random pillar.
func (v *arenaView) steam() (particles.Particle, bool) {
	w, f := v.world, v.frame
	cell, ok := v.cellAt(f.X+int(gp.RandFloat(0, float32(f.Width()))), f.Y+int(gp.RandFloat(0, float32(f.Height()))))
	if !ok || w.tiles[cell] != tileSolid || w.isBorder(cell) {
		return particles.Particle{}, false
	}
	x, y := v.center(cell)
	return particles.Particle{
		X: x + gp.RandFloat(-1.5, 1.5), Y: y - 1, VY: -0.13, Sway: 0.1, Life: int(gp.RandFloat(18, 34)), Chars: "%:::..",
		Colors: []gp.Color{hex(0xc8c0c8), hex(0x8a828c), hex(0x4a4450)},
	}, true
}

// drawPuddles draws the water that the flames have left on the ice.
func (v *arenaView) drawPuddles(p painter) {
	ex, w, s := v.extras(), v.world, v.sprite
	for i := range w.w * w.h {
		if !ex.puddle[i] || ex.flamed[i] || w.tiles[i] != tileFloor || w.extras.ground[i] != groundPlain {
			continue
		}
		tx, ty := w.xy(i)
		for dy := range tileH {
			for dx := range tileW {
				x, y := s.x0+tx*tileW+dx, s.y0+ty*tileH+dy
				n := shaders.Noise(float32(tx*tileW+dx)*0.3, float32(ty*tileH+dy)*0.7)
				zpx, bg, ok := p.open(x, y)
				if !ok || zpx.Z != 0 || n < 0.42 {
					continue
				}
				bg = steps(mix(bg, hex(0x3a78b0), min((n-0.42)*2.2, 0.55)))
				px := zpx.Px.WithBg(bg)
				if n > 0.62 && (x+v.tick/9+y*3)%7 == 0 {
					px = gp.NewPixelBg('~', steps(mix(bg, white, 0.55)), bg)
				}
				p.c.DrawPixel(px, x, y, 0)
			}
		}
	}
}

// drawShaft draws the light above the exit: green when it is open, and red when it is locked.
func (v *arenaView) drawShaft(p painter) {
	w := v.world
	cell := w.exitCell()
	if cell < 0 || !v.isNear(cell) {
		return
	}
	color, strength := hex(0xe02058), float32(0.6)
	if w.numLiving() == 0 {
		color, strength = openColor, 0.42
	}
	x, y := v.center(cell)
	const height = 2 * tileH
	for up := range height + 1 {
		row := floor(y) - 1 - up
		part := strength * (1 - float32(up)/(height+1))
		half := 2 + up/3 // It gets wider.
		for dx := -half; dx < half; dx++ {
			shimmer := 0.55 + 0.9*shaders.Noise(float32(dx)*0.7+float32(up)*0.2, float32(v.tick)*0.08)
			p.tint(floor(x)+dx, row, color, part*shimmer*(1-0.5*abs32(float32(dx)+0.5)/float32(half)))
		}
	}
}
