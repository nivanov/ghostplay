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
	"math"

	"github.com/nivanov/ghostplay"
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

// FlashlightOptions has the settings of a [FlashlightShader]. Radius is required.
type FlashlightOptions struct {
	// Radius is the radius of the light in rows. It must be positive. The light is about twice as
	// many columns wide, because a character is about twice as high as it is wide.
	Radius int

	// AutoStart is whether the light is on from the first frame. If it is false, call
	// [FlashlightShader.Start].
	AutoStart bool

	// Skip returns true for pixels that the shader must not change, for example everything except
	// the background. The position is the one on the canvas. Can be nil.
	Skip func(zpx ghostplay.ZPixel, x, y int) bool
}

// FlashlightShader draws a circle of light around the center of an object. It makes the foreground
// colors lighter, by 20% in the center and gradually less towards the edge of the circle. Background
// colors are not changed, so nothing is visible on spaces.
//
// The light also falls on the object itself, and on all other objects that are already drawn. Use
// [FlashlightOptions.Skip] to leave them out:
//
//	Skip: func(zpx ghostplay.ZPixel, _, _ int) bool { return zpx.Px.Char != bgPx.Char }
//
// The effect goes on until [FlashlightShader.Stop] is called.
type FlashlightShader struct {
	opts   FlashlightOptions
	active bool
}

// NewFlashlightShader returns a flashlight shader. It panics if the radius is not positive.
func NewFlashlightShader(opts FlashlightOptions) *FlashlightShader {
	if opts.Radius <= 0 {
		panic(fmt.Sprintf("shaders: radius of a flashlight shader must be > 0: %d", opts.Radius))
	}
	return &FlashlightShader{opts: opts, active: opts.AutoStart}
}

// Start turns the light on.
func (s *FlashlightShader) Start() { s.active = true }

// Stop turns the light off.
func (s *FlashlightShader) Stop() { s.active = false }

// Toggle calls Stop if the light is on, and Start if it isn't.
func (s *FlashlightShader) Toggle() { s.active = !s.active }

// IsActive reports whether the light is on.
func (s *FlashlightShader) IsActive() bool { return s.active }

// Render implements [ghostplay.Shader]. It does nothing while the object is invisible. If the object
// is outside the camera frame, the light is still drawn, because a part of it can be inside.
func (s *FlashlightShader) Render(ctx ghostplay.SceneObjectContext, objRect ghostplay.Rect, _ bool) {
	if !s.active || !ctx.IsVisible() {
		return
	}
	// The height of a character divided by its width. The real value depends on the font, and a
	// terminal doesn't tell it.
	const charRatio = 1.85

	canv := ctx.Canvas()
	radius, cx, cy := s.opts.Radius, objRect.CenterX(), objRect.CenterY()
	area := ghostplay.NewRect(cx-radius*2, cy-radius, ghostplay.MustDim(radius*4+1, radius*2+1))
	for x, y := range area.Intersect(canv.Rect()).Points() {
		dist := float32(math.Hypot(float64(x-cx)/charRatio, float64(y-cy))) / float32(radius)
		if dist >= 1 {
			continue
		}
		zpx := canv.ZPixel(x, y)
		if s.opts.Skip != nil && s.opts.Skip(zpx, x, y) {
			continue
		}
		canv.DrawPixel(zpx.Px.WithLighterFg(0.2*(1-dist)), x, y, zpx.Z)
	}
}
