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

// The colors of the worlds, their sets of tiles and of the characters.

func hex(rgb int) gp.Color { return gp.ColorFromRGB(rgb) }

// theme has the colors of a world.
type theme struct {
	skyTop, skyLow    gp.Color
	hillFar, hillNear gp.Color
	ground            gp.Color
	accent            gp.Color
	set               tileSet
}

// tileSet has the colors of the tiles of a world or of a kind of place.
type tileSet struct {
	ground, groundDark              gp.Color
	cap, capUnder, capLight         gp.Color
	capArt                          []string // 'c', 'l' and 's' for capUnder.
	brick, brickLight, mortar, rim  gp.Color
	stone, stoneLight, stoneDark    gp.Color
	plat, platLight, platDark, vine gp.Color
	walls                           bool // Stone is one surface, not blocks.
}

// The shapes of the caps on ground.
var (
	capGrass  = []string{"llllll", "cc ccc", " s  s "}
	capSand   = []string{"llllll", "c cc c", "   s  "}
	capSnow   = []string{"llllll", "llllll", " cc  c"}
	capSoot   = []string{"cccccc", "s cc s", "  c   "}
	capCobble = []string{"ll lll", "cc ccc", "ss sss"}
	capMoss   = []string{"cc lcc", " cc c ", "    s "}
	capAsh    = []string{"llllll", "c  cc ", "      "}
)

// look is what makes the tiles of one world.
type look struct {
	capArt                  []string
	cap, capUnder, capLight int
	brick, mortar           int
	stone, plat, vine       int
}

// looks are the tiles of the 8 worlds.
var looks = [numWorlds]look{
	{capGrass, 0x5fb447, 0x3f8a34, 0x9ade62, 0xc0603c, 0x5c2a1e, 0x9a96a8, 0xc08850, 0x3f9f3f},
	{capSand, 0xd8bc78, 0xb89858, 0xf4e0a0, 0xc47c4c, 0x603424, 0x9c9a8c, 0xa88458, 0x6a9a4a},
	{capCobble, 0x7c689c, 0x5c4a7c, 0xb49cd4, 0x8c4c7c, 0x381c38, 0x7c749c, 0xb06a4a, 0x5a8a7a},
	{capGrass, 0x86c834, 0x5a9422, 0xc4ec5a, 0xbc5038, 0x581e18, 0xa49c90, 0xb47c40, 0x4a9a30},
	{capSnow, 0xc4d8ec, 0x9cb4d4, 0xffffff, 0x90687c, 0x442c40, 0x98acc4, 0x8c7c8c, 0x5a9a8a},
	{capSoot, 0x2c2022, 0xff7b3a, 0x74646a, 0xac5428, 0x4c1c10, 0x86706c, 0x9c6438, 0x7a8a3a},
	{capMoss, 0x8a9c48, 0x64743a, 0xc9f26b, 0x80705c, 0x342c24, 0x82887c, 0x8c7450, 0x6a9a3a},
	{capAsh, 0xb4b4bc, 0x84848c, 0xe8e8ec, 0xac604c, 0x4c241c, 0x8c8c94, 0xa0805c, 0x5a9a4a},
}

// newTileSet builds the set of a world on its ground color.
func newTileSet(l look, ground gp.Color) tileSet {
	brick, stone, plat := hex(l.brick), hex(l.stone), hex(l.plat)
	return tileSet{
		ground: ground, groundDark: ground.Darker(0.25),
		cap: hex(l.cap), capUnder: hex(l.capUnder), capLight: hex(l.capLight), capArt: l.capArt,
		brick: brick, brickLight: brick.Lighter(0.25), mortar: hex(l.mortar), rim: colorCore.Darker(0.2),
		stone: stone, stoneLight: stone.Lighter(0.35), stoneDark: stone.Darker(0.35),
		plat: plat, platLight: plat.Lighter(0.3), platDark: plat.Darker(0.4), vine: hex(l.vine),
	}
}

func newTheme(world int, skyTop, skyLow, far, near, ground, accent int) theme {
	return theme{hex(skyTop), hex(skyLow), hex(far), hex(near), hex(ground), hex(accent),
		newTileSet(looks[world-1], hex(ground))}
}

var worldThemes = [numWorlds]theme{
	newTheme(1, 0x3e7cb8, 0xa9d6e5, 0x7fb6a8, 0x4f9a72, 0x7a4e2d, 0xffd166),
	newTheme(2, 0x2b5c74, 0xf2c48d, 0x6f8f8c, 0x3f6f6b, 0x8a7350, 0xff9f6b),
	newTheme(3, 0x0e1030, 0x3b2a5a, 0x2a2550, 0x1d1a3c, 0x4a3a58, 0xffb347),
	newTheme(4, 0x4a90a4, 0xd8ebc2, 0x8dbf7a, 0x4e8c4a, 0x6b4a2b, 0xf25f5c),
	newTheme(5, 0x6e8faf, 0xe6eef5, 0xb4c8da, 0x8aa6c1, 0x5e6e86, 0x7bdff2),
	newTheme(6, 0x1a1214, 0x6b3420, 0x3d241f, 0x2a1817, 0x5a3a2c, 0xff7b3a),
	newTheme(7, 0x1b262f, 0x4c6470, 0x33454f, 0x22313a, 0x4b4f4a, 0xc9f26b),
	newTheme(8, 0x17171a, 0x4a4a50, 0x303036, 0x222227, 0x3e3e44, 0xe8e8ec),
}

// themeFor returns the colors of an area of a world.
func themeFor(world int, kind levelKind) theme {
	t := worldThemes[min(max(world, 1), numWorlds)-1]
	s := &t.set
	switch kind {
	case kindUnderground, kindWarp:
		// Near black, with the accent of the world on edges and lamps.
		dark := hex(0x0b0a10)
		t.skyTop, t.skyLow, t.hillFar, t.hillNear = dark, dark, dark, dark
		t.ground = gp.MixColors(t.ground, hex(0x303040), 0.5)
		*s = darkSet(t.ground, gp.MixColors(t.ground, t.accent, 0.25), t.accent)
	case kindCastle:
		dark := hex(0x0b0a10)
		t.skyTop, t.skyLow, t.hillFar, t.hillNear = dark, dark, dark, dark
		t.ground = hex(0x4a4652)
		*s = darkSet(t.ground, hex(0x5c5866), hex(0x8a8496))
		s.plat, s.platLight, s.platDark = hex(0x9c6c44), hex(0xc8945c), hex(0x5c3c28) // The bridge.
	case kindWater:
		blue := hex(0x0d3b66)
		t.skyTop = gp.MixColors(t.skyTop, blue, 0.5)
		t.skyLow = gp.MixColors(t.skyLow, blue, 0.8)
		t.hillFar = gp.MixColors(t.hillFar, blue, 0.6)
		t.hillNear = gp.MixColors(t.hillNear, blue, 0.6)
		sea := hex(0x2a7a9a)
		for _, c := range []*gp.Color{&s.ground, &s.groundDark, &s.brick, &s.brickLight, &s.mortar,
			&s.stone, &s.stoneLight, &s.stoneDark} {
			*c = gp.MixColors(*c, sea, 0.35)
		}
		// Sand with weeds.
		s.capArt = capSand
		s.cap, s.capUnder, s.capLight = hex(0xc8b878), hex(0x4aa878), hex(0xe8dca0)
	case kindSurface, kindTreetops, kindClouds:
	}
	return t
}

// darkSet is the tiles below the ground and in castles: dark stone whose upper
// edges have the color light.
func darkSet(ground, brick, light gp.Color) tileSet {
	return tileSet{
		ground: ground, groundDark: ground.Darker(0.35),
		cap: light, capUnder: light.Darker(0.4), capLight: light, capArt: capAsh,
		brick: brick, brickLight: light, mortar: ground.Darker(0.55), rim: light,
		stone: ground, stoneLight: gp.MixColors(ground, light, 0.6), stoneDark: ground.Darker(0.45),
		plat: brick, platLight: light, platDark: ground.Darker(0.4), vine: hex(0x4a8a5a),
		walls: true,
	}
}

var (
	colorDark    = hex(0x14101c)
	colorEdge    = hex(0x08060c) // The dark edge around actors.
	colorRimDim  = hex(0x807ca0) // A dim one on the darkest backgrounds, where a dark edge can't be seen.
	colorRim     = hex(0xc8c4dc) // The light one, on backgrounds between the two.
	colorWhite   = hex(0xffffff)
	colorText    = hex(0xe8e6f0)
	colorDim     = hex(0x8c88a0)
	colorGold    = hex(0xffd166)
	colorHud     = hex(0x100c1c)
	colorCurtain = hex(0x3a1420)
	colorFold    = hex(0x2a0e18)
	colorBrick   = hex(0xb5593a)
	colorMortar  = hex(0x5c2a1e)
	colorStone   = hex(0x8d8a99)
	colorIron    = hex(0x585f6e)
	colorBronze  = hex(0xff8a1f)
	colorCore    = hex(0xffe08a)
	colorShade   = hex(0x464a6c) // The softer edge of the brothers.
	colorSoft    = hex(0xb08470) // The soft edge beside skin.
	colorSkin    = hex(0xf2c39b)
	colorBoot    = hex(0x3b2418)
	colorGlow    = hex(0xffb000)
)

// channel is the linear value of an sRGB channel.
var channel = func() (t [256]float64) {
	for i := range t {
		v := float64(i) / 255
		if v <= 0.04045 {
			t[i] = v / 12.92
		} else {
			t[i] = math.Pow((v+0.055)/1.055, 2.4)
		}
	}
	return t
}()

// luminance is the relative luminance of WCAG.
func luminance(c gp.Color) float64 {
	return 0.2126*channel[c.R] + 0.7152*channel[c.G] + 0.0722*channel[c.B]
}

// contrast is the contrast ratio of WCAG, from 1 to 21.
func contrast(a, b gp.Color) float64 {
	x, y := luminance(a), luminance(b)
	return (max(x, y) + 0.05) / (min(x, y) + 0.05)
}
