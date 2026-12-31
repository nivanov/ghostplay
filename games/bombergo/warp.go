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

import gp "github.com/nivanov/ghostplay"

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

// warpShader draws the waves of the effects, lets hot air flicker, and shakes the picture.
type warpShader struct {
	view *arenaView
	buf  []gp.PosPixel
}

const waveWidth = 4 // In columns, to both sides.

// Render implements [gp.Shader].
func (s *warpShader) Render(ctx gp.SceneObjectContext, _ gp.Rect, _ bool) {
	v := s.view
	fx := v.fx
	if fx.shake == 0 && len(fx.waves) == 0 && v.fire.isOut {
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
		dx += v.hotAir(cx, cy)
		for _, w := range fx.waves {
			part := float32(w.age+1) / float32(w.life)
			r := w.front()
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
			if v.isFire(cx, cy) && !v.isFire(sx, sy) { // Tiles that kill always look like that.
				continue
			}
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

// isFire reports whether a position is on a tile that kills.
func (v *arenaView) isFire(x, y int) bool {
	cell, ok := v.cellAt(x, y)
	return ok && v.world.isHot(cell)
}

// hotAir returns how far a character is moved by the heat below it.
func (v *arenaView) hotAir(x, y int) float32 {
	if v.fire.isOut || v.isCalm {
		return 0
	}
	x, y = x-v.sprite.x0, y-v.sprite.y0
	if h := max(v.fire.at(x, 2*y+3), v.fire.at(x, 2*y+7)); h < 0.12 || v.fire.at(x, 2*y) > maxOutside {
		return 0
	}
	return 0.9 * sin(float32(y)*1.1-float32(v.tick)*0.22)
}

// irisShader closes the arena in a circle with a glowing edge. When it is closed, it stays closed.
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
	area := arenaRect(ctx.CameraFrame())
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
