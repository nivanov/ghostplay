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

// BeatSmoothing is how a [BeatShader] gets the brightness from the current level of the sound, which
// is from 0 to 1.
type BeatSmoothing int

const (
	BeatSmoothUp   BeatSmoothing = iota // The level above the threshold, and 0 below it.
	BeatSmoothDown                      // 1 above the threshold, and the level below it.
	BeatSmoothBoth                      // Always the level. The threshold is not used.
	BeatSmoothNone                      // 1 above the threshold, and 0 below it, so the object blinks.
)

// BeatOptions has the settings of a [BeatShader]. All of them are optional.
type BeatOptions struct {
	Smoothing BeatSmoothing

	// ThresholdGain is a factor for the threshold. Values from 0.5 to 0.9 are typical for fine tuning.
	// With a smaller one more of the sound is a beat. 0 means 1.
	ThresholdGain float32

	// ThresholdTail is the time before the current position that the threshold is calculated from. It
	// must be at least 10 ms. 0 means 2 seconds.
	ThresholdTail time.Duration
}

// BeatShader makes the characters of an object lighter with the beat of a sound. Spaces are not
// changed.
//
// There is a beat when the current level of the sound is at or above a threshold, which is the root
// mean square of the levels in the last seconds. This simple method doesn't work well for all sounds.
// Try different options to get the best effect.
//
// The shader doesn't know when the sound is played. Start both at the same time:
//
//	sh := shaders.NewBeatShader(music, shaders.BeatOptions{})
//	// ...
//	music.Loop(0)
//	sh.Start()
//
// The effect starts over when the duration of the sound is over, so it also works for a loop. It goes
// on until [BeatShader.Stop] is called.
type BeatShader struct {
	opts   BeatOptions
	active bool
	start  time.Time

	duration time.Duration // Of the sound. 0 if there is no sound.
	levels   []float64     // For each beatWindow of the sound, from 0 to 1.
	squares  []float64     // squares[i] is the sum of the squares of the first i levels.
}

const beatWindow = 10 * time.Millisecond

// NewBeatShader returns a beat shader for the given sound, which can be nil if you call
// [BeatShader.SetSound] later. It panics if the options are invalid.
//
// The whole sound is analyzed here. Do it before the game starts, because a long one can take longer
// than a frame.
func NewBeatShader(snd *ghostplay.Sound, opts BeatOptions) *BeatShader {
	if opts.ThresholdGain == 0 {
		opts.ThresholdGain = 1
	}
	if opts.ThresholdTail == 0 {
		opts.ThresholdTail = 2 * time.Second
	}
	if opts.Smoothing < BeatSmoothUp || opts.Smoothing > BeatSmoothNone {
		panic(fmt.Sprintf("shaders: unknown smoothing of a beat shader: %d", opts.Smoothing))
	}
	if !(opts.ThresholdGain > 0) { // Also true for NaN.
		panic(fmt.Sprintf("shaders: threshold gain of a beat shader must be >= 0: %v", opts.ThresholdGain))
	}
	if opts.ThresholdTail < beatWindow {
		panic(fmt.Sprintf("shaders: threshold tail of a beat shader must be >= %v: %v", beatWindow, opts.ThresholdTail))
	}
	s := &BeatShader{opts: opts}
	s.SetSound(snd)
	return s
}

// SetSound stops the effect and sets another sound, which can be nil. See [NewBeatShader].
func (s *BeatShader) SetSound(snd *ghostplay.Sound) {
	s.Stop()
	s.duration, s.levels, s.squares = 0, nil, nil
	if snd == nil {
		return
	}
	s.duration = snd.Duration()
	s.levels = soundLevels(snd)
	s.squares = make([]float64, len(s.levels)+1)
	for i, v := range s.levels {
		s.squares[i+1] = s.squares[i] + v*v
	}
}

// soundLevels returns the average sample in each beatWindow, scaled so that the smallest one is 0 and
// the largest one is 1. They are all 0 if the sound is silent.
func soundLevels(snd *ghostplay.Sound) []float64 {
	var levels []float64
	var sum float64
	i, count, rate := 0, 0, snd.SampleRate()
	finish := func() {
		levels = append(levels, sum/float64(max(count, 1)))
		sum, count = 0, 0
	}
	for left, right := range snd.Samples() {
		for window := i * int(time.Second/beatWindow) / rate; len(levels) < window; {
			finish()
		}
		sum += float64(left+right) / 2
		count++
		i++
	}
	finish()

	lo, hi := math.Inf(1), math.Inf(-1)
	for _, v := range levels {
		lo, hi = min(lo, v), max(hi, v)
	}
	for i, v := range levels {
		if levels[i] = 0; hi > lo {
			levels[i] = (v - lo) / (hi - lo)
		}
	}
	return levels
}

// Start starts the effect from the beginning of the sound, also if it is active. It panics if there is
// no sound.
func (s *BeatShader) Start() {
	if s.duration == 0 {
		panic("shaders: a beat shader needs a sound before it can start")
	}
	s.start = time.Now()
	s.active = true
}

// Stop ends the effect.
func (s *BeatShader) Stop() { s.active = false }

// Toggle calls Stop if the effect is active, and Start if it isn't.
func (s *BeatShader) Toggle() {
	if s.active {
		s.Stop()
	} else {
		s.Start()
	}
}

// IsActive reports whether the effect has started and was not stopped.
func (s *BeatShader) IsActive() bool { return s.active }

// Render implements [ghostplay.Shader]. It does nothing while the object is invisible or outside the
// camera frame, but the beat goes on.
func (s *BeatShader) Render(ctx ghostplay.SceneObjectContext, objRect ghostplay.Rect, inCamera bool) {
	if !s.active || !inCamera || !ctx.IsVisible() {
		return
	}
	// The frame can have started before Start was called.
	brightness := s.brightness(max(ctx.FrameStart().Sub(s.start), 0))
	canv := ctx.Canvas()
	for x, y := range objRect.Intersect(canv.Rect()).Points() {
		if zpx := canv.ZPixel(x, y); zpx.Px.Char != ' ' {
			canv.DrawPixel(zpx.Px.WithLighterFg(brightness), x, y, zpx.Z)
		}
	}
}

// brightness returns how much lighter the object is at the given time since the start, from 0 to 1.
func (s *BeatShader) brightness(elapsed time.Duration) float32 {
	n := len(s.levels)
	i := min(int(elapsed%s.duration/beatWindow), n-1)
	level := s.levels[i]

	// The threshold is calculated from the windows before the current one, also those before the sound
	// started over. At the start there are none, and the threshold is 0.
	to := int(elapsed/s.duration)*n + i
	from := max(to-int(s.opts.ThresholdTail/beatWindow), 0)
	sum := func(windows int) float64 { return float64(windows/n)*s.squares[n] + s.squares[windows%n] }
	threshold := 0.0
	if to > from {
		// Rounding can make the difference negative.
		threshold = math.Sqrt(max(sum(to)-sum(from), 0)/float64(to-from)) * float64(s.opts.ThresholdGain)
	}

	switch beat := level >= threshold; {
	case s.opts.Smoothing == BeatSmoothBoth:
		return float32(level)
	case s.opts.Smoothing == BeatSmoothUp && beat:
		return float32(level)
	case s.opts.Smoothing == BeatSmoothDown && !beat:
		return float32(level)
	case beat:
		return 1
	default:
		return 0
	}
}
