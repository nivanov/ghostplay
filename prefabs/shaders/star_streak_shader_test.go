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

var starColors = []ghostplay.Color{ghostplay.NewColor(200, 200, 200)}

// findStars returns the positions of all pixels with the given character.
func findStars(c *ghostplay.Canvas, char rune) []ghostplay.Int2 {
	var pts []ghostplay.Int2
	for x, y := range c.Rect().Points() {
		if c.ZPixel(x, y).Px.Char == char {
			pts = append(pts, ghostplay.Int2{X: x, Y: y})
		}
	}
	return pts
}

func TestStarStreakShaderLife(t *testing.T) {
	// The only star starts at one position, and its color shows the step of its life.
	steps := map[uint8]int{150: 0, 100: 1, 50: 2, 0: 3}
	tests := []struct {
		name   string
		start  ghostplay.Int2
		dx, dy float32
		path   []ghostplay.Int2 // By number of frames since the start.
	}{
		{"right", ghostplay.Int2{X: 0, Y: 0}, 0.5, 0, []ghostplay.Int2{{X: 0, Y: 0}, {X: 1, Y: 0}, {X: 1, Y: 0}, {X: 2, Y: 0}}},
		{"left", ghostplay.Int2{X: 3, Y: 1}, -0.5, 0, []ghostplay.Int2{{X: 3, Y: 1}, {X: 3, Y: 1}, {X: 2, Y: 1}, {X: 2, Y: 1}}},
		{"down", ghostplay.Int2{X: 2, Y: 0}, 0, 0.25, []ghostplay.Int2{{X: 2, Y: 0}, {X: 2, Y: 0}, {X: 2, Y: 1}, {X: 2, Y: 1}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sh := NewStarStreakShader(StarStreakOptions{
				Bg:        ghostplay.NewColor(0, 0, 0),
				Streaks:   []StarStreak{{Char: '*', Colors: starColors, Ratio: 1.0 / 8, Steps: 4, DX: tt.dx, DY: tt.dy, Z: 5}},
				AutoStart: true,
			})
			ctx := &testContext{}
			prev, age := 3, 0
			for frame := range 200 {
				ctx.draw(slidePx)
				sh.Render(ctx, ghostplay.NewRect(tt.start.X, tt.start.Y, ghostplay.MustDim(1, 1)), true)
				got := findStars(ctx.canvas, '*')
				if len(got) != 1 {
					t.Fatalf("frame %d: got %d stars, want 1", frame, len(got))
				}
				zpx := ctx.canvas.ZPixel(got[0].X, got[0].Y)
				step, ok := steps[zpx.Px.Fg.R]
				if !ok || zpx.Z != 5 {
					t.Fatalf("frame %d: got %v", frame, zpx)
				}
				if bg, _ := zpx.Px.Bg(); bg != ghostplay.NewColor(120, 120, 120) {
					t.Fatalf("frame %d: background is %v, want the one of the object", frame, bg)
				}
				if prev == 3 {
					age = 0
				} else {
					age++
					if step != prev+1 {
						t.Fatalf("frame %d: step %d after %d", frame, step, prev)
					}
				}
				if got[0] != tt.path[age] {
					t.Fatalf("frame %d: star is at %v after %d frames, want %v", frame, got[0], age, tt.path[age])
				}
				prev = step
			}
		})
	}
}

func TestStarStreakShaderCount(t *testing.T) {
	// The first two are the same, but each of them has its own stars.
	same := StarStreak{Char: '.', Colors: starColors, Ratio: 0.04, Steps: 10, DX: -1}
	sh := NewStarStreakShader(StarStreakOptions{
		EntireFrame: true,
		Streaks:     []StarStreak{same, same, {Char: '_', Colors: starColors, Ratio: 0.0005, Steps: 3}, {Char: 'x', Colors: starColors, Steps: 1}},
		AutoStart:   true,
	})
	ctx := &testContext{}
	for range 30 {
		ctx.canvas = ghostplay.NewCanvas(ghostplay.MustDim(100, 50), bgPx)
		ctx.camera = ctx.canvas.Rect()
		sh.Render(ctx, ghostplay.Rect{}, false)
		for i, want := range []int{200, 200, 3, 0} { // 2.5 is rounded up.
			if got := len(sh.stars[i]); got != want {
				t.Fatalf("streak %d: got %d stars, want %d", i, got, want)
			}
		}
	}
}

func TestStarStreakShaderArea(t *testing.T) {
	all := ghostplay.NewRect(0, 0, ghostplay.MustDim(4, 2))
	left := func(x, _ int) bool { return x < 2 }
	none := func(_, _ int) bool { return false }
	tests := []struct {
		name     string
		opts     StarStreakOptions
		z        int
		rect     ghostplay.Rect
		inCamera bool
		hidden   bool
		want     func(x, y int) bool
	}{
		{"object", StarStreakOptions{}, 1, ghostplay.NewRect(1, 1, ghostplay.MustDim(2, 1)), true, false,
			func(x, y int) bool { return (x == 1 || x == 2) && y == 1 }},
		{"partly outside of the canvas", StarStreakOptions{}, 1, ghostplay.NewRect(-1, -1, ghostplay.MustDim(3, 9)), true, false, left},
		{"camera frame", StarStreakOptions{EntireFrame: true}, 1, ghostplay.Rect{}, false, true, left},
		{"outside camera", StarStreakOptions{}, 1, all, false, false, none},
		{"invisible", StarStreakOptions{}, 1, all, true, true, none},
		{"empty object", StarStreakOptions{}, 1, ghostplay.Rect{}, true, false, none},
		{"behind the object", StarStreakOptions{}, 0, all, true, false, none},
		{"skip", StarStreakOptions{
			Skip: func(zpx ghostplay.ZPixel, x, y int) bool {
				return zpx.Px == slidePx && zpx.Z == 1 && (x != 3 || y != 1)
			},
		}, 1, all, true, false, func(x, y int) bool { return x == 3 && y == 1 }},
		{"skip all", StarStreakOptions{
			Skip: func(ghostplay.ZPixel, int, int) bool { return true },
		}, 1, all, true, false, none},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opts := tt.opts
			opts.Streaks = []StarStreak{{Char: '*', Colors: starColors, Ratio: 1, Steps: 1, Z: tt.z}}
			opts.AutoStart = true
			sh := NewStarStreakShader(opts)
			ctx := &testContext{hidden: tt.hidden}
			seen := map[ghostplay.Int2]bool{}
			for range 100 { // Enough to have a star at each possible position.
				ctx.draw(slidePx)
				sh.Render(ctx, tt.rect, tt.inCamera)
				for _, p := range findStars(ctx.canvas, '*') {
					seen[p] = true
				}
			}
			for x, y := range all.Points() {
				if got, want := seen[ghostplay.Int2{X: x, Y: y}], tt.want(x, y); got != want {
					t.Errorf("(%d,%d): star = %t, want %t", x, y, got, want)
				}
			}
		})
	}
}

func TestStarStreakShaderSetStreaks(t *testing.T) {
	streak := func(char rune) StarStreak {
		return StarStreak{Char: char, Colors: starColors, Ratio: 1, Steps: 100, Z: 1}
	}
	sh := NewStarStreakShader(StarStreakOptions{EntireFrame: true, Streaks: []StarStreak{streak('a')}})
	ctx := &testContext{}
	check := func(wantA, wantB bool) {
		t.Helper()
		ctx.draw(bgPx)
		sh.Render(ctx, ghostplay.Rect{}, true)
		a, b := len(findStars(ctx.canvas, 'a')) > 0, len(findStars(ctx.canvas, 'b')) > 0
		if a != wantA || b != wantB {
			t.Errorf("got stars a = %t, b = %t, want %t, %t", a, b, wantA, wantB)
		}
	}
	check(false, false) // Not started.
	sh.Start()
	check(true, false)
	sh.SetStreaks([]StarStreak{streak('b')})
	check(false, true)
	if got := sh.Streaks(); len(got) != 1 || got[0].Char != 'b' {
		t.Errorf("Streaks = %v", got)
	}
	sh.Stop()
	check(false, false)
}

func TestStarStreakShaderDuration(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		finished := 0
		sh := NewStarStreakShader(StarStreakOptions{
			Streaks:   []StarStreak{{Char: '*', Colors: starColors, Ratio: 1, Steps: 5, Z: 1}},
			AutoStart: true,
			Duration:  time.Second,
			OnFinish:  func(ghostplay.SceneObjectContext) { finished++ },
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
			if got, want := len(findStars(ctx.canvas, '*')) > 0, wantActive && !ctx.hidden; got != want {
				t.Errorf("stars = %t, want %t", got, want)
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
		check(time.Second, true, 1)
		sh.Start() // The duration starts again.
		check(time.Second, true, 1)
		ctx.hidden = true
		check(time.Hour, true, 1)
		ctx.hidden = false
		check(0, false, 2)
	})
}

func TestStarStreakShaderPanics(t *testing.T) {
	ok := StarStreak{Char: '*', Colors: starColors, Ratio: 1, Steps: 1}
	with := func(change func(*StarStreak)) StarStreakOptions {
		bad := ok
		change(&bad)
		return StarStreakOptions{Streaks: []StarStreak{ok, bad}}
	}
	tests := map[string]StarStreakOptions{
		"no streaks":     {},
		"no colors":      with(func(s *StarStreak) { s.Colors = nil }),
		"negative ratio": with(func(s *StarStreak) { s.Ratio = -0.1 }),
		"large ratio":    with(func(s *StarStreak) { s.Ratio = 1.1 }),
		"NaN ratio":      with(func(s *StarStreak) { s.Ratio = float32(math.NaN()) }),
		"no steps":       with(func(s *StarStreak) { s.Steps = 0 }),
		"short duration": {Streaks: []StarStreak{ok}, Duration: ghostplay.FrameTime},
	}
	for name, opts := range tests {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Error("no panic")
				}
			}()
			NewStarStreakShader(opts)
		})
	}
}
