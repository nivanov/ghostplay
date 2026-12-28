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
	"slices"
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

// manyColors has so many colors that two random picks of 8 are practically never the same.
var manyColors = func() []ghostplay.Color {
	var cs []ghostplay.Color
	for i := range 1 << 16 {
		cs = append(cs, ghostplay.ColorFromRGB(i<<8|0xFF))
	}
	return cs
}()

func fgs(c *ghostplay.Canvas, r ghostplay.Rect) []ghostplay.Color {
	var cs []ghostplay.Color
	for x, y := range r.Points() {
		cs = append(cs, c.ZPixel(x, y).Px.Fg)
	}
	return cs
}

func TestShimmerShaderKeyFrame(t *testing.T) {
	sh := NewShimmerShader(ShimmerOptions{Colors: manyColors, KeyFrame: 3, AutoStart: true})
	ctx := &testContext{}
	var prev []ghostplay.Color
	for frame := int64(1); frame <= 7; frame++ {
		// The object moves and changes its character. The colors move with it.
		px := ghostplay.NewPixel(rune('a'+frame), ghostplay.ColorBlack)
		ctx.draw(px)
		r := ghostplay.NewRect(int(frame%3), 0, ghostplay.MustDim(2, 2))
		sh.Render(ctx, r, true)
		got := fgs(ctx.canvas, r)
		if same, want := slices.Equal(got, prev), frame != 1 && frame%3 != 0; same != want {
			t.Errorf("frame %d: same colors = %t, want %t", frame, same, want)
		}
		if ch := ctx.canvas.ZPixel(r.X, r.Y).Px.Char; ch != px.Char {
			t.Errorf("frame %d: character = %q, want %q", frame, ch, px.Char)
		}
		prev = got
	}

	// A new size and a restart need new colors.
	ctx.draw(ghostplay.NewPixel('x', ghostplay.ColorBlack)) // Frame 8.
	sh.Render(ctx, ctx.canvas.Rect(), true)
	all := fgs(ctx.canvas, ctx.canvas.Rect())
	if slices.Contains(all, ghostplay.ColorBlack) {
		t.Errorf("some pixels were not changed: %v", all)
	}
	sh.Start()
	sh.Render(ctx, ctx.canvas.Rect(), true)
	if slices.Equal(fgs(ctx.canvas, ctx.canvas.Rect()), all) {
		t.Error("Start should pick new colors")
	}
}

func TestShimmerShaderArea(t *testing.T) {
	c := ghostplay.NewColor(1, 2, 3)
	x := ghostplay.NewPixelBg('x', ghostplay.ColorRed, ghostplay.ColorBlue)
	sp := x.WithChar(' ')
	left := func(x, _ int) bool { return x < 2 }
	tests := []struct {
		name     string
		opts     ShimmerOptions
		px, want ghostplay.Pixel
		rect     ghostplay.Rect
		inCamera bool
		changed  func(x, y int) bool
	}{
		{"character", ShimmerOptions{}, x, x.WithFg(c), ghostplay.NewRect(-1, 0, ghostplay.MustDim(3, 9)), true, left},
		{"space", ShimmerOptions{}, sp, sp.WithBg(c), ghostplay.NewRect(-1, 0, ghostplay.MustDim(3, 9)), true, left},
		{"camera frame", ShimmerOptions{EntireFrame: true}, x, x.WithFg(c), ghostplay.Rect{}, false, left},
		{"outside camera", ShimmerOptions{}, x, x, ghostplay.NewRect(0, 0, ghostplay.MustDim(4, 2)), false, left},
		{"skip", ShimmerOptions{
			Skip: func(zpx ghostplay.ZPixel, x, y int) bool { return zpx.Z == 1 && x == 3 && y == 1 },
		}, x, x.WithFg(c), ghostplay.NewRect(0, 0, ghostplay.MustDim(4, 2)), true, func(x, y int) bool { return x != 3 || y != 1 }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opts := tt.opts
			opts.Colors, opts.KeyFrame, opts.AutoStart = []ghostplay.Color{c}, 1, true
			ctx := &testContext{hidden: opts.EntireFrame}
			ctx.draw(tt.px)
			NewShimmerShader(opts).Render(ctx, tt.rect, tt.inCamera)
			for x, y := range ctx.canvas.Rect().Points() {
				want := ghostplay.ZPixel{Px: tt.px, Z: 1}
				if tt.changed(x, y) {
					want.Px = tt.want
				}
				if got := ctx.canvas.ZPixel(x, y); got != want {
					t.Errorf("(%d,%d): got %v, want %v", x, y, got, want)
				}
			}
		})
	}
}

func TestShimmerShaderDuration(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		finished := 0
		sh := NewShimmerShader(ShimmerOptions{
			Colors: manyColors, KeyFrame: 1, AutoStart: true, Duration: time.Second,
			OnFinish: func(ghostplay.SceneObjectContext) { finished++ },
		})
		ctx := &testContext{}
		check := func(wait time.Duration, wantActive bool, wantFinished int) {
			t.Helper()
			time.Sleep(wait)
			ctx.draw(bgPx)
			sh.Render(ctx, ctx.canvas.Rect(), true)
			if sh.IsActive() != wantActive || finished != wantFinished {
				t.Errorf("IsActive = %t, finished = %d, want %t, %d", sh.IsActive(), finished, wantActive, wantFinished)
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

		sh.Start()
		check(0, true, 1)
		ctx.hidden = true
		check(time.Hour, true, 1)
		ctx.hidden = false
		check(0, false, 2)

		sh.SetDuration(0)
		sh.Start()
		check(0, true, 2)
		check(1000*time.Hour, true, 2)
	})
}

func TestShimmerShaderPanics(t *testing.T) {
	tests := map[string]ShimmerOptions{
		"no colors":      {KeyFrame: 1},
		"no key frame":   {Colors: manyColors},
		"short duration": {Colors: manyColors, KeyFrame: 1, Duration: ghostplay.FrameTime},
	}
	for name, opts := range tests {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Error("no panic")
				}
			}()
			NewShimmerShader(opts)
		})
	}
}
