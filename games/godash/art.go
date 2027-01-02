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
	"github.com/nivanov/ghostplay/prefabs/shaders"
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

// art is the characters of a cell. A space is transparent, or shows the background color of the cell.
type art [cellH]string

// tile is a cell with colors.
type tile [cellH][cellW]gp.Pixel

// All elements can be told apart by their shapes alone.
var (
	boulderArt = [...]art{ // A mark goes around while it rolls.
		{`/""\`, `\__/`},
		{`/"'\`, `\__/`},
		{`/""\`, `\_,/`},
		{`/""\`, `\,_/`},
		{`/'"\`, `\__/`},
	}
	diamondArt = art{`/==\`, `\==/`}
	wallArt    = art{`_|__`, `__|_`}
	steelArt   = art{`o o `, ` o o`}
	magicArt   = [...]art{{`*~*~`, `~*~*`}, {`~*~*`, `*~*~`}}
	slimeArt   = [...]art{{`~-~-`, `-~-~`}, {`-~-~`, `~-~-`}}
	fireflyArt = [...]art{{` /\ `, ` \/ `}, {` <> `, ` <> `}}
	// The first and the last column of the second one are transparent.
	butterflyArt = [...]art{{`\\//`, `//\\`}, {` \/ `, ` /\ `}}
	exitArt      = [...]art{{`.--.`, `|##|`}, {`.--.`, `|  |`}}
	inboxArt     = art{`+--+`, `+--+`}
	birthArt     = [...]art{{` .. `, ` '' `}, {`.**.`, `'**'`}, {` ▀▀ `, ` ▀▀ `}}
	explosionArt = [...]art{{`####`, `####`}, {`*##*`, `*##*`}, {`%**%`, `%**%`}, {`+:*'`, `.*:+`}, {`. ' `, ` ' .`}}
	coverArt     = art{`o o `, ` o o`}

	// The upper half of the first row is the head, and the lower half is the body, see [skin.playerTile].
	standArt     = art{` ▀▀*`, ` ▛▜ `}
	blinkArt     = art{` ▀▀.`, ` ▛▜ `}
	tapArt       = art{` ▀▀*`, ` ▛▀ `}
	runArt       = [...]art{{` ▀▀*`, `▗▛▚▖`}, {` ▀▀*`, ` ▜▌ `}}
	climbArt     = [...]art{{`▖▀▀*`, ` ▛▟ `}, {`▘▀▀*`, ` ▙▜ `}}
	pushArt      = [...]art{{` ▀▀*`, `▗▛▚=`}, {` ▀▀*`, ` ▜▌=`}}
	snapArt      = art{` ▀▀*`, ` ▛▜>`}
	snapUpArt    = art{` ▀▀^`, ` ▛▜ `}
	snapDownArt  = art{` ▀▀*`, ` ▛▜v`}
	soulArt      = art{` () `, ` || `}
	mirroredArt  = mirrorPairs(`/\`, `<>`, `()`, `▛▜`, `▙▟`, `▚▞`, `▗▖`, `▘▝`, `▌▐`)
	dirtChars    = []rune(`.:,'.,:.`)
	amoebaChars  = []rune(`oO..`)
	numIdleTicks = 5 * gp.FPS // Until a player who stands still taps with a foot.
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

// paint sets all pixels of the tile. If bg returns false, the background is transparent, and spaces are not
// drawn at all.
func (t *tile) paint(a art, fg func(x, y int) gp.Color, bg func(x, y int) (gp.Color, bool)) {
	for y, row := range a {
		x := -1
		for _, ch := range row {
			x++
			switch b, ok := bg(x, y); {
			case ok:
				t[y][x] = gp.NewPixelBg(ch, fg(x, y), b)
			case ch == ' ':
				t[y][x] = gp.XRayPixel
			default:
				t[y][x] = gp.NewPixel(ch, fg(x, y))
			}
		}
	}
}

// draw draws the part of the tile inside of clip at a position of the canvas.
func (t tile) draw(c *gp.Canvas, clip gp.Rect, x, y, z int) {
	for dy := range cellH {
		for dx := range cellW {
			if clip.Contains(x+dx, y+dy) {
				c.DrawPixel(t[dy][dx], x+dx, y+dy, z)
			}
		}
	}
}

func noBg(int, int) (gp.Color, bool) { return gp.Color{}, false }

func oneColor(c gp.Color) func(int, int) gp.Color { return func(int, int) gp.Color { return c } }

func isOuter(x int) bool { return x == 0 || x == cellW-1 }

// tileOf returns the look of an element in a cell of the map. tick counts frames, and turn is how far a
// boulder has rolled, in quarters.
func (k *skin) tileOf(e element, x, y, tick, turn int) tile {
	var t tile
	solid := func(c gp.Color) func(int, int) (gp.Color, bool) {
		return func(int, int) (gp.Color, bool) { return c, true }
	}
	tick += int(shaders.Hash(x, y) * 100) // So that not all cells change in the same frame.
	switch {
	case e == elDirt:
		for dy := range cellH {
			for dx := range cellW {
				n := shaders.Hash(x*cellW+dx, y*cellH+dy)
				fg := k.dirtFg
				if n < 1.0/6 {
					fg = k.dirtSpeck
				}
				ch := dirtChars[int(shaders.Hash(y*cellH+dy, x*cellW+dx)*float32(len(dirtChars)))%len(dirtChars)]
				t[dy][dx] = gp.NewPixelBg(ch, fg, k.dirtBg[dy])
			}
		}
	case e == elWall || e == elExpandingWall || e == elMagicWall:
		t.paint(wallArt, oneColor(k.wallFg), solid(k.wallBg))
	case e == elSteel || e == elExitClosed:
		t.paint(steelArt, oneColor(k.steelFg), solid(k.steelBg))
	case e.isBoulder():
		a := boulderArt[0]
		if turn != 0 {
			a = boulderArt[1+(turn%4+4)%4]
		}
		t.paint(a, func(_, dy int) gp.Color { return k.boulderFg[dy] }, func(dx, dy int) (gp.Color, bool) {
			if isOuter(dx) {
				return k.boulderSide, true
			}
			return k.boulderBg[dy], true
		})
	case e.isDiamond():
		glint := tick%90 - x%4*3 // It runs from left to right.
		t.paint(diamondArt, func(dx, _ int) gp.Color {
			switch {
			case glint >= 0 && glint/2 == dx:
				return white
			case isOuter(dx):
				return k.diamondEdge
			}
			return k.diamondFg
		}, func(dx, dy int) (gp.Color, bool) {
			if glint >= 0 && glint/2 == dx && !isOuter(dx) {
				return white, true
			}
			return k.diamondBg[dy], !isOuter(dx)
		})
	case e.isFirefly():
		t.paint(fireflyArt[tick/6%2], oneColor(k.flyFg), func(dx, _ int) (gp.Color, bool) {
			if isOuter(dx) {
				return k.c3, true
			}
			return k.flyBg, true
		})
	case e.isButterfly():
		t.paint(butterflyArt[tick/5%2], func(dx, _ int) gp.Color {
			if isOuter(dx) {
				return k.flyEdge
			}
			return k.flyFg
		}, func(dx, _ int) (gp.Color, bool) { return k.butterflyBg, !isOuter(dx) })
	case e == elAmoeba:
		for dy := range cellH {
			for dx := range cellW {
				fx, fy := float32(x*cellW+dx), float32(y*cellH+dy)
				n := shaders.Noise(fx*0.45+float32(tick/lightTicks)*0.02, fy*0.9)
				ch := ' '
				if spot := shaders.Hash(x*cellW+dx, (y*cellH+dy)*3+tick/24); spot < 0.22 {
					ch = amoebaChars[int(spot/0.22*4)%4]
				}
				t[dy][dx] = gp.NewPixelBg(ch, k.amoebaFg, gp.MixColors(k.amoeba, k.amoebaFg, 0.45*n))
			}
		}
	case e == elSlime:
		t.paint(slimeArt[tick/12%2], oneColor(k.slimeFg), solid(k.slime))
	case e == elExitOpen:
		t.paint(exitArt[tick/8%2], oneColor(k.exit), noBg)
	case e == elInbox:
		if tick/5%2 == 0 {
			t.paint(steelArt, oneColor(k.steelFg), solid(k.steelBg))
		} else {
			t.paint(inboxArt, oneColor(k.boulderFg[0]), solid(k.bg))
		}
	case e.isBirth():
		t.paint(birthArt[e-elBirth1], oneColor(k.lamp), noBg)
	case e.isExplosion():
		t.paintStage(int(e-elExplosion1), fireColors, k.bg)
	case e.isDiamondBirth():
		t.paintStage(int(e-elDiamondBirth1), k.diamondBirthColors, k.bg)
	default:
		t.paint(art{"    ", "    "}, oneColor(k.bg), solid(k.bg))
	}
	return t
}

// paintStage draws a stage of an explosion, from 0 to 4. It gets darker from one to the next.
func (t *tile) paintStage(stage int, colors []gp.Color, bg gp.Color) {
	heat := []float32{1, 0.8, 0.5, 0.25, 0.08}[stage]
	behind := gp.MixColors(bg, colors[min(stage+1, len(colors)-1)], heat)
	t.paint(explosionArt[stage], oneColor(colors[stage]), func(int, int) (gp.Color, bool) { return behind, true })
}

// magicTile returns the look of an active magic wall.
func (k *skin) magicTile(x, y, tick int) tile {
	var t tile
	phase := tick/4 + x + y
	t.paint(magicArt[phase%2], oneColor(white), func(dx, dy int) (gp.Color, bool) {
		wave := 0.5 + 0.5*sin(float32(x*cellW+dx)*0.9+float32(y*cellH+dy)*1.7-float32(tick/lightTicks)*0.6)
		return gp.MixColors(k.wallBg, k.c3, wave), true
	})
	return t
}

// playerTile returns the look of the player. The lamp is next to the head.
func (k *skin) playerTile(a art) tile {
	var t tile
	t.paint(a, func(x, y int) gp.Color {
		switch {
		case y == 0 && !isOuter(x):
			return k.head
		case y == 0 && !isLimb(a, x):
			return k.lamp
		}
		return k.body
	}, func(x, y int) (gp.Color, bool) { return k.body, y == 0 && !isOuter(x) })
	return t
}

// isLimb reports whether the character next to the head is a hand.
func isLimb(a art, x int) bool {
	ch := []rune(a[0])[x]
	return ch >= '▖' && ch <= '▟'
}
