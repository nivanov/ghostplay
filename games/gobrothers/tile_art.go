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

// Simple flat pictures of the tiles, 6x6 dots each.

// drawTile draws a tile with its upper left corner at column x and dot row y.
// above is the tile over it, and ticks animates chimes.
func drawTile(p *painter, t, above tile, x, y int, th theme, ticks int) {
	switch t {
	case tileGround:
		p.fill(x, y, tileCols, tileDots, th.ground)
		if above != tileGround {
			p.fill(x, y, tileCols, 2, th.hillNear.Lighter(0.15))
		}
		p.dot(x+1, y+3, th.ground.Darker(0.25))
		p.dot(x+4, y+5, th.ground.Darker(0.25))
	case tileStone:
		block(p, x, y, colorStone)
	case tilePlain:
		block(p, x, y, th.ground.Darker(0.1))
		p.fill(x+2, y+2, 2, 2, th.ground.Darker(0.4))
	case tileBrick, tileBrickPower, tileBrickMany, tileBrickComet, tileBrickLife, tileBrickVine:
		// A brick with something in it looks like any other brick.
		p.fill(x, y, tileCols, tileDots, colorBrick)
		p.fill(x, y+2, tileCols, 1, colorMortar)
		p.fill(x, y+5, tileCols, 1, colorMortar)
		p.fill(x+2, y, 1, 2, colorMortar)
		p.fill(x+5, y+3, 1, 2, colorMortar)
	case tilePlatform:
		p.fill(x, y, tileCols, 3, th.accent.Darker(0.2))
		p.fill(x, y+2, tileCols, 1, th.ground.Darker(0.3))
	case tileIce:
		p.fill(x, y, tileCols, tileDots, hex(0xb9e6f5))
		p.fill(x, y+5, tileCols, 1, hex(0x7cb8d6))
		p.dot(x+1, y+1, colorWhite)
		p.dot(x+2, y+1, colorWhite)
	case tileDrumChime, tileDrumPower:
		p.sprite(x, y, []string{
			" rrrr ",
			"rssssr",
			"rssssr",
			"wbbbbw",
			"wbwwbw",
			" wwww ",
		}, map[rune]gp.Color{'r': colorCore, 's': hex(0xe9d3a0), 'b': hex(0xb03a48), 'w': hex(0x6b2232)}, false, false)
	case tileRimLeft, tileRimRight, tileLyingMouthTop, tileLyingMouthBottom:
		p.fill(x, y, tileCols, tileDots, colorBrick.Lighter(0.15))
		p.fill(x, y+5, tileCols, 1, colorMortar)
		p.fill(x, y, tileCols, 1, colorCore.Darker(0.3))
		if t == tileRimLeft {
			p.fill(x, y, 1, tileDots, colorMortar)
		}
		if t == tileRimRight {
			p.fill(x+5, y, 1, tileDots, colorMortar)
		}
	case tileFlueLeft, tileFlueRight, tileLyingBodyTop, tileLyingBodyBottom:
		x0, w := x, tileCols
		switch t {
		case tileFlueLeft:
			x0, w = x+1, tileCols-1
		case tileFlueRight:
			w = tileCols - 1
		}
		p.fill(x0, y, w, tileDots, colorBrick)
		p.fill(x0, y+2, w, 1, colorMortar)
		p.fill(x0, y+5, w, 1, colorMortar)
	case tileBronze:
		p.fill(x, y, tileCols, tileDots, colorBronze)
		if above != tileBronze {
			p.fill(x, y, tileCols, 1, colorCore)
		}
	case tileRope:
		p.fill(x+3, y, 1, tileDots, hex(0xd9b382))
		p.dot(x+2, y+2, hex(0xd9b382))
	case tileLever:
		p.sprite(x, y, []string{
			"rr    ",
			"rr    ",
			"  s   ",
			"   s  ",
			"  ssss",
			" ssssss",
		}, map[rune]gp.Color{'r': hex(0xe4572e), 's': colorStone}, false, false)
	case tileChime:
		drawChime(p, x, y, ticks)
	case tileVine:
		p.fill(x+2, y, 2, tileDots, hex(0x3f8f3f))
		p.dot(x+1, y+1, hex(0x6fc25a))
		p.dot(x+4, y+4, hex(0x6fc25a))
	case tileSpring:
		p.fill(x, y, tileCols, 1, th.accent)
		p.fill(x+1, y+2, 4, 1, colorStone)
		p.fill(x+1, y+4, 4, 1, colorStone)
		p.fill(x, y+5, tileCols, 1, colorIron)
	case tileMortar:
		p.fill(x, y+1, tileCols, 3, colorIron)
		p.fill(x+1, y, 4, 5, colorIron.Darker(0.3))
		p.fill(x+1, y+5, 4, 1, colorIron)
	case tileMortarBase:
		p.fill(x+1, y, 4, tileDots, colorIron.Darker(0.2))
	case tileAir, tileHiddenLife, tileHiddenChime:
		// Nothing to see.
	}
}

// block is a plain square with a light upper and a dark lower edge.
func block(p *painter, x, y int, c gp.Color) {
	p.fill(x, y, tileCols, tileDots, c)
	p.fill(x, y, tileCols, 1, c.Lighter(0.35))
	p.fill(x, y+5, tileCols, 1, c.Darker(0.4))
	p.fill(x+5, y+1, 1, 4, c.Darker(0.25))
}

// drawChime draws the small bell that is collected.
func drawChime(p *painter, x, y, ticks int) {
	art := [2][]string{
		{"  gg  ", " gggg ", " gggg ", "gggggg", "  dd  "},
		{"  gg  ", "  gg  ", "  gg  ", " gggg ", "  dd  "},
	}
	p.sprite(x, y, art[ticks/20%2], map[rune]gp.Color{'g': colorGold, 'd': colorBrick}, false, false)
}

// drawBelfry draws the bell above the top of a bell rope.
func drawBelfry(p *painter, x, y int, th theme) {
	p.sprite(x-3, y-9, []string{
		"tttttttttttt",
		" t        t ",
		" t   gg   t ",
		" t  gggg  t ",
		" t  gggg  t ",
		" t gggggg t ",
		" t   dd   t ",
		" t        t ",
		" t        t ",
	}, map[rune]gp.Color{'t': th.ground.Lighter(0.2), 'g': colorGold, 'd': colorBrick}, false, false)
}
