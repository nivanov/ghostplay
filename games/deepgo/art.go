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
	"slices"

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

// art is the characters of a cell. A space is transparent.
type art [cellH]string

// All things can be told apart by their shapes alone. The characters face right.
var (
	playerArt      = art{` A_o`, `/|\ `}
	emptyHandedArt = art{` A_ `, `/|\ `}

	// Two frames of each creature, in the order of the kinds.
	creatureArt = [...][2]art{
		kindSnuffler: {{`(oo>`, ` /"\`}, {`(oo>`, ` "/\`}},
		kindBurr:     {{`\oo/`, `/||\`}, {`-oo-`, `-/\-`}},
		kindWeaver:   {{`/oo\`, `\/\/`}, {`/oo\`, `/\/\`}},
		kindFilch:    {{` ^.^`, `<_/ `}, {` ^.^`, `<_\ `}},
	}
	dazzledArt = [...]art{
		kindSnuffler: {`(@@>`, ` /"\`},
		kindBurr:     {`\@@/`, `/||\`},
		kindWeaver:   {`/@@\`, `\/\/`},
		kindFilch:    {` @.@`, `<_/ `},
	}

	// The columns of the eyes in the first row of a creature that faces right.
	eyeCols = [...][2]int{kindSnuffler: {1, 2}, kindBurr: {1, 2}, kindWeaver: {1, 2}, kindFilch: {1, 3}}

	lanternArt = art{` () `, ` '' `}
	relicArt   = art{` <> `, ` <> `}
	slabArt    = art{`[##]`, `[##]`}
	propArt    = art{` || `, ` || `}
	gasArt     = [...]art{{`' , `, `, ' `}, {` ' ,`, ` , '`}}
	webArt     = art{`\ |/`, `/ |\`}
	goldArt    = art{` $  `, `  $ `}
	rockArt    = art{`_/\_`, `\__/`}
	fireArt    = [...]art{{`^*^'`, `*^*^`}, {`'^*^`, `^*^*`}}

	// One kind of thing in the earth for each region: roots, gears, shells and embers. earthThings are longer.
	earthBits   = [4][]rune{[]rune(`~{}~`), []rune(`*o+*`), []rune(`@()c`), []rune(`'^'"`)}
	earthThings = [4][]string{
		{"~}", "{~", "~", "Y", "}~{"},
		{"(*)", "*", "+", "÷", "-*"},
		{"(·)", "(c", "9", "ɔ", "c)"},
		{"'^", "`", "^'", "\"", "'"},
	}

	// digitArt is the large font for the points of a kill, 3x3 characters for each digit.
	digitArt = [10][3]string{
		{"█▀█", "█ █", "▀▀▀"}, {"▄█ ", " █ ", "▀▀▀"}, {"▀▀█", "█▀▀", "▀▀▀"}, {"▀▀█", " ▀█", "▀▀▀"},
		{"█ █", "▀▀█", "  ▀"}, {"█▀▀", "▀▀█", "▀▀▀"}, {"█▀▀", "█▀█", "▀▀▀"}, {"▀▀█", "  █", "  ▀"},
		{"█▀█", "█▀█", "▀▀▀"}, {"█▀█", "▀▀█", "▀▀▀"},
	}

	mirroredArt = mirrorPairs(`/\`, `<>`, `()`, `{}`)
)

func mirrorPairs(pairs ...string) map[rune]rune {
	m := map[rune]rune{}
	for _, p := range pairs {
		r := []rune(p)
		m[r[0]], m[r[1]] = r[1], r[0]
	}
	return m
}

// mirrored returns the art for the other direction.
func (a art) mirrored() art {
	for y, row := range a {
		r := []rune(row)
		slices.Reverse(r)
		for x, ch := range r {
			if m, ok := mirroredArt[ch]; ok {
				r[x] = m
			}
		}
		a[y] = string(r)
	}
	return a
}

// draw draws the characters. They keep the background that is there. fg can depend on the character.
func (a art) draw(c *gp.Canvas, x, y, z int, fg func(ch rune, col, row int) gp.Color) {
	for row, line := range a {
		col := 0
		for _, ch := range line {
			if ch != ' ' {
				c.DrawPixel(gp.NewPixel(ch, fg(ch, col, row)), x+col, y+row, z)
			}
			col++
		}
	}
}

func solid(c gp.Color) func(rune, int, int) gp.Color {
	return func(rune, int, int) gp.Color { return c }
}
