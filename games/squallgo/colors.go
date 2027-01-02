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

// Z-indexes of the layers. Shaders leave out everything from zHUD on.
const (
	zSky      = 0
	zClouds   = 1
	zRain     = 2
	zBuoys    = 3
	zFog      = 4
	zBoss     = 5
	zCreature = 8
	zSkiff    = 10
	zShot     = 12
	zSpark    = 14
	zBolt     = 20
	zEffects  = 30
	zHUD      = 100
	zDialog   = 200
)

// palette has the colors of the place of a region.
type palette struct{ skyTop, skyHorizon, cloud, sea, accent gp.Color }

// The horizon of Glass Shoals is a little darker than #3F6474 of the spec,
// where Murks and Drizzlets had a contrast below 3.
var regionPalettes = [5]palette{
	{rgbHex(0x0B1026), rgbHex(0x3A2A4E), rgbHex(0x2A2C48), rgbHex(0x0D1B30), rgbHex(0xFFB45E)},
	{rgbHex(0x0C1A26), rgbHex(0x365666), rgbHex(0x2C4454), rgbHex(0x0E2A38), rgbHex(0xA8F0F4)},
	{rgbHex(0x14171A), rgbHex(0x3C4448), rgbHex(0x2A3034), rgbHex(0x161E22), rgbHex(0xD6E27A)},
	{rgbHex(0x1C0D16), rgbHex(0x6A3324), rgbHex(0x40222A), rgbHex(0x221018), rgbHex(0xFF7D4D)},
	{rgbHex(0x05060F), rgbHex(0x1B1F4A), rgbHex(0x171A38), rgbHex(0x070B1C), rgbHex(0xB79BFF)},
}

// regionPalette returns the colors of region 1 to 5.
func regionPalette(region int) palette { return regionPalettes[min(max(region, 1), 5)-1] }

func rgbHex(v int) gp.Color { return gp.ColorFromRGB(v) }

// blend returns a for f = 0 and b for f = 1.
func blend(a, b gp.Color, f float32) gp.Color {
	f = min(max(f, 0), 1)
	m := func(x, y uint8) uint8 { return uint8(float32(x) + (float32(y)-float32(x))*f + 0.5) }
	return gp.NewColor(m(a.R, b.R), m(a.G, b.G), m(a.B, b.B))
}

// contrast returns the contrast ratio of two colors after the WCAG formula, from 1 to 21.
func contrast(a, b gp.Color) float64 {
	lum := func(c gp.Color) float64 {
		ch := func(v uint8) float64 {
			s := float64(v) / 255
			if s <= 0.04045 {
				return s / 12.92
			}
			return math.Pow((s+0.055)/1.055, 2.4)
		}
		return 0.2126*ch(c.R) + 0.7152*ch(c.G) + 0.0722*ch(c.B)
	}
	x, y := lum(a), lum(b)
	return (max(x, y) + 0.05) / (min(x, y) + 0.05)
}

// creatureColors are the body colors by kind.
var creatureColors = [creatureKinds]gp.Color{
	drizzlet:   rgbHex(0x5CB8FF),
	gustling:   rgbHex(0x7CE8B5),
	murk:       rgbHex(0xA9A4C4),
	hailback:   rgbHex(0xE3EEF5),
	stormcrown: rgbHex(0xFFD25E),
}

var (
	colSkiff     = rgbHex(0xF2EBDD)
	colFin       = rgbHex(0xE4484D)
	colSpark     = rgbHex(0xFFF6B0)
	colSparkEdge = rgbHex(0x7FA8FF)
	// colDanger is the color of everything that can kill the player. Nothing else has it.
	colDanger     = rgbHex(0xFF5577)
	colDangerCore = rgbHex(0xFFFFFF)
	// colDangerEdge is the dark rim of dangers. #FF5577 alone has only 2.1 against
	// the horizon of the Glass Shoals.
	colDangerEdge = rgbHex(0x05040A)

	colWhite   = rgbHex(0xFFFFFF)
	colBlack   = rgbHex(0x000000)
	colEye     = rgbHex(0xF6FAFF)
	colPupil   = rgbHex(0x10122A)
	colLitEye  = rgbHex(0xFFEC3D)
	colSpray   = rgbHex(0xBFE0F0)
	colBuoy    = rgbHex(0x9AA6B2)
	colFog     = rgbHex(0x8C92AC)
	colBrass   = rgbHex(0xD9AE6A)
	colKettle  = rgbHex(0xA39BC0)
	colIce     = rgbHex(0xBFEAFB)
	colMurkFog = rgbHex(0x605A80)
	colCoil    = rgbHex(0x93A6E6)
	colCoda    = rgbHex(0xBE93E0)
	colStorm   = rgbHex(0x8078C8)
	colSclera  = rgbHex(0xE6E2FF)
)
