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

// isSpace is for SolidLuma.
func isSpace(px Pixel) bool { return px.Char == ' ' }

func checkGradients(t *testing.T, name string, got *Array2D[Gradient], want [][]Gradient) {
	t.Helper()
	if got.Height() != len(want) || got.Width() != len(want[0]) {
		t.Fatalf("%s: dimension = %v, want %dx%d", name, got.Dim(), len(want[0]), len(want))
	}
	for x, y := range got.Rect().Points() {
		if g := got.Get(x, y); g != want[y][x] {
			t.Errorf("%s: gradient at (%d,%d) = %v, want %v", name, x, y, g, want[y][x])
		}
	}
}

func TestImageSobel(t *testing.T) {
	const full, part = 255, 63.75 // 63.75 is a quarter of 255.
	no := Gradient{}
	right, left, down, up := Gradient{X: full}, Gradient{X: -full}, Gradient{Y: full}, Gradient{Y: -full}
	tests := []struct {
		name string
		img  *Image
		want [][]Gradient
	}{
		{"vertical edge", textImage("  xx", "  xx", "  xx"), [][]Gradient{
			{no, right, right, no}, {no, right, right, no}, {no, right, right, no},
		}},
		{"vertical edge, dark on the right", textImage("xx  "), [][]Gradient{{no, left, left, no}}},
		{"horizontal edge", textImage("  ", "  ", "xx", "xx"), [][]Gradient{
			{no, no}, {down, down}, {down, down}, {no, no},
		}},
		{"horizontal edge, dark at the bottom", textImage("x", " "), [][]Gradient{{up}, {up}}},
		{"one pixel in the middle", textImage("     ", "     ", "  x  ", "     ", "     "), [][]Gradient{
			{no, no, no, no, no},
			{no, {part, part}, {0, 2 * part}, {-part, part}, no},
			{no, {2 * part, 0}, no, {-2 * part, 0}, no},
			{no, {part, -part}, {0, -2 * part}, {-part, -part}, no},
			{no, no, no, no, no},
		}},
		{"solid image", textImage("xy", "zx"), [][]Gradient{{no, no}, {no, no}}},
		{"transparent pixels", textImage("?x"), [][]Gradient{{right, right}}},
		{"single pixel", textImage("x"), [][]Gradient{{no}}},
	}
	for _, tt := range tests {
		checkGradients(t, tt.name, tt.img.Sobel(SolidLuma(isSpace)), tt.want)
	}

	if got := NewImage(NewArray2D[Pixel](Dim{})).Sobel(nil); !got.IsEmpty() {
		t.Errorf("empty image: dimension = %v", got.Dim())
	}
}

// TestImageSobelLuma checks that nil means Pixel.Luma: only the characters or only the background
// colors differ.
func TestImageSobelLuma(t *testing.T) {
	g := Gradient{X: NewPixel('#', ColorWhite).Luma()}
	checkGradients(t, "characters", textImage(" #").Sobel(nil), [][]Gradient{{g, g}})

	img := ImageFromPixels([]Pixel{NewPixelBg(' ', ColorRed, ColorBlack), NewPixelBg(' ', ColorRed, ColorWhite)})
	g = Gradient{X: ColorWhite.Luma()}
	checkGradients(t, "backgrounds", img.Sobel(nil), [][]Gradient{{g, g}})
}

func TestCanvasSobel(t *testing.T) {
	c := newTestCanvas(5, 3)
	c.FillRect(NewRect(3, 0, MustDim(2, 3)), 7, solid('x'))
	value := SolidLuma(func(px Pixel) bool { return px.Char == '.' })
	no, right := Gradient{}, Gradient{X: 255}

	before := c.Capture(c.Rect())
	checkGradients(t, "full canvas", c.Sobel(c.Rect(), value), [][]Gradient{
		{no, no, right, right, no}, {no, no, right, right, no}, {no, no, right, right, no},
	})
	if !c.Capture(c.Rect()).SamePixels(before) {
		t.Error("Sobel should not change the canvas")
	}

	checkGradients(t, "neighbors outside r", c.Sobel(NewRect(1, 1, MustDim(2, 1)), value), [][]Gradient{{no, right}})
	checkGradients(t, "partly outside the canvas", c.Sobel(NewRect(2, -1, MustDim(4, 2)), value), [][]Gradient{
		{no, no, no, no}, {right, right, no, no},
	})
	checkGradients(t, "outside the canvas", c.Sobel(NewRect(9, 9, MustDim(2, 1)), value), [][]Gradient{{no, no}})
}

func TestGradient(t *testing.T) {
	tests := []struct {
		g                Gradient
		magnitude, angle float64
	}{
		{Gradient{}, 0, 0},
		{Gradient{2, 0}, 2, 0},
		{Gradient{0, 2}, 2, 90},
		{Gradient{-2, 0}, 2, 180},
		{Gradient{0, -2}, 2, -90},
		{Gradient{3, 3}, 3 * math.Sqrt2, 45},
		{Gradient{3, -4}, 5, -53.130102},
	}
	for _, tt := range tests {
		if got := float64(tt.g.Magnitude()); math.Abs(got-tt.magnitude) > 1e-5 {
			t.Errorf("%v: Magnitude = %v, want %v", tt.g, got, tt.magnitude)
		}
		if got := float64(tt.g.Angle()); math.Abs(got-tt.angle) > 1e-5 {
			t.Errorf("%v: Angle = %v, want %v", tt.g, got, tt.angle)
		}
	}
}
