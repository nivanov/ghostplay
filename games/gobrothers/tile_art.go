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

// The pictures of the tiles, 6x6 dots each. A tile has large areas of one
// color. Its pattern is on the edges that show, which depend on the tiles
// around it, and in a few dots.

// around is what is next to a tile.
type around struct{ above, below, left, right tile }

// drawTile draws a tile with its upper left corner at column x and dot row y.
// above is the tile over it, and ticks animates chimes, drums and the bronze.
func drawTile(p *painter, t, above tile, x, y int, th theme, ticks int) {
	drawTileAt(p, t, around{above, t, t, t}, x, y, th, ticks)
}

// drawTileAt is drawTile with all neighbors.
func drawTileAt(p *painter, t tile, n around, x, y int, th theme, ticks int) {
	s := &th.set
	switch t {
	case tileGround:
		drawGround(p, n, x, y, s)
	case tileStone:
		drawStone(p, n, x, y, s)
	case tilePlain:
		// A drum that has given what was in it.
		p.sprite(x, y, []string{" rrrr ", "rssssr", "rssssr", "wbbbbw", "wbbbbw", " wwww "},
			map[rune]gp.Color{'r': s.stoneLight, 's': s.stone, 'b': s.stoneDark, 'w': s.stoneDark.Darker(0.3)}, false, false)
	case tileBrick, tileBrickPower, tileBrickMany, tileBrickComet, tileBrickLife, tileBrickVine:
		// A brick with something in it looks like any other brick.
		p.fill(x, y, tileCols, tileDots, s.brick)
		p.fill(x, y+2, tileCols, 1, s.mortar)
		p.fill(x, y+5, tileCols, 1, s.mortar)
		p.fill(x+2, y, 1, 2, s.mortar)
		p.fill(x+5, y+3, 1, 2, s.mortar)
		if !n.above.solid() {
			p.fill(x, y, tileCols, 1, s.brickLight)
		}
	case tilePlatform:
		p.fill(x, y, tileCols, 1, s.platLight)
		p.fill(x, y+1, tileCols, 2, s.plat)
		p.dot(x+1, y+1, s.platDark)
		p.dot(x+4, y+1, s.platDark)
		// Posts hold the two ends.
		if n.left != tilePlatform {
			p.fill(x+1, y+3, 1, 2, s.platDark)
		}
		if n.right != tilePlatform {
			p.fill(x+4, y+3, 1, 2, s.platDark)
		}
	case tileIce:
		p.fill(x, y, tileCols, tileDots, hex(0xb9e6f5))
		p.fill(x, y+5, tileCols, 1, hex(0x7cb8d6))
		p.dot(x+1, y+1, colorWhite)
		p.dot(x+2, y+1, colorWhite)
		p.dot(x+1, y+2, colorWhite)
		if !n.above.solid() {
			p.fill(x, y, tileCols, 1, colorWhite)
		}
	case tileDrumChime, tileDrumPower:
		// The skin of a full drum glows slowly.
		k := ticks / 16 % 8
		k = min(k, 8-k) // 0 to 4 and back.
		skin := mix(hex(0xe9d3a0), hex(0xfffbe0), k, 4)
		p.sprite(x, y, []string{" rrrr ", "rssssr", "rssssr", "wbbbbw", "wbwwbw", " wwww "},
			map[rune]gp.Color{'r': colorCore, 's': skin, 'b': hex(0xd05060), 'w': hex(0x7a2a3c)}, false, false)
	case tileRimLeft, tileRimRight:
		p.fill(x, y, tileCols, tileDots, s.brick.Lighter(0.18))
		p.fill(x, y, tileCols, 1, s.rim)
		p.fill(x, y+5, tileCols, 1, s.mortar)
		if t == tileRimLeft {
			p.fill(x, y+1, 1, 4, s.mortar)
			p.fill(x+1, y+1, 1, 4, s.brickLight)
		} else {
			p.fill(x+5, y+1, 1, 4, s.mortar)
		}
	case tileFlueLeft, tileFlueRight:
		left := t == tileFlueLeft
		x0 := x
		if left {
			x0++
		}
		p.fill(x0, y, tileCols-1, tileDots, s.brick)
		p.fill(x0, y+2, tileCols-1, 1, s.mortar)
		p.fill(x0, y+5, tileCols-1, 1, s.mortar)
		if left {
			p.fill(x+1, y, 1, tileDots, s.mortar)
			p.fill(x+2, y, 1, tileDots, s.brickLight)
		} else {
			p.fill(x+4, y, 1, tileDots, s.mortar)
		}
	case tileLyingMouthTop, tileLyingMouthBottom:
		p.fill(x, y, tileCols, tileDots, s.brick.Lighter(0.18))
		p.fill(x, y, 1, tileDots, s.rim)
		p.fill(x+5, y, 1, tileDots, s.mortar)
		if t == tileLyingMouthTop {
			p.fill(x+1, y, 4, 1, s.mortar)
			p.fill(x+1, y+1, 4, 1, s.brickLight)
		} else {
			p.fill(x+1, y+5, 4, 1, s.mortar)
		}
	case tileLyingBodyTop, tileLyingBodyBottom:
		top := t == tileLyingBodyTop
		y0 := y
		if top {
			y0++
		}
		p.fill(x, y0, tileCols, tileDots-1, s.brick)
		p.fill(x+2, y0, 1, tileDots-1, s.mortar)
		if top {
			p.fill(x, y+1, tileCols, 1, s.mortar)
			p.fill(x, y+2, tileCols, 1, s.brickLight)
		} else {
			p.fill(x, y+4, tileCols, 1, s.mortar)
		}
	case tileBronze:
		p.fill(x, y, tileCols, tileDots, colorBronze)
		if n.above != tileBronze {
			// A bright surface with slow waves.
			p.fill(x, y, tileCols, 1, colorCore)
			k := (ticks/12 + x/tileCols) % 3
			p.fill(x+2*k, y+1, 2, 1, colorCore)
		} else {
			k := (x/tileCols + y/tileDots) % 3
			p.fill(x+k, y+2+k, 2, 1, hex(0xffae3c))
		}
	case tileRope:
		p.fill(x+3, y, 1, tileDots, colorRope)
		p.dot(x+2, y+1, colorRope.Darker(0.3))
		p.dot(x+2, y+4, colorRope.Darker(0.3))
		if n.below != tileRope {
			p.fill(x+2, y+4, 3, 2, colorGold) // The knot at the end.
		}
	case tileLever:
		p.sprite(x, y, []string{"rr    ", "rr    ", "  s   ", "   s  ", " iiii ", "iiiiii"},
			map[rune]gp.Color{'r': hex(0xff6a4a), 's': hex(0xd8dce8), 'i': colorStone}, false, false)
	case tileChime:
		drawChime(p, x, y, ticks)
	case tileVine:
		p.fill(x+2, y, 2, tileDots, s.vine)
		p.sprite(x, y, []string{"      ", "ll    ", " l    ", "      ", "    ll", "    l "},
			map[rune]gp.Color{'l': s.vine.Lighter(0.35)}, false, false)
		if n.above != tileVine {
			p.fill(x+3, y, 2, 1, s.vine.Lighter(0.5)) // The curled tip.
		}
	case tileSpring:
		drawSpring(p, x, y, th, 0)
	case tileMortar:
		p.fill(x, y+3, tileCols, 3, colorIron)
		p.fill(x+1, y+1, 4, 2, colorIron.Darker(0.2))
		p.fill(x, y+3, tileCols, 1, colorStone)
	case tileMortarBase:
		p.fill(x+1, y, 4, tileDots, colorIron.Darker(0.15))
		p.fill(x+1, y, 1, tileDots, colorStone)
		if !n.below.solid() || n.below != tileMortarBase {
			p.fill(x, y+5, tileCols, 1, colorIron)
		}
	case tileAir, tileHiddenLife, tileHiddenChime:
		// Nothing to see.
	}
}

// drawGround draws ground with the cap of its world on top and darker sides.
func drawGround(p *painter, n around, x, y int, s *tileSet) {
	p.fill(x, y, tileCols, tileDots, s.ground)
	p.dot(x+1, y+3, s.groundDark)
	p.dot(x+4, y+5, s.groundDark)
	if n.left != tileGround && !n.left.solid() {
		p.fill(x, y, 1, tileDots, s.groundDark)
	}
	if n.right != tileGround && !n.right.solid() {
		p.fill(x+tileCols-1, y, 1, tileDots, s.groundDark)
	}
	if n.below == tileAir {
		p.fill(x, y+tileDots-1, tileCols, 1, s.groundDark)
	}
	if n.above != tileGround {
		p.sprite(x, y, s.capArt, map[rune]gp.Color{'c': s.cap, 's': s.capUnder, 'l': s.capLight}, false, false)
	}
}

// drawStone draws stone: single blocks with a bevel, or in walls of the dark
// areas one surface with edges only where it ends.
func drawStone(p *painter, n around, x, y int, s *tileSet) {
	p.fill(x, y, tileCols, tileDots, s.stone)
	edge := func(t tile) bool { return !s.walls || t != tileStone }
	if edge(n.left) {
		p.fill(x, y, 1, tileDots, s.stoneLight)
	}
	if edge(n.right) {
		p.fill(x+tileCols-1, y, 1, tileDots, s.stoneDark)
	}
	if edge(n.above) {
		p.fill(x, y, tileCols, 1, s.stoneLight)
		if n.above == tileAir {
			p.fill(x, y, tileCols, 1, s.capLight)
		}
	}
	if edge(n.below) {
		p.fill(x, y+tileDots-1, tileCols, 1, s.stoneDark)
	}
	if s.walls {
		p.dot(x+3, y+2, s.stoneDark)
		p.dot(x+1, y+4, s.stoneDark)
	} else {
		p.dot(x+2, y+2, s.stoneDark)
		p.dot(x+3, y+3, s.stoneDark)
	}
}

// drawSpring draws a spring that is pressed down by depth dots, 0 to 3.
func drawSpring(p *painter, x, y int, th theme, depth int) {
	d := min(max(depth, 0), 3)
	p.fill(x, y+d, tileCols, 1, th.accent)
	// The coils get closer under the weight.
	for row := y + d + 1; row < y+5; row++ {
		if (y+5-row)%2 == 1 || d >= 2 {
			p.fill(x+1, row, 4, 1, colorStone)
		} else {
			p.fill(x+2, row, 2, 1, colorIron)
		}
	}
	p.fill(x, y+5, tileCols, 1, colorIron)
}

// chimeArt are the 4 pictures of the swinging chime, 'l' its bright core.
var chimeArt = [4][]string{
	{"  gg  ", " glgg ", " glgg ", "gglggg", "  dd  "},
	{" gg   ", " glg  ", "  glg ", " gglgg", "    d "},
	{"  gg  ", " glgg ", " glgg ", "gglggg", "  dd  "},
	{"   gg ", "  glg ", " glg  ", "gglgg ", " d    "},
}

// drawChime draws the small bell that is collected.
func drawChime(p *painter, x, y, ticks int) {
	p.actor(x, y, chimeArt[ticks/10%4], map[rune]gp.Color{'g': colorGold, 'l': colorCore, 'd': hex(0xd89858)}, false, false)
}

// drawBelfry draws the bell above the top of a bell rope.
func drawBelfry(p *painter, x, y int, th theme) { drawBelfrySwing(p, x, y, th, 0) }

// drawBelfrySwing is drawBelfry with the bell swung by -1, 0 or 1 dots.
func drawBelfrySwing(p *painter, x, y int, th theme, swing int) {
	s := &th.set
	p.sprite(x-3, y-9, []string{
		"     rr     ",
		"  rrrrrrrr  ",
		"rrrrrrrrrrrr",
		" t        t ",
		" t        t ",
		" t        t ",
		" t        t ",
		" t        t ",
		" t        t ",
	}, map[rune]gp.Color{'r': s.brickLight, 't': s.platLight}, false, false)
	colors := map[rune]gp.Color{'g': colorGold, 'l': colorCore, 'd': s.mortar}
	p.sprite(x, y-6, []string{"  gg  "}, colors, false, false)
	p.sprite(x+swing, y-5, []string{" glgg ", " glgg ", "gglggg"}, colors, false, false)
	p.sprite(x-swing, y-2, []string{"  dd  "}, colors, false, false)
	p.fill(x+3, y-1, 1, 1, colorRope)
}

// drawSoot marks an entrance that can be used: the soot of its smoke on the
// rim of an upright flue, or around the mouth of a lying one.
func drawSoot(p *painter, x, y int, lying bool) {
	soot, ember := hex(0x241c20), hex(0xff8a3a)
	if lying {
		p.fill(x, y+3, 1, 2*tileDots-6, soot)
		p.dot(x, y+5, ember)
		return
	}
	p.fill(x+3, y, 2*tileCols-6, 1, soot)
	p.dot(x+4, y, ember)
	p.dot(x+7, y, ember)
}
