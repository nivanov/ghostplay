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
	"fmt"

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

const (
	defaultMaxLight = 1.9
	defaultEvery    = 2
	airGlow         = 0.09 // How much of the added light even black air gets.
)

// LightOptions has the settings of a [LightShader].
type LightOptions struct {
	// Ambient is the light without any lamps. With [RGB]{1, 1, 1} the picture stays as it is until a light is
	// added, and with the zero value everything that isn't lit is black.
	Ambient RGB

	// Lights adds the lights of the scene to the map, which already has the ambient light. Can be nil.
	Lights func(m *LightMap)

	// MaxLight is the most light that a character gets in each channel. If it is 0, it is 1.9.
	MaxLight float32

	// Every is the number of frames after which the light is calculated again. Each change is sent to the
	// terminal, so a small number is only for fast things. If it is 0, it is 2.
	Every int

	// Area returns the part of the camera frame that is lit. If it is nil, all of it is.
	Area func(frame gp.Rect) gp.Rect

	// Skip returns true for pixels that the shader must not change, for example those of a status line. The
	// position is the one on the canvas. Can be nil.
	Skip func(zpx gp.ZPixel, x, y int) bool

	// Glows returns true for pixels whose character shines by itself, for example particles. Only their
	// background is lit. Can be nil.
	Glows func(zpx gp.ZPixel, x, y int) bool
}

// LightShader multiplies the colors of the scene with the light of a [LightMap]. With only 256 colors, it
// leaves the backgrounds as they are, because the light would make spots on them.
//
// It always works on the camera frame, so attach it to a [gp.OffScreenSprite]. This one is a lamp at the
// player, and leaves out the status line:
//
//	light := shaders.NewLightShader(shaders.LightOptions{
//		Ambient: shaders.RGB{R: 0.5, G: 0.5, B: 0.6},
//		Lights: func(m *shaders.LightMap) {
//			m.Add(float32(player.X()), float32(player.Y()), 24, shaders.ToRGB(gp.ColorGold1).Scale(0.6))
//		},
//		Skip: func(zpx gp.ZPixel, _, _ int) bool { return zpx.Z >= hudZ },
//	})
//
// For lights that go out by themselves, see the Effects in the particles package.
type LightShader struct {
	opts  LightOptions
	m     LightMap
	frame int // From 1.
	litAt int // Frame when the light was calculated, or 0.
}

// NewLightShader returns a shader that is always active. It panics if MaxLight or Every is negative.
func NewLightShader(opts LightOptions) *LightShader {
	if opts.MaxLight < 0 || opts.Every < 0 {
		panic(fmt.Sprintf("shaders: max light and frames of a light shader must be >= 0: %v, %d", opts.MaxLight, opts.Every))
	}
	if opts.MaxLight == 0 {
		opts.MaxLight = defaultMaxLight
	}
	if opts.Every == 0 {
		opts.Every = defaultEvery
	}
	return &LightShader{opts: opts}
}

// Render implements [gp.Shader].
func (s *LightShader) Render(ctx gp.SceneObjectContext, _ gp.Rect, _ bool) {
	o := &s.opts
	s.frame++
	canv := ctx.Canvas()
	area := shadedArea(ctx, o.Area)
	if s.litAt == 0 || s.frame-s.litAt >= o.Every || s.m.area != area {
		s.litAt = s.frame
		s.m.Reset(area, o.Ambient)
		if o.Lights != nil {
			o.Lights(&s.m)
		}
	}
	if !s.m.isLit && o.Ambient == (RGB{1, 1, 1}) && o.MaxLight >= 1 {
		return // Nothing changes, and the colors must not be rounded.
	}
	is8Bit := gp.Uses8BitColors()
	for x, y := range area.Points() {
		zpx := canv.ZPixel(x, y)
		if o.Skip != nil && o.Skip(zpx, x, y) {
			continue
		}
		light := s.m.At(x, y).Limit(o.MaxLight)
		fg, bg := ToRGB(zpx.Px.Fg), BgOf(zpx.Px)
		if !is8Bit {
			bg = bg.Mul(light).Add(light.Add(o.Ambient.Scale(-1)).Scale(airGlow))
		}
		if o.Glows == nil || !o.Glows(zpx, x, y) {
			fg = fg.Mul(light)
		}
		canv.DrawPixel(Shade(zpx.Px, fg, bg), x, y, zpx.Z)
	}
}

// shadedArea returns the part of the canvas that a shader changes. area can be nil.
func shadedArea(ctx gp.SceneObjectContext, area func(frame gp.Rect) gp.Rect) gp.Rect {
	r := ctx.CameraFrame()
	if area != nil {
		r = area(r)
	}
	return r.Intersect(ctx.Canvas().Rect())
}
