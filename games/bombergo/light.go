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

// lightTicks is how often lights and fire change, in frames.
const lightTicks = 2

const (
	maxLight      = 1.7
	maxActorLight = 1.12
	floorGlow     = 0.17 // How much a light adds to a dark floor.
)

var (
	lampLight  = shaders.RGB{R: 0.60, G: 0.48, B: 0.26} // Of the player.
	fuseLight  = shaders.RGB{R: 0.75, G: 0.46, B: 0.14}
	fireLight  = shaders.RGB{R: 0.95, G: 0.46, B: 0.12}
	flashLight = shaders.RGB{R: 1.60, G: 1.20, B: 0.70}
	openLight  = shaders.RGB{R: 0.10, G: 0.95, B: 0.45}
	lockLight  = shaders.RGB{R: 0.80, G: 0.12, B: 0.10}
	coldLight  = shaders.RGB{R: 0.30, G: 0.70, B: 1.00}
	alarmLight = shaders.RGB{R: 1.20, G: 0.16, B: 0.10}
)

// lightMap has the light for each character of an area of the scene. Lights don't go through walls.
type lightMap struct {
	shaders.LightMap
	walls  [maxCells]bool
	w, h   int // The size of the arena in tiles.
	x0, y0 int // Where the arena is in the scene.
}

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

// addLamp adds a light at a position in the scene. The radius is in columns. With more points, its shadows are
// softer.
func (m *lightMap) addLamp(x, y, radius float32, light shaders.RGB, points int) {
	a := m.Area()
	left, right := max(floor(x-radius), a.X), min(floor(x+radius), a.XMax())
	fx, fy := (x-float32(m.x0))/tileW, (y-float32(m.y0))/tileH
	inWall := m.wallAt(floor(fx), floor(fy))
	for py := max(floor(y-radius/2), a.Y); py <= min(floor(y+radius/2), a.YMax()); py++ {
		dy := (float32(py) + 0.5 - y) * 2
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
				m.AddAt(px, py, light.Scale(d*d*float32(n)/float32(points)))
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
	dim   float32     // The brightness, from 0 to 1.
	alarm float32     // How red the light is, from 0 to 1.
	gray  float32     // How gray the picture is, from 0 to 1.
	vivid float32     // How much stronger the colors are.
	edge  shaders.RGB // Light at the edge of the picture.
	dark  float32     // How much of the light of the world is gone, from 0 to 1.
}

// shade changes the colors in the frame.
func (l *arenaLight) shade(c *gp.Canvas, frame gp.Rect, md mood) {
	v := l.view
	if v.tick-l.tick >= lightTicks || !l.m.Area().ContainsRect(frame) {
		l.tick = v.tick
		const margin = lightTicks * panStep // It still fits when the camera has moved a bit.
		l.m.Reset(gp.NewRect(frame.X-margin, frame.Y-margin, gp.MustDim(frame.Width()+2*margin, frame.Height()+2*margin)), shaders.RGB{})
		l.addLights()
	}
	is8Bit := gp.Uses8BitColors()
	base := v.look.base.Mix(shaders.RGB{R: 1.0, G: 0.45, B: 0.35}, 0.5*md.alarm)
	for y := frame.Y; y <= frame.YMax(); y++ {
		for x := frame.X; x <= frame.XMax(); x++ {
			zpx := c.ZPixel(x, y)
			if zpx.Z >= hudZ {
				continue
			}
			px := zpx.Px
			glow := l.m.At(x, y)
			light := base.Add(v.worldLight(x, y)).Scale(1 - md.dark).Add(glow).Limit(maxLight)
			if zpx.Z >= bombZ { // The colors of actors stay clear in bright light.
				light = light.Limit(maxActorLight)
			}
			fg, bg := shaders.ToRGB(px.Fg), shaders.BgOf(px)
			if zpx.Z != fxZ && zpx.Z != dustZ { // Particles shine by themselves.
				fg = fg.Mul(light)
			}
			if !is8Bit { // With few colors, the light would only make spots on the surfaces.
				bg = bg.Mul(light)
				if zpx.Z < bombZ {
					bg = bg.Add(glow.Limit(maxLight).Scale(floorGlow))
				}
			}
			if zpx.Z < fxZ {
				px, fg, bg = v.fire.cover(px, fg, bg, x-v.sprite.x0, y-v.sprite.y0, zpx.Z)
			}
			if md.edge != (shaders.RGB{}) {
				side := float32(min(x-frame.X, frame.XMax()-x, 2*(y-frame.Y), 2*(frame.YMax()-y)))
				if part := 1 - side/14; part > 0 {
					bg, fg = bg.Add(md.edge.Scale(part*part)), fg.Add(md.edge.Scale(part*part))
				}
			}
			if md.vivid > 0 {
				fg, bg = vivid(fg, md.vivid), vivid(bg, md.vivid)
			}
			if md.gray > 0 {
				fg, bg = vivid(fg, -md.gray), vivid(bg, -md.gray)
			}
			c.DrawPixel(shaders.Shade(px, fg.Scale(md.dim), bg.Scale(md.dim)), x, y, zpx.Z)
		}
	}
}

// vivid moves a color away from gray, or towards it for a negative part.
func vivid(c shaders.RGB, part float32) shaders.RGB {
	gray := 0.3*c.R + 0.59*c.G + 0.11*c.B
	return shaders.RGB{R: c.R + (c.R-gray)*part, G: c.G + (c.G-gray)*part, B: c.B + (c.B-gray)*part}
}

// drawOutlines makes the picture dark, and lets the edges of everything shine in a color.
func drawOutlines(c *gp.Canvas, area gp.Rect, color shaders.RGB) {
	const fullEdge = 130 // The difference in brightness from which on an edge is as bright as it gets.
	edges := c.Sobel(area, nil)
	is8Bit := gp.Uses8BitColors()
	for x, y := range area.Points() {
		zpx := c.ZPixel(x, y)
		if zpx.Z >= hudZ {
			continue
		}
		part := min(edges.Get(x-area.X, y-area.Y).Magnitude()/fullEdge, 1)
		fg, bg := shaders.ToRGB(zpx.Px.Fg).Scale(0.25).Mix(color, part), shaders.BgOf(zpx.Px).Scale(0.12)
		if !is8Bit || part > 0.5 { // With few colors, weak edges would only make spots.
			bg = bg.Mix(color.Scale(0.5), part)
		}
		c.DrawPixel(shaders.Shade(zpx.Px, fg, bg), x, y, zpx.Z)
	}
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
	area := m.Area()
	near := gp.NewRect(area.X-24, area.Y-12, gp.MustDim(area.Width()+48, area.Height()+24))
	lamp := func(cell int, radius float32, light shaders.RGB, points int) {
		if x, y := v.center(cell); near.Contains(floor(x), floor(y)) {
			m.addLamp(x, y, radius, light, points)
		}
	}
	for i := range w.w * w.h {
		flicker := 0.8 + 0.4*shaders.Noise(float32(i)*0.37, tick*0.4)
		switch {
		case w.flames[i] > 0:
			lamp(i, 15, fireLight.Scale(0.45*flicker*min(float32(w.flames[i])/3, 1)), 1)
		case w.burning[i] > 0:
			lamp(i, 12, fireLight.Scale(0.5*flicker), 1)
		case w.isOnFire(i):
			lamp(i, 13, fireLight.Scale(0.4*flicker), 1)
		case w.isStruck(i):
			lamp(i, 9, v.strikeLight().Scale(0.3*flicker), 1)
		case w.extras.ground[i] == groundPortal && w.tiles[i] == tileFloor:
			lamp(i, 13, portalLight(w, i).Scale(0.35*flicker), 1)
		}
		switch w.tiles[i] {
		case tileExit:
			light := lockLight
			if w.numLiving() == 0 {
				light = openLight
			}
			lamp(i, 22, light.Scale(0.7+0.2*sin(tick*0.3)), 3)
		case tilePower:
			lamp(i, 12, shaders.ToRGB(powerColors[w.stageRules().power]).Scale(0.4), 1)
		case tileItem:
			lamp(i, 12, shaders.ToRGB(powerColors[w.extras.items[i]]).Scale(0.4), 1)
		case tileSolid:
			v.addSign(m, i, tick)
		}
	}
	if sp.playerShown() {
		x, y := v.actorCenter(w.player.place)
		light := lampLight
		if w.powers.Mystery > 0 {
			light = shaders.ToRGB(gp.ColorFromHSB(float32(v.tick%60)/60, 0.7, 1)).Scale(0.8)
		}
		m.addLamp(x, y, 32, light, 3)
	}
	for i := range w.bombs {
		b := &w.bombs[i]
		if b.state == bombNone {
			continue
		}
		x, y := sp.bombCenter(b)
		flicker := 0.7 + 0.6*shaders.Hash(i, int(tick)/fuseFlicker(w, b))
		light := fuseLight
		if w.powers.Detonator && !b.slag {
			light = shaders.RGB{R: 0.8, G: 0.15, B: 0.1}.Scale(0.6 + 0.4*sin(tick*0.4))
		}
		m.addLamp(x, y-1, 17, light.Scale(flicker), 1)
	}
	for i := range w.enemies {
		if e := &w.enemies[i]; e.isLiving() && (e.typ == typeSpark || e.typ == typeWisp || e.typ == typeFang) {
			x, y := v.actorCenter(e.place)
			m.addLamp(x, y, 13, shaders.ToRGB(enemyColors[e.typ]).Scale(0.3), 1)
		}
	}
	if w.secret.left > 0 {
		lamp(w.secret.cell, 14, shaders.RGB{R: 0.8, G: 0.7, B: 0.3}, 1)
	}
	if b := &w.extras.boss; b.world > 0 {
		x, y := v.actorCenter(b.place)
		m.addLamp(x, y, 34, v.look.light.Scale(0.6+0.2*sin(tick*0.2)), 1)
	}
	for f := range v.fx.Flashes() {
		m.addLamp(f.X, f.Y, f.Radius, f.Light, 5)
	}
}

// fuseFlicker returns for how long the light of a fuse stays the same. It gets shorter before the explosion.
func fuseFlicker(w *world, b *bomb) int {
	if b.fuse < 40 && !w.powers.Detonator {
		return 1
	}
	return 3
}

func portalLight(w *world, cell int) shaders.RGB {
	for i, c := range w.extras.portals {
		if c == cell && i/2 == 1 {
			return shaders.RGB{R: 1.0, G: 0.3, B: 0.8}
		}
	}
	return shaders.RGB{R: 0.2, G: 0.8, B: 1.0}
}

// addSign adds the light of a sign in the neon city. Some of the pillars have one.
func (v *arenaView) addSign(m *lightMap, cell int, tick float32) {
	x, y := v.world.xy(cell)
	color, ok := v.sign(x, y)
	if !ok {
		return
	}
	light := shaders.ToRGB(color)
	if n := shaders.Hash(cell, int(tick)/4); n < 0.06 { // It flickers.
		light = light.Scale(0.3)
	}
	cx, cy := v.center(cell)
	m.addLamp(cx, cy, 16, light.Scale(0.32), 1)
}

// sign returns the color of the neon sign on a pillar.
func (v *arenaView) sign(x, y int) (gp.Color, bool) {
	n := shaders.Hash(x+900, y+v.world.stage)
	if v.look.world != 4 || n > 0.45 {
		return gp.Color{}, false
	}
	if n < 0.22 {
		return v.look.accent, true
	}
	return v.look.glow, true
}

// worldLight returns the light that belongs to a world, for a position in the scene. It changes slowly.
func (v *arenaView) worldLight(x, y int) shaders.RGB {
	t := float32(v.tick/8) * 0.27
	fx, fy := float32(x), float32(y)
	switch v.look.world {
	case 1: // Sun from the left, and the shadows of the pillars to the right.
		tx, ty := floorDiv(x-v.sprite.x0, tileW), floorDiv(y-v.sprite.y0, tileH)
		sun := 0.12 + 0.12*shaders.Noise(fx*0.06-t*0.1, fy*0.1)
		if v.light.m.wallAt(tx-1, ty) && x-v.sprite.x0-tx*tileW < 3 {
			sun = -0.12
		}
		return v.look.light.Scale(sun)
	case 2: // Glow from below.
		n := shaders.Noise(fx*0.05, fy*0.12+t*0.25)
		return v.look.light.Scale(0.32 * n * n)
	case 3: // An aurora.
		n := shaders.Noise(fx*0.035+t*0.12, fy*0.08-t*0.05)
		green := shaders.Noise(fx*0.03-t*0.1, fy*0.1+40)
		return shaders.ToRGB(v.look.glow).Mix(v.look.light, green).Scale(0.42 * n * n)
	case 4:
		return v.look.light.Scale(0.05 * shaders.Noise(fx*0.04, fy*0.1+t*0.2))
	case 5: // Pulses from the center.
		w := v.world
		dx, dy := fx-float32(w.w*tileW)/2, 2*(fy-float32(w.h*tileH)/2)
		return v.look.light.Scale(0.13 + 0.13*sin(sqrt(dx*dx+dy*dy)*0.09-t*0.8))
	}
	return shaders.RGB{}
}

func floorDiv(a, b int) int { return int(math.Floor(float64(a) / float64(b))) }
