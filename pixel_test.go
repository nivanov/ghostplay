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
	"cmp"
	"math"
	"slices"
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

// TestPixel is a port of CPPixelTest.pixelTest, with more checks for equality.
func TestPixel(t *testing.T) {
	noBg := NewPixel('x', ColorBlack)
	if noBg != (Pixel{Char: 'x', Fg: ColorBlack}) {
		t.Errorf("NewPixel = %v", noBg)
	}
	if bg, ok := noBg.Bg(); ok {
		t.Errorf("NewPixel has background %v", bg)
	}
	withBg := NewPixelBg('x', ColorBlack, ColorWhite)
	if bg, ok := withBg.Bg(); !ok || bg != ColorWhite {
		t.Errorf("Bg = %v, %v", bg, ok)
	}
	if noBg.WithBg(ColorWhite) != withBg || withBg.WithoutBg() != noBg {
		t.Error("pixels with the same values should be equal")
	}
	if noBg == NewPixelBg('x', ColorBlack, ColorBlack) {
		t.Error("a black background should differ from no background")
	}
	if noBg == noBg.WithTag(1) {
		t.Error("pixels with different tags should differ")
	}
}

func TestPixelModifications(t *testing.T) {
	c := Color{32, 64, 128}
	noBg, withBg := NewPixel('x', c), NewPixelBg('x', c, c).WithTag(2)
	tests := []struct {
		name      string
		got, want Pixel
	}{
		{"char", withBg.WithChar('y'), NewPixelBg('y', c, c).WithTag(2)},
		{"fg", withBg.WithFg(ColorRed), NewPixelBg('x', ColorRed, c).WithTag(2)},
		{"upper", withBg.ToUpper(), withBg.WithChar('X')},
		{"lower", withBg.ToUpper().ToLower(), withBg},
		{"inverse", withBg.WithFg(ColorRed).Inverse(), withBg.WithBg(ColorRed)},
		{"inverse without bg", noBg.Inverse(), noBg},
		{"lighter fg", noBg.WithLighterFg(0.5), NewPixel('x', c.Lighter(0.5))},
		{"darker fg", noBg.WithDarkerFg(0.5), NewPixel('x', c.Darker(0.5))},
		{"lighter bg", withBg.WithLighterBg(0.5), withBg.WithBg(c.Lighter(0.5))},
		{"darker bg", withBg.WithDarkerBg(0.5), withBg.WithBg(c.Darker(0.5))},
		{"lighter without bg", noBg.WithLighterBg(0.5), noBg},
		{"darker without bg", noBg.WithDarkerBg(0.5), noBg},
	}
	for _, tt := range tests {
		if tt.got != tt.want {
			t.Errorf("%s: got %v, want %v", tt.name, tt.got, tt.want)
		}
	}
}

func TestPixelXRay(t *testing.T) {
	if !XRayPixel.IsXRay() || !XRayPixel.WithBg(ColorRed).IsXRay() {
		t.Error("a pixel with character 0 should be x-ray")
	}
	if NewPixel(' ', ColorBlack).IsXRay() {
		t.Error("a space should not be x-ray")
	}
}

func TestPixelLuma(t *testing.T) {
	white := func(ch rune) Pixel { return NewPixel(ch, ColorWhite) }
	gray := Color{100, 100, 100}
	tests := []struct {
		name string
		px   Pixel
		want float64
	}{
		{"transparent", XRayPixel.WithFg(ColorWhite).WithBg(ColorWhite), 0},
		{"space", white(' '), 0},
		{"space with bg", white(' ').WithBg(gray), 100},
		{"no-break space", white('\u00a0'), 0},
		{"full block", white('█').WithBg(gray), 255},
		{"half block", white('▄').WithBg(gray), 177.5},
		{"dark on light", NewPixelBg('▓', ColorBlack, ColorWhite), 63.75},
		{"same colors", NewPixelBg('#', gray, gray), 100},
		{"first ASCII", white('!'), 0.09 * 255},
		{"last ASCII", white('~'), 0.09 * 255},
		{"last block", white('▟'), 0.75 * 255},
		{"other character", white('é'), 0.2 * 255},
	}
	for _, tt := range tests {
		if got := float64(tt.px.Luma()); math.Abs(got-tt.want) > 1e-3 {
			t.Errorf("%s: Luma = %v, want %v", tt.name, got, tt.want)
		}
	}

	// Each character is darker than the next one.
	if ramp := PixelSeq(" .:+#█", white); !slices.IsSortedFunc(ramp, func(a, b Pixel) int {
		return cmp.Compare(a.Luma(), b.Luma())
	}) {
		t.Error("the characters should be sorted by brightness")
	}
	if len(asciiCoverage) != '~'-' '+1 || len(blockCoverage) != '▟'-'▀'+1 {
		t.Errorf("wrong table sizes: %d, %d", len(asciiCoverage), len(blockCoverage))
	}
}

func TestPixelText(t *testing.T) {
	p := NewPixel('x', Color{1, 2, 3})
	fg, bg := Color{1, 2, 3}.FgANSI(), Color{4, 5, 6}.BgANSI()
	tests := []struct{ got, want string }{
		{p.ANSI(), "\x1b[0m" + fg + "x"},
		{p.WithBg(Color{4, 5, 6}).ANSI(), "\x1b[0m" + fg + bg + "x"},
		{p.String(), "Pixel ['x', fg=[r=1,g=2,b=3], bg=none, tag=0]"},
		{p.WithBg(Color{4, 5, 6}).String(), "Pixel ['x', fg=[r=1,g=2,b=3], bg=[r=4,g=5,b=6], tag=0]"},
	}
	for _, tt := range tests {
		if tt.got != tt.want {
			t.Errorf("got %q, want %q", tt.got, tt.want)
		}
	}
}

func TestPixelSeq(t *testing.T) {
	red := func(ch rune) Pixel { return NewPixel(ch, ColorRed) }
	want := []Pixel{red('a'), red('b'), red('c')}
	if got := PixelRange('a', 'c', red); !slices.Equal(got, want) {
		t.Errorf("PixelRange = %v", got)
	}
	if got := PixelSeq("abc", red); !slices.Equal(got, want) {
		t.Errorf("PixelSeq = %v", got)
	}
	expectPanic(t, "PixelRange", func() { PixelRange('b', 'a', red) })
}
