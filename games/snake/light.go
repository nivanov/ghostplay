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

// rgb is a color or a light. Its parts can be larger than 1.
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

func hex(rgb int) gp.Color { return gp.ColorFromRGB(rgb) }

// mix returns a color between a and b. Parts outside of 0 to 1 are allowed.
func mix(a, b gp.Color, part float32) gp.Color {
	return toRGB(a).mix(toRGB(b), min(max(part, 0), 1)).color()
}

// gradient returns the color at a position from 0 to 1.
func gradient(colors []gp.Color, pos float32) gp.Color {
	if len(colors) == 1 {
		return colors[0]
	}
	f := min(max(pos, 0), 1) * float32(len(colors)-1)
	i := min(int(f), len(colors)-2)
	return mix(colors[i], colors[i+1], f-float32(i))
}

const maxLight = 1.9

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

// lightShader multiplies the colors of the scene with the light of its lamps and of the effects. The
// particles shine by themselves, and the status line and dialogs are left out.
type lightShader struct {
	fx      *effects
	ambient rgb
	lamps   func(m *lightMap) // Adds the lights of the scene. Can be nil.
	m       lightMap
	tick    int // When the light was calculated.
}

// Render implements [gp.Shader].
func (s *lightShader) Render(ctx gp.SceneObjectContext, _ gp.Rect, _ bool) {
	if s.lamps == nil && len(s.fx.flashes) == 0 && s.ambient == (rgb{1, 1, 1}) {
		return
	}
	c, area := ctx.Canvas(), ctx.CameraFrame()
	if s.fx.tick-s.tick >= lightTicks || s.m.area != area {
		s.tick = s.fx.tick
		s.m.reset(area, s.ambient)
		if s.lamps != nil {
			s.lamps(&s.m)
		}
		s.fx.addFlashes(&s.m)
	}
	is8Bit := gp.Uses8BitColors()
	for x, y := range area.Points() {
		zpx := c.ZPixel(x, y)
		if zpx.Z >= hudZ {
			continue
		}
		light := s.m.at(x, y)
		light = rgb{min(light.r, maxLight), min(light.g, maxLight), min(light.b, maxLight)}
		bg := bgOf(zpx.Px)
		if !is8Bit { // With few colors, the light would only make spots on the surfaces.
			// Even black air is a bit brighter in the light.
			bg = bg.mul(light).add(light.add(s.ambient.scale(-1)).scale(0.09))
		}
		fg := toRGB(zpx.Px.Fg)
		if zpx.Z != fxZ {
			fg = fg.mul(light)
		}
		c.DrawPixel(shadedPixel(zpx.Px, fg, bg), x, y, zpx.Z)
	}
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
