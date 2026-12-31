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

// rgb is a color or a light, with 1 for the full channel.
type rgb struct{ r, g, b float32 }

func toRGB(c gp.Color) rgb {
	return rgb{float32(c.R) / 255, float32(c.G) / 255, float32(c.B) / 255}
}

func (a rgb) add(b rgb) rgb            { return rgb{a.r + b.r, a.g + b.g, a.b + b.b} }
func (a rgb) mul(b rgb) rgb            { return rgb{a.r * b.r, a.g * b.g, a.b * b.b} }
func (a rgb) scale(f float32) rgb      { return rgb{a.r * f, a.g * f, a.b * f} }
func (a rgb) mix(b rgb, f float32) rgb { return a.scale(1 - f).add(b.scale(f)) }

// color returns the closest color out of 64 steps per channel. The engine only sends characters that have
// changed, so without the steps the slightest flicker would send all of them.
func (a rgb) color() gp.Color {
	f := func(v float32) uint8 { return uint8(min(max(int(v*63.75+0.5), 0), 63) * 4) }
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

// lightMap has a light for each character of an area of the scene.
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

// at returns the light of a character in the area.
func (m *lightMap) at(x, y int) rgb { return m.px[(y-m.area.Y)*m.area.Width()+x-m.area.X] }

// addAt adds light to a character. It does nothing outside of the area.
func (m *lightMap) addAt(x, y int, light rgb) {
	if m.area.Contains(x, y) {
		i := (y-m.area.Y)*m.area.Width() + x - m.area.X
		m.px[i] = m.px[i].add(light)
	}
}

// add adds a round light. The radius is in columns, and a row is as high as 2 columns are wide.
func (m *lightMap) add(x, y, radius float32, light rgb) { m.addMasked(x, y, radius, light, nil) }

// addMasked is like add. seen returns how much of the light gets to a character, from 0 to 1. It can be nil.
func (m *lightMap) addMasked(x, y, radius float32, light rgb, seen func(x, y int) float32) {
	a := m.area
	if radius <= 0 {
		return
	}
	for py := max(floor(y-radius/2), a.Y); py <= min(floor(y+radius/2), a.YMax()); py++ {
		for px := max(floor(x-radius), a.X); px <= min(floor(x+radius), a.XMax()); px++ {
			dx, dy := float32(px)+0.5-x, (float32(py)+0.5-y)*2
			d := 1 - (dx*dx+dy*dy)/(radius*radius)
			if d <= 0 {
				continue
			}
			f := d * (2 - d)
			if seen != nil {
				f *= seen(px, py)
			}
			i := (py-a.Y)*a.Width() + px - a.X
			m.px[i] = m.px[i].add(light.scale(f))
		}
	}
}

// bgOf returns the background of a pixel on a canvas.
func bgOf(px gp.Pixel) rgb {
	bg, _ := px.Bg() // Pixels on a canvas always have one.
	return toRGB(bg)
}

// shadedPixel returns px with other colors. In 8-bit colors, light changes only the characters, so call it
// with the old background then.
func shadedPixel(px gp.Pixel, fg, bg rgb) gp.Pixel {
	if px.Char != ' ' {
		px = px.WithFg(fg.color())
	}
	return px.WithBg(bg.color())
}

// hash returns a number from 0 to 1 that is always the same for a place.
func hash(x, y int) float32 {
	h := uint32(x)*374761393 + uint32(y)*668265263
	h = (h ^ h>>13) * 1274126177
	return float32((h^h>>16)&0xffff) / 0x10000
}

// noise is like hash, but close places have similar numbers.
func noise(x, y float32) float32 {
	ix, iy := floor(x), floor(y)
	fx, fy := x-float32(ix), y-float32(iy)
	fx, fy = fx*fx*(3-2*fx), fy*fy*(3-2*fy)
	top := hash(ix, iy)*(1-fx) + hash(ix+1, iy)*fx
	bottom := hash(ix, iy+1)*(1-fx) + hash(ix+1, iy+1)*fx
	return top*(1-fy) + bottom*fy
}

func sin(x float32) float32  { return float32(math.Sin(float64(x))) }
func cos(x float32) float32  { return float32(math.Cos(float64(x))) }
func sqrt(x float32) float32 { return float32(math.Sqrt(float64(x))) }
func floor(x float32) int    { return int(math.Floor(float64(x))) }
