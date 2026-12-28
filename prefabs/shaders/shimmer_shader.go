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
	"time"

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

// ShimmerOptions has the settings of a [ShimmerShader]. Colors and KeyFrame are required.
type ShimmerOptions struct {
	// EntireFrame is whether the shader changes the entire camera frame instead of only the object
	// that it is attached to.
	EntireFrame bool

	// Colors are the colors to pick from.
	Colors []ghostplay.Color

	// KeyFrame is how often the colors change. If it is 5, they change on each 5th frame.
	KeyFrame int

	// AutoStart is whether the effect starts on the first frame. If it is false, call
	// [ShimmerShader.Start].
	AutoStart bool

	// Skip returns true for pixels that the shader must not change, usually the background. The
	// position is the one on the canvas. Can be nil.
	Skip func(zpx ghostplay.ZPixel, x, y int) bool

	// Duration of the effect. If it is 0, the effect has no end. Otherwise it must be longer than
	// [ghostplay.FrameTime].
	Duration time.Duration

	// OnFinish is called when the effect ends after Duration. Can be nil.
	OnFinish func(ctx ghostplay.SceneObjectContext)
}

// ShimmerShader gives each pixel of an object or of the entire camera frame a random color, and
// picks new ones every few frames. A space gets a background color, and all other characters get a
// foreground color. To use it for the camera frame, attach it to a [ghostplay.OffScreenSprite].
type ShimmerShader struct {
	opts   ShimmerOptions
	active bool
	start  time.Time // Zero until the first frame of the effect.

	colors []ghostplay.Color // By position in the area, row by row.
	dim    ghostplay.Dim     // Size of the area.
}

// NewShimmerShader returns a shimmer shader. It panics if the options are invalid.
func NewShimmerShader(opts ShimmerOptions) *ShimmerShader {
	if len(opts.Colors) == 0 {
		panic("shaders: a shimmer shader needs at least one color")
	}
	if opts.KeyFrame <= 0 {
		panic(fmt.Sprintf("shaders: key frame of a shimmer shader must be > 0: %d", opts.KeyFrame))
	}
	s := &ShimmerShader{opts: opts, active: opts.AutoStart}
	s.SetDuration(opts.Duration)
	return s
}

// SetDuration sets the duration of the effect, counted from its start. If d is 0, the effect has no
// end. Otherwise it panics if d is not longer than [ghostplay.FrameTime].
func (s *ShimmerShader) SetDuration(d time.Duration) {
	if d != 0 && d <= ghostplay.FrameTime {
		panic(fmt.Sprintf("shaders: duration of a shader must be 0 or > %v: %v", ghostplay.FrameTime, d))
	}
	s.opts.Duration = d
}

// Start starts the effect with new colors, also if it is active. The duration is counted from the
// next frame.
func (s *ShimmerShader) Start() {
	s.reset()
	s.active = true
}

// Stop ends the effect without calling OnFinish.
func (s *ShimmerShader) Stop() {
	s.reset()
	s.active = false
}

func (s *ShimmerShader) reset() {
	s.start = time.Time{}
	s.colors = nil
}

// Toggle calls Stop if the effect is active, and Start if it isn't.
func (s *ShimmerShader) Toggle() {
	if s.active {
		s.Stop()
	} else {
		s.Start()
	}
}

// IsActive reports whether the effect has started and is not finished.
func (s *ShimmerShader) IsActive() bool { return s.active }

// Render implements [ghostplay.Shader]. Without EntireFrame, it does nothing while the object is
// invisible or outside the camera frame, but that time counts towards the duration.
func (s *ShimmerShader) Render(ctx ghostplay.SceneObjectContext, objRect ghostplay.Rect, inCamera bool) {
	if !s.active {
		return
	}
	if s.start.IsZero() {
		s.start = time.Now()
	}
	if !s.opts.EntireFrame && (!inCamera || !ctx.IsVisible()) {
		return
	}
	if s.opts.Duration != 0 && time.Since(s.start) > s.opts.Duration {
		s.Stop()
		if s.opts.OnFinish != nil {
			s.opts.OnFinish(ctx)
		}
		return
	}

	rect := objRect
	if s.opts.EntireFrame {
		rect = ctx.CameraFrame()
	}
	if s.colors == nil || s.dim != rect.Dim() || ctx.Frame()%int64(s.opts.KeyFrame) == 0 {
		s.dim = rect.Dim()
		s.colors = make([]ghostplay.Color, rect.Area())
		for i := range s.colors {
			s.colors[i] = ghostplay.Rand(s.opts.Colors)
		}
	}
	canv := ctx.Canvas()
	for x, y := range rect.Intersect(canv.Rect()).Points() {
		zpx := canv.ZPixel(x, y)
		if s.opts.Skip != nil && s.opts.Skip(zpx, x, y) {
			continue
		}
		px, c := zpx.Px, s.colors[(y-rect.Y)*rect.Width()+x-rect.X]
		if px.Char == ' ' {
			px = px.WithBg(c)
		} else {
			px = px.WithFg(c)
		}
		canv.DrawPixel(px, x, y, zpx.Z)
	}
}
