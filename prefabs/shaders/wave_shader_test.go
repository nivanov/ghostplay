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

	gp "github.com/nivanov/ghostplay"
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

// newColumns returns a context with another character in each column.
func newColumns() *testContext {
	c := &testContext{canvas: gp.NewCanvas(gp.MustDim(60, 20), bgPx)}
	c.camera = c.canvas.Rect()
	for x, y := range c.canvas.Rect().Points() {
		c.canvas.DrawPixel(gp.NewPixelBg('0'+rune(x), gp.ColorBlack, gp.ColorBlack), x, y, 1+x%2)
	}
	return c
}

func TestWaves(t *testing.T) {
	var w Waves
	w.Add(0, 0, 10, RGB{}, 0, 2)
	w.Shake(3)
	w.Shake(1) // It already shakes for longer.
	for i, want := range []struct{ waves, shake int }{{1, 2}, {0, 1}, {0, 0}, {0, 0}} {
		if w.Update(); len(w.waves) != want.waves || w.shake != want.shake {
			t.Errorf("frame %d: %d waves, shakes for %d frames, want %v", i, len(w.waves), w.shake, want)
		}
	}
	w.Add(0, 0, 10, RGB{}, 0, 2)
	w.Shake(3)
	if w.Clear(); len(w.waves) != 0 || w.shake != 0 {
		t.Error("Clear leaves something")
	}
	wantPanic(t, "life", func() { w.Add(0, 0, 10, RGB{}, 0, 0) })
}

func TestWaveShader(t *testing.T) {
	isSkipped := func(_ gp.ZPixel, x, _ int) bool { return x >= 50 }
	const row = 10
	tests := []struct {
		name            string
		start           func(w *Waves)
		isMoved, hasLit bool
	}{
		{"nothing", func(*Waves) {}, false, false},
		{"light", func(w *Waves) { w.Add(30, row+0.5, 30, RGB{R: 1}, 0, 4) }, false, true},
		{"push", func(w *Waves) { w.Add(30, row+0.5, 30, RGB{}, 3, 4) }, true, false},
		{"shake", func(w *Waves) { w.Shake(10) }, true, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var w Waves
			tt.start(&w)
			ctx := newColumns()
			NewWaveShader(WaveOptions{Waves: &w, Skip: isSkipped}).Render(ctx, gp.Rect{}, false)
			isMoved, hasLit := false, false
			for x, y := range ctx.canvas.Rect().Points() {
				zpx := ctx.canvas.ZPixel(x, y)
				bg, _ := zpx.Px.Bg()
				from := int(zpx.Px.Char - '0')
				isMoved, hasLit = isMoved || from != x, hasLit || bg != gp.ColorBlack
				if zpx.Z != 1+x%2 {
					t.Fatalf("(%d,%d): the z-index has changed", x, y)
				}
				if x >= 50 && (from != x || bg != gp.ColorBlack) || x < 50 && from >= 50 {
					t.Fatalf("(%d,%d): a skipped pixel was used", x, y)
				}
			}
			if isMoved != tt.isMoved || hasLit != tt.hasLit {
				t.Errorf("moved = %t, lit = %t, want %t and %t", isMoved, hasLit, tt.isMoved, tt.hasLit)
			}
		})
	}
	wantPanic(t, "no waves", func() { NewWaveShader(WaveOptions{}) })
}

func TestWavesState(t *testing.T) {
	var ws Waves
	ws.Add(10, 5, 20, RGB{R: 1}, 2, 2)
	ws.Add(0, 0, 9, RGB{}, 0, 1)
	got := slices.Collect(ws.All())
	if want := (Wave{X: 10, Y: 5, Front: 15, Push: 1, Light: RGB{R: 0.5}}); ws.Len() != 2 || got[0] != want {
		t.Errorf("got %v, want %v first", got, want)
	}
	if dx, _, light := ws.At(24, 5); dx <= 0 || light.R <= 0 {
		t.Errorf("at the ring: moved by %v, light %v", dx, light)
	}
	if dx, dy, light := ws.At(10, 5); dx != 0 || dy != 0 || light != (RGB{}) {
		t.Errorf("inside of the ring: moved by %v, %v, light %v", dx, dy, light)
	}
	ws.Update()
	if ws.Len() != 1 {
		t.Errorf("%d waves, want 1", ws.Len())
	}
	ws.Shake(9)
	ws.LimitShake(2)
	ws.Update()
	if !ws.IsShaking() {
		t.Error("the shaking ends too early")
	}
	ws.LimitShake(0)
	if ws.IsShaking() {
		t.Error("the picture still shakes")
	}
}
