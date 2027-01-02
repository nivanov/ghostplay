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

func TestRGB(t *testing.T) {
	a, b := RGB{0.5, 0.25, 1}, RGB{0.5, 1, 0}
	tests := []struct {
		name      string
		got, want RGB
	}{
		{"add", a.Add(b), RGB{1, 1.25, 1}},
		{"mul", a.Mul(b), RGB{0.25, 0.25, 0}},
		{"scale", a.Scale(2), RGB{1, 0.5, 2}},
		{"mix", a.Mix(b, 0.5), RGB{0.5, 0.625, 0.5}},
		{"limit", a.Limit(0.5), RGB{0.5, 0.25, 0.5}},
		{"of a color", ToRGB(gp.NewColor(255, 0, 51)), RGB{1, 0, 0.2}},
		{"background", BgOf(gp.NewPixelBg('x', gp.ColorBlack, gp.ColorWhite)), RGB{1, 1, 1}},
		{"no background", BgOf(gp.NewPixel('x', gp.ColorWhite)), RGB{}},
	}
	for _, tt := range tests {
		if tt.got != tt.want {
			t.Errorf("%s: got %v, want %v", tt.name, tt.got, tt.want)
		}
	}
}

func TestRGBColor(t *testing.T) {
	if got := (RGB{-1, 0.5, 7}).Color(); got != gp.NewColor(0, 128, 255) {
		t.Errorf("got %v", got)
	}
	seen := map[gp.Color]bool{}
	for i := range 1000 {
		seen[RGB{R: float32(i) / 999}.Color()] = true
	}
	if len(seen) != 65 { // 0, 4 ... 252 and 255.
		t.Errorf("%d different colors, want 65", len(seen))
	}
}

func TestShade(t *testing.T) {
	red, blue := RGB{R: 1}, RGB{B: 1}
	px := Shade(gp.NewPixel('x', gp.ColorWhite), red, blue)
	if px != gp.NewPixelBg('x', red.Color(), blue.Color()) {
		t.Errorf("got %v", px)
	}
	px = Shade(gp.NewPixel(' ', gp.ColorWhite), red, blue)
	if px != gp.NewPixelBg(' ', gp.ColorWhite, blue.Color()) {
		t.Errorf("space: got %v", px)
	}
}

func TestGradient(t *testing.T) {
	r, g, b := gp.NewColor(255, 0, 0), gp.NewColor(0, 255, 0), gp.NewColor(0, 0, 255)
	tests := []struct {
		colors []gp.Color
		pos    float32
		want   gp.Color
	}{
		{[]gp.Color{r}, 0.7, r},
		{[]gp.Color{r, g, b}, -1, r},
		{[]gp.Color{r, g, b}, 0, r},
		{[]gp.Color{r, g, b}, 0.25, gp.NewColor(128, 128, 0)},
		{[]gp.Color{r, g, b}, 0.5, g},
		{[]gp.Color{r, g, b}, 1, b},
		{[]gp.Color{r, g, b}, 3, b},
	}
	for _, tt := range tests {
		if got := Gradient(tt.colors, tt.pos); got != tt.want {
			t.Errorf("%v at %v: got %v, want %v", tt.colors, tt.pos, got, tt.want)
		}
	}
	wantPanic(t, "no colors", func() { Gradient(nil, 0) })
}

// wantPanic checks that f panics.
func wantPanic(t *testing.T, name string, f func()) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Errorf("%s: no panic", name)
		}
	}()
	f()
}

func TestNoise(t *testing.T) {
	seen := map[float32]bool{}
	sum := float32(0)
	for y := -20; y < 20; y++ {
		for x := -20; x < 20; x++ {
			h := Hash(x, y)
			if h < 0 || h > 1 || h != Hash(x, y) {
				t.Fatalf("hash of (%d,%d) is %v", x, y, h)
			}
			if n := Noise(float32(x), float32(y)); n != h {
				t.Errorf("noise at (%d,%d) is %v, want %v", x, y, n, h)
			}
			if a, b := Noise(float32(x)+0.5, 0.5), Noise(float32(x)+0.51, 0.5); max(a-b, b-a) > 0.05 {
				t.Errorf("noise jumps from %v to %v", a, b)
			}
			seen[h] = true
			sum += h
		}
	}
	if avg := sum / 1600; len(seen) < 1200 || avg < 0.45 || avg > 0.55 {
		t.Errorf("%d different numbers with the average %v", len(seen), avg)
	}
}
