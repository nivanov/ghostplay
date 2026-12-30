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

func TestFlashlightShaderArea(t *testing.T) {
	all := gp.NewRect(0, 0, gp.MustDim(13, 7))
	px := gp.NewPixelBg('.', gp.ColorBlack, gp.ColorBlue).WithTag(7)
	circle := []string{
		".............",
		"..#########..",
		".###########.",
		".###########.",
		".###########.",
		"..#########..",
		".............",
	}
	// In want, # is a lighter pixel.
	tests := []struct {
		name     string
		rect     gp.Rect
		hidden   bool
		inCamera bool
		skip     func(zpx gp.ZPixel, x, y int) bool
		want     []string
	}{
		{"one character", gp.NewRect(6, 3, gp.MustDim(1, 1)), false, true, nil, circle},
		{"center of an object", gp.NewRect(5, 2, gp.MustDim(4, 3)), false, true, nil, circle},
		{"outside camera", gp.NewRect(6, 3, gp.MustDim(1, 1)), false, false, nil, circle},
		{"partly outside of the canvas", gp.NewRect(-1, 0, gp.MustDim(1, 1)), false, true, nil, []string{
			"#####........",
			"#####........",
			"####.........",
			".............",
			".............",
			".............",
			".............",
		}},
		{"skip", gp.NewRect(6, 3, gp.MustDim(1, 1)), false, true,
			func(zpx gp.ZPixel, x, y int) bool { return zpx.Z == 1 && zpx.Px == px && (x < 6 || y == 2) },
			[]string{
				".............",
				"......#####..",
				".............",
				"......######.",
				"......######.",
				"......#####..",
				".............",
			}},
		{"invisible", gp.NewRect(6, 3, gp.MustDim(1, 1)), true, true, nil, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := &testContext{canvas: gp.NewCanvas(all.Dim(), bgPx), hidden: tt.hidden}
			ctx.canvas.FillRect(all, 1, gp.SolidPixel(px))
			sh := NewFlashlightShader(FlashlightOptions{Radius: 3, AutoStart: true, Skip: tt.skip})
			sh.Render(ctx, tt.rect, tt.inCamera)
			for x, y := range all.Points() {
				got := ctx.canvas.ZPixel(x, y)
				lit, want := got.Px.Fg != px.Fg, tt.want != nil && tt.want[y][x] == '#'
				if lit != want {
					t.Errorf("(%d,%d): lighter = %t, want %t", x, y, lit, want)
				}
				// Only the foreground color changes.
				if got.Px = got.Px.WithFg(px.Fg); got != (gp.ZPixel{Px: px, Z: 1}) {
					t.Errorf("(%d,%d): got %v, want %v", x, y, got, px)
				}
			}
		})
	}
}

func TestFlashlightShaderColors(t *testing.T) {
	px := gp.NewPixel('.', gp.NewColor(0, 55, 255))
	ctx := &testContext{canvas: gp.NewCanvas(gp.MustDim(13, 7), px)}
	sh := NewFlashlightShader(FlashlightOptions{Radius: 3, AutoStart: true})
	sh.Render(ctx, gp.NewRect(6, 3, gp.MustDim(1, 1)), true)
	tests := []struct {
		x, y int
		want gp.Color
	}{
		{6, 3, gp.NewColor(51, 95, 255)}, // 20% lighter.
		{6, 2, gp.NewColor(34, 82, 255)}, // 1/3 of the way to the edge.
		{6, 4, gp.NewColor(34, 82, 255)},
		{6, 5, gp.NewColor(17, 68, 255)}, // 2/3.
		{6, 6, px.Fg},
		{7, 3, gp.NewColor(42, 88, 255)}, // A column is 1/1.85 of a row.
		{5, 3, gp.NewColor(42, 88, 255)},
	}
	for _, tt := range tests {
		if got := ctx.canvas.ZPixel(tt.x, tt.y).Px.Fg; got != tt.want {
			t.Errorf("(%d,%d): got %v, want %v", tt.x, tt.y, got, tt.want)
		}
	}
}

func TestFlashlightShaderStart(t *testing.T) {
	px := gp.NewPixel('.', gp.ColorBlack)
	sh := NewFlashlightShader(FlashlightOptions{Radius: 1})
	check := func(name string, want bool) {
		t.Helper()
		ctx := &testContext{canvas: gp.NewCanvas(gp.MustDim(1, 1), px)}
		sh.Render(ctx, ctx.canvas.Rect(), true)
		if lit := ctx.canvas.ZPixel(0, 0).Px.Fg != px.Fg; lit != want || sh.IsActive() != want {
			t.Errorf("%s: lighter = %t, IsActive = %t, want %t", name, lit, sh.IsActive(), want)
		}
	}
	check("new", false)
	sh.Start()
	check("Start", true)
	sh.Stop()
	check("Stop", false)
	sh.Toggle()
	check("first Toggle", true)
	sh.Toggle()
	check("second Toggle", false)
}

func TestFlashlightShaderPanics(t *testing.T) {
	for _, radius := range []int{0, -1} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("no panic for radius %d", radius)
				}
			}()
			NewFlashlightShader(FlashlightOptions{Radius: radius})
		}()
	}
}
