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
	"math"
	"testing"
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

// sparklePx and sparkleColors differ in the foreground color: 0 for the object and 200 for sparkles.
var (
	sparklePx     = ghostplay.NewPixelBg('x', ghostplay.NewColor(0, 0, 0), ghostplay.ColorBlue).WithTag(7)
	sparkleColors = []ghostplay.Color{ghostplay.NewColor(200, 200, 200)}
)

func TestSparkleShaderSteps(t *testing.T) {
	want := []uint8{50, 100, 150, 200, 150, 100, 50, 0}
	for _, steps := range []int{8, 9} { // An odd number is rounded down.
		sh := NewSparkleShader(SparkleOptions{Colors: sparkleColors, Ratio: 1.0 / 8, Steps: steps, AutoStart: true})
		ctx := &testContext{}
		prev := len(want) - 1
		starts := map[int]bool{}
		for frame := range 1000 {
			// The object moves and changes its character. The sparkle moves with it.
			px := sparklePx.WithChar(rune('a' + frame%5))
			ctx.draw(px)
			x := frame % 4
			sh.Render(ctx, ghostplay.NewRect(x, 1, ghostplay.MustDim(1, 1)), true)
			if len(sh.sparkles) != 1 {
				t.Fatalf("frame %d: got %d sparkles, want 1", frame, len(sh.sparkles))
			}
			step := sh.sparkles[0].step - 1
			if prev == len(want)-1 {
				starts[step] = true
			} else if step != prev+1 {
				t.Fatalf("frame %d: step %d after %d", frame, step, prev)
			}
			prev = step
			for cx, cy := range ctx.canvas.Rect().Points() {
				wantPx := px
				if cx == x && cy == 1 {
					wantPx = px.WithFg(ghostplay.NewColor(want[step], want[step], want[step]))
				}
				if got := ctx.canvas.ZPixel(cx, cy); got != (ghostplay.ZPixel{Px: wantPx, Z: 1}) {
					t.Fatalf("frame %d, step %d, (%d,%d): got %v, want %v", frame, step, cx, cy, got, wantPx)
				}
			}
		}
		if len(starts) != len(want) {
			t.Errorf("sparkles start at the steps %v, want all of 0 to %d", starts, len(want)-1)
		}
	}
}

func TestSparkleShaderCount(t *testing.T) {
	all := ghostplay.NewRect(0, 0, ghostplay.MustDim(100, 50))
	tests := []struct {
		name  string
		ratio float32
		rect  ghostplay.Rect
		want  int
	}{
		{"default", 0, all, 200},
		{"rounded up", 0.0005, all, 3},
		{"all", 1, all, 5000},
		{"small object", 0, ghostplay.NewRect(5, 5, ghostplay.MustDim(10, 3)), 30},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sh := NewSparkleShader(SparkleOptions{Colors: sparkleColors, Ratio: tt.ratio, AutoStart: true})
			ctx := &testContext{}
			for range 50 {
				ctx.canvas = ghostplay.NewCanvas(all.Dim(), bgPx)
				sh.Render(ctx, tt.rect, true)
				used := map[ghostplay.Int2]bool{}
				for _, sp := range sh.sparkles {
					used[sp.pos] = true
				}
				if len(sh.sparkles) != tt.want || len(used) != tt.want {
					t.Fatalf("got %d sparkles at %d positions, want %d", len(sh.sparkles), len(used), tt.want)
				}
			}
		})
	}
}

func TestSparkleShaderArea(t *testing.T) {
	all := ghostplay.NewRect(0, 0, ghostplay.MustDim(4, 2))
	left := func(x, _ int) bool { return x < 2 }
	none := func(_, _ int) bool { return false }
	tests := []struct {
		name     string
		opts     SparkleOptions
		rect     ghostplay.Rect
		inCamera bool
		hidden   bool
		want     func(x, y int) bool
	}{
		{"object", SparkleOptions{}, ghostplay.NewRect(1, 1, ghostplay.MustDim(2, 1)), true, false,
			func(x, y int) bool { return (x == 1 || x == 2) && y == 1 }},
		{"partly outside of the canvas", SparkleOptions{}, ghostplay.NewRect(-1, -1, ghostplay.MustDim(3, 9)), true, false, left},
		{"camera frame", SparkleOptions{EntireFrame: true}, ghostplay.Rect{}, false, true, left},
		{"outside camera", SparkleOptions{}, all, false, false, none},
		{"invisible", SparkleOptions{}, all, true, true, none},
		{"empty object", SparkleOptions{}, ghostplay.Rect{}, true, false, none},
		{"skip", SparkleOptions{
			Skip: func(zpx ghostplay.ZPixel, x, y int) bool {
				return zpx.Px == sparklePx && zpx.Z == 1 && (x != 3 || y != 1)
			},
		}, all, true, false, func(x, y int) bool { return x == 3 && y == 1 }},
		{"skip all", SparkleOptions{
			Skip: func(ghostplay.ZPixel, int, int) bool { return true },
		}, all, true, false, none},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opts := tt.opts
			opts.Colors, opts.Ratio, opts.Steps, opts.AutoStart = sparkleColors, 1, 4, true
			sh := NewSparkleShader(opts)
			ctx := &testContext{hidden: tt.hidden}
			seen := map[ghostplay.Int2]bool{}
			for range 20 { // More than the steps, because the last step has the original color.
				ctx.draw(sparklePx)
				sh.Render(ctx, tt.rect, tt.inCamera)
				for x, y := range all.Points() {
					if ctx.canvas.ZPixel(x, y).Px != sparklePx {
						seen[ghostplay.Int2{X: x, Y: y}] = true
					}
				}
			}
			for x, y := range all.Points() {
				if got, want := seen[ghostplay.Int2{X: x, Y: y}], tt.want(x, y); got != want {
					t.Errorf("(%d,%d): sparkle = %t, want %t", x, y, got, want)
				}
			}
		})
	}
}

func TestSparkleShaderChanges(t *testing.T) {
	// An object that Skip excludes moves in front of the sparkles.
	other := sparklePx.WithChar('o')
	sh := NewSparkleShader(SparkleOptions{
		EntireFrame: true,
		Colors:      sparkleColors,
		Ratio:       1,
		AutoStart:   true,
		Skip:        func(zpx ghostplay.ZPixel, _, _ int) bool { return zpx.Px.Char == 'o' },
	})
	ctx := &testContext{}
	for frame := range 200 {
		px := sparklePx
		if frame%2 == 1 {
			px = other
		}
		ctx.draw(px)
		sh.Render(ctx, ghostplay.Rect{}, true)
		if got := ctx.canvas.ZPixel(0, 0).Px; px == other && got != other {
			t.Fatalf("frame %d: got %v, want %v", frame, got, other)
		}
	}

	// The camera moves to the right half. The sparkles on the left are dropped.
	ctx.draw(sparklePx)
	ctx.camera = ghostplay.NewRect(2, 0, ghostplay.MustDim(2, 2))
	sh.Render(ctx, ghostplay.Rect{}, true)
	if len(sh.sparkles) != 4 {
		t.Errorf("got %d sparkles, want 4", len(sh.sparkles))
	}
	for _, sp := range sh.sparkles {
		if !ctx.camera.Contains(sp.pos.X, sp.pos.Y) {
			t.Errorf("sparkle at %v is outside of the camera frame", sp.pos)
		}
	}
}

func TestSparkleShaderDuration(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		finished := 0
		sh := NewSparkleShader(SparkleOptions{
			Colors: sparkleColors, AutoStart: true, Ratio: 1, Duration: time.Second,
			OnFinish: func(ghostplay.SceneObjectContext) { finished++ },
		})
		ctx := &testContext{}
		check := func(wait time.Duration, wantActive bool, wantFinished int) {
			t.Helper()
			time.Sleep(wait)
			ctx.draw(sparklePx)
			sh.Render(ctx, ctx.canvas.Rect(), true)
			if sh.IsActive() != wantActive || finished != wantFinished {
				t.Errorf("IsActive = %t, finished = %d, want %t, %d", sh.IsActive(), finished, wantActive, wantFinished)
			}
			if got := len(sh.sparkles) > 0; got != wantActive {
				t.Errorf("sparkles = %t, want %t", got, wantActive)
			}
		}
		check(time.Hour, true, 0) // The time before the first frame doesn't count.
		check(time.Second, true, 0)
		check(time.Millisecond, false, 1)
		check(time.Hour, false, 1)

		sh.Toggle()
		check(0, true, 1)
		sh.Toggle()
		check(time.Hour, false, 1) // Stop doesn't call OnFinish.

		sh.SetDuration(0)
		sh.Start()
		check(0, true, 1)
		check(1000*time.Hour, true, 1)
		sh.SetDuration(time.Minute)
		check(0, false, 2)
	})
}

func TestSparkleShaderPanics(t *testing.T) {
	tests := map[string]SparkleOptions{
		"no colors":      {},
		"negative ratio": {Colors: sparkleColors, Ratio: -0.1},
		"large ratio":    {Colors: sparkleColors, Ratio: 1.1},
		"NaN ratio":      {Colors: sparkleColors, Ratio: float32(math.NaN())},
		"one step":       {Colors: sparkleColors, Steps: 1},
		"short duration": {Colors: sparkleColors, Duration: ghostplay.FrameTime},
	}
	for name, opts := range tests {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Error("no panic")
				}
			}()
			NewSparkleShader(opts)
		})
	}
}
