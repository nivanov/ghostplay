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

func TestLightMap(t *testing.T) {
	var m LightMap
	if m.At(0, 0) != (RGB{}) {
		t.Error("an empty map has light")
	}
	m.Reset(gp.NewRect(10, 5, gp.MustDim(21, 11)), RGB{R: 0.5})
	m.Add(20.5, 10.5, 8, RGB{G: 1})
	tests := []struct {
		x, y int
		want RGB
	}{
		{20, 10, RGB{R: 0.5, G: 1}},
		{10, 5, RGB{R: 0.5}},
		{9, 10, RGB{}}, // Outside. It must not read the row above.
		{31, 10, RGB{}},
	}
	for _, tt := range tests {
		if got := m.At(tt.x, tt.y); got != tt.want {
			t.Errorf("(%d,%d): got %v, want %v", tt.x, tt.y, got, tt.want)
		}
	}
	// A row is as high as 2 columns are wide.
	if a, b := m.At(24, 10), m.At(20, 12); a != b || a.G <= 0 || a.G >= 1 {
		t.Errorf("the light is not round: %v and %v", a, b)
	}
	m.Add(0, 0, 3, RGB{B: 1}) // Too far away.
	m.AddAt(10, 5, RGB{B: 1})
	m.AddAt(9, 5, RGB{B: 1})
	for x, y := range m.Area().Points() {
		if want := x == 10 && y == 5; (m.At(x, y).B == 1) != want {
			t.Errorf("(%d,%d) is %v", x, y, m.At(x, y))
		}
	}
	m.Reset(gp.NewRect(0, 0, gp.MustDim(2, 2)), RGB{})
	if m.At(1, 1) != (RGB{}) {
		t.Error("the old light is still there after Reset")
	}
}

func newLitContext() *testContext {
	c := &testContext{canvas: gp.NewCanvas(gp.MustDim(20, 10), bgPx)}
	c.canvas.FillRect(c.canvas.Rect(), 1, gp.SolidPixel(gp.NewPixelBg('x', gp.NewColor(200, 200, 200), gp.NewColor(100, 100, 100))))
	c.camera = gp.NewRect(2, 2, gp.MustDim(40, 40)) // A part of it is outside of the canvas.
	return c
}

func TestLightShader(t *testing.T) {
	if gp.Uses8BitColors() {
		t.Skip("backgrounds have no light")
	}
	ctx := newLitContext()
	ctx.canvas.DrawPixel(ctx.canvas.ZPixel(0, 0).Px, 6, 6, 3) // It glows.
	old := ctx.canvas.ZPixel(0, 0)
	sh := NewLightShader(LightOptions{
		Ambient:  RGB{0.5, 0.5, 0.5},
		Lights:   func(m *LightMap) { m.Add(10.5, 5.5, 4, RGB{R: 9}) },
		MaxLight: 1,
		Area:     func(r gp.Rect) gp.Rect { return gp.NewRect(r.X, r.Y, gp.MustDim(r.Width(), 6)) },
		Skip:     func(_ gp.ZPixel, x, y int) bool { return x == 3 && y == 3 },
		Glows:    func(zpx gp.ZPixel, _, _ int) bool { return zpx.Z == 3 },
	})
	sh.Render(ctx, gp.Rect{}, false)
	px := func(fg, bg RGB) gp.Pixel { return gp.NewPixelBg('x', fg.Color(), bg.Color()) }
	f, b := ToRGB(old.Px.Fg), BgOf(old.Px)
	tests := []struct {
		name string
		x, y int
		want gp.ZPixel
	}{
		{"ambient", 2, 2, gp.ZPixel{Px: px(f.Scale(0.5), b.Scale(0.5)), Z: 1}},
		{"lit", 10, 5, gp.ZPixel{Px: px(f.Mul(RGB{1, 0.5, 0.5}), b.Mul(RGB{1, 0.5, 0.5}).Add(RGB{R: 0.5 * airGlow})), Z: 1}},
		{"outside of the camera", 1, 2, old},
		{"outside of the area", 10, 8, old},
		{"skipped", 3, 3, old},
		{"glows", 6, 6, gp.ZPixel{Px: px(f, b.Scale(0.5)), Z: 3}},
	}
	for _, tt := range tests {
		if got := ctx.canvas.ZPixel(tt.x, tt.y); got != tt.want {
			t.Errorf("%s: got %v, want %v", tt.name, got, tt.want)
		}
	}
}

func TestLightShaderEvery(t *testing.T) {
	calls := 0
	sh := NewLightShader(LightOptions{Lights: func(*LightMap) { calls++ }, Every: 3})
	ctx := newLitContext()
	for i, want := range []int{1, 1, 1, 2, 2, 2, 3} {
		if sh.Render(ctx, gp.Rect{}, false); calls != want {
			t.Errorf("frame %d: calculated %d times, want %d", i, calls, want)
		}
	}
	ctx.camera = gp.NewRect(0, 0, gp.MustDim(5, 5))
	if sh.Render(ctx, gp.Rect{}, false); calls != 4 {
		t.Error("the light is not calculated again after the camera has moved")
	}
}

func TestLightShaderPanics(t *testing.T) {
	wantPanic(t, "light", func() { NewLightShader(LightOptions{MaxLight: -1}) })
	wantPanic(t, "frames", func() { NewLightShader(LightOptions{Every: -1}) })
}
