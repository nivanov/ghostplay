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

type rgb struct{ r, g, b float32 }

func toRGB(c gp.Color) rgb {
	return rgb{float32(c.R) / 255, float32(c.G) / 255, float32(c.B) / 255}
}

func (a rgb) add(b rgb) rgb            { return rgb{a.r + b.r, a.g + b.g, a.b + b.b} }
func (a rgb) mul(b rgb) rgb            { return rgb{a.r * b.r, a.g * b.g, a.b * b.b} }
func (a rgb) scale(f float32) rgb      { return rgb{a.r * f, a.g * f, a.b * f} }
func (a rgb) mix(b rgb, f float32) rgb { return a.scale(1 - f).add(b.scale(f)) }

// color returns the closest color out of 64 steps per channel. The engine only sends characters that
// have changed to the terminal, so without the steps the slightest flicker would send all of them.
func (a rgb) color() gp.Color {
	f := func(v float32) uint8 { return uint8(min(max(int(v*63.75+0.5)*4, 0), 255)) }
	return gp.NewColor(f(a.r), f(a.g), f(a.b))
}

// gradient returns the color at a position from 0 to 1.
func gradient(colors []gp.Color, pos float32) gp.Color {
	if len(colors) == 1 {
		return colors[0]
	}
	f := min(max(pos, 0), 1) * float32(len(colors)-1)
	i := min(int(f), len(colors)-2)
	return gp.MixColors(colors[i], colors[i+1], f-float32(i))
}

// The light of the things in the cave. Without any light a cell still has more than 80% of its color.
var (
	ambientLight = rgb{0.82, 0.82, 0.87}
	lampLight    = rgb{0.52, 0.42, 0.24} // Of the player.
	fireLight    = rgb{1.00, 0.50, 0.12}
	exitLight    = rgb{0.12, 0.90, 0.28}
	bloodLight   = rgb{1.10, 0.22, 0.14}
	flashLight   = rgb{0.90, 0.85, 0.70}
)

const maxLight = 1.45

// fullEdge is the difference in brightness, out of 255, from which on an outline is as bright as it gets.
const fullEdge = 90

var outlineColor = rgb{0.35, 0.94, 1.00} // Of everything in the cave during a pause.

// lightMap has the light for each character of an area of the scene.
type lightMap struct {
	area gp.Rect
	px   []rgb // Row by row.
}

// reset sets the area, and the same light everywhere.
func (m *lightMap) reset(area gp.Rect, light rgb) {
	m.area = area
	if n := area.Area(); cap(m.px) < n {
		m.px = make([]rgb, n)
	} else {
		m.px = m.px[:n]
	}
	for i := range m.px {
		m.px[i] = light
	}
}

func (m *lightMap) at(x, y int) rgb { return m.px[(y-m.area.Y)*m.area.Width()+x-m.area.X] }

// add adds a round light. The radius is in columns.
func (m *lightMap) add(x, y, radius float32, light rgb) {
	a := m.area
	for py := max(floor(y-radius/2), a.Y); py <= min(floor(y+radius/2), a.YMax()); py++ {
		for px := max(floor(x-radius), a.X); px <= min(floor(x+radius), a.XMax()); px++ {
			dx, dy := float32(px)+0.5-x, (float32(py)+0.5-y)*2
			if d := 1 - (dx*dx+dy*dy)/(radius*radius); d > 0 {
				i := (py-a.Y)*a.Width() + px - a.X
				m.px[i] = m.px[i].add(light.scale(d * d))
			}
		}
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

// caveShader lights the cave of a play scene. It is dark while the game is paused, with outlines that shine.
type caveShader struct {
	scene   *playScene
	dark    float32 // From 0 to 1.
	outline float32 // From 0 to 1.
}

// Render implements [gp.Shader].
func (s *caveShader) Render(ctx gp.SceneObjectContext, _ gp.Rect, _ bool) {
	sc := s.scene
	if sc.paused || sc.isWaiting {
		s.dark = min(s.dark+0.15, 1)
	} else {
		s.dark = max(s.dark-0.15, 0)
	}
	if sc.paused {
		s.outline = min(s.outline+0.15, 1)
	} else {
		s.outline = max(s.outline-0.15, 0)
	}
	alarm := float32(0)
	if sc.isUrgent() {
		alarm = 0.55 * (0.5 + 0.5*cos(float32(sc.sprite.tick/2)*math.Pi/4)) // In the same rhythm as the time.
	}
	sc.light.shade(ctx.Canvas(), caveRect(ctx.CameraFrame()), 1-0.6*s.dark, alarm, s.outline)
}

// caveLight lights a cave: the lamp of the player, the diamonds, the flies and everything else that shines
// make what is around them brighter.
type caveLight struct {
	view *caveView
	m    lightMap
	tick int // When the light was calculated.
}

// shade changes the colors in the frame. dim is the brightness of everything, and alarm is how red the edge
// is, and outline is how bright the outlines of everything are, all from 0 to 1.
func (l *caveLight) shade(c *gp.Canvas, frame gp.Rect, dim, alarm, outline float32) {
	tick := l.view.sprite.tick
	if tick-l.tick >= lightTicks || !l.m.area.ContainsRect(frame) {
		l.tick = tick
		// It is larger than the frame, so that it still fits when the camera has moved a bit.
		const margin = lightTicks * panStep
		l.m.reset(gp.NewRect(frame.X-margin, frame.Y-margin, gp.MustDim(frame.Width()+2*margin, frame.Height()+2*margin)), ambientLight)
		l.addLights()
	}
	var edges *gp.Array2D[gp.Gradient]
	if outline > 0 {
		edges = c.Sobel(frame, nil) // Before the light, so that they are the same everywhere in the cave.
	}
	is8Bit := gp.Uses8BitColors()
	for x, y := range frame.Points() {
		zpx := c.ZPixel(x, y)
		if zpx.Z >= hudZ {
			continue
		}
		light := l.m.at(x, y)
		light = rgb{min(light.r, maxLight), min(light.g, maxLight), min(light.b, maxLight)}
		fg, bg := toRGB(zpx.Px.Fg), bgOf(zpx.Px)
		isEdge := is8Bit && zpx.Px.Char >= '▀' && zpx.Px.Char <= '▐' // Of dirt, which has to fit to its surface.
		if zpx.Z != fxZ && zpx.Z != dustZ && !isEdge {               // Particles shine by themselves.
			fg = fg.mul(light)
		}
		if !is8Bit { // With few colors, the light would only make spots on the surfaces.
			// Even black air is a bit brighter in the light.
			bg = bg.mul(light).add(rgb{light.r - ambientLight.r, light.g - ambientLight.g, light.b - ambientLight.b}.scale(0.07))
		}
		if alarm > 0 {
			side := min(x-frame.X, frame.XMax()-x, 2*(y-frame.Y), 2*(frame.YMax()-y))
			if red := alarm * (1 - float32(side)/14); red > 0 {
				fg, bg = fg.mix(rgb{1, 0.2, 0.1}, red), bg.mix(rgb{0.8, 0.05, 0.02}, red)
			}
		}
		fg, bg = fg.scale(dim), bg.scale(dim)
		if edges != nil && !isNextToDialog(c, x, y) {
			part := outline * min(edges.Get(x-frame.X, y-frame.Y).Magnitude()/fullEdge, 1)
			fg = fg.mix(outlineColor, part)
			if !is8Bit {
				bg = bg.mix(outlineColor.scale(0.45), part)
			}
		}
		c.DrawPixel(shadedPixel(zpx.Px, fg, bg), x, y, zpx.Z)
	}
}

// isNextToDialog reports whether a dialog or the status line is next to a pixel. Its border isn't an outline
// of something in the cave.
func isNextToDialog(c *gp.Canvas, x, y int) bool {
	for nx, ny := range gp.NewRect(x-1, y-1, gp.MustDim(3, 3)).Intersect(c.Rect()).Points() {
		if c.ZPixel(nx, ny).Z >= hudZ {
			return true
		}
	}
	return false
}

// addLights adds the light of everything near the frame.
func (l *caveLight) addLights() {
	v, m := l.view, &l.m
	w, k, sp, tick := v.world, v.skin, v.sprite, float32(v.sprite.tick/lightTicks)
	gem, fly := toRGB(k.c3).scale(0.26), toRGB(k.c3).add(rgb{0.3, 0.3, 0.3}).scale(0.32)
	slimeLight, amoebaLight := toRGB(k.slime).scale(0.1), toRGB(k.amoeba.Lighter(0.2)).scale(0.16)
	near := gp.NewRect(m.area.X-10, m.area.Y-5, gp.MustDim(m.area.Width()+20, m.area.Height()+10))
	for i, e := range w.cells {
		x, y := sp.cellPos(i)
		if e == elSpace || e == elDirt || !near.Contains(x, y) || sp.isCovered(i) {
			continue
		}
		dx, dy := sp.offset(w.moved[i])
		cx, cy := float32(x+dx)+cellW/2, float32(y+dy)+cellH/2
		flicker := 0.75 + 0.5*noise(float32(i)*0.37, tick*0.25)
		switch {
		case e.isDiamond():
			m.add(cx, cy, 9, gem)
		case e.isFirefly() || e.isButterfly():
			m.add(cx, cy, 13, fly.scale(flicker))
		case e == elAmoeba:
			m.add(cx, cy, 8, amoebaLight.scale(0.7+0.6*sin(tick*0.2+float32(i%mapW)*0.4)))
		case e == elSlime:
			m.add(cx, cy, 7, slimeLight)
		case e == elMagicWall && w.magic == magicActive:
			m.add(cx, cy, 12, toRGB(k.c3).scale(0.3*flicker))
		case e == elExitOpen:
			m.add(cx, cy, 24, exitLight.scale(0.7+0.3*sin(tick*0.5)))
		case e.isBirth():
			m.add(cx, cy, 26, lampLight.scale(1.4*flicker))
		case e.isExplosion():
			m.add(cx, cy, 12, fireLight.scale(0.3*float32(elExplosion5+1-e)/4))
		case e.isDiamondBirth():
			m.add(cx, cy, 10, gem.scale(1.5))
		case e == elPlayer:
			m.add(cx, cy, 30, lampLight)
		}
	}
	v.fx.addFlashes(m)
}

// waveShader draws the waves of the effects and shakes the picture.
type waveShader struct {
	fx  *effects
	buf []gp.PosPixel
}

const waveWidth = 4 // In columns, to both sides.

// Render implements [gp.Shader].
func (s *waveShader) Render(ctx gp.SceneObjectContext, _ gp.Rect, _ bool) {
	fx := s.fx
	if fx.shake == 0 && len(fx.waves) == 0 {
		return
	}
	c, area := ctx.Canvas(), ctx.CameraFrame()
	s.buf = s.buf[:0] // All pixels are read before the first one is changed.
	for cx, cy := range area.Points() {
		zpx := c.ZPixel(cx, cy)
		if zpx.Z >= hudZ {
			continue
		}
		var dx, dy float32
		var light rgb
		if fx.shake > 0 {
			dx = float32(floor(3*hash(cy-area.Y, fx.tick/2))-1) * min(1, float32(fx.shake)/4)
		}
		for _, w := range fx.waves {
			part := float32(w.age+1) / float32(w.life)
			r := w.radius * (1 - (1-part)*(1-part)) // It slows down.
			x, y := float32(cx)+0.5-w.x, (float32(cy)+0.5-w.y)*2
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
		px := zpx.Px
		if area.Contains(sx, sy) && c.ZPixel(sx, sy).Z < hudZ {
			px = c.ZPixel(sx, sy).Px
		}
		if light != (rgb{}) {
			px = shadedPixel(px, toRGB(px.Fg).add(light.scale(0.5)), bgOf(px).add(light.scale(0.5)))
		}
		s.buf = append(s.buf, gp.PosPixel{Px: px, X: cx, Y: cy})
	}
	for _, p := range s.buf {
		c.DrawPixel(p.Px, p.X, p.Y, c.ZPixel(p.X, p.Y).Z)
	}
}

// lightTicks is how often lights and most animations change, in frames.
const lightTicks = 3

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

func random(a, b float32) float32 { return gp.RandFloat(a, b) }

// chance returns true with the given probability.
func chance(p float32) bool { return random(0, 1) < p }

func sin(x float32) float32  { return float32(math.Sin(float64(x))) }
func cos(x float32) float32  { return float32(math.Cos(float64(x))) }
func sqrt(x float32) float32 { return float32(math.Sqrt(float64(x))) }
func floor(x float32) int    { return int(math.Floor(float64(x))) }

// irisShader closes the cave in a circle with a glowing edge. When it is closed, it stays closed.
type irisShader struct {
	x, y          float32 // The center in the scene.
	frame, frames int
	isActive      bool
}

const irisEdge = 4 // In columns.

func (s *irisShader) close(x, y float32, frames int) { *s = irisShader{x, y, 0, frames, true} }

// Render implements [gp.Shader].
func (s *irisShader) Render(ctx gp.SceneObjectContext, _ gp.Rect, _ bool) {
	if !s.isActive {
		return
	}
	s.frame = min(s.frame+1, s.frames)
	area := caveRect(ctx.CameraFrame())
	farX := max(s.x-float32(area.X), float32(area.X+area.Width())-s.x)
	farY := 2 * max(s.y-float32(area.Y), float32(area.Y+area.Height())-s.y)
	radius := (1 - float32(s.frame)/float32(s.frames)) * (sqrt(farX*farX+farY*farY) + irisEdge)
	c := ctx.Canvas()
	for x, y := range area.Points() {
		zpx := c.ZPixel(x, y)
		if zpx.Z >= hudZ {
			continue
		}
		dx, dy := float32(x)+0.5-s.x, (float32(y)+0.5-s.y)*2
		switch d := radius - sqrt(dx*dx+dy*dy); {
		case d <= 0:
			c.DrawPixel(bgPx, x, y, zpx.Z)
		case d < irisEdge:
			f := 0.8 * (1 - d/irisEdge)
			bg, _ := zpx.Px.Bg()
			c.DrawPixel(zpx.Px.WithFg(gp.MixColors(zpx.Px.Fg, fireColors[2], f)).WithBg(gp.MixColors(bg, fireColors[3], f)), x, y, zpx.Z)
		}
	}
}
