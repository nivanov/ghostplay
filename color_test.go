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

// TestColorDarker is a port of CPColorTests.darkerTest.
func TestColorDarker(t *testing.T) {
	if got := ColorLime.Darker(0.5); got != NewColor(0, 128, 0) {
		t.Errorf("Darker(0.5) = %v", got)
	}
}

// TestColorDelta is a port of CPColorTests.lumaVsBrightness.
func TestColorDelta(t *testing.T) {
	c := Color{10, 20, 30}
	if r, g, b := c.Delta(c); r != 1 || g != 1 || b != 1 {
		t.Errorf("Delta = %v, %v, %v", r, g, b)
	}
	if got := ColorBlack.Luma(); got != 0 {
		t.Errorf("black luma = %v", got)
	}
	if got := ColorWhite.Luma(); got != 255 {
		t.Errorf("white luma = %v", got)
	}
}

// TestColorHSB is a port of CPColorTests.HSBandRGBTest, with more colors.
func TestColorHSB(t *testing.T) {
	for _, c := range slices.Concat([]Color{{10, 20, 30}}, ColorsX11All, ColorsXtermAll) {
		if got := ColorFromHSB(c.HSB()); got != c {
			t.Errorf("%v became %v", c, got)
		}
	}
}

// TestColorModifications is a port of CPColorTests.modificationsTest. The Scala test
// has no assertions, so the expected values are calculated from the Scala code.
func TestColorModifications(t *testing.T) {
	c := Color{32, 64, 128}
	transformed, err := c.TransformRGB(0.2, 0.8, 0.5)
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name      string
		got, want Color
	}{
		{"bw", c.BW(), Color{74, 74, 74}},
		{"bw2", c.BW2(), Color{61, 61, 61}},
		{"darker", c.Darker(0.5), Color{16, 32, 64}},
		{"lighter", c.Lighter(0.5), Color{144, 160, 192}},
		{"lighter to white", c.Lighter(1), ColorWhite},
		{"transform rgb", transformed, Color{6, 51, 64}},
		{"transform hsb", c.TransformHSB(1, 0, 1), Color{128, 128, 128}},
		// This result is different if the compiler fuses float operations.
		{"transform hsb rounding", Color{0, 160, 110}.TransformHSB(1, 1.11, 1), Color{239, 160, 105}},
		{"with red", c.WithRed(1), Color{1, 64, 128}},
		{"with green", c.WithGreen(1), Color{32, 1, 128}},
		{"with blue", c.WithBlue(1), Color{32, 64, 1}},
		{"mix", MixColors(ColorBlack, c, 0.5), Color{16, 32, 64}},
		{"mix all first", MixColors(ColorRed, c, 0), ColorRed},
		{"mix all second", MixColors(ColorRed, c, 1), c},
	}
	for _, tt := range tests {
		if tt.got != tt.want {
			t.Errorf("%s: got %v, want %v", tt.name, tt.got, tt.want)
		}
	}

	if _, err := c.TransformRGB(1, 1, 2); err == nil {
		t.Error("TransformRGB above 255 should return an error")
	}
	// Black has a delta of +Inf or NaN. As in Scala, black times NaN is black.
	if got, err := ColorBlack.TransformRGB(ColorBlack.Delta(c)); err != nil || got != ColorBlack {
		t.Errorf("black delta = %v, %v", got, err)
	}
}

func TestColorGradient(t *testing.T) {
	want := []Color{{191, 191, 191}, {128, 128, 128}, {64, 64, 64}, {0, 0, 0}}
	if got := ColorGradient(ColorWhite, ColorBlack, 4); !slices.Equal(got, want) {
		t.Errorf("ColorGradient = %v, want %v", got, want)
	}
	for _, steps := range []int{0, -1} {
		if got := ColorGradient(ColorWhite, ColorBlack, steps); len(got) != 0 {
			t.Errorf("ColorGradient with %d steps = %v", steps, got)
		}
	}
	next := ColorGradientFunc(ColorWhite, ColorBlack, 4)
	for i := range 9 {
		if got := next(); got != want[i%4] {
			t.Errorf("color %d = %v, want %v", i, got, want[i%4])
		}
	}
}

func TestColorPanics(t *testing.T) {
	nan := float32(math.NaN())
	tests := map[string]func(){
		"darker below 0":   func() { ColorRed.Darker(-0.1) },
		"lighter above 1":  func() { ColorRed.Lighter(1.1) },
		"darker nan":       func() { ColorRed.Darker(nan) },
		"mix out of range": func() { MixColors(ColorBlack, ColorWhite, 2) },
		"no steps":         func() { ColorGradientFunc(ColorBlack, ColorWhite, 0) },
	}
	for name, f := range tests {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Error("should panic")
				}
			}()
			f()
		})
	}
}

// TestColorXterm is a port of CPColorTests.xterm256Test, with a few grays added.
func TestColorXterm(t *testing.T) {
	tests := []struct {
		c    Color
		want uint8
	}{
		{Color{0, 0, 0}, 16},
		{Color{0, 0, 95}, 17},
		{Color{0, 0, 135}, 18},
		{Color{0, 0, 175}, 19},
		{Color{0, 0, 215}, 20},
		{Color{0, 0, 255}, 21},
		{Color{0, 95, 0}, 22},
		{Color{0, 95, 95}, 23},
		{Color{0, 95, 135}, 24},
		{Color{0, 95, 175}, 25},
		{Color{0, 95, 215}, 26},
		{Color{0, 95, 255}, 27},
		{Color{0, 135, 0}, 28},
		{Color{0, 135, 95}, 29},
		{Color{0, 135, 135}, 30},
		{Color{0, 135, 175}, 31},
		{Color{0, 135, 215}, 32},
		{Color{0, 135, 255}, 33},
		{Color{0, 175, 0}, 34},
		{Color{0, 175, 95}, 35},
		{Color{0, 175, 135}, 36},
		{Color{0, 175, 175}, 37},
		{Color{0, 175, 215}, 38},
		{Color{0, 175, 255}, 39},
		{Color{0, 215, 0}, 40},
		{Color{0, 215, 95}, 41},
		{Color{0, 215, 135}, 42},
		{Color{0, 215, 175}, 43},
		{Color{0, 215, 215}, 44},
		{Color{0, 215, 255}, 45},
		{Color{0, 255, 0}, 46},
		{Color{0, 255, 95}, 47},
		{Color{0, 255, 135}, 48},
		{Color{0, 255, 175}, 49},
		{Color{0, 255, 215}, 50},
		{Color{0, 255, 255}, 51},
		{Color{95, 0, 0}, 52},
		{Color{95, 0, 95}, 53},
		{Color{95, 0, 135}, 54},
		{Color{95, 0, 175}, 55},
		{Color{95, 0, 215}, 56},
		{Color{8, 8, 8}, 232},
		{Color{238, 238, 238}, 255},
		{Color{255, 255, 255}, 231},
	}
	for _, tt := range tests {
		if got := tt.c.Xterm(); got != tt.want {
			t.Errorf("%v: got %d, want %d", tt.c, got, tt.want)
		}
	}
}

// TestParseColor is a port of CPColorTests.equalTest, with the other formats and
// invalid values added.
func TestParseColor(t *testing.T) {
	tests := []struct {
		s    string
		want Color
	}{
		{"0x008000", Color{0, 128, 0}},
		{"0X008000", Color{0, 128, 0}},
		{"#008000", Color{0, 128, 0}},
		{"#808000", Color{128, 128, 0}},
		{"0xFF112233", Color{}}, // Does not fit in 32 bits with a sign.
		{"0x7F112233", Color{0x11, 0x22, 0x33}},
		{"255", Color{0, 0, 255}},
		{"0377", Color{0, 0, 255}},
		{"0", Color{}},
		{"-1", Color{255, 255, 255}},
	}
	for _, tt := range tests {
		got, err := ParseColor(tt.s)
		if wantErr := tt.s == "0xFF112233"; got != tt.want || (err != nil) != wantErr {
			t.Errorf("ParseColor(%q) = %v, %v", tt.s, got, err)
		}
	}
	for _, s := range []string{"", "#", "0x", "red", "0x-5", "+-5", "#12_34", "08"} {
		if _, err := ParseColor(s); err == nil {
			t.Errorf("ParseColor(%q) should return an error", s)
		}
	}
}

func TestColorArithmetic(t *testing.T) {
	a, b := Color{100, 50, 9}, Color{2, 5, 4}
	tests := []struct {
		name string
		f    func() (Color, error)
		want Color
	}{
		{"add", func() (Color, error) { return a.Add(b) }, Color{102, 55, 13}},
		{"sub", func() (Color, error) { return a.Sub(b) }, Color{98, 45, 5}},
		{"mul", func() (Color, error) { return a.Mul(b) }, Color{200, 250, 36}},
		{"div", func() (Color, error) { return a.Div(b) }, Color{50, 10, 2}},
		{"add int", func() (Color, error) { return a.AddInt(1) }, Color{101, 51, 10}},
		{"sub int", func() (Color, error) { return a.SubInt(9) }, Color{91, 41, 0}},
		{"mul int", func() (Color, error) { return a.MulInt(2) }, Color{200, 100, 18}},
		{"div int", func() (Color, error) { return a.DivInt(2) }, Color{50, 25, 4}},
	}
	for _, tt := range tests {
		if got, err := tt.f(); err != nil || got != tt.want {
			t.Errorf("%s: got %v, %v, want %v", tt.name, got, err, tt.want)
		}
	}

	invalid := map[string]func() (Color, error){
		"add":          func() (Color, error) { return a.Add(ColorWhite) },
		"sub":          func() (Color, error) { return b.Sub(a) },
		"mul":          func() (Color, error) { return a.Mul(a) },
		"div":          func() (Color, error) { return a.Div(Color{1, 0, 1}) },
		"add int":      func() (Color, error) { return a.AddInt(200) },
		"sub int":      func() (Color, error) { return a.SubInt(10) },
		"mul int":      func() (Color, error) { return a.MulInt(3) },
		"div int":      func() (Color, error) { return a.DivInt(-1) },
		"div int by 0": func() (Color, error) { return a.DivInt(0) },
	}
	for name, f := range invalid {
		if _, err := f(); err == nil {
			t.Errorf("%s should return an error", name)
		}
	}
}

func TestColorStrings(t *testing.T) {
	c := Color{1, 0xab, 0xff}
	tests := []struct{ name, got, want string }{
		{"string", c.String(), "[r=1,g=171,b=255]"},
		{"hex", c.Hex(), "0x01ABFF"},
		{"css hex", c.CSSHex(), "#01ABFF"},
	}
	for _, tt := range tests {
		if tt.got != tt.want {
			t.Errorf("%s: got %q, want %q", tt.name, tt.got, tt.want)
		}
	}
}

func TestColorANSI(t *testing.T) {
	saved := force8BitColor
	t.Cleanup(func() { force8BitColor = saved })

	c := Color{0, 95, 215}
	for _, tt := range []struct {
		force8Bit bool
		fg, bg    string
	}{
		{false, "\x1b[38;2;0;95;215m", "\x1b[48;2;0;95;215m"},
		{true, "\x1b[38;5;26m", "\x1b[48;5;26m"},
	} {
		force8BitColor = tt.force8Bit
		if fg, bg := c.FgANSI(), c.BgANSI(); fg != tt.fg || bg != tt.bg {
			t.Errorf("force 8-bit %v: got %q and %q", tt.force8Bit, fg, bg)
		}
	}
}

func TestColorSets(t *testing.T) {
	if len(ColorsXtermAll) != 240 || len(ColorsX11All) != 139 || len(ColorsSystem) != 16 {
		t.Errorf("got %d xterm, %d X11 and %d system colors", len(ColorsXtermAll), len(ColorsX11All), len(ColorsSystem))
	}
	for _, colors := range append(ColorsX11Groups, ColorsXtermAll) {
		if !slices.IsSortedFunc(colors, Color.Compare) {
			t.Errorf("not sorted: %v", colors)
		}
	}
	if n := len(slices.Concat(ColorsX11Groups...)); n != len(ColorsX11All) {
		t.Errorf("groups have %d colors, ColorsX11All has %d", n, len(ColorsX11All))
	}
}

func TestColorLess(t *testing.T) {
	a := Color{5, 5, 5}
	tests := []struct {
		b                 Color
		less, lessOrEqual bool
	}{
		{Color{6, 6, 6}, true, true},
		{Color{5, 5, 5}, false, true},
		{Color{5, 6, 6}, false, true},
		{Color{4, 6, 6}, false, false},
		{Color{6, 5, 6}, false, true},
		{Color{6, 4, 6}, false, false},
		{Color{6, 6, 5}, false, true},
		{Color{6, 6, 4}, false, false},
	}
	for _, tt := range tests {
		if a.Less(tt.b) != tt.less || tt.b.Greater(a) != tt.less {
			t.Errorf("%v < %v should be %t", a, tt.b, tt.less)
		}
		if a.LessOrEqual(tt.b) != tt.lessOrEqual || tt.b.GreaterOrEqual(a) != tt.lessOrEqual {
			t.Errorf("%v <= %v should be %t", a, tt.b, tt.lessOrEqual)
		}
	}
}

func TestUses8BitColors(t *testing.T) {
	saved := force8BitColor
	defer func() { force8BitColor = saved }()
	for _, force := range []bool{true, false} {
		force8BitColor = force
		if Uses8BitColors() != force {
			t.Errorf("Uses8BitColors should be %t", force)
		}
	}
}
