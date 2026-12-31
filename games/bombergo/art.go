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

import gp "github.com/nivanov/ghostplay"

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

// The size of a tile in characters.
const (
	tileW = 6
	tileH = 3
)

// art is a picture of one tile. It has 2 dots in each character, one above the other, and characters over
// them. The letters of the dots are keys of a palette, and a dot is transparent.
type art struct {
	dots [2 * tileH]string
	text [tileH]string
}

type artPalette map[byte]gp.Color

// draw draws the picture. A character that is only half covered shows the background in the other half.
func (a *art) draw(c *gp.Canvas, clip gp.Rect, x, y, z int, pal artPalette, f func(gp.Color) gp.Color) {
	if f == nil {
		f = func(c gp.Color) gp.Color { return c }
	}
	for dy := range tileH {
		for dx := range tileW {
			if !clip.Contains(x+dx, y+dy) {
				continue
			}
			top, hasTop := pal[a.dots[2*dy][dx]]
			bottom, hasBottom := pal[a.dots[2*dy+1][dx]]
			char := byte(' ')
			if dx < len(a.text[dy]) {
				char = a.text[dy][dx]
			}
			var px gp.Pixel
			switch {
			case char != ' ' && hasBottom:
				px = gp.NewPixelBg(rune(char), f(pal['k']), f(bottom))
			case char != ' ':
				px = gp.NewPixel(rune(char), f(pal['w']))
			case hasTop && hasBottom && top == bottom:
				px = gp.NewPixelBg(' ', f(top), f(top))
			case hasTop && hasBottom:
				px = gp.NewPixelBg('▀', f(top), f(bottom))
			case hasTop:
				px = gp.NewPixel('▀', f(top))
			case hasBottom:
				px = gp.NewPixel('▄', f(bottom))
			default:
				continue
			}
			c.DrawPixel(px, x+dx, y+dy, z)
		}
	}
}

var mirroredChars = map[byte]byte{'/': '\\', '\\': '/', '(': ')', ')': '(', '<': '>', '>': '<', '[': ']', ']': '['}

// mirrored returns the picture with left and right exchanged.
func (a art) mirrored() art {
	flip := func(s string, isText bool) string {
		if s == "" {
			return s
		}
		b := make([]byte, tileW)
		for i := range b {
			ch := byte(' ')
			if i < len(s) {
				ch = s[i]
			}
			if m, ok := mirroredChars[ch]; ok && isText {
				ch = m
			}
			b[tileW-1-i] = ch
		}
		return string(b)
	}
	for i, s := range a.dots {
		a.dots[i] = flip(s, false)
	}
	for i, s := range a.text {
		a.text[i] = flip(s, true)
	}
	return a
}

// The player: h helmet, l lamp, f face, r scarf, s suit, b boots.
var (
	playerDown = [3]art{
		{[6]string{"..ll..", ".hhhh.", ".hffh.", ".rffr.", ".ssss.", ".b..b."}, [3]string{"", "  ..  "}},
		{[6]string{"..ll..", ".hhhh.", ".hffh.", ".rffr.", ".ssss.", ".b...."}, [3]string{"", "  ..  "}},
		{[6]string{"..ll..", ".hhhh.", ".hffh.", ".rffr.", ".ssss.", "....b."}, [3]string{"", "  ..  "}},
	}
	playerUp = [3]art{
		{[6]string{"..hh..", ".hhhh.", ".hhhh.", ".rrrr.", ".ssss.", ".b..b."}, [3]string{}},
		{[6]string{"..hh..", ".hhhh.", ".hhhh.", ".rrrr.", ".ssss.", ".b...."}, [3]string{}},
		{[6]string{"..hh..", ".hhhh.", ".hhhh.", ".rrrr.", ".ssss.", "....b."}, [3]string{}},
	}
	playerRight = [3]art{
		{[6]string{"..hhl.", ".hhhh.", ".hhff.", ".rrff.", "..sss.", "..b.b."}, [3]string{"", "    . "}},
		{[6]string{"..hhl.", ".hhhh.", ".hhff.", ".rrff.", "..sss.", ".b...b"}, [3]string{"", "    . "}},
		{[6]string{"..hhl.", ".hhhh.", ".hhff.", ".rrff.", "..sss.", "...b.."}, [3]string{"", "    . "}},
	}
	playerWave = art{[6]string{"..ll..", "bhhhhb", ".hffh.", ".rffr.", ".ssss.", ".b..b."}, [3]string{"", "  ..  "}}
)

func playerPalette() artPalette {
	return artPalette{
		'h': helmetColor, 'l': hex(0xfff6c8), 'f': faceColor, 'r': scarfColor, 's': suitColor, 'b': bootColor,
		'k': ink, 'w': white,
	}
}

// enemyArt has 2 frames for each type. The letter a is the body, d its dark parts, and c its light ones.
// The eyes are added when it is drawn.
var enemyArt = [numTypes + 1][2]art{
	typePuff: {
		{[6]string{"..aa..", ".acaa.", "aaaaaa", "aaaaaa", ".aaaa.", "..dd.."}, [3]string{}},
		{[6]string{"......", ".aaaa.", "acaaaa", "aaaaaa", "aaaaaa", "..dd.."}, [3]string{}},
	},
	typeDrip: {
		{[6]string{"..a...", "..aa..", ".acaa.", ".aaaa.", "aaaaaa", ".dddd."}, [3]string{}},
		{[6]string{"...a..", "..aa..", ".aaca.", ".aaaa.", "aaaaaa", "d.dd.d"}, [3]string{}},
	},
	typeKeg: {
		{[6]string{".aaaa.", "dddddd", "aaaaaa", "aaaaaa", "dddddd", ".aaaa."}, [3]string{}},
		{[6]string{".aaaa.", "aaaaaa", "dddddd", "aaaaaa", "aaaaaa", ".dddd."}, [3]string{}},
	},
	typeGrin: {
		{[6]string{".aaaa.", "aaaaaa", "aaaaaa", "aaaaaa", "awwwwa", ".aaaa."}, [3]string{}},
		{[6]string{".aaaa.", "aaaaaa", "aaaaaa", "awwwwa", "awwwwa", ".aaaa."}, [3]string{}},
	},
	typeGloop: {
		{[6]string{"......", "..ca..", ".aaaa.", "aaaaaa", "aaaaaa", "a.aa.a"}, [3]string{}},
		{[6]string{"......", "......", ".acaa.", ".aaaa.", "aaaaaa", ".aa.aa"}, [3]string{}},
	},
	typeWisp: {
		{[6]string{".cccc.", "aaaaaa", "aaaaaa", "aaaaaa", "aaaaaa", "a.a.a."}, [3]string{}},
		{[6]string{".cccc.", "aaaaaa", "aaaaaa", "aaaaaa", "aaaaaa", ".a.a.a"}, [3]string{}},
	},
	typeFang: {
		{[6]string{"a....a", "aaaaaa", "aaaaaa", "daaaad", ".wddw.", "..aa.."}, [3]string{}},
		{[6]string{"a....a", "aa..aa", "aaaaaa", "aaaaaa", "dwddwd", "..aa.."}, [3]string{}},
	},
	typeSpark: {
		{[6]string{"..aa..", "a.aa.a", "aaaaaa", "aaaaaa", "a.aa.a", "..aa.."}, [3]string{}},
		{[6]string{"a....a", ".aaaa.", ".aaaa.", ".aaaa.", ".aaaa.", "a....a"}, [3]string{}},
	},
}

func enemyPalette(t enemyType) artPalette {
	c := enemyColors[t]
	return artPalette{'a': c, 'd': c.Darker(0.35), 'c': c.Lighter(0.5), 'k': ink, 'w': white}
}

// enemyEyes returns the row, the columns and the character of the eyes.
func enemyEyes(d direction, sees, isStunned bool, tick int) (cols [2]int, char byte) {
	cols, char = [2]int{1, 4}, 'o'
	switch d {
	case dirLeft:
		cols = [2]int{0, 3}
	case dirRight:
		cols = [2]int{2, 5}
	case dirDown:
		cols = [2]int{2, 3}
	}
	switch {
	case isStunned:
		char = 'x'
	case sees:
		char = 'O'
	case tick%90 > 85:
		char = '-'
	}
	return cols, char
}

// The sizes of a bomb while it pulses: b body, d its dark side and c the light on it.
var bombArt = [2]art{
	{[6]string{"......", "......", "..cb..", ".bbbb.", ".bbdd.", "..dd.."}, [3]string{}},
	{[6]string{"......", "..bb..", ".cbbb.", "bbbbbb", "bbbddd", ".dddd."}, [3]string{}},
}

// itemArt is a power-up. Its symbol is added when it is drawn.
var itemArt = art{[6]string{"dddddd", "daaaad", "daaaad", "daaaad", "daaaad", "dddddd"}, [3]string{}}

// exitArt is the exit: d the frame, a the door.
var exitArt = art{[6]string{".dddd.", "daaaad", "daaaad", "daaaad", "daaaad", "daaaad"}, [3]string{}}
