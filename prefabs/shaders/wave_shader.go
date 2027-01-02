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

package shaders

import (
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

const waveWidth = 4 // In columns, to both sides.

// WaveOptions has the settings of a [WaveShader]. Waves is required.
type WaveOptions struct {
	// Waves are what the shader shows.
	Waves *Waves

	// Area returns the part of the camera frame that the shader changes. If it is nil, it changes all of it.
	Area func(frame gp.Rect) gp.Rect

	// Skip returns true for pixels that the shader must not change or move, for example those of a status
	// line. The position is the one on the canvas. Can be nil.
	Skip func(zpx gp.ZPixel, x, y int) bool
}

// WaveShader draws [Waves], which are rings of light that bend the picture, and shakes the picture. It does nothing while there are none.
//
// It always works on the camera frame, so attach it to a [gp.OffScreenSprite], after a [LightShader].
type WaveShader struct {
	opts WaveOptions
	buf  []gp.PosPixel
}

// NewWaveShader returns a shader that is always active. It panics if Waves is nil.
func NewWaveShader(opts WaveOptions) *WaveShader {
	if opts.Waves == nil {
		panic("shaders: wave shader needs waves")
	}
	return &WaveShader{opts: opts}
}

// Render implements [gp.Shader].
func (s *WaveShader) Render(ctx gp.SceneObjectContext, _ gp.Rect, _ bool) {
	ws := s.opts.Waves
	if ws.shake == 0 && len(ws.waves) == 0 {
		return
	}
	canv, area := ctx.Canvas(), shadedArea(ctx, s.opts.Area)
	isSkipped := func(zpx gp.ZPixel, x, y int) bool { return s.opts.Skip != nil && s.opts.Skip(zpx, x, y) }
	s.buf = s.buf[:0] // All pixels are read before the first one is changed.
	for cx, cy := range area.Points() {
		zpx := canv.ZPixel(cx, cy)
		if isSkipped(zpx, cx, cy) {
			continue
		}
		var dx, dy float32
		var light RGB
		if ws.shake > 0 {
			dx = float32(floor(3*Hash(cy-area.Y, ws.tick/2))-1) * min(1, float32(ws.shake)/4)
		}
		for _, w := range ws.waves {
			part := float32(w.age+1) / float32(w.life)
			r := w.radius * (1 - (1-part)*(1-part)) // It slows down.
			x, y := float32(cx)+0.5-w.x, (float32(cy)+0.5-w.y)*2
			d := sqrt(x*x + y*y)
			edge := 1 - max(d-r, r-d)/waveWidth
			if edge <= 0 || d == 0 {
				continue
			}
			edge *= 1 - part
			light = light.Add(w.light.Scale(edge))
			dx += w.push * edge * x / d
			dy += w.push * edge * y / d / 2
		}
		sx, sy := cx-floor(dx+0.5), cy-floor(dy+0.5)
		if sx == cx && sy == cy && light == (RGB{}) {
			continue
		}
		px := zpx.Px
		if area.Contains(sx, sy) {
			if from := canv.ZPixel(sx, sy); !isSkipped(from, sx, sy) {
				px = from.Px
			}
		}
		if light != (RGB{}) {
			px = Shade(px, ToRGB(px.Fg).Add(light.Scale(0.5)), BgOf(px).Add(light.Scale(0.5)))
		}
		s.buf = append(s.buf, gp.PosPixel{Px: px, X: cx, Y: cy})
	}
	for _, p := range s.buf {
		canv.DrawPixel(p.Px, p.X, p.Y, canv.ZPixel(p.X, p.Y).Z)
	}
}
