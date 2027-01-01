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

// lightTicks is how often lights and fire change, in frames.
const lightTicks = 2

const (
	maxLight      = 1.7
	maxActorLight = 1.12
	floorGlow     = 0.17 // How much a light adds to a dark floor.
)

var (
	lampLight  = rgb{0.60, 0.48, 0.26} // Of the player.
	fuseLight  = rgb{0.75, 0.46, 0.14}
	fireLight  = rgb{0.95, 0.46, 0.12}
	flashLight = rgb{1.60, 1.20, 0.70}
	openLight  = rgb{0.10, 0.95, 0.45}
	lockLight  = rgb{0.80, 0.12, 0.10}
	coldLight  = rgb{0.30, 0.70, 1.00}
	alarmLight = rgb{1.20, 0.16, 0.10}
)

// lightMap has the light for each character of an area of the scene. Lights don't go through walls.
type lightMap struct {
	area   gp.Rect
	px     []rgb // Row by row.
	walls  [maxCells]bool
	w, h   int // The size of the arena in tiles.
	x0, y0 int // Where the arena is in the scene.
}

// reset sets the area, and makes everything dark.
func (m *lightMap) reset(area gp.Rect) {
	m.area = area
	n := area.Area()
	if cap(m.px) < n {
		m.px = make([]rgb, n)
	}
	m.px = m.px[:n]
	clear(m.px)
}

func (m *lightMap) at(x, y int) rgb { return m.px[(y-m.area.Y)*m.area.Width()+x-m.area.X] }

// wallAt reports whether a tile is a wall. The border around the arena is none.
func (m *lightMap) wallAt(x, y int) bool {
	return x >= 0 && y >= 0 && x < m.w && y < m.h && m.walls[y*m.w+x]
}

// reaches reports whether light gets from one point to another one, in tiles. The walls at both ends don't
// count, so that a wall is bright on its lit side.
func (m *lightMap) reaches(x, y, toX, toY float32) bool {
	cx, cy, ex, ey := floor(x), floor(y), floor(toX), floor(toY)
	dx, dy := toX-x, toY-y
	stepX, stepY := 1, 1
	nextX, nextY := float32(cx+1)-x, float32(cy+1)-y
	if dx < 0 {
		stepX, nextX, dx = -1, x-float32(cx), -dx
	}
	if dy < 0 {
		stepY, nextY, dy = -1, y-float32(cy), -dy
	}
	// The ray is cut at the lines between tiles. All lengths are multiplied by dx and dy, so there is no
	// division by 0.
	a, b := nextX*dy, nextY*dx
	for n := abs(ex-cx) + abs(ey-cy); n > 1; n-- {
		if a < b {
			a += dy
			cx += stepX
		} else {
			b += dx
			cy += stepY
		}
		if m.wallAt(cx, cy) {
			return false
		}
	}
	return true
}

// The points of a light for soft shadows, in tiles.
var lightPoints = [...][2]float32{{0, 0}, {-0.32, 0.2}, {0.32, -0.2}, {0.2, 0.32}, {-0.2, -0.32}}

// add adds a light at a position in the scene. The radius is in columns. With more points, its shadows are
// softer.
func (m *lightMap) add(x, y, radius float32, light rgb, points int) {
	a := m.area
	left, right := max(floor(x-radius), a.X), min(floor(x+radius), a.XMax())
	fx, fy := (x-float32(m.x0))/tileW, (y-float32(m.y0))/tileH
	inWall := m.wallAt(floor(fx), floor(fy))
	for py := max(floor(y-radius/2), a.Y); py <= min(floor(y+radius/2), a.YMax()); py++ {
		dy := (float32(py) + 0.5 - y) * 2
		row := (py - a.Y) * a.Width()
		ty := (float32(py-m.y0) + 0.5) / tileH
		for px := left; px <= right; px++ {
			dx := float32(px) + 0.5 - x
			d := 1 - (dx*dx+dy*dy)/(radius*radius)
			if d <= 0 {
				continue
			}
			tx := (float32(px-m.x0) + 0.5) / tileW
			n := 0
			for _, p := range lightPoints[:points] {
				sx, sy := fx+p[0], fy+p[1]
				if points > 1 && !inWall && m.wallAt(floor(sx), floor(sy)) {
					sx, sy = fx, fy
				}
				if m.reaches(sx, sy, tx, ty) {
					n++
				}
			}
			if n > 0 {
				i := row + px - a.X
				m.px[i] = m.px[i].add(light.scale(d * d * float32(n) / float32(points)))
			}
		}
	}
}

// arenaLight lights an arena, and draws its fire.
type arenaLight struct {
	view *arenaView
	m    lightMap
	tick int // When the light was calculated.
}

// mood is how the whole picture looks.
type mood struct {
	dim   float32 // The brightness, from 0 to 1.
	alarm float32 // How red the light is, from 0 to 1.
	gray  float32 // How gray the picture is, from 0 to 1.
	vivid float32 // How much stronger the colors are.
	edge  rgb     // Light at the edge of the picture.
	dark  float32 // How much of the light of the world is gone, from 0 to 1.
}

// shade changes the colors in the frame.
func (l *arenaLight) shade(c *gp.Canvas, frame gp.Rect, md mood) {
	v := l.view
	if v.tick-l.tick >= lightTicks || !l.m.area.ContainsRect(frame) {
		l.tick = v.tick
		const margin = lightTicks * panStep // It still fits when the camera has moved a bit.
		l.m.reset(gp.NewRect(frame.X-margin, frame.Y-margin, gp.MustDim(frame.Width()+2*margin, frame.Height()+2*margin)))
		l.addLights()
	}
	is8Bit := gp.Uses8BitColors()
	base := v.look.base.mix(rgb{1.0, 0.45, 0.35}, 0.5*md.alarm)
	for y := frame.Y; y <= frame.YMax(); y++ {
		for x := frame.X; x <= frame.XMax(); x++ {
			zpx := c.ZPixel(x, y)
			if zpx.Z >= hudZ {
				continue
			}
			px := zpx.Px
			glow := l.m.at(x, y)
			light := base.add(v.worldLight(x, y)).scale(1 - md.dark).add(glow).limit(maxLight)
			if zpx.Z >= bombZ { // The colors of actors stay clear in bright light.
				light = light.limit(maxActorLight)
			}
			fg, bg := toRGB(px.Fg), bgOf(px)
			if zpx.Z != fxZ && zpx.Z != dustZ { // Particles shine by themselves.
				fg = fg.mul(light)
			}
			if !is8Bit { // With few colors, the light would only make spots on the surfaces.
				bg = bg.mul(light)
				if zpx.Z < bombZ {
					bg = bg.add(glow.limit(maxLight).scale(floorGlow))
				}
			}
			if zpx.Z < fxZ {
				px, fg, bg = v.fire.cover(px, fg, bg, x-v.sprite.x0, y-v.sprite.y0, zpx.Z)
			}
			if md.edge != (rgb{}) {
				side := float32(min(x-frame.X, frame.XMax()-x, 2*(y-frame.Y), 2*(frame.YMax()-y)))
				if part := 1 - side/14; part > 0 {
					bg, fg = bg.add(md.edge.scale(part*part)), fg.add(md.edge.scale(part*part))
				}
			}
			if md.vivid > 0 {
				fg, bg = vivid(fg, md.vivid), vivid(bg, md.vivid)
			}
			if md.gray > 0 {
				fg, bg = vivid(fg, -md.gray), vivid(bg, -md.gray)
			}
			c.DrawPixel(shadedPixel(px, fg.scale(md.dim), bg.scale(md.dim)), x, y, zpx.Z)
		}
	}
}

// vivid moves a color away from gray, or towards it for a negative part.
func vivid(c rgb, part float32) rgb {
	gray := 0.3*c.r + 0.59*c.g + 0.11*c.b
	return rgb{c.r + (c.r-gray)*part, c.g + (c.g-gray)*part, c.b + (c.b-gray)*part}
}

// drawOutlines makes the picture dark, and lets the edges of everything shine in a color.
func drawOutlines(c *gp.Canvas, area gp.Rect, color rgb) {
	const fullEdge = 130 // The difference in brightness from which on an edge is as bright as it gets.
	edges := c.Sobel(area, nil)
	is8Bit := gp.Uses8BitColors()
	for x, y := range area.Points() {
		zpx := c.ZPixel(x, y)
		if zpx.Z >= hudZ {
			continue
		}
		part := min(edges.Get(x-area.X, y-area.Y).Magnitude()/fullEdge, 1)
		fg, bg := toRGB(zpx.Px.Fg).scale(0.25).mix(color, part), bgOf(zpx.Px).scale(0.12)
		if !is8Bit || part > 0.5 { // With few colors, weak edges would only make spots.
			bg = bg.mix(color.scale(0.5), part)
		}
		c.DrawPixel(shadedPixel(zpx.Px, fg, bg), x, y, zpx.Z)
	}
}

// shadedPixel returns px with other colors. The color of a space stays, because nobody sees it.
func shadedPixel(px gp.Pixel, fg, bg rgb) gp.Pixel {
	if px.Char != ' ' {
		px = px.WithFg(fg.color())
	}
	return px.WithBg(bg.color())
}

func bgOf(px gp.Pixel) rgb {
	bg, _ := px.Bg() // Pixels on a canvas always have one.
	return toRGB(bg)
}

// addLights adds the light of everything that shines.
func (l *arenaLight) addLights() {
	v, m := l.view, &l.m
	w, sp, tick := v.world, v.sprite, float32(v.tick/lightTicks)
	m.w, m.h, m.x0, m.y0 = w.w, w.h, sp.x0, sp.y0
	for i := range w.w * w.h {
		t := w.tiles[i]
		m.walls[i] = t == tileSolid || (t == tileBrick || t == tileExitBrick || t == tilePowerBrick) && sp.isLanded(i)
	}
	near := gp.NewRect(m.area.X-24, m.area.Y-12, gp.MustDim(m.area.Width()+48, m.area.Height()+24))
	lamp := func(cell int, radius float32, light rgb, points int) {
		if x, y := v.center(cell); near.Contains(floor(x), floor(y)) {
			m.add(x, y, radius, light, points)
		}
	}
	for i := range w.w * w.h {
		flicker := 0.8 + 0.4*noise(float32(i)*0.37, tick*0.4)
		switch {
		case w.flames[i] > 0:
			lamp(i, 15, fireLight.scale(0.45*flicker*min(float32(w.flames[i])/3, 1)), 1)
		case w.burning[i] > 0:
			lamp(i, 12, fireLight.scale(0.5*flicker), 1)
		case w.isOnFire(i):
			lamp(i, 13, fireLight.scale(0.4*flicker), 1)
		case w.isStruck(i):
			lamp(i, 9, v.strikeLight().scale(0.3*flicker), 1)
		case w.extras.ground[i] == groundPortal && w.tiles[i] == tileFloor:
			lamp(i, 13, portalLight(w, i).scale(0.35*flicker), 1)
		}
		switch w.tiles[i] {
		case tileExit:
			light := lockLight
			if w.numLiving() == 0 {
				light = openLight
			}
			lamp(i, 22, light.scale(0.7+0.2*sin(tick*0.3)), 3)
		case tilePower:
			lamp(i, 12, toRGB(powerColors[w.stageRules().power]).scale(0.4), 1)
		case tileItem:
			lamp(i, 12, toRGB(powerColors[w.extras.items[i]]).scale(0.4), 1)
		case tileSolid:
			v.addSign(m, i, tick)
		}
	}
	if sp.playerShown() {
		x, y := v.actorCenter(w.player.place)
		light := lampLight
		if w.powers.Mystery > 0 {
			light = toRGB(gp.ColorFromHSB(float32(v.tick%60)/60, 0.7, 1)).scale(0.8)
		}
		m.add(x, y, 32, light, 3)
	}
	for i := range w.bombs {
		b := &w.bombs[i]
		if b.state == bombNone {
			continue
		}
		x, y := sp.bombCenter(b)
		flicker := 0.7 + 0.6*hash(i, int(tick)/fuseFlicker(w, b))
		light := fuseLight
		if w.powers.Detonator && !b.slag {
			light = rgb{0.8, 0.15, 0.1}.scale(0.6 + 0.4*sin(tick*0.4))
		}
		m.add(x, y-1, 17, light.scale(flicker), 1)
	}
	for i := range w.enemies {
		if e := &w.enemies[i]; e.isLiving() && (e.typ == typeSpark || e.typ == typeWisp || e.typ == typeFang) {
			x, y := v.actorCenter(e.place)
			m.add(x, y, 13, toRGB(enemyColors[e.typ]).scale(0.3), 1)
		}
	}
	if w.secret.left > 0 {
		lamp(w.secret.cell, 14, rgb{0.8, 0.7, 0.3}, 1)
	}
	if b := &w.extras.boss; b.world > 0 {
		x, y := v.actorCenter(b.place)
		m.add(x, y, 34, v.look.light.scale(0.6+0.2*sin(tick*0.2)), 1)
	}
	for _, f := range v.fx.flashes {
		m.add(f.x, f.y, f.radius, f.light.scale(1-float32(f.age)/float32(f.life)), 5)
	}
}

// fuseFlicker returns for how long the light of a fuse stays the same. It gets shorter before the explosion.
func fuseFlicker(w *world, b *bomb) int {
	if b.fuse < 40 && !w.powers.Detonator {
		return 1
	}
	return 3
}

func portalLight(w *world, cell int) rgb {
	for i, c := range w.extras.portals {
		if c == cell && i/2 == 1 {
			return rgb{1.0, 0.3, 0.8}
		}
	}
	return rgb{0.2, 0.8, 1.0}
}

// addSign adds the light of a sign in the neon city. Some of the pillars have one.
func (v *arenaView) addSign(m *lightMap, cell int, tick float32) {
	x, y := v.world.xy(cell)
	color, ok := v.sign(x, y)
	if !ok {
		return
	}
	light := toRGB(color)
	if n := hash(cell, int(tick)/4); n < 0.06 { // It flickers.
		light = light.scale(0.3)
	}
	cx, cy := v.center(cell)
	m.add(cx, cy, 16, light.scale(0.32), 1)
}

// sign returns the color of the neon sign on a pillar.
func (v *arenaView) sign(x, y int) (gp.Color, bool) {
	n := hash(x+900, y+v.world.stage)
	if v.look.world != 4 || n > 0.45 {
		return gp.Color{}, false
	}
	if n < 0.22 {
		return v.look.accent, true
	}
	return v.look.glow, true
}

// worldLight returns the light that belongs to a world, for a position in the scene. It changes slowly.
func (v *arenaView) worldLight(x, y int) rgb {
	t := float32(v.tick/8) * 0.27
	fx, fy := float32(x), float32(y)
	switch v.look.world {
	case 1: // Sun from the left, and the shadows of the pillars to the right.
		tx, ty := floorDiv(x-v.sprite.x0, tileW), floorDiv(y-v.sprite.y0, tileH)
		sun := 0.12 + 0.12*noise(fx*0.06-t*0.1, fy*0.1)
		if v.light.m.wallAt(tx-1, ty) && x-v.sprite.x0-tx*tileW < 3 {
			sun = -0.12
		}
		return v.look.light.scale(sun)
	case 2: // Glow from below.
		n := noise(fx*0.05, fy*0.12+t*0.25)
		return v.look.light.scale(0.32 * n * n)
	case 3: // An aurora.
		n := noise(fx*0.035+t*0.12, fy*0.08-t*0.05)
		green := noise(fx*0.03-t*0.1, fy*0.1+40)
		return toRGB(v.look.glow).mix(v.look.light, green).scale(0.42 * n * n)
	case 4:
		return v.look.light.scale(0.05 * noise(fx*0.04, fy*0.1+t*0.2))
	case 5: // Pulses from the center.
		w := v.world
		dx, dy := fx-float32(w.w*tileW)/2, 2*(fy-float32(w.h*tileH)/2)
		return v.look.light.scale(0.13 + 0.13*sin(sqrt(dx*dx+dy*dy)*0.09-t*0.8))
	}
	return rgb{}
}

func floorDiv(a, b int) int { return int(math.Floor(float64(a) / float64(b))) }
