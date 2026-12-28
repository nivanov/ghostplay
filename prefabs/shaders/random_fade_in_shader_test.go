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

var randomFadePx = ghostplay.NewPixelBg('~', ghostplay.NewColor(200, 100, 0), ghostplay.NewColor(0, 40, 80)).WithTag(7)

// randomFadeIn returns options for 4 frames on which all characters are random.
func randomFadeIn(keyFrame int) RandomFadeInOptions {
	return RandomFadeInOptions{
		DurationShaderOptions: ghostplay.DurationShaderOptions{
			Duration:  4 * ghostplay.FrameTime,
			BgPx:      bgPx,
			AutoStart: true,
			Balance:   func(_, _ int) float32 { return 0 },
		},
		KeyFrame: keyFrame,
	}
}

// drawLarge draws a 40x20 canvas filled with px, so that two random sets of characters are
// practically never the same.
func (c *testContext) drawLarge(px ghostplay.Pixel) {
	c.draw(px)
	c.canvas = ghostplay.NewCanvas(ghostplay.MustDim(40, 20), bgPx)
	c.canvas.FillRect(c.canvas.Rect(), 1, ghostplay.SolidPixel(px))
	c.camera = c.canvas.Rect()
}

func runes(c *ghostplay.Canvas, r ghostplay.Rect) []rune {
	var chs []rune
	for x, y := range r.Points() {
		chs = append(chs, c.ZPixel(x, y).Px.Char)
	}
	return chs
}

func TestRandomFadeInShaderPixels(t *testing.T) {
	finished := 0
	opts := randomFadeIn(1)
	opts.Balance = nil
	opts.OnFinish = func(ghostplay.SceneObjectContext) { finished++ }
	sh := NewRandomFadeInShader(opts)
	want := []struct {
		fg, bg ghostplay.Color
		real   int // Percentage of real characters.
	}{
		{ghostplay.NewColor(0, 100, 200), ghostplay.NewColor(80, 0, 0), 0},
		{ghostplay.NewColor(50, 100, 150), ghostplay.NewColor(60, 10, 20), 25},
		{ghostplay.NewColor(100, 100, 100), ghostplay.NewColor(40, 20, 40), 50},
		{ghostplay.NewColor(150, 100, 50), ghostplay.NewColor(20, 30, 60), 75},
		{randomFadePx.Fg, ghostplay.NewColor(0, 40, 80), 100}, // Finished.
	}
	ctx := &testContext{}
	for i, want := range want {
		ctx.drawLarge(randomFadePx)
		sh.Render(ctx, ctx.canvas.Rect(), true)
		same := 0
		for x, y := range ctx.canvas.Rect().Points() {
			zpx := ctx.canvas.ZPixel(x, y)
			ch := zpx.Px.Char
			if ch == '~' {
				same++
			} else if !slices.Contains(fadeInChars, ch) {
				t.Fatalf("frame %d: unexpected character %q", i, ch)
			}
			if px := ghostplay.NewPixelBg(ch, want.fg, want.bg).WithTag(7); zpx != (ghostplay.ZPixel{Px: px, Z: 1}) {
				t.Fatalf("frame %d: got %v, want %v", i, zpx, px)
			}
		}
		// 10% is more than 5 standard deviations for 800 pixels.
		if got := same * 100 / 800; got < want.real-10 || got > want.real+10 {
			t.Errorf("frame %d: %d%% real characters, want about %d%%", i, got, want.real)
		}
	}
	if finished != 1 || sh.IsActive() {
		t.Errorf("OnFinish was called %d times, want 1. Active: %t", finished, sh.IsActive())
	}
}

func TestRandomFadeInShaderKeyFrame(t *testing.T) {
	opts := randomFadeIn(3)
	opts.Duration = 100 * ghostplay.FrameTime
	sh := NewRandomFadeInShader(opts)
	ctx := &testContext{}
	var prev []rune
	for frame := 1; frame <= 7; frame++ {
		// The object moves. The characters move with it.
		ctx.drawLarge(randomFadePx)
		r := ghostplay.NewRect(frame, 0, ghostplay.MustDim(20, 20))
		sh.Render(ctx, r, true)
		got := runes(ctx.canvas, r)
		if same, want := slices.Equal(got, prev), frame != 1 && frame%3 != 0; same != want {
			t.Errorf("frame %d: same characters = %t, want %t", frame, same, want)
		}
		prev = got
	}

	// A restart needs new characters, also between key frames.
	sh.Start()
	ctx.drawLarge(randomFadePx) // Frame 8.
	r := ghostplay.NewRect(0, 0, ghostplay.MustDim(20, 20))
	sh.Render(ctx, r, true)
	if slices.Equal(runes(ctx.canvas, r), prev) {
		t.Error("Start should pick new characters")
	}

	// A new size, partly outside of the canvas.
	ctx.frame = 9
	ctx.drawLarge(randomFadePx) // Frame 10.
	sh.Render(ctx, ghostplay.NewRect(-5, -5, ghostplay.MustDim(100, 100)), true)
	if slices.Contains(runes(ctx.canvas, ctx.canvas.Rect()), '~') {
		t.Error("all characters should be random")
	}
}

func TestRandomFadeInShaderArea(t *testing.T) {
	sp := randomFadePx.WithChar(' ')
	tests := []struct {
		name     string
		px       ghostplay.Pixel
		set      func(o *RandomFadeInOptions)
		rect     ghostplay.Rect
		inCamera bool
		random   bool // Whether the character at 0,0 is random.
		faded    bool // Whether the colors at 0,0 are those of the background.
	}{
		{"object", randomFadePx, nil, ghostplay.NewRect(0, 0, ghostplay.MustDim(4, 2)), true, true, true},
		{"outside camera", randomFadePx, nil, ghostplay.NewRect(0, 0, ghostplay.MustDim(4, 2)), false, false, false},
		{"camera frame", randomFadePx, func(o *RandomFadeInOptions) { o.EntireFrame = true }, ghostplay.Rect{}, false, true, true},
		{"space", sp, nil, ghostplay.NewRect(0, 0, ghostplay.MustDim(4, 2)), true, true, true},
		{"skip spaces", sp, func(o *RandomFadeInOptions) { o.SkipSpaces = true }, ghostplay.NewRect(0, 0, ghostplay.MustDim(4, 2)), true, false, true},
		{"skip", randomFadePx, func(o *RandomFadeInOptions) {
			o.Skip = func(_ ghostplay.ZPixel, x, y int) bool { return x == 0 && y == 0 }
		}, ghostplay.NewRect(0, 0, ghostplay.MustDim(4, 2)), true, false, false},
		{"final color", randomFadePx.WithFg(bgPx.Fg), nil, ghostplay.NewRect(0, 0, ghostplay.MustDim(4, 2)), true, false, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opts := randomFadeIn(1)
			if tt.set != nil {
				tt.set(&opts)
			}
			ctx := &testContext{}
			ctx.draw(tt.px)
			NewRandomFadeInShader(opts).Render(ctx, tt.rect, tt.inCamera)
			got := ctx.canvas.ZPixel(0, 0).Px
			if random := got.Char != tt.px.Char; random != tt.random {
				t.Errorf("got %q, want random = %t", got.Char, tt.random)
			}
			want := tt.px
			if tt.faded {
				bg, _ := bgPx.Bg()
				want = want.WithFg(bgPx.Fg).WithBg(bg)
			}
			if got.WithChar(want.Char) != want {
				t.Errorf("got colors of %v, want %v", got, want)
			}
		})
	}
}

func TestNewRandomFadeInShaderPanics(t *testing.T) {
	for _, keyFrame := range []int{0, -1} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("key frame %d should panic", keyFrame)
				}
			}()
			NewRandomFadeInShader(randomFadeIn(keyFrame))
		}()
	}
}
