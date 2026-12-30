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

package main

import (
	"math"
	"strconv"
	"strings"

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

// scheme has the colors of a cave. Dirt, walls, steel, boulders, diamonds and flies only use the background
// color and the colors 1 to 3.
type scheme struct {
	bg, c1, c2, c3 gp.Color
	amoeba, slime  gp.Color
}

// atariColors are the colors for the codes in the cave files of the Atari version.
var atariColors = map[uint8]int{
	0x00: 0x000000, 0x04: 0x404040, 0x06: 0x5b595d, 0x08: 0x808080, 0x0c: 0xbebebe,
	0x14: 0x64421f, 0x16: 0x986000,
	0x20: 0x380f0c, 0x24: 0x69312c, 0x26: 0x98510e, 0x2c: 0xffb263, 0x2e: 0xfdcf81,
	0x30: 0x3a0000, 0x34: 0x56252b, 0x36: 0x9a464c, 0x3c: 0xe8a7ae, 0x3e: 0xffc6cc,
	0x44: 0x671869, 0x46: 0x893d8e, 0x4c: 0xe0a4ea,
	0x54: 0x3f2f88, 0x56: 0x4d378a, 0x5a: 0xa58ae0, 0x5c: 0xc6abef,
	0x66: 0x4a42b0,
	0x72: 0x282984, 0x74: 0x1b3790, 0x76: 0x0d4596, 0x7c: 0x78a4db,
	0x84: 0x12489c, 0x86: 0x2c64b4,
	0x96: 0x1963a2,
	0xa4: 0x0a5651, 0xa6: 0x267a74,
	0xb4: 0x165f08, 0xb6: 0x367f28,
	0xc4: 0x2f5f00, 0xc6: 0x4f7f00, 0xcc: 0xa9c83c,
	0xd4: 0x4e5606, 0xd6: 0x6b7800,
	0xe6: 0x856d00,
	0xf6: 0x986000, 0xfc: 0xf1ba2d,
}

// c64Colors is the palette "Vice new" of GDash, with the names from cave files in lower case.
var c64Colors = map[string]int{
	"black": 0x000000, "white": 0xffffff, "red": 0x894036, "cyan": 0x7abfc7,
	"purple": 0x8a46ae, "green": 0x68a941, "blue": 0x3e31a2, "yellow": 0xd0dc71,
	"orange": 0x905f25, "brown": 0x5c4700, "lightred": 0xbb776d, "gray1": 0x555555,
	"gray2": 0x808080, "lightgreen": 0xacea88, "lightblue": 0x7c70da, "gray3": 0xababab,
}

// atariSchemes are the codes of the colors for the caves of both games, in the order of the caves: the
// background, 1, 2, 3, amoeba and slime. They are from the cave files of the Atari version in GDash.
var atariSchemes = [2][]string{
	{
		"20 26 06 0c d4 d4", "00 44 76 cc 04 04", "00 c4 46 4c 04 04", "00 74 36 3c d4 d4", "00 76 44 7c 04 04",
		"00 14 56 4c 04 04", "00 84 46 0c d4 d4", "00 24 46 3c d4 d4", "00 34 96 7c 04 04", "00 74 08 2c 00 00",
		"30 36 76 7c 04 04", "00 84 26 0c d4 d4", "00 04 26 2c 00 00", "00 06 54 5a d4 d4", "00 76 36 7c 14 14",
		"00 74 26 2c d4 d4", "00 06 26 fc 00 00", "00 36 76 7c 04 04", "00 24 56 2c d4 d4", "00 74 36 7c 04 04",
	},
	{
		"00 a4 46 0c 56 56", "00 36 76 7c d4 d4", "00 74 36 3e 66 66", "00 a4 26 2e d4 d4", "00 f6 44 7c a6 a6",
		"00 06 26 fc 72 72", "00 14 56 4c 16 16", "00 44 76 cc f6 f6", "00 34 96 7c d4 d4", "00 b4 36 7c b6 b6",
		"00 04 26 2c 56 56", "00 84 16 0c 46 46", "00 34 76 7c 86 86", "00 24 56 2c 96 96", "00 84 08 2c c6 c6",
		"00 d4 26 5c 72 72", "00 c4 46 4c a6 a6", "00 84 e6 0c 26 26", "00 14 46 3c 36 36", "00 d6 36 7c e6 e6",
	},
}

// parseScheme returns the scheme for the names of 6 colors, or false if one of them isn't known.
func parseScheme(names []string) (scheme, bool) {
	if len(names) != 6 {
		return scheme{}, false
	}
	var colors [6]gp.Color
	for i, name := range names {
		name = strings.ToLower(name)
		rgb, ok := c64Colors[name]
		if !ok {
			code, err := strconv.ParseUint(strings.TrimPrefix(name, "atari"), 16, 8)
			if err != nil {
				return scheme{}, false
			}
			if rgb, ok = atariColors[uint8(code)]; !ok {
				return scheme{}, false
			}
		}
		colors[i] = gp.ColorFromRGB(rgb)
	}
	s := scheme{colors[0], colors[1], colors[2], colors[3], colors[4], colors[5]}
	s.separate()
	return s, true
}

// scheme returns the colors of the cave with the given index. Caves from other files have their own ones,
// or those of the first cave if these aren't known.
func (set *caveSet) scheme(i int) scheme {
	if i < len(set.schemes) {
		if s, ok := parseScheme(strings.Fields(set.schemes[i])); ok {
			return s
		}
	}
	names := set.caves[i].colors
	switch len(names) { // As in GDash.
	case 3:
		names = []string{"black", names[0], names[1], names[2], names[2], names[0]}
	case 5:
		names = []string{names[1], names[2], names[3], names[4], names[4], names[2]}
	case 7:
		names = names[1:] // Without the border.
	}
	if s, ok := parseScheme(names); ok {
		return s
	}
	s, _ := parseScheme(strings.Fields(atariSchemes[0][0]))
	return s
}

// separate makes the colors 1 to 3 different from each other, also in the palette of 256 colors.
func (s *scheme) separate() {
	for range 20 {
		c1, c2, c3 := s.c1.Xterm(), s.c2.Xterm(), s.c3.Xterm()
		switch {
		case c3 != c1 && c3 != c2 && c1 != c2:
			return
		case c1 == c2:
			s.c1, s.c2 = s.c1.Darker(0.1), s.c2.Lighter(0.1)
		case s.c3.Luma() < 240:
			s.c3 = s.c3.Lighter(0.1)
		case c3 == c1:
			s.c1 = s.c1.Darker(0.1)
		default:
			s.c2 = s.c2.Darker(0.1)
		}
	}
}

// contrast returns the contrast ratio of two colors after WCAG, from 1 to 21.
func contrast(a, b gp.Color) float64 {
	light := func(c gp.Color) float64 {
		channel := func(v uint8) float64 {
			f := float64(v) / 255
			if f <= 0.04045 {
				return f / 12.92
			}
			return math.Pow((f+0.055)/1.055, 2.4)
		}
		return 0.2126*channel(c.R) + 0.7152*channel(c.G) + 0.0722*channel(c.B)
	}
	la, lb := light(a), light(b)
	return (max(la, lb) + 0.05) / (min(la, lb) + 0.05)
}

const minContrast = 3

// readable returns the color, or a lighter one with the same hue if it is too close to the background.
func readable(c, bg gp.Color) gp.Color {
	for range 50 {
		if contrast(c, bg) >= minContrast {
			break
		}
		c = c.Lighter(0.06)
	}
	return c
}

var (
	white       = gp.ColorFromRGB(0xffffff)
	screenColor = gp.ColorFromRGB(0x01121a) // Of the title and the end screens.
	logoColor   = gp.ColorFromRGB(0xe51d0c)
	lampColor   = gp.ColorFromRGB(0xffe27a)
	minerColor  = gp.ColorFromRGB(0xff5aaa)
	exitColor   = gp.ColorFromRGB(0x40ff60)

	fireColors = []gp.Color{
		white, gp.ColorFromRGB(0xfff080), gp.ColorFromRGB(0xffb020), gp.ColorFromRGB(0xe84010), gp.ColorFromRGB(0x701008),
	}
)

// skin has the colors of the surfaces and characters of a cave.
type skin struct {
	scheme

	dirtBg             [cellH]gp.Color
	dirtFg, dirtSpeck  gp.Color
	wallBg, wallFg     gp.Color
	steelBg, steelFg   gp.Color
	boulderBg          [cellH]gp.Color // In the middle.
	boulderSide        gp.Color
	boulderFg          [cellH]gp.Color
	diamondBg          [cellH]gp.Color
	diamondFg          gp.Color // The stripes.
	diamondEdge        gp.Color
	flyBg, flyFg       gp.Color
	flyEdge            gp.Color
	butterflyBg        gp.Color
	head, lamp, body   gp.Color
	exit               gp.Color
	needFg, restFg     gp.Color // In the status line.
	amoebaFg, slimeFg  gp.Color
	sparkles, crumbs   []gp.Color
	diamondBirthColors []gp.Color
}

func newSkin(s scheme) *skin {
	if gp.Uses8BitColors() { // They have no such dark colors.
		s.bg = gp.ColorBlack
	}
	mix := func(a, b gp.Color, f float32) gp.Color { return gp.MixColors(a, b, f) }
	over := func(c gp.Color, part float32) gp.Color { return mix(s.bg, c, part) }
	read := func(c gp.Color) gp.Color { return readable(c, s.bg) }
	k := &skin{
		scheme:      s,
		dirtBg:      [cellH]gp.Color{over(s.c1, 0.62), over(s.c1, 0.42)},
		dirtFg:      s.c1.Lighter(0.15),
		dirtSpeck:   s.c2.Lighter(0.1),
		wallBg:      over(s.c2, 0.55),
		wallFg:      s.c3,
		steelBg:     over(s.c2, 0.7),
		steelFg:     s.c2.Darker(0.75),
		boulderBg:   [cellH]gp.Color{mix(s.c2, s.c3, 0.35), s.c2},
		boulderSide: over(s.c2, 0.5),
		boulderFg:   [cellH]gp.Color{read(s.c3), read(mix(s.c2, s.c3, 0.5))},
		diamondBg:   [cellH]gp.Color{s.c3.Lighter(0.5), s.c3},
		diamondFg:   read(s.c2.Darker(0.2)),
		diamondEdge: read(s.c3.Lighter(0.4)),
		flyBg:       s.c2.Darker(0.65),
		flyFg:       read(white),
		flyEdge:     read(s.c3),
		butterflyBg: over(s.c2, 0.6),
		head:        read(white),
		lamp:        read(lampColor),
		body:        read(minerColor),
		exit:        read(exitColor),
		needFg:      readable(s.c2.Lighter(0.3), gp.ColorBlack),
		restFg:      readable(s.c3, gp.ColorBlack),
		amoebaFg:    s.amoeba.Darker(0.6),
		slimeFg:     s.slime.Darker(0.5),
		sparkles:    []gp.Color{white, s.c3.Lighter(0.4), s.c3, s.c3.Darker(0.5)},
		crumbs:      []gp.Color{s.c1.Lighter(0.35), s.c1, s.c2, s.c1.Darker(0.5)},
	}
	if gp.Uses8BitColors() { // The palette turns dark colors into gray, so the surfaces are lighter.
		k.dirtBg = [cellH]gp.Color{s.c1, s.c1}
		k.dirtFg = s.c1.Lighter(0.35)
		k.wallBg = s.c2.Darker(0.15)
		k.steelBg = s.c2
	}
	k.diamondBirthColors = []gp.Color{white, s.c3.Lighter(0.6), s.c3, s.c3, s.c3}
	return k
}
