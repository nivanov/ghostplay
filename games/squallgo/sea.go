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

// The sea: waves, rings where things fall in, buoys at the edges of the field,
// and the mirror in the last rows of the field.

const ringLife = 24 // In frames.

type seaRing struct {
	x        int // Column.
	row, age int
	strength float32
}

type seaView struct {
	view  fieldView
	frame int
	rings []seaRing
}

// ripple makes a ring at column x of the scene, in a row of the sea from 0 to 4.
func (s *seaView) ripple(x float32, row int, strength float32) {
	if len(s.rings) < 40 {
		s.rings = append(s.rings, seaRing{skyFloor(x), min(max(row, 0), seaRows-1), 0, strength})
	}
}

func (s *seaView) update(v fieldView) {
	s.view = v
	s.frame++
	n := 0
	for _, r := range s.rings {
		if r.age++; r.age < ringLife {
			s.rings[n] = r
			n++
		}
	}
	s.rings = s.rings[:n]
}

// color returns the color of the water in a row of the sea, from 0.
func (s *seaView) color(sky *skyView, row int) shaders.RGB {
	t := sky.theme
	far := 1 - skySmooth(0, 7, float32(row))
	return t.sea.Mix(t.horizon, 0.4*far*far).Scale(1 - 0.35*sky.dark)
}

// draw draws the water from the horizon to the bottom of the scene, the rings
// and the buoys.
func (s *seaView) draw(c *gp.Canvas, sky *skyView) {
	v := s.view
	slow := s.frame / 8
	for y := max(v.water(), 0); y < v.h; y++ {
		row := y - v.water()
		base := s.color(sky, row)
		bg := base.Color()
		if sky.plain {
			bg = sky.theme.sea.Color()
		}
		glint := base.Mix(sky.theme.horizon.Add(sky.theme.accent.Scale(0.15)), 0.75).Color()
		// Rows near the horizon have short waves, near rows long ones.
		long := 2 + row/2
		for x := range v.w {
			px := gp.NewPixelBg(' ', bg, bg)
			shift := slow * (1 + row%3)
			if row%2 == 0 {
				shift = -shift
			}
			cell := (x + shift/2 + 1000*long)
			if h := skyHash(cell/long, row*31+1); h < 0.17-float32(min(row, 6))*0.008 && (slow/4+cell/long)%5 != 0 {
				ch := '-'
				if row > 2 && cell%long == 0 {
					ch = '~'
				}
				px = gp.NewPixelBg(ch, glint, bg)
			}
			c.DrawPixel(px, x, y, zSky)
		}
	}
	for _, r := range s.rings {
		y := v.water() + r.row
		if y >= v.h || y < 0 {
			continue
		}
		fade := 1 - float32(r.age)/ringLife
		col := s.color(sky, r.row).Mix(skyBlue.Mix(skyWhite, 0.4), fade*r.strength).Color()
		rad := 1 + r.age/4
		if r.age < 3 {
			c.DrawPixel(gp.NewPixel('\'', col), r.x, y, zRain)
		}
		c.DrawPixel(gp.NewPixel('(', col), r.x-rad, y, zRain)
		c.DrawPixel(gp.NewPixel(')', col), r.x+rad, y, zRain)
		if r.age > 5 {
			c.DrawPixel(gp.NewPixel('_', col), r.x-rad+1, y, zRain)
			c.DrawPixel(gp.NewPixel('_', col), r.x+rad-1, y, zRain)
		}
	}
	s.drawBuoys(c, sky)
}

// drawBuoys draws the thin line of buoys at the edges of the field, if the scene
// is wider than the field.
func (s *seaView) drawBuoys(c *gp.Canvas, sky *skyView) {
	v := s.view
	if v.x0 < 1 {
		return
	}
	line := sky.theme.horizon.Mix(sky.theme.accent, 0.3).Color()
	for _, x := range [2]int{v.x0 - 1, v.x0 + fieldCols} {
		for y := max(v.y0, 0); y < v.water()-1; y += 3 {
			c.DrawPixel(gp.NewPixel('.', line), x, y, zRain)
		}
		lamp := sky.theme.sea.Mix(sky.theme.accent, 0.4)
		if (s.frame/20+x)%2 == 0 {
			lamp = sky.theme.accent
		}
		c.DrawPixel(gp.NewPixel('o', lamp.Color()), x, v.water()-1, zRain)
		c.DrawPixel(gp.NewPixel('A', sky.theme.accent.Scale(0.5).Color()), x, v.water(), zRain)
	}
}

// mirrorShader shows the lights above the sea in the last rows of the field,
// broken by waves.
type mirrorShader struct{ look *stormLook }

// Render implements [gp.Shader].
func (s *mirrorShader) Render(ctx gp.SceneObjectContext, _ gp.Rect, _ bool) {
	k := s.look
	if k.plain {
		return
	}
	c, frame := ctx.Canvas(), ctx.CameraFrame()
	v, sky := k.view, k.sky
	t := float32(k.seaFrame() / 8)
	water := v.water()
	for row := range seaRows {
		y := water + row
		if y < 0 || y >= v.h {
			continue
		}
		deep := float32(row) / seaRows
		for x := range v.w {
			if !frame.Contains(x, y) {
				continue
			}
			at := c.ZPixel(x, y)
			if at.Z > zRain {
				continue
			}
			// A wave moves the picture to a side, and a trough breaks it.
			wob := skyFloor(skySin(float32(row)*1.9+t*0.9+float32(x)*0.21)*(0.6+0.25*float32(row)) + 0.5)
			trough := skySin(float32(x)*0.55+float32(row)*2.3-t*0.7) + skySin(float32(x)*0.23-float32(row)+t*0.4)
			if trough > 1.15 {
				continue
			}
			bg, _ := at.Px.Bg()
			col := shaders.ToRGB(bg)
			// The skyline, upside down and half as high.
			sway := skyFloor(skySin(float32(row)*1.9+t*0.9)*0.8 + 0.5) // The same for the whole row.
			if sy, sx := water-1-row*2, x+sway; sy >= 0 && sx >= 0 && sx < v.w {
				if src := c.ZPixel(sx, sy); src.Z <= zClouds {
					// A blurred copy, so that the water doesn't look like blocks.
					above, _ := src.Px.Bg()
					sum := shaders.ToRGB(above).Scale(2)
					for _, d := range [2]int{-2, 2} {
						near, _ := c.ZPixel(min(max(sx+d, 0), v.w-1), sy).Px.Bg()
						sum = sum.Add(shaders.ToRGB(near))
					}
					col = col.Mix(sum.Scale(0.25), 0.6*(1-deep))
				}
			}
			var light shaders.RGB
			var best float32
			for i := range 4 { // Each row of the sea shows the lights of 4 rows.
				sy := water - 1 - row*4 - i
				for d := -1; d <= 1; d++ {
					sx := x + wob + d
					if sy < 0 || sx < 0 || sx >= v.w {
						continue
					}
					src := c.ZPixel(sx, sy)
					if src.Z >= skyTopZ {
						continue
					}
					e, sum := skyExcess(src, sky, sy)
					weight := float32(1)
					if d != 0 {
						weight = 0.45
					}
					if src.Z > zRain && src.Z < zBolt {
						weight *= 0.65 // Things are dimmer in the water than lights.
					}
					if sum*weight > best {
						light, best = e.Scale(weight), sum*weight
					}
				}
			}
			light = light.Scale(1 - 0.5*deep)
			col = col.Add(light.Scale(0.18))
			px := at.Px.WithBg(col.Color())
			if best > 0.25 && skyHash(x/2+int(t)%7, row) < 0.6 {
				ch := '~'
				if (x+row+int(t))%3 == 0 {
					ch = '-'
				}
				px = px.WithChar(ch).WithFg(col.Add(light.Scale(0.85)).Color())
			}
			c.DrawPixel(px, x, y, at.Z)
		}
	}
}

// skyExcess returns how much brighter than the clear sky a pixel at row y is,
// and the sum of the parts.
func skyExcess(p gp.ZPixel, sky *skyView, y int) (shaders.RGB, float32) {
	base := sky.baseAt(2*y + 1)
	px := p.Px
	limit := float32(0.05)
	var col shaders.RGB
	if p.Z <= zClouds { // Only windows, lamps and lit clouds shine.
		limit = 0.13
		bg, _ := px.Bg()
		col = shaders.ToRGB(bg)
		if px.Char != ' ' {
			f := shaders.ToRGB(px.Fg)
			if f.R+f.G+f.B > col.R+col.G+col.B {
				col = f
			}
		}
	} else {
		if px.Char == ' ' {
			return shaders.RGB{}, 0
		}
		col = shaders.ToRGB(px.Fg)
		if p.Z == zRain {
			limit = 0.25
		}
	}
	e := shaders.RGB{R: max(col.R-base.R-limit, 0), G: max(col.G-base.G-limit, 0), B: max(col.B-base.B-limit, 0)}
	return e, e.R + e.G + e.B
}
