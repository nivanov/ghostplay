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

func TestBorderShaderArea(t *testing.T) {
	all := ghostplay.NewRect(0, 0, ghostplay.MustDim(11, 6))
	px := ghostplay.NewPixelBg('x', ghostplay.ColorRed, ghostplay.NewColor(50, 100, 200)).WithTag(7)
	// In want, a digit is the factor for the darker background in tenths. A dot is an unchanged pixel.
	tests := []struct {
		name     string
		opts     BorderOptions
		rect     ghostplay.Rect
		hidden   bool
		inCamera bool
		want     []string
	}{
		{"wide sides", BorderOptions{Width: 2}, all, false, true, []string{
			"22222222222",
			"22111111122",
			"2211...1122",
			"2211...1122",
			"22111111122",
			"22222222222",
		}},
		{"narrow sides", BorderOptions{Width: 2, NarrowSides: true}, all, false, true, []string{
			"22222222222",
			"21111111112",
			"21.......12",
			"21.......12",
			"21111111112",
			"22222222222",
		}},
		{"wider than the object", BorderOptions{Width: 9}, ghostplay.NewRect(1, 1, ghostplay.MustDim(7, 5)), false, true, []string{
			"...........",
			".9999999...",
			".9988899...",
			".9988899...",
			".9988899...",
			".9999999...",
		}},
		{"one row", BorderOptions{Width: 2}, ghostplay.NewRect(1, 1, ghostplay.MustDim(7, 1)), false, true, []string{
			"...........",
			".2222222...",
			"...........",
			"...........",
			"...........",
			"...........",
		}},
		{"partly outside of the canvas", BorderOptions{Width: 2}, ghostplay.NewRect(-2, -1, ghostplay.MustDim(9, 5)), false, true, []string{
			"1111122....",
			"11.1122....",
			"1111122....",
			"2222222....",
			"...........",
			"...........",
		}},
		{"camera frame", BorderOptions{Width: 1, EntireFrame: true}, ghostplay.Rect{}, true, false, []string{
			"...........",
			"..11111111.",
			"..11....11.",
			"..11....11.",
			"..11111111.",
			"...........",
		}},
		{"no width", BorderOptions{}, all, false, true, nil},
		{"negative width", BorderOptions{Width: -1}, all, false, true, nil},
		{"empty", BorderOptions{Width: 2}, ghostplay.Rect{}, false, true, nil},
		{"invisible", BorderOptions{Width: 2}, all, true, true, nil},
		{"outside camera", BorderOptions{Width: 2}, all, false, false, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := &testContext{
				canvas: ghostplay.NewCanvas(all.Dim(), bgPx),
				camera: ghostplay.NewRect(2, 1, ghostplay.MustDim(8, 4)),
				hidden: tt.hidden,
			}
			ctx.canvas.FillRect(all, 1, ghostplay.SolidPixel(px))
			opts := tt.opts
			opts.MixPerStep, opts.AutoStart = -0.1, true
			NewBorderShader(opts).Render(ctx, tt.rect, tt.inCamera)
			for x, y := range all.Points() {
				want := ghostplay.ZPixel{Px: px, Z: 1}
				if tt.want != nil && tt.want[y][x] != '.' {
					want.Px = px.WithDarkerBg(float32(tt.want[y][x]-'0') * 0.1)
				}
				if got := ctx.canvas.ZPixel(x, y); got != want {
					t.Errorf("(%d,%d): got %v, want %v", x, y, got, want)
				}
			}
		})
	}
}

func TestBorderShaderMix(t *testing.T) {
	px := ghostplay.NewPixelBg('x', ghostplay.ColorRed, ghostplay.NewColor(55, 155, 200))
	tests := []struct {
		name  string
		mix   float32
		width int
		want  ghostplay.Color // At the edge.
	}{
		{"darker", -0.25, 2, ghostplay.NewColor(28, 78, 100)},
		{"lighter", 0.25, 2, ghostplay.NewColor(155, 205, 228)},
		{"none", 0, 2, ghostplay.NewColor(55, 155, 200)},
		{"at most black", -0.5, 3, ghostplay.NewColor(0, 0, 0)},
		{"at most white", 1, 3, ghostplay.NewColor(255, 255, 255)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := &testContext{}
			ctx.draw(px)
			sh := NewBorderShader(BorderOptions{Width: tt.width, MixPerStep: tt.mix, AutoStart: true})
			sh.Render(ctx, ctx.canvas.Rect(), true)
			if got, want := ctx.canvas.ZPixel(0, 0).Px, px.WithBg(tt.want); got != want {
				t.Errorf("got %v, want %v", got, want)
			}
		})
	}
}

func TestBorderShaderNoBackground(t *testing.T) {
	px := ghostplay.NewPixel('x', ghostplay.ColorRed)
	ctx := &testContext{canvas: ghostplay.NewCanvas(ghostplay.MustDim(4, 2), px)}
	NewBorderShader(BorderOptions{Width: 1, MixPerStep: 0.5, AutoStart: true}).Render(ctx, ctx.canvas.Rect(), true)
	if got := ctx.canvas.ZPixel(0, 0).Px; got != px {
		t.Errorf("got %v, want %v", got, px)
	}
}

func TestBorderShaderStart(t *testing.T) {
	px := ghostplay.NewPixelBg('x', ghostplay.ColorRed, ghostplay.ColorBlue)
	sh := NewBorderShader(BorderOptions{Width: 1, MixPerStep: -1})
	check := func(name string, want bool) {
		t.Helper()
		ctx := &testContext{}
		ctx.draw(px)
		sh.Render(ctx, ctx.canvas.Rect(), true)
		if changed := ctx.canvas.ZPixel(0, 0).Px != px; changed != want || sh.IsActive() != want {
			t.Errorf("%s: changed = %t, IsActive = %t, want %t", name, changed, sh.IsActive(), want)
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

func TestBorderShaderPanics(t *testing.T) {
	for _, mix := range []float32{-1.1, 1.1, float32(math.NaN())} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("no panic for %v", mix)
				}
			}()
			NewBorderShader(BorderOptions{Width: 1, MixPerStep: mix})
		}()
	}
}
