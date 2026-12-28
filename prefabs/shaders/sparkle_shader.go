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
	"slices"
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

// SparkleOptions has the settings of a [SparkleShader]. Colors is required.
type SparkleOptions struct {
	// EntireFrame is whether the shader changes the entire camera frame instead of only the object
	// that it is attached to.
	EntireFrame bool

	// Colors are the colors to pick from.
	Colors []ghostplay.Color

	// Ratio is the number of pixels that sparkle at any given time, relative to the size of the
	// canvas, from 0 to 1. If it is 0.04 and the canvas has 100x50 characters, 200 pixels sparkle, or
	// all pixels if the object has fewer. 0 means 0.04.
	Ratio float32

	// Steps is the number of frames in which a pixel gets its new color and goes back to its own. It
	// must be at least 2, and an odd number is rounded down. Each pixel starts at a random step. 0
	// means 40.
	Steps int

	// AutoStart is whether the effect starts on the first frame. If it is false, call
	// [SparkleShader.Start].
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

// SparkleShader picks random pixels of an object or of the entire camera frame, and gradually changes
// their foreground colors to a random color and back. Spaces are picked too, but nothing is visible
// there. [ShimmerShader] changes the colors of all pixels at once and without steps between them.
//
// To use it for the camera frame, attach it to a [ghostplay.OffScreenSprite].
type SparkleShader struct {
	timedShader
	opts     SparkleOptions
	sparkles []sparkle
}

type sparkle struct {
	pos   ghostplay.Int2 // On the canvas for the camera frame, otherwise inside the object.
	color ghostplay.Color
	step  int
}

// NewSparkleShader returns a sparkle shader. It panics if the options are invalid.
func NewSparkleShader(opts SparkleOptions) *SparkleShader {
	if opts.Ratio == 0 {
		opts.Ratio = 0.04
	}
	if opts.Steps == 0 {
		opts.Steps = 40
	}
	if len(opts.Colors) == 0 {
		panic("shaders: a sparkle shader needs at least one color")
	}
	if !(opts.Ratio > 0 && opts.Ratio <= 1) { // Also true for NaN.
		panic(fmt.Sprintf("shaders: ratio of a sparkle shader must be in [0,1]: %v", opts.Ratio))
	}
	if opts.Steps < 2 {
		panic(fmt.Sprintf("shaders: number of steps of a sparkle shader must be >= 2: %d", opts.Steps))
	}
	s := &SparkleShader{opts: opts}
	s.timedShader = timedShader{
		entireFrame: opts.EntireFrame,
		active:      opts.AutoStart,
		onFinish:    opts.OnFinish,
		reset:       func() { s.sparkles = nil },
	}
	s.SetDuration(opts.Duration)
	return s
}

// Render implements [ghostplay.Shader]. Without EntireFrame, it does nothing while the object is
// invisible or outside the camera frame, but that time counts towards the duration.
func (s *SparkleShader) Render(ctx ghostplay.SceneObjectContext, objRect ghostplay.Rect, inCamera bool) {
	if !s.nextFrame(ctx, inCamera) {
		return
	}
	canv := ctx.Canvas()
	rect, origin := objRect, ghostplay.Int2{X: objRect.X, Y: objRect.Y}
	if s.opts.EntireFrame {
		rect, origin = ctx.CameraFrame(), ghostplay.Int2{}
	}
	rect = rect.Intersect(canv.Rect())

	half := s.opts.Steps / 2
	s.sparkles = slices.DeleteFunc(s.sparkles, func(sp sparkle) bool {
		return sp.step == 2*half || !rect.Contains(origin.X+sp.pos.X, origin.Y+sp.pos.Y)
	})
	s.addSparkles(canv, rect, origin)

	for i := range s.sparkles {
		sp := &s.sparkles[i]
		sp.step++
		x, y := origin.X+sp.pos.X, origin.Y+sp.pos.Y
		zpx := canv.ZPixel(x, y)
		if s.skip(zpx, x, y) { // Something else is there now.
			continue
		}
		bal := float32(min(sp.step, 2*half-sp.step)) / float32(half)
		canv.DrawPixel(zpx.Px.WithFg(ghostplay.MixColors(zpx.Px.Fg, sp.color, bal)), x, y, zpx.Z)
	}
}

// addSparkles picks new pixels inside rect until there are enough of them, or no more are left.
func (s *SparkleShader) addSparkles(canv *ghostplay.Canvas, rect ghostplay.Rect, origin ghostplay.Int2) {
	missing := roundHalfUp(float32(canv.Dim().Area())*s.opts.Ratio) - len(s.sparkles)
	if missing <= 0 {
		return
	}
	used := make(map[ghostplay.Int2]bool, len(s.sparkles))
	for _, sp := range s.sparkles {
		used[sp.pos] = true
	}
	var free []ghostplay.Int2
	for x, y := range rect.Points() {
		pos := ghostplay.Int2{X: x - origin.X, Y: y - origin.Y}
		if !used[pos] && !s.skip(canv.ZPixel(x, y), x, y) {
			free = append(free, pos)
		}
	}
	for ; missing > 0 && len(free) > 0; missing-- {
		i, last := ghostplay.RandInt(0, len(free)), len(free)-1
		s.sparkles = append(s.sparkles, sparkle{
			pos:   free[i],
			color: ghostplay.Rand(s.opts.Colors),
			step:  ghostplay.RandInt(0, s.opts.Steps/2*2),
		})
		free[i] = free[last]
		free = free[:last]
	}
}

func (s *SparkleShader) skip(zpx ghostplay.ZPixel, x, y int) bool {
	return s.opts.Skip != nil && s.opts.Skip(zpx, x, y)
}
