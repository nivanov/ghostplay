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

// BorderOptions has the settings of a [BorderShader]. Without Width and MixPerStep the shader does
// nothing.
type BorderOptions struct {
	// EntireFrame is whether the shader changes the entire camera frame instead of only the object
	// that it is attached to.
	EntireFrame bool

	// Width is the width of the border, in rows at the top and bottom. On the left and right sides
	// it is two columns for each row, so that all sides look equally wide, because a character is
	// about twice as high as it is wide. See NarrowSides.
	Width int

	// NarrowSides makes the left and right sides one column wide for each row.
	NarrowSides bool

	// MixPerStep is how much the background color changes with each step from the inside of the
	// border to its edge, from -1 to 1. A negative value makes it darker, and a positive one makes it
	// lighter. With a width of 5 and -0.03, the innermost step is 3% darker, and the edge is 15%
	// darker. The edge is never more than black or white.
	MixPerStep float32

	// AutoStart is whether the effect starts on the first frame. If it is false, call
	// [BorderShader.Start].
	AutoStart bool
}

// BorderShader draws a gradual shade along the border of an object or of the entire camera frame. It
// makes the background colors darker or lighter, the more the closer they are to the edge. Characters
// and their colors are not changed, and neither are pixels without a background color.
//
// The effect goes on until [BorderShader.Stop] is called.
//
// To use it for the camera frame, attach it to a [ghostplay.OffScreenSprite].
type BorderShader struct {
	opts   BorderOptions
	active bool
}

// NewBorderShader returns a border shader. It panics if MixPerStep is not in [-1,1].
func NewBorderShader(opts BorderOptions) *BorderShader {
	if !(opts.MixPerStep >= -1 && opts.MixPerStep <= 1) { // Also true for NaN.
		panic(fmt.Sprintf("shaders: mix per step of a border shader must be in [-1,1]: %v", opts.MixPerStep))
	}
	return &BorderShader{opts: opts, active: opts.AutoStart}
}

// Start starts the effect.
func (s *BorderShader) Start() { s.active = true }

// Stop ends the effect.
func (s *BorderShader) Stop() { s.active = false }

// Toggle calls Stop if the effect is active, and Start if it isn't.
func (s *BorderShader) Toggle() { s.active = !s.active }

// IsActive reports whether the effect has started and was not stopped.
func (s *BorderShader) IsActive() bool { return s.active }

// Render implements [ghostplay.Shader]. Without EntireFrame, it does nothing while the object is
// invisible or outside the camera frame.
func (s *BorderShader) Render(ctx ghostplay.SceneObjectContext, objRect ghostplay.Rect, inCamera bool) {
	if !s.active || !s.opts.EntireFrame && (!inCamera || !ctx.IsVisible()) {
		return
	}
	rect := objRect
	if s.opts.EntireFrame {
		rect = ctx.CameraFrame()
	}
	canv := ctx.Canvas()
	for x, y := range rect.Intersect(canv.Rect()).Points() {
		// The number of steps from the edge.
		hor, ver := min(x-rect.X, rect.XMax()-x), min(y-rect.Y, rect.YMax()-y)
		if !s.opts.NarrowSides {
			hor /= 2
		}
		step := min(hor, ver)
		if step >= s.opts.Width {
			continue
		}
		mix := float32(s.opts.Width-step) * s.opts.MixPerStep
		zpx := canv.ZPixel(x, y)
		if mix < 0 {
			zpx.Px = zpx.Px.WithDarkerBg(min(-mix, 1))
		} else {
			zpx.Px = zpx.Px.WithLighterBg(min(mix, 1))
		}
		canv.DrawPixel(zpx.Px, x, y, zpx.Z)
	}
}
