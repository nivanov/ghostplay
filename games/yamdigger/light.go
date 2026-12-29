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

import "github.com/nivanov/ghostplay"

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

// rgb is a color or an amount of light. 1 is the full brightness, and light can be more.
type rgb struct{ r, g, b float32 }

func toRGB(c ghostplay.Color) rgb {
	return rgb{float32(c.R) / 255, float32(c.G) / 255, float32(c.B) / 255}
}

func (a rgb) add(b rgb) rgb            { return rgb{a.r + b.r, a.g + b.g, a.b + b.b} }
func (a rgb) mul(b rgb) rgb            { return rgb{a.r * b.r, a.g * b.g, a.b * b.b} }
func (a rgb) scale(f float32) rgb      { return rgb{a.r * f, a.g * f, a.b * f} }
func (a rgb) mix(b rgb, f float32) rgb { return a.scale(1 - f).add(b.scale(f)) }

// color returns the closest color out of 64 steps per channel. The engine only sends characters that
// have changed to the terminal, so without the steps the slightest flicker would send all of them.
func (a rgb) color() ghostplay.Color {
	f := func(v float32) uint8 { return uint8(min(max(int(v*63.75+0.5)*4, 0), 255)) }
	return ghostplay.NewColor(f(a.r), f(a.g), f(a.b))
}

// gradient returns the color at a position from 0 to 1.
func gradient(colors []ghostplay.Color, pos float32) ghostplay.Color {
	f := min(max(pos, 0), 1) * float32(len(colors)-1)
	i := min(int(f), max(len(colors)-2, 0))
	if len(colors) == 1 {
		return colors[0]
	}
	return ghostplay.MixColors(colors[i], colors[i+1], f-float32(i))
}

// The light of the things in the cave.
var (
	ambientLight = rgb{0.60, 0.60, 0.68}
	lampLight    = rgb{0.50, 0.44, 0.32} // Of the player.
	lavaLight    = rgb{1.00, 0.36, 0.06}
	yamLight     = rgb{0.42, 0.34, 0.06}
	guardLight   = rgb{0.34, 0.10, 0.34}
	thiefLight   = rgb{0.20, 0.14, 0.44} // Of a guard with a yam.
	doorLight    = rgb{0.12, 0.80, 0.24}
	shotLight    = rgb{0.90, 0.75, 0.40}
	bloodLight   = rgb{1.10, 0.20, 0.12}
)

const maxLight = 1.35

// lightOfGuard returns the light of a guard, which has the color of the guard.
func lightOfGuard(hasYam bool) rgb {
	if hasYam {
		return thiefLight
	}
	return guardLight
}

// lightTicks is how often lights flicker, in frames.
const lightTicks = 3

// lightMap has the light for each character of an area.
type lightMap struct {
	w, h int
	px   []rgb // Row by row.
}

// reset sets the size, and the same light everywhere.
func (m *lightMap) reset(w, h int, light rgb) {
	m.w, m.h = w, h
	if cap(m.px) < w*h {
		m.px = make([]rgb, w*h)
	}
	m.px = m.px[:w*h]
	for i := range m.px {
		m.px[i] = light
	}
}

func (m *lightMap) at(x, y int) rgb { return m.px[y*m.w+x] }

// add adds a round light. The radius is in columns.
func (m *lightMap) add(x, y, radius float32, light rgb) {
	for py := max(floor(y-radius/2), 0); py < min(floor(y+radius/2)+1, m.h); py++ {
		for px := max(floor(x-radius), 0); px < min(floor(x+radius)+1, m.w); px++ {
			dx, dy := float32(px)+0.5-x, (float32(py)+0.5-y)*2
			if d := 1 - (dx*dx+dy*dy)/(radius*radius); d > 0 {
				i := py*m.w + px
				m.px[i] = m.px[i].add(light.scale(d * d))
			}
		}
	}
}

// addGlow adds the light of a sea of lava that starts in row top.
func (m *lightMap) addGlow(top, tick int, power float32) {
	t := float32(tick / lightTicks * lightTicks)
	for x := range m.w {
		wobble := 1 + 0.15*sin(float32(x)*0.13+t*0.07) + 0.1*sin(float32(x)*0.31-t*0.05)
		for y := range min(m.h, top+1) {
			d := float32(top-y) / 14
			i := y*m.w + x
			m.px[i] = m.px[i].add(lavaLight.scale(power * wobble / (1 + 6*d*d)))
		}
	}
}

// hash returns a number from 0 to 1 that is always the same for a position.
func hash(x, y int) float32 {
	n := uint32(x)*0x9e3779b1 ^ uint32(y)*0x85ebca77
	n = (n ^ n>>15) * 0x2c1b3c6d
	n = (n ^ n>>12) * 0x297a2d39
	return float32((n^n>>15)&0xffff) / 0xffff
}

// noise is like hash, but close positions have similar numbers.
func noise(x, y float32) float32 {
	ix, iy := floor(x), floor(y)
	fx, fy := x-float32(ix), y-float32(iy)
	fx, fy = fx*fx*(3-2*fx), fy*fy*(3-2*fy)
	top := hash(ix, iy)*(1-fx) + hash(ix+1, iy)*fx
	bottom := hash(ix, iy+1)*(1-fx) + hash(ix+1, iy+1)*fx
	return top*(1-fy) + bottom*fy
}

// caveColor returns the color of the wall behind everything. It is so dark that the game stays easy to
// read. Lights in front of it make it brighter, but warm ones don't change its color, see [wallLight].
// glow is how much of the light is added to the wall in the color of the light.
func caveColor(x, y int, tint, ambient, light rgb, glow float32) rgb {
	if ghostplay.Uses8BitColors() { // They have no such dark colors.
		return rgb{}
	}
	n := 0.35 + 0.9*noise(float32(x)*0.16, float32(y)*0.34) + 0.35*hash(x/2, y)
	extra := wallLight(rgb{max(light.r-ambient.r, 0), max(light.g-ambient.g, 0), max(light.b-ambient.b, 0)})
	light = ambient.add(extra)
	light = rgb{min(light.r, maxLight), min(light.g, maxLight), min(light.b, maxLight)}
	return tint.mul(light).add(extra.scale(glow)).scale(n)
}

// wallLight returns the light that the wall of the cave gets from light. The warmer it is, the closer it
// gets to gray. Otherwise the wall around lava would be orange too, and hard to tell from the lava.
func wallLight(light rgb) rgb {
	if light.r <= light.b {
		return light
	}
	gray := (light.r + light.g + light.b) / 3
	return light.mix(rgb{gray, gray, gray}, 1-light.b/light.r)
}

// caveTints are the colors of the caves. None is close to the orange and red of lava.
var caveTints = []ghostplay.Color{
	ghostplay.ColorFromRGB(0x101a34), // Blue.
	ghostplay.ColorFromRGB(0x340c20), // Bordeaux.
	ghostplay.ColorFromRGB(0x0c2814), // Green.
	ghostplay.ColorFromRGB(0x1c1238), // Indigo.
	ghostplay.ColorFromRGB(0x0a282c), // Teal.
}

// caveTint returns the color of the cave in a level. The level is from 1.
func caveTint(level int) rgb { return toRGB(caveTints[(level-1)%len(caveTints)]) }

var lavaColors = []ghostplay.Color{
	ghostplay.ColorFromRGB(0x5a0c00),
	ghostplay.ColorFromRGB(0xb82800),
	ghostplay.ColorFromRGB(0xe85800),
	ghostplay.ColorFromRGB(0xffa010),
}

// lavaLook returns the colors of a character of lava. depth is 0 at the surface and 1 deep down.
func lavaLook(x, y, tick int, depth float32) (fg, bg rgb) {
	fx, fy, t := float32(x), float32(y), float32(tick/lightTicks*lightTicks)
	heat := 0.52 + 0.2*sin(fx*0.21+t*0.05+2*sin(fy*0.6-t*0.03)) + 0.16*sin(fx*0.47-t*0.08+fy) + 0.12*sin(t*0.1+fx*0.09)
	heat -= 0.5 * depth
	bg = toRGB(gradient(lavaColors, heat))
	return bg.mix(rgb{1, 0.95, 0.35}, 0.25+0.6*min(max(heat, 0), 1)), bg
}

// shadedPixel returns px with other colors. The color of a space stays, because nobody sees it.
func shadedPixel(px ghostplay.Pixel, fg, bg rgb) ghostplay.Pixel {
	if px.Char != ' ' {
		px = px.WithFg(fg.color())
	}
	return px.WithBg(bg.color())
}

func bgOf(px ghostplay.Pixel) rgb {
	bg, _ := px.Bg() // Pixels on a canvas always have one.
	return toRGB(bg)
}

// fieldShader lights the field: the lava, the yams, the actors and the door shine on the walls
// around them. It also draws the door.
type fieldShader struct {
	scene *playScene
	light lightMap
	dark  float32 // From 0 to 1 while the game is paused.

	doorFrames int // Frames since the door started to open, or 0.
}

// Render implements [ghostplay.Shader].
func (s *fieldShader) Render(ctx ghostplay.SceneObjectContext, _ ghostplay.Rect, _ bool) {
	sc := s.scene
	if !sc.field.IsVisible() {
		return
	}
	if sc.paused {
		s.dark = min(s.dark+0.15, 1)
	} else {
		s.dark = max(s.dark-0.15, 0)
	}
	if sc.world.doorOpen {
		s.doorFrames++
	} else {
		s.doorFrames = 0
	}
	s.addLights()
	c, w, tick := ctx.Canvas(), sc.world, sc.fx.tick
	tint, dim := caveTint(sc.number), 1-0.65*s.dark
	area := ghostplay.NewRect(sc.fieldX, sc.fieldY, ghostplay.MustDim(fieldW, fieldH))
	for cx, cy := range area.Intersect(c.Rect()).Points() {
		zpx := c.ZPixel(cx, cy)
		if zpx.Z == dialogZ {
			continue
		}
		x, y := cx-area.X, cy-area.Y
		mapX, mapY := x/cellW, y/cellH
		cl := w.cells[mapX][mapY]
		light := s.light.at(x, y)
		cave := func() rgb {
			bg := caveColor(x, y, tint, ambientLight, s.light.at(x, y), 0.10)
			if mapY > 0 && y%cellH == 0 && w.cells[mapX][mapY-1].is(isWall) {
				bg = bg.scale(0.55) // The shadow of the ceiling.
			}
			return bg
		}
		light = rgb{min(light.r, maxLight), min(light.g, maxLight), min(light.b, maxLight)}
		fg, bg := toRGB(zpx.Px.Fg), bgOf(zpx.Px)
		lit := fg.mul(light)
		switch {
		case cl.is(isLava):
			fill := lavaFill(w, x, y, tick)
			if mapY > 0 && w.cells[mapX][mapY-1].is(isLava) {
				lit, bg = lavaLook(x, y, tick, 0.4+0.2*float32(y%cellH))
				break
			}
			depth := max(float32(fill)/8-1, 0) // Of the top of the row, in rows.
			lit, bg = lavaLook(x, y, tick, 0.2*depth)
			bg = bg.add(surfaceGlow(depth))
			switch {
			case fill >= 8:
			case zpx.Z > 0: // Something is in front of the surface, so there is only one color for the row.
				if fill < 4 {
					bg = cave()
				}
			case fill > 0:
				zpx.Px = zpx.Px.WithChar(lowerBlocks[fill-1])
				lit, bg = bg, cave()
			default:
				zpx.Px = zpx.Px.WithChar(' ')
				bg = cave()
			}
		case cl.is(isWall):
			shade := wallShade(w, mapX, mapY, y%cellH)
			lit, bg = lit.scale(min(shade, 1.1)), bg.mul(light).scale(shade)
		default:
			bg = cave()
			if cl == cellYam {
				lit = lit.scale(0.95 + 0.1*sin(float32(tick/lightTicks)*0.4+6*hash(mapX, mapY)))
				if (tick+int(100*hash(mapX, mapY))+x%cellW*3)%100 < 5 { // A glint from left to right.
					lit = rgb{1, 1, 1}
				}
			}
		}
		if zpx.Z == 0 {
			fg = lit
		} // Everything above the cells shines by itself.
		c.DrawPixel(shadedPixel(zpx.Px, fg.scale(dim), bg.scale(dim)), cx, cy, zpx.Z)
	}
	s.drawDoor(c, dim)
}

// The height of lava in the columns at an open side, in eighths of a row, from the side inwards.
var lavaSlope = [cellW]int{6, 12}

// poolHeight returns the height of the lava in a cell without open sides, in eighths of a row. The
// surface is in the upper row.
func poolHeight(x, tick int) int {
	return 8*(cellH-1) + floor(8*(0.55+0.26*lavaWave(x, tick))+0.5) // The last part is from 1 to 8.
}

// lavaFill returns how much lava is in and below a character of a lava cell, in eighths of a row from
// the bottom of the character. From 8 on, the character is full. The surface has waves in the upper row
// of the cell and slopes down to open sides.
func lavaFill(w *world, x, y, tick int) int {
	mapX, mapY, below := x/cellW, y/cellH, 8*(cellH-1-y%cellH)
	if mapY > 0 && w.cells[mapX][mapY-1].is(isLava) {
		return 8*cellH - below
	}
	height := poolHeight(x, tick)
	isOpen := func(x int) bool {
		return x >= 0 && x < mapW && !w.cells[x][mapY].is(isLava|holdsActor)
	}
	if isOpen(mapX - 1) {
		height = min(height, lavaSlope[x%cellW])
	}
	if isOpen(mapX + 1) {
		height = min(height, lavaSlope[cellW-1-x%cellW])
	}
	return max(height-below, 0)
}

// wallShade returns the brightness of a row of a wall. The upper edge gets more light, and no two
// stones look the same.
func wallShade(w *world, x, y, row int) float32 {
	shade := 0.86 + 0.28*hash(x, y)
	switch {
	case row == 0 && y > 0 && !w.cells[x][y-1].is(isWall):
		shade *= 1.3
	case row == cellH-1 && y+1 < mapH && !w.cells[x][y+1].is(isWall):
		shade *= 0.7
	}
	return shade
}

// addLights calculates the light in the field.
func (s *fieldShader) addLights() {
	sc := s.scene
	w, m, tick := sc.world, &s.light, sc.fx.tick/lightTicks
	m.reset(fieldW, fieldH, ambientLight)
	center := func(x, y int) (float32, float32) { return float32(x*cellW) + 1, float32(y*cellH) + 1 }
	for x := range mapW {
		for y := range mapH {
			switch cl := w.cells[x][y]; {
			case cl.is(isLava) && y > 0 && !w.cells[x][y-1].is(isLava):
				cx, cy := center(x, y)
				m.add(cx, cy, 13, lavaLight.scale(0.17*(0.75+0.5*noise(float32(x)*0.4, float32(tick)*0.25))))
			case cl == cellYam:
				cx, cy := center(x, y)
				m.add(cx, cy+0.5, 6, yamLight)
			}
		}
	}
	s.addDoorLight(tick)
	for i := range w.guards {
		if g := &w.guards[i]; g.reborn == 0 {
			m.add(float32(g.px)+2, float32(g.py)+1, 9, lightOfGuard(g.hasYam))
		}
	}
	if p := &w.player; !sc.field.hidePlayer {
		m.add(float32(p.px)+2, float32(p.py)+1, 24, lampLight)
	}
	if b := w.bullet; b.dir != dirNone {
		cx, cy := center(b.x, b.y)
		m.add(cx, cy, 9, shotLight.scale(0.6))
	}
	sc.fx.addFlashes(m)
}

// waveShader draws the waves of the effects and shakes the picture.
type waveShader struct {
	fx  *effects
	buf []ghostplay.PosPixel
}

const waveWidth = 4 // In columns, to both sides.

// Render implements [ghostplay.Shader].
func (s *waveShader) Render(ctx ghostplay.SceneObjectContext, _ ghostplay.Rect, _ bool) {
	fx := s.fx
	if fx.shake == 0 && len(fx.waves) == 0 {
		return
	}
	c, area := ctx.Canvas(), fx.area.Intersect(ctx.Canvas().Rect())
	s.buf = s.buf[:0] // All pixels are read before the first one is changed.
	for cx, cy := range area.Points() {
		var dx, dy float32
		var light rgb
		if fx.shake > 0 {
			dx = float32(floor(3*hash(cy, fx.tick/2))-1) * min(1, float32(fx.shake)/4)
		}
		for _, w := range fx.waves {
			part := float32(w.age+1) / float32(w.life)
			r := w.radius * (1 - (1-part)*(1-part)) // It slows down.
			x, y := float32(cx-fx.area.X)+0.5-w.x, (float32(cy-fx.area.Y)+0.5-w.y)*2
			d := sqrt(x*x + y*y)
			edge := 1 - max(d-r, r-d)/waveWidth
			if edge <= 0 || d == 0 {
				continue
			}
			edge *= 1 - part
			light = light.add(w.light.scale(edge))
			dx += w.push * edge * x / d
			dy += w.push * edge * y / d / 2
		}
		sx, sy := cx-floor(dx+0.5), cy-floor(dy+0.5)
		if sx == cx && sy == cy && light == (rgb{}) {
			continue
		}
		px := c.ZPixel(cx, cy).Px
		if area.Contains(sx, sy) {
			px = c.ZPixel(sx, sy).Px
		}
		if light != (rgb{}) {
			px = shadedPixel(px, toRGB(px.Fg).add(light.scale(0.5)), bgOf(px).add(light.scale(0.5)))
		}
		s.buf = append(s.buf, ghostplay.PosPixel{Px: px, X: cx, Y: cy})
	}
	for _, p := range s.buf {
		if z := c.ZPixel(p.X, p.Y).Z; z < bubbleZ {
			c.DrawPixel(p.Px, p.X, p.Y, z)
		}
	}
}

// irisShader shows a level through a round hole with a glowing edge. The hole opens at the start of the
// level and closes at its end.
type irisShader struct {
	fx            *effects
	x, y          float32 // The center in the area.
	frame, frames int
	isActive      bool
	isClosing     bool // When it is closed, it stays closed until open is called.
}

func (s *irisShader) open(x, y float32, frames int)  { s.start(x, y, frames, false) }
func (s *irisShader) close(x, y float32, frames int) { s.start(x, y, frames, true) }

func (s *irisShader) start(x, y float32, frames int, isClosing bool) {
	s.x, s.y, s.frame, s.frames, s.isActive, s.isClosing = x, y, 0, frames, true, isClosing
}

func (s *irisShader) stop() { s.isActive = false }

// Render implements [ghostplay.Shader].
func (s *irisShader) Render(ctx ghostplay.SceneObjectContext, _ ghostplay.Rect, _ bool) {
	if !s.isActive {
		return
	}
	s.frame = min(s.frame+1, s.frames)
	part := float32(s.frame) / float32(s.frames)
	if s.isClosing {
		part = 1 - part
	}
	area := s.fx.area
	farX := max(s.x, float32(area.Width())-s.x)
	farY := 2 * max(s.y, float32(area.Height())-s.y)
	radius := part * (sqrt(farX*farX+farY*farY) + waveWidth)
	c := ctx.Canvas()
	for cx, cy := range area.Intersect(c.Rect()).Points() {
		dx, dy := float32(cx-area.X)+0.5-s.x, (float32(cy-area.Y)+0.5-s.y)*2
		zpx := c.ZPixel(cx, cy)
		switch d := radius - sqrt(dx*dx+dy*dy); {
		case zpx.Z == dialogZ:
		case d <= 0:
			c.DrawPixel(bgPx, cx, cy, zpx.Z)
		case d < waveWidth:
			glow := lavaLight.scale(1 - d/waveWidth)
			c.DrawPixel(shadedPixel(zpx.Px, toRGB(zpx.Px.Fg).add(glow), bgOf(zpx.Px).add(glow.scale(0.8))), cx, cy, zpx.Z)
		}
	}
	if s.frame == s.frames && !s.isClosing {
		s.isActive = false
	}
}
