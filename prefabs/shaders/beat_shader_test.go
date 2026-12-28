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
	"bytes"
	"encoding/binary"
	"math"
	"testing"
	"testing/fstest"
	"testing/synctest"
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

// newBeatSound returns a mono sound with the given samples, from -1 to 1.
func newBeatSound(t *testing.T, rate int, samples ...float64) *ghostplay.Sound {
	t.Helper()
	size := len(samples) * 2
	var b bytes.Buffer
	b.WriteString("RIFF")
	binary.Write(&b, binary.LittleEndian, uint32(36+size))
	b.WriteString("WAVEfmt ")
	for _, v := range []any{uint32(16), uint16(1), uint16(1), uint32(rate), uint32(rate * 2), uint16(2), uint16(16)} {
		binary.Write(&b, binary.LittleEndian, v)
	}
	b.WriteString("data")
	binary.Write(&b, binary.LittleEndian, uint32(size))
	for _, v := range samples {
		binary.Write(&b, binary.LittleEndian, int16(v*(1<<15-1)))
	}
	snd, err := ghostplay.LoadSound(fstest.MapFS{"beat.wav": {Data: b.Bytes()}}, "beat.wav")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(snd.Close)
	return snd
}

// repeat returns n copies of each value.
func repeat(n int, values ...float64) []float64 {
	var all []float64
	for _, v := range values {
		for range n {
			all = append(all, v)
		}
	}
	return all
}

func nearly(a, b float64) bool { return math.Abs(a-b) < 0.001 }

func TestBeatShaderLevels(t *testing.T) {
	alternating := repeat(10, 0, 0.5, 0)
	for i := range 10 { // The average of the last window is 0.25.
		alternating[20+i] = 0.5 * float64(i%2)
	}
	tests := []struct {
		name    string
		rate    int
		samples []float64
		want    []float64
	}{
		{"negative samples", 1000, repeat(10, -0.5, 0, 0.5, 0.25), []float64{0, 0.5, 1, 0.75}},
		{"average", 1000, alternating, []float64{0, 1, 0.5}},
		{"silence", 1000, repeat(10, 0, 0), []float64{0, 0}},
		{"constant", 1000, repeat(10, 0.5, 0.5), []float64{0, 0}},
		{"short", 1000, []float64{0.5}, []float64{0}},
		// The last window has 2 samples.
		{"incomplete window", 1000, append(repeat(10, 0, 1), 0.5, 0.5), []float64{0, 1, 0.5}},
		// A window has 10.5 samples, so the windows start at 0, 10.5, 21, 31.5.
		{"other rate", 1050, append(repeat(21, 0, 1), 0.5), []float64{0, 0, 1, 1, 0.5}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := soundLevels(newBeatSound(t, tt.rate, tt.samples...))
			ok := len(got) == len(tt.want)
			for i := range min(len(got), len(tt.want)) {
				ok = ok && nearly(got[i], tt.want[i])
			}
			if !ok {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestBeatShaderBrightness(t *testing.T) {
	// The levels are 0.6, 0, 1, 0.8, 0.5. With a tail of 2 windows the thresholds are 0, 0.6,
	// 0.42, 0.71, 0.91, and when the sound starts over 0.67, 0.55, 0.42, 0.71, 0.91.
	snd := newBeatSound(t, 1000, repeat(10, 0.6, 0, 1, 0.8, 0.5)...)
	tests := []struct {
		name string
		opts BeatOptions
		want []float64
	}{
		{"up", BeatOptions{}, []float64{0.6, 0, 1, 0.8, 0, 0, 0, 1, 0.8, 0}},
		{"down", BeatOptions{Smoothing: BeatSmoothDown}, []float64{1, 0, 1, 1, 0.5, 0.6, 0, 1, 1, 0.5}},
		{"both", BeatOptions{Smoothing: BeatSmoothBoth}, []float64{0.6, 0, 1, 0.8, 0.5, 0.6, 0, 1, 0.8, 0.5}},
		{"none", BeatOptions{Smoothing: BeatSmoothNone}, []float64{1, 0, 1, 1, 0, 0, 0, 1, 1, 0}},
		{"gain", BeatOptions{Smoothing: BeatSmoothNone, ThresholdGain: 0.5}, []float64{1, 0, 1, 1, 1, 1, 0, 1, 1, 1}},
		// All windows since the start: 0, 0.6, 0.42, 0.67, 0.71, 0.67, 0.66, 0.61, 0.67, 0.68.
		{"long tail", BeatOptions{Smoothing: BeatSmoothNone, ThresholdTail: time.Hour}, []float64{1, 0, 1, 1, 0, 0, 0, 1, 1, 0}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opts := tt.opts
			if opts.ThresholdTail == 0 {
				opts.ThresholdTail = 20 * time.Millisecond
			}
			sh := NewBeatShader(snd, opts)
			for i, want := range tt.want {
				at := time.Duration(i)*beatWindow + 3*time.Millisecond
				if got := sh.brightness(at); !nearly(float64(got), want) {
					t.Errorf("%v: got %v, want %v", at, got, want)
				}
			}
		})
	}
}

// beatContext is a context with the time of the frame.
type beatContext struct{ testContext }

func (c *beatContext) FrameStart() time.Time { return time.Now() }

func TestBeatShaderRender(t *testing.T) {
	// 1 s with the level 1, then 1 s with 0.5, then 1 s with 0.
	snd := newBeatSound(t, 1000, repeat(1000, 1, 0.5, 0)...)
	synctest.Test(t, func(t *testing.T) {
		sh := NewBeatShader(nil, BeatOptions{Smoothing: BeatSmoothBoth})
		ctx := &beatContext{}
		px := ghostplay.NewPixelBg('x', ghostplay.NewColor(55, 155, 255), ghostplay.ColorBlue).WithTag(7)
		rect := ghostplay.NewRect(-1, 0, ghostplay.MustDim(3, 9)) // The left half is on the canvas.
		check := func(name string, px, want ghostplay.Pixel, inCamera bool) {
			t.Helper()
			ctx.draw(px)
			sh.Render(ctx, rect, inCamera)
			for x, y := range ctx.canvas.Rect().Points() {
				want := ghostplay.ZPixel{Px: want, Z: 1}
				if x >= 2 {
					want.Px = px
				}
				if got := ctx.canvas.ZPixel(x, y); got != want {
					t.Errorf("%s, (%d,%d): got %v, want %v", name, x, y, got, want)
				}
			}
		}
		white, half := px.WithFg(ghostplay.ColorWhite), px.WithFg(ghostplay.NewColor(155, 205, 255))

		check("no sound", px, px, true)
		sh.SetSound(snd)
		check("not started", px, px, true)
		time.Sleep(time.Hour)
		sh.Toggle()
		check("start", px, white, true)
		check("space", px.WithChar(' '), px.WithChar(' '), true)
		check("outside camera", px, px, false)
		ctx.hidden = true
		check("invisible", px, px, true)
		time.Sleep(1500 * time.Millisecond)
		ctx.hidden = false
		check("after 1.5 s", px, half, true)
		time.Sleep(time.Second)
		check("after 2.5 s", px, px, true)
		time.Sleep(time.Second)
		check("sound starts over", px, white, true)
		time.Sleep(time.Second)
		check("after 4.5 s", px, half, true)
		sh.Start()
		check("restart", px, white, true)
		sh.Toggle()
		check("stopped", px, px, true)

		sh.Start()
		if !sh.IsActive() {
			t.Error("the shader should be active")
		}
		sh.SetSound(snd)
		if sh.IsActive() {
			t.Error("SetSound should stop the shader")
		}
	})
}

func TestBeatShaderPanics(t *testing.T) {
	for name, f := range map[string]func(){
		"smoothing": func() { NewBeatShader(nil, BeatOptions{Smoothing: 4}) },
		"gain":      func() { NewBeatShader(nil, BeatOptions{ThresholdGain: -1}) },
		"tail":      func() { NewBeatShader(nil, BeatOptions{ThresholdTail: time.Millisecond}) },
		"no sound":  func() { NewBeatShader(nil, BeatOptions{}).Start() },
	} {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Error("no panic")
				}
			}()
			f()
		})
	}
}
