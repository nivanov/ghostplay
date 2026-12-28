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
	"fmt"
	"unicode"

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

// Pixel is a character with a foreground color, an optional background color and a
// tag. It is the smallest area that can be drawn on the screen. A pixel has no
// z-index, it can be drawn at any.
//
// Pixels can be compared with ==. The zero value is [XRayPixel].
type Pixel struct {
	Char rune
	Fg   Color
	Tag  int // Marks a pixel, for example as visited by a fill algorithm.

	bg    Color // Must be zero if hasBg is false, so that == works.
	hasBg bool
}

// XRayPixel is a transparent pixel that is never rendered. It is used for drawing on a
// canvas and in images.
var XRayPixel = Pixel{}

// NewPixel returns a pixel without a background color.
func NewPixel(char rune, fg Color) Pixel { return Pixel{Char: char, Fg: fg} }

// NewPixelBg returns a pixel with a background color.
func NewPixelBg(char rune, fg, bg Color) Pixel {
	return Pixel{Char: char, Fg: fg, bg: bg, hasBg: true}
}

// PixelRange returns a pixel for each character from first to last, both inclusive. It
// panics if first > last.
func PixelRange(first, last rune, f func(rune) Pixel) []Pixel {
	if first > last {
		panic(fmt.Sprintf("ghostplay: first character %q must be <= last character %q", first, last))
	}
	pxs := make([]Pixel, 0, last-first+1)
	for ch := first; ch <= last; ch++ {
		pxs = append(pxs, f(ch))
	}
	return pxs
}

// PixelSeq returns a pixel for each character of s.
func PixelSeq(s string, f func(rune) Pixel) []Pixel {
	pxs := make([]Pixel, 0, len(s))
	for _, ch := range s {
		pxs = append(pxs, f(ch))
	}
	return pxs
}

// Bg returns the background color. The second result is false if there is none, and
// then rendering the pixel does not set a background color.
func (p Pixel) Bg() (Color, bool) { return p.bg, p.hasBg }

// IsXRay reports whether the pixel is transparent, which depends only on its
// character. See [XRayPixel].
func (p Pixel) IsXRay() bool { return p.Char == XRayPixel.Char }

// ANSI returns the ANSI sequence that renders the pixel.
func (p Pixel) ANSI() string {
	s := ansi.ResetAll + p.Fg.FgANSI()
	if p.hasBg {
		s += p.bg.BgANSI()
	}
	return s + string(p.Char)
}

// ToLower returns the pixel with its character in lower case.
func (p Pixel) ToLower() Pixel { return p.WithChar(unicode.ToLower(p.Char)) }

// ToUpper returns the pixel with its character in upper case.
func (p Pixel) ToUpper() Pixel { return p.WithChar(unicode.ToUpper(p.Char)) }

// Inverse returns the pixel with its foreground and background colors swapped. A pixel
// without a background color is returned unchanged.
func (p Pixel) Inverse() Pixel {
	if p.hasBg {
		p.Fg, p.bg = p.bg, p.Fg
	}
	return p
}

// WithChar returns the pixel with a new character.
func (p Pixel) WithChar(char rune) Pixel {
	p.Char = char
	return p
}

// WithFg returns the pixel with a new foreground color.
func (p Pixel) WithFg(fg Color) Pixel {
	p.Fg = fg
	return p
}

// WithBg returns the pixel with a new background color.
func (p Pixel) WithBg(bg Color) Pixel {
	p.bg, p.hasBg = bg, true
	return p
}

// WithoutBg returns the pixel without a background color.
func (p Pixel) WithoutBg() Pixel {
	p.bg, p.hasBg = Color{}, false
	return p
}

// WithTag returns the pixel with a new tag.
func (p Pixel) WithTag(tag int) Pixel {
	p.Tag = tag
	return p
}

// WithLighterFg returns the pixel with a lighter foreground color. See [Color.Lighter].
func (p Pixel) WithLighterFg(factor float32) Pixel { return p.WithFg(p.Fg.Lighter(factor)) }

// WithDarkerFg returns the pixel with a darker foreground color. See [Color.Darker].
func (p Pixel) WithDarkerFg(factor float32) Pixel { return p.WithFg(p.Fg.Darker(factor)) }

// WithLighterBg returns the pixel with a lighter background color. A pixel without a
// background color is returned unchanged. See [Color.Lighter].
func (p Pixel) WithLighterBg(factor float32) Pixel {
	if !p.hasBg {
		return p
	}
	return p.WithBg(p.bg.Lighter(factor))
}

// WithDarkerBg returns the pixel with a darker background color. A pixel without a
// background color is returned unchanged. See [Color.Darker].
func (p Pixel) WithDarkerBg(factor float32) Pixel {
	if !p.hasBg {
		return p
	}
	return p.WithBg(p.bg.Darker(factor))
}

// String returns the pixel as text for logs. Use [Pixel.ANSI] to render it.
func (p Pixel) String() string {
	bg := "none"
	if p.hasBg {
		bg = p.bg.String()
	}
	return fmt.Sprintf("Pixel [%q, fg=%v, bg=%s, tag=%d]", p.Char, p.Fg, bg, p.Tag)
}
