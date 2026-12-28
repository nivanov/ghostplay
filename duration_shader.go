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

package ghostplay

import (
	"fmt"
	"math"
	"time"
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

// DurationShaderOptions has the settings that the shaders with a duration have in common. Duration
// and BgPx are required.
type DurationShaderOptions struct {
	// EntireFrame is whether the shader changes the entire camera frame instead of only the object
	// that it is attached to.
	EntireFrame bool

	// Duration of the effect. It must be longer than [FrameTime].
	Duration time.Duration

	// BgPx is the background that the effect starts from or ends with. It must have a background
	// color. Pixels on the canvas that are equal to it are not changed.
	BgPx Pixel

	// OnFinish is called on the last frame of the effect. Can be nil.
	OnFinish func(ctx SceneObjectContext)

	// AutoStart is whether the effect starts on the first frame. If it is false, call
	// [DurationShader.Start].
	AutoStart bool

	// Skip returns true for pixels that the shader must not change, for example those with a
	// certain z-index. The position is the one on the canvas. Can be nil.
	Skip func(zpx ZPixel, x, y int) bool

	// Balance returns how far the effect is on the given frame, from 0 for the start to 1 for the
	// end. The first frame is 0, and frame is always less than frames. The shader panics if the
	// result is outside [0,1]. If Balance is nil, it is frame / frames.
	Balance func(frame, frames int) float32
}

// SigmoidBalance is a function for [DurationShaderOptions]. The colors change quickly in the middle
// of the effect, and hardly at its start and end.
func SigmoidBalance(frame, frames int) float32 {
	return float32(1 / (1 + math.Exp(-float64(frame-frames/2))))
}

// DurationShader is the common part of shaders whose effect lasts for a number of frames. It is
// embedded in the types of shaders, such as [FadeOutShader]. Such a type has to define Render, which
// usually only calls [DurationShader.RenderPixels].
//
// Create it with [NewDurationShader].
type DurationShader struct {
	opts   DurationShaderOptions
	frame  int // Next frame of the effect, from 0.
	frames int
	active bool
}

// NewDurationShader returns the common part of a shader. It panics if the duration is too short or
// BgPx has no background color.
func NewDurationShader(opts DurationShaderOptions) DurationShader {
	if _, ok := opts.BgPx.Bg(); !ok {
		panic(fmt.Sprintf("ghostplay: background pixel of a shader needs a background color: %v", opts.BgPx))
	}
	s := DurationShader{opts: opts, active: opts.AutoStart}
	s.SetDuration(opts.Duration)
	return s
}

// SetDuration sets the duration of the effect. If the effect is active and has already lasted
// longer than d, the next frame is its last one. It panics if d is not longer than [FrameTime].
func (s *DurationShader) SetDuration(d time.Duration) {
	if d <= FrameTime {
		panic(fmt.Sprintf("ghostplay: duration of a shader must be > %v: %v", FrameTime, d))
	}
	s.frames = int(d / FrameTime)
}

// SetOnFinish sets the function that is called on the last frame of the effect. It can be nil.
func (s *DurationShader) SetOnFinish(f func(ctx SceneObjectContext)) { s.opts.OnFinish = f }

// Start starts the effect from the beginning, also if it is active.
func (s *DurationShader) Start() {
	s.frame = 0
	s.active = true
}

// IsActive reports whether the effect has started and is not finished.
func (s *DurationShader) IsActive() bool { return s.active }

// BgPx returns the background pixel.
func (s *DurationShader) BgPx() Pixel { return s.opts.BgPx }

// Balance returns how far the effect is on the given frame, from 0 to 1. See
// [DurationShaderOptions].
func (s *DurationShader) Balance(frame, frames int) float32 {
	if s.opts.Balance == nil {
		return float32(frame) / float32(frames)
	}
	b := s.opts.Balance(frame, frames)
	if !(b >= 0 && b <= 1) { // Also true for NaN.
		panic(fmt.Sprintf("ghostplay: shader balance must be in [0,1]: %v", b))
	}
	return b
}

// RenderPixels plays one frame of the effect. The first three arguments are those of
// [Shader.Render]. It replaces each pixel with the result of f, except for background and skipped
// pixels. The arguments of f are the pixel, its position on the canvas, and the current frame and
// number of frames of the effect. The z-index of a pixel stays the same.
//
// It does nothing if the effect is not active. Without EntireFrame, the effect is paused while the
// object is invisible or outside the camera frame.
func (s *DurationShader) RenderPixels(
	ctx SceneObjectContext, objRect Rect, inCamera bool, f func(zpx ZPixel, x, y, frame, frames int) Pixel,
) {
	if !s.active || !s.opts.EntireFrame && (!inCamera || !ctx.IsVisible()) {
		return
	}
	rect := objRect
	if s.opts.EntireFrame {
		rect = ctx.CameraFrame()
	}
	frame := min(s.frame, s.frames-1) // SetDuration can make the effect shorter.
	canv := ctx.Canvas()
	for x, y := range rect.Intersect(canv.Rect()).Points() {
		zpx := canv.ZPixel(x, y)
		if zpx.Px == s.opts.BgPx || s.opts.Skip != nil && s.opts.Skip(zpx, x, y) {
			continue
		}
		canv.DrawPixel(f(zpx, x, y, frame, s.frames), x, y, zpx.Z)
	}
	s.frame = frame + 1
	if s.frame == s.frames {
		s.active = false // OnFinish can start the effect again.
		if s.opts.OnFinish != nil {
			s.opts.OnFinish(ctx)
		}
	}
}
