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
	"math"
	"testing"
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

// shaderContext is a [testContext] for calling a shader.
type shaderContext struct {
	testContext
	camera Rect
	hidden bool
}

func (c *shaderContext) CameraFrame() Rect { return c.camera }
func (c *shaderContext) IsVisible() bool   { return !c.hidden }

// newShaderContext returns a context with a 4x2 canvas filled with px at z-index 1. The camera
// frame is the left half.
func newShaderContext(px Pixel) *shaderContext {
	c := NewCanvas(MustDim(4, 2), testBgPx)
	c.FillRect(c.Rect(), 1, SolidPixel(px))
	return &shaderContext{testContext: testContext{canvas: c}, camera: NewRect(0, 0, MustDim(2, 2))}
}

func TestDurationShaderFrames(t *testing.T) {
	ctx := newShaderContext(NewPixel('x', ColorRed))
	finished := 0
	s := NewDurationShader(DurationShaderOptions{
		Duration: 4 * FrameTime,
		BgPx:     testBgPx,
		OnFinish: func(SceneObjectContext) { finished++ },
	})
	frame, frames := -1, -1
	render := func(inCamera bool) {
		frame, frames = -1, -1
		s.RenderPixels(ctx, ctx.canvas.Rect(), inCamera, func(zpx ZPixel, _, _, f, n int) Pixel {
			frame, frames = f, n
			return zpx.Px
		})
	}
	check := func(wantFrame, wantFrames, wantFinished int, wantActive bool) {
		t.Helper()
		if frame != wantFrame || frames != wantFrames || finished != wantFinished || s.IsActive() != wantActive {
			t.Errorf("frame %d of %d, finished = %d, IsActive = %t, want frame %d of %d, %d, %t",
				frame, frames, finished, s.IsActive(), wantFrame, wantFrames, wantFinished, wantActive)
		}
	}

	render(true)
	check(-1, -1, 0, false)
	s.Start()
	for i := range 4 {
		render(true)
		check(i, 4, i/3, i < 3)
	}
	render(true)
	check(-1, -1, 1, false)

	// Paused while the object can't be seen.
	s.Start()
	render(true)
	render(false)
	check(-1, -1, 1, true)
	ctx.hidden = true
	render(true)
	check(-1, -1, 1, true)
	ctx.hidden = false
	render(true)
	check(1, 4, 1, true)

	// Shorter than the time that has passed.
	render(true)
	s.SetDuration(2 * FrameTime)
	render(true)
	check(1, 2, 2, false)

	// OnFinish can start the effect again.
	s.SetOnFinish(func(SceneObjectContext) { s.Start() })
	s.Start()
	render(true)
	render(true)
	check(1, 2, 2, true)
	render(true)
	check(0, 2, 2, true)

	s.SetOnFinish(nil)
	render(true)
	check(1, 2, 2, false)
}

func TestDurationShaderArea(t *testing.T) {
	x, o := NewPixelBg('x', ColorRed, ColorBlue), NewPixelBg('o', ColorRed, ColorBlue)
	tests := []struct {
		name string
		opts DurationShaderOptions
		rect Rect
		want string // Rows of the canvas.
	}{
		{"object", DurationShaderOptions{}, NewRect(1, 0, MustDim(2, 1)), " oox xxx"},
		{"partly outside", DurationShaderOptions{}, NewRect(2, 1, MustDim(9, 9)), " xxx xoo"},
		{"camera frame", DurationShaderOptions{EntireFrame: true}, Rect{}, " oxx oxx"},
		{"skip", DurationShaderOptions{
			Skip: func(zpx ZPixel, x, y int) bool { return zpx.Z == 1 && x == 2 && y == 0 },
		}, NewRect(0, 0, MustDim(4, 2)), " oxo ooo"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := newShaderContext(x)
			for y := range 2 {
				ctx.canvas.DrawPixel(testBgPx, 0, y, 1) // The background is never changed.
			}
			opts := tt.opts
			opts.Duration, opts.BgPx, opts.AutoStart = time.Second, testBgPx, true
			s := NewDurationShader(opts)
			// An invisible object matters only without EntireFrame.
			ctx.hidden = opts.EntireFrame
			s.RenderPixels(ctx, tt.rect, !opts.EntireFrame, func(ZPixel, int, int, int, int) Pixel { return o })
			got := ""
			for x, y := range ctx.canvas.Rect().Points() {
				zpx := ctx.canvas.ZPixel(x, y)
				got += string(zpx.Px.Char)
				if zpx.Z != 1 {
					t.Errorf("z-index at (%d,%d) = %d, want 1", x, y, zpx.Z)
				}
			}
			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestSigmoidBalance(t *testing.T) {
	for _, tt := range []struct {
		frame, frames int
		want          float32
	}{{0, 40, 0}, {19, 40, 0.26894143}, {20, 40, 0.5}, {21, 40, 0.7310586}, {39, 40, 1}, {0, 1, 0.5}, {2, 5, 0.5}} {
		if got := SigmoidBalance(tt.frame, tt.frames); math.Abs(float64(got-tt.want)) > 1e-6 {
			t.Errorf("SigmoidBalance(%d, %d) = %v, want %v", tt.frame, tt.frames, got, tt.want)
		}
	}
}

func TestDurationShaderPanics(t *testing.T) {
	valid := DurationShaderOptions{Duration: time.Second, BgPx: testBgPx}
	balance := func(b float32) func() {
		return func() {
			opts := valid
			opts.Balance = func(int, int) float32 { return b }
			s := NewDurationShader(opts)
			s.Balance(0, 1)
		}
	}
	tests := map[string]func(){
		"no duration":   func() { NewDurationShader(DurationShaderOptions{BgPx: testBgPx}) },
		"no background": func() { NewDurationShader(DurationShaderOptions{Duration: time.Second}) },
		"SetDuration":   func() { s := NewDurationShader(valid); s.SetDuration(FrameTime) },
		"balance < 0":   balance(-0.1),
		"balance > 1":   balance(1.1),
		"balance NaN":   balance(float32(math.NaN())),
	}
	for name, f := range tests {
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
