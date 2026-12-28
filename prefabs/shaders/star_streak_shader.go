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

// StarStreak is a set of stars of a [StarStreakShader] that look alike and move in the same way.
// All fields except DX, DY and Z are required.
type StarStreak struct {
	Char rune // Character of the stars.

	// Colors are the initial colors. Each star gets a random one, and fades from it to the background.
	Colors []ghostplay.Color

	// Ratio is the number of stars at any given time, relative to the size of the canvas, from 0 to 1.
	// If it is 0.04 and the canvas has 100x50 characters, there are 200 stars.
	Ratio float32

	// Steps is the largest number of frames that a star lives. Each star starts at a random step of
	// its life, so most of them live shorter.
	Steps int

	// DX and DY are the speed and the direction, in characters per frame.
	DX, DY float32

	Z int // Z-index of the stars.
}

// StarStreakOptions has the settings of a [StarStreakShader]. Streaks is required.
type StarStreakOptions struct {
	// EntireFrame is whether new stars appear in the entire camera frame instead of only in the area
	// of the object that the shader is attached to.
	EntireFrame bool

	// Bg is the background color that the stars fade into.
	Bg ghostplay.Color

	// Streaks are the sets of stars. If stars of the same z-index meet, the later streak is on top.
	Streaks []StarStreak

	// AutoStart is whether the effect starts on the first frame. If it is false, call
	// [StarStreakShader.Start].
	AutoStart bool

	// Skip returns true for pixels where no new star must appear. Stars can still move there later. The
	// position is the one on the canvas. Can be nil.
	Skip func(zpx ghostplay.ZPixel, x, y int) bool

	// Duration of the effect. If it is 0, the effect has no end. Otherwise it must be longer than
	// [ghostplay.FrameTime].
	Duration time.Duration

	// OnFinish is called when the effect ends after Duration. Can be nil.
	OnFinish func(ctx ghostplay.SceneObjectContext)
}

// StarStreakShader draws stars that appear at random positions, move and fade into the background.
// Streaks with different speeds give a parallax effect, for example for a starry sky:
//
//	sh := shaders.NewStarStreakShader(shaders.StarStreakOptions{
//		EntireFrame: true,
//		Bg:          ghostplay.ColorBlack,
//		Streaks: []shaders.StarStreak{
//			{Char: '.', Colors: colors, Ratio: 0.025, Steps: 30, DX: -0.5},
//			{Char: '.', Colors: colors, Ratio: 0.015, Steps: 25, DX: -1.5},
//			{Char: '_', Colors: colors, Ratio: 0.005, Steps: 50, DX: -2},
//		},
//		AutoStart: true,
//	})
//
// To use it for the camera frame, attach it to a [ghostplay.OffScreenSprite].
type StarStreakShader struct {
	timedShader
	opts  StarStreakOptions
	stars [][]*star // By streak.
}

// NewStarStreakShader returns a star streak shader. It panics if the options are invalid.
func NewStarStreakShader(opts StarStreakOptions) *StarStreakShader {
	s := &StarStreakShader{opts: opts}
	s.timedShader = timedShader{
		entireFrame: opts.EntireFrame,
		active:      opts.AutoStart,
		onFinish:    opts.OnFinish,
		reset:       func() { s.stars = make([][]*star, len(s.opts.Streaks)) },
	}
	s.SetDuration(opts.Duration)
	s.SetStreaks(opts.Streaks)
	return s
}

// SetStreaks replaces the streaks and removes all stars. It panics if there are no streaks or one of
// them is invalid.
func (s *StarStreakShader) SetStreaks(streaks []StarStreak) {
	if len(streaks) == 0 {
		panic("shaders: a star streak shader needs at least one streak")
	}
	for _, st := range streaks {
		if len(st.Colors) == 0 {
			panic("shaders: a star streak needs at least one color")
		}
		if !(st.Ratio >= 0 && st.Ratio <= 1) { // Also true for NaN.
			panic(fmt.Sprintf("shaders: ratio of a star streak must be in [0,1]: %v", st.Ratio))
		}
		if st.Steps <= 0 {
			panic(fmt.Sprintf("shaders: number of steps of a star streak must be > 0: %d", st.Steps))
		}
	}
	s.opts.Streaks = slices.Clone(streaks)
	s.reset()
}

// Streaks returns the current streaks.
func (s *StarStreakShader) Streaks() []StarStreak { return slices.Clone(s.opts.Streaks) }

// Render implements [ghostplay.Shader]. Without EntireFrame, it does nothing while the object is
// invisible or outside the camera frame, but that time counts towards the duration.
func (s *StarStreakShader) Render(ctx ghostplay.SceneObjectContext, objRect ghostplay.Rect, inCamera bool) {
	if !s.nextFrame(ctx, inCamera) {
		return
	}

	rect := objRect
	if s.opts.EntireFrame {
		rect = ctx.CameraFrame()
	}
	canv := ctx.Canvas()
	s.addStars(canv, rect.Intersect(canv.Rect()))
	for i, st := range s.opts.Streaks {
		for _, star := range s.stars[i] {
			star.draw(canv, st)
		}
	}
}

// addStars replaces the dead stars with new ones inside rect. All of them are placed before any star
// is drawn, so that Skip doesn't get the pixels of stars.
func (s *StarStreakShader) addStars(canv *ghostplay.Canvas, rect ghostplay.Rect) {
	var free []ghostplay.Int2 // Where new stars can appear. Only filled if there are new stars.
	for i, st := range s.opts.Streaks {
		s.stars[i] = slices.DeleteFunc(s.stars[i], func(s *star) bool { return len(s.colors) == 0 })
		num := roundHalfUp(float32(canv.Dim().Area()) * st.Ratio)
		for len(s.stars[i]) < num {
			if free == nil {
				if free = s.freePoints(canv, rect); len(free) == 0 {
					break
				}
			}
			s.stars[i] = append(s.stars[i], newStar(st, s.opts.Bg, ghostplay.Rand(free)))
		}
	}
}

func (s *StarStreakShader) freePoints(canv *ghostplay.Canvas, rect ghostplay.Rect) []ghostplay.Int2 {
	pts := make([]ghostplay.Int2, 0, rect.Area())
	for x, y := range rect.Points() {
		if s.opts.Skip == nil || !s.opts.Skip(canv.ZPixel(x, y), x, y) {
			pts = append(pts, ghostplay.Int2{X: x, Y: y})
		}
	}
	return pts
}

type star struct {
	x, y   float32
	colors []ghostplay.Color // For the remaining frames. A star without colors is dead.
}

func newStar(st StarStreak, bg ghostplay.Color, pos ghostplay.Int2) *star {
	colors := ghostplay.ColorGradient(ghostplay.Rand(st.Colors), bg, st.Steps)
	return &star{float32(pos.X), float32(pos.Y), colors[ghostplay.RandInt(0, st.Steps):]}
}

// draw draws the star and moves it to its place on the next frame.
func (s *star) draw(canv *ghostplay.Canvas, st StarStreak) {
	canv.DrawPixel(ghostplay.NewPixel(st.Char, s.colors[0]), roundHalfUp(s.x), roundHalfUp(s.y), st.Z)
	s.x += st.DX
	s.y += st.DY
	s.colors = s.colors[1:]
}

// roundHalfUp rounds like Scala, also for negative numbers: -0.5 is 0.
func roundHalfUp(f float32) int { return int(math.Floor(float64(f) + 0.5)) }
