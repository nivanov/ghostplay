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
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"

	"github.com/nivanov/ghostplay/internal/ansi"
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

// Color is a 24-bit RGB color. The zero value is black, and colors can be compared
// with ==.
//
// Colors are rendered as 24-bit colors by default. Set the environment variable
// GHOSTPLAY_FORCE_8BIT_COLOR to true to render the nearest 8-bit xterm color, for
// terminals without 24-bit color support. Fades and gradients look less smooth with
// 8-bit colors.
//
// There are two sets of predefined colors. Names starting with ColorX11 are from
// https://en.wikipedia.org/wiki/X11_color_names. Most others are from
// https://www.ditig.com/256-colors-cheat-sheet. Some names are in both sets with
// different values.
type Color struct {
	R, G, B uint8
}

var force8BitColor = strings.EqualFold(os.Getenv("GHOSTPLAY_FORCE_8BIT_COLOR"), "true")

// Uses8BitColors reports whether colors are rendered as 8-bit xterm colors. If not, they
// are rendered as 24-bit colors. See [Color].
func Uses8BitColors() bool { return force8BitColor }

// NewColor returns the color with the given red, green and blue values.
func NewColor(r, g, b uint8) Color { return Color{r, g, b} }

// ColorFromRGB returns the color for a 0xRRGGBB value. Higher bits are ignored.
func ColorFromRGB(rgb int) Color { return Color{uint8(rgb >> 16), uint8(rgb >> 8), uint8(rgb)} }

// ColorFromHSB returns the color with the given hue, saturation and brightness. Only
// the fractional part of the hue is used. Saturation and brightness must be in
// [0,1], other values give an unrelated color.
func ColorFromHSB(hue, saturation, brightness float32) Color {
	// Same steps as java.awt.Color.HSBtoRGB. The float32 conversions, here and below,
	// keep the compiler from fusing operations (even across statements), which would
	// change the rounding on some CPUs.
	channel := func(f float32) int32 { return int32(float32(f*255) + 0.5) }

	v := channel(brightness)
	if saturation == 0 {
		return ColorFromRGB(int(v<<16 | v<<8 | v))
	}
	h := float32(float32(hue-floor32(hue)) * 6)
	f := h - floor32(h)
	p := channel(brightness * float32(1-saturation))
	q := channel(brightness * float32(1-float32(saturation*f)))
	t := channel(brightness * float32(1-float32(saturation*float32(1-f))))

	var r, g, b int32
	switch int(h) {
	case 0:
		r, g, b = v, t, p
	case 1:
		r, g, b = q, v, p
	case 2:
		r, g, b = p, v, t
	case 3:
		r, g, b = p, q, v
	case 4:
		r, g, b = t, p, v
	case 5:
		r, g, b = v, p, q
	}
	return ColorFromRGB(int(r<<16 | g<<8 | b))
}

// ParseColor parses an RGB value such as "0x1212ef" or "#1212ef". Without a prefix
// the value is decimal, or octal if it starts with 0. Bits above the lower 24 are
// ignored. It returns an error if s is not a 32-bit integer.
func ParseColor(s string) (Color, error) {
	sign, digits, base := "", s, 10
	if strings.HasPrefix(s, "-") || strings.HasPrefix(s, "+") {
		sign, digits = s[:1], s[1:]
	}
	switch {
	case strings.HasPrefix(digits, "0x"), strings.HasPrefix(digits, "0X"):
		digits, base = digits[2:], 16
	case strings.HasPrefix(digits, "#"):
		digits, base = digits[1:], 16
	case len(digits) > 1 && digits[0] == '0':
		digits, base = digits[1:], 8
	}
	if strings.HasPrefix(digits, "-") || strings.HasPrefix(digits, "+") {
		return Color{}, fmt.Errorf("invalid color %q: sign in the wrong position", s)
	}
	rgb, err := strconv.ParseInt(sign+digits, base, 32)
	if err != nil {
		return Color{}, fmt.Errorf("invalid color %q: %w", s, err)
	}
	return ColorFromRGB(int(rgb)), nil
}

// RGB returns the color as a 0xRRGGBB value.
func (c Color) RGB() int { return int(c.R)<<16 | int(c.G)<<8 | int(c.B) }

// HSB returns the hue, saturation and brightness, each in [0,1].
func (c Color) HSB() (hue, saturation, brightness float32) {
	// Same steps as java.awt.Color.RGBtoHSB.
	hi, lo := max(c.R, c.G, c.B), min(c.R, c.G, c.B)
	brightness = float32(hi) / 255
	if hi == lo {
		return 0, 0, brightness
	}
	span := float32(hi - lo)
	saturation = span / float32(hi)
	r, g, b := float32(hi-c.R)/span, float32(hi-c.G)/span, float32(hi-c.B)/span
	switch hi {
	case c.R:
		hue = b - g
	case c.G:
		hue = 2 + r - b
	default:
		hue = 4 + g - r
	}
	hue /= 6
	if hue < 0 {
		hue++
	}
	return hue, saturation, brightness
}

// Luma returns the ITU-R BT.709 brightness in [0,255]. Darker colors have smaller
// values.
func (c Color) Luma() float32 {
	return float32(0.2126*float32(c.R)) + float32(0.7152*float32(c.G)) + float32(0.0722*float32(c.B))
}

// Xterm returns the number of the closest color in the xterm 256-color table. It is
// never one of the first 16 colors, because terminals can redefine those.
func (c Color) Xterm() uint8 {
	// https://stackoverflow.com/questions/11765623/convert-hex-to-closest-x11-color-number
	levels := [...]int{0, 0x5f, 0x87, 0xaf, 0xd7, 0xff}
	level := func(v int) int {
		switch {
		case v < 48:
			return 0
		case v < 115:
			return 1
		default:
			return (v - 35) / 40
		}
	}
	r, g, b := int(c.R), int(c.G), int(c.B)
	dist := func(r2, g2, b2 int) int {
		return (r2-r)*(r2-r) + (g2-g)*(g2-g) + (b2-b)*(b2-b)
	}

	ir, ig, ib := level(r), level(g), level(b)
	gray := min(((r+g+b)/3-3)/10, 23)
	gv := 8 + 10*gray
	if dist(levels[ir], levels[ig], levels[ib]) <= dist(gv, gv, gv) {
		return uint8(16 + 36*ir + 6*ig + ib)
	}
	return uint8(232 + gray)
}

// Hex returns the color as "0xRRGGBB" in upper case.
func (c Color) Hex() string { return fmt.Sprintf("0x%06X", c.RGB()) }

// CSSHex returns the color as "#RRGGBB" in upper case.
func (c Color) CSSHex() string { return fmt.Sprintf("#%06X", c.RGB()) }

// FgANSI returns the ANSI sequence that sets this color as the foreground.
func (c Color) FgANSI() string {
	if force8BitColor {
		return ansi.Fg8Bit(c.Xterm())
	}
	return ansi.Fg24Bit(c.R, c.G, c.B)
}

// BgANSI returns the ANSI sequence that sets this color as the background.
func (c Color) BgANSI() string {
	if force8BitColor {
		return ansi.Bg8Bit(c.Xterm())
	}
	return ansi.Bg24Bit(c.R, c.G, c.B)
}

// Compare orders colors by their RGB value. It returns -1, 0 or +1.
func (c Color) Compare(other Color) int { return cmp.Compare(c.RGB(), other.RGB()) }

// Less reports whether the red, green and blue values are all less than those of other. This
// is not the order of [Color.Compare].
func (c Color) Less(other Color) bool { return c.R < other.R && c.G < other.G && c.B < other.B }

// LessOrEqual reports whether the red, green and blue values are all less than or equal to
// those of other.
func (c Color) LessOrEqual(other Color) bool {
	return c.R <= other.R && c.G <= other.G && c.B <= other.B
}

// Greater reports whether the red, green and blue values are all greater than those of other.
func (c Color) Greater(other Color) bool { return other.Less(c) }

// GreaterOrEqual reports whether the red, green and blue values are all greater than or equal
// to those of other.
func (c Color) GreaterOrEqual(other Color) bool { return other.LessOrEqual(c) }

// WithRed returns a copy with the given red value.
func (c Color) WithRed(v uint8) Color { return Color{v, c.G, c.B} }

// WithGreen returns a copy with the given green value.
func (c Color) WithGreen(v uint8) Color { return Color{c.R, v, c.B} }

// WithBlue returns a copy with the given blue value.
func (c Color) WithBlue(v uint8) Color { return Color{c.R, c.G, v} }

// Delta returns the red, green and blue values of other divided by those of c. The
// result is infinite or NaN where c has a zero.
func (c Color) Delta(other Color) (r, g, b float32) {
	return float32(other.R) / float32(c.R), float32(other.G) / float32(c.G), float32(other.B) / float32(c.B)
}

// TransformRGB multiplies the red, green and blue values by the given factors and
// rounds them. It returns an error if any result is outside [0,255].
func (c Color) TransformRGB(r, g, b float32) (Color, error) {
	return colorFromInts(round32(float32(c.R)*r), round32(float32(c.G)*g), round32(float32(c.B)*b))
}

// TransformHSB multiplies the hue, saturation and brightness by the given factors.
// See [ColorFromHSB] for the valid range of the results.
func (c Color) TransformHSB(h, s, b float32) Color {
	hue, saturation, brightness := c.HSB()
	return ColorFromHSB(float32(hue*h), float32(saturation*s), float32(brightness*b))
}

// Darker returns a darker color. A factor of 0.1 is 10% darker and 1 is black. It
// panics if factor is outside [0,1].
func (c Color) Darker(factor float32) Color {
	checkFactor(factor)
	inv := 1 - factor
	f := func(v uint8) uint8 { return uint8(round32(float32(v) * inv)) }
	return Color{f(c.R), f(c.G), f(c.B)}
}

// Lighter returns a lighter color. A factor of 0.1 is 10% lighter and 1 is white. It
// panics if factor is outside [0,1].
func (c Color) Lighter(factor float32) Color {
	checkFactor(factor)
	f := func(v uint8) uint8 {
		return uint8(round32(float32(v) + float32(float32(255-v)*factor)))
	}
	return Color{f(c.R), f(c.G), f(c.B)}
}

// BW returns the gray with the average of the red, green and blue values.
func (c Color) BW() Color {
	avg := uint8((int(c.R) + int(c.G) + int(c.B)) / 3)
	return Color{avg, avg, avg}
}

// BW2 is like [Color.BW] but uses a weighted average, with the largest weight for
// green and the smallest for blue.
func (c Color) BW2() Color {
	avg := uint8(float64(float64(c.R)*0.299) + float64(float64(c.G)*0.587) + float64(float64(c.B)*0.114))
	return Color{avg, avg, avg}
}

// Map applies f to the red, green and blue values. It returns an error if any result
// is outside [0,255].
func (c Color) Map(f func(int) int) (Color, error) {
	return colorFromInts(f(int(c.R)), f(int(c.G)), f(int(c.B)))
}

// Add adds the matching values. It returns an error if any result is above 255.
func (c Color) Add(other Color) (Color, error) {
	return colorFromInts(int(c.R)+int(other.R), int(c.G)+int(other.G), int(c.B)+int(other.B))
}

// Sub subtracts the matching values of other. It returns an error if any result is
// negative.
func (c Color) Sub(other Color) (Color, error) {
	return colorFromInts(int(c.R)-int(other.R), int(c.G)-int(other.G), int(c.B)-int(other.B))
}

// Mul multiplies the matching values. It returns an error if any result is above 255.
func (c Color) Mul(other Color) (Color, error) {
	return colorFromInts(int(c.R)*int(other.R), int(c.G)*int(other.G), int(c.B)*int(other.B))
}

// Div divides by the matching values of other, truncating toward zero. It returns an
// error if any of them is zero.
func (c Color) Div(other Color) (Color, error) {
	if other.R == 0 || other.G == 0 || other.B == 0 {
		return Color{}, errDivByZero
	}
	return Color{c.R / other.R, c.G / other.G, c.B / other.B}, nil
}

// AddInt adds n to each value. It returns an error if any result is outside [0,255].
func (c Color) AddInt(n int) (Color, error) {
	return c.Map(func(v int) int { return v + n })
}

// SubInt subtracts n from each value. It returns an error if any result is outside
// [0,255].
func (c Color) SubInt(n int) (Color, error) {
	return c.Map(func(v int) int { return v - n })
}

// MulInt multiplies each value by n. It returns an error if any result is outside
// [0,255].
func (c Color) MulInt(n int) (Color, error) {
	return c.Map(func(v int) int { return v * n })
}

// DivInt divides each value by n, truncating toward zero. It returns an error if n is
// zero or any result is negative.
func (c Color) DivInt(n int) (Color, error) {
	if n == 0 {
		return Color{}, errDivByZero
	}
	return c.Map(func(v int) int { return v / n })
}

// String returns the color as "[r=R,g=G,b=B]".
func (c Color) String() string { return fmt.Sprintf("[r=%d,g=%d,b=%d]", c.R, c.G, c.B) }

// MixColors returns a mixture of c1 and c2. A balance of 0 is c1 and a balance of 1
// is c2. It panics if balance is so far outside [0,1] that the result is not a valid
// color.
func MixColors(c1, c2 Color, balance float32) Color {
	f := func(v1, v2 uint8) int {
		return round32(float32(v1) + float32(float32(int(v2)-int(v1))*balance))
	}
	c, err := colorFromInts(f(c1.R, c2.R), f(c1.G, c2.G), f(c1.B, c2.B))
	if err != nil {
		panic(err)
	}
	return c
}

// ColorGradient returns the given number of colors going from c1 to c2. The first one
// is a step away from c1 and the last one is c2. The result is empty if steps is not
// positive.
func ColorGradient(c1, c2 Color, steps int) []Color {
	f := func(v1, v2 uint8, i int) uint8 {
		d := float32(int(v2)-int(v1)) / float32(steps)
		return uint8(round32(float32(v1) + float32(float32(i)*d)))
	}
	colors := make([]Color, max(steps, 0))
	for i := range colors {
		colors[i] = Color{f(c1.R, c2.R, i+1), f(c1.G, c2.G, i+1), f(c1.B, c2.B, i+1)}
	}
	return colors
}

// ColorGradientFunc returns a function that returns the next color of
// [ColorGradient] on each call and starts over after the last one. It panics if steps
// is not positive.
func ColorGradientFunc(c1, c2 Color, steps int) func() Color {
	if steps <= 0 {
		panic(fmt.Sprintf("invalid gradient steps %d: must be > 0", steps))
	}
	colors := ColorGradient(c1, c2, steps)
	i := 0
	return func() Color {
		c := colors[i]
		i = (i + 1) % steps
		return c
	}
}

func colorFromInts(r, g, b int) (Color, error) {
	if min(r, g, b) < 0 || max(r, g, b) > 255 {
		return Color{}, fmt.Errorf("invalid RGB values [%d,%d,%d]: must be in [0,255]", r, g, b)
	}
	return Color{uint8(r), uint8(g), uint8(b)}, nil
}

func checkFactor(factor float32) {
	if !(factor >= 0 && factor <= 1) { // Also true for NaN.
		panic(fmt.Sprintf("invalid factor %v: must be in [0,1]", factor))
	}
}

func floor32(f float32) float32 { return float32(math.Floor(float64(f))) }

// round32 matches Math.round in Java: halves go up, NaN is 0, and values outside the
// int32 range are clamped to it.
func round32(f float32) int {
	if f != f {
		return 0
	}
	return int(min(max(math.Floor(float64(f)+0.5), math.MinInt32), math.MaxInt32))
}
