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

// The colors of the worlds and of the characters.

func hex(rgb int) gp.Color { return gp.ColorFromRGB(rgb) }

// theme has the colors of a world.
type theme struct {
	skyTop, skyLow    gp.Color
	hillFar, hillNear gp.Color
	ground            gp.Color
	accent            gp.Color
}

func newTheme(skyTop, skyLow, far, near, ground, accent int) theme {
	return theme{hex(skyTop), hex(skyLow), hex(far), hex(near), hex(ground), hex(accent)}
}

var worldThemes = [numWorlds]theme{
	newTheme(0x3e7cb8, 0xa9d6e5, 0x7fb6a8, 0x4f9a72, 0x7a4e2d, 0xffd166),
	newTheme(0x2b5c74, 0xf2c48d, 0x6f8f8c, 0x3f6f6b, 0x8a7350, 0xff9f6b),
	newTheme(0x0e1030, 0x3b2a5a, 0x2a2550, 0x1d1a3c, 0x4a3a58, 0xffb347),
	newTheme(0x4a90a4, 0xd8ebc2, 0x8dbf7a, 0x4e8c4a, 0x6b4a2b, 0xf25f5c),
	newTheme(0x6e8faf, 0xe6eef5, 0xb4c8da, 0x8aa6c1, 0x5e6e86, 0x7bdff2),
	newTheme(0x1a1214, 0x6b3420, 0x3d241f, 0x2a1817, 0x5a3a2c, 0xff7b3a),
	newTheme(0x1b262f, 0x4c6470, 0x33454f, 0x22313a, 0x4b4f4a, 0xc9f26b),
	newTheme(0x17171a, 0x4a4a50, 0x303036, 0x222227, 0x3e3e44, 0xe8e8ec),
}

// themeFor returns the colors of an area of a world.
func themeFor(world int, kind levelKind) theme {
	t := worldThemes[min(max(world, 1), numWorlds)-1]
	switch kind {
	case kindUnderground, kindCastle, kindWarp:
		dark := hex(0x0b0a10)
		t.skyTop, t.skyLow = dark, dark
		t.hillFar, t.hillNear = dark, dark
		t.ground = gp.MixColors(t.ground, hex(0x303040), 0.5)
		if kind == kindCastle {
			t.ground = hex(0x4a4652)
		}
	case kindWater:
		blue := hex(0x0d3b66)
		t.skyTop = gp.MixColors(t.skyTop, blue, 0.5)
		t.skyLow = gp.MixColors(t.skyLow, blue, 0.8)
		t.hillFar = gp.MixColors(t.hillFar, blue, 0.6)
		t.hillNear = gp.MixColors(t.hillNear, blue, 0.6)
	}
	return t
}

var (
	colorDark    = hex(0x14101c)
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
	colorSkin    = hex(0xf2c39b)
	colorBoot    = hex(0x3b2418)
	colorGlow    = hex(0xffb000)
)
