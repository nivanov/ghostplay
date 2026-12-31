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

// regionColors are the colors of a region.
type regionColors struct {
	air, dark, light, rock, accent gp.Color
}

var regions = [4]struct {
	name                           string
	air, dark, light, rock, accent int
}{
	{"Rootcellar", 0x0c0a08, 0x4a3322, 0x6e4e32, 0x2b2a2e, 0x9ccb5a},
	{"Clockwork Mine", 0x080b0d, 0x2f4a4f, 0x4a6e70, 0x1e2226, 0xd98e4a},
	{"Glass Lake", 0x070916, 0x2a3570, 0x43539c, 0x171b33, 0x8fe8f0},
	{"The Furnace", 0x0f0606, 0x4f1e26, 0x7a2f33, 0x241318, 0xff7a45},
}

// colorsOf returns the colors of a region from 1 to 4.
func colorsOf(region int) regionColors {
	r := regions[(max(region, 1)-1)%len(regions)]
	c := regionColors{hex(r.air), hex(r.dark), hex(r.light), hex(r.rock), hex(r.accent)}
	if gp.Uses8BitColors() { // The palette has no such dark colors.
		c.air = gp.ColorBlack
	}
	return c
}

func hex(v int) gp.Color { return steps(gp.ColorFromRGB(v)) }

// steps returns the color with 64 steps per channel, so that the engine sends fewer characters.
func steps(c gp.Color) gp.Color { return gp.ColorFromRGB(c.RGB() & 0xfcfcfc) }

func mix(a, b gp.Color, f float32) gp.Color { return steps(gp.MixColors(a, b, f)) }

var (
	hoodColor    = hex(0xe8e4d8)
	scarfColor   = hex(0xe0405a)
	lanternColor = hex(0xffd98a)
	snufflerFg   = hex(0xc79a7b)
	burrFg       = hex(0x8fd14f)
	weaverFg     = hex(0xc9b8ff)
	filchFg      = hex(0x5fd0e0)
	gasColor     = hex(0x7fbf6a)
	goldColor    = hex(0xffc93c)
	angryEye     = hex(0xff5050)
	whiteColor   = hex(0xffffff)
	eyeColor     = hex(0xfffbe8)
	woodColor    = hex(0xc8945c)
	webColor     = hex(0xbcb8cc)
	stoneColor   = hex(0x8a8a94)

	kindColors = [...]gp.Color{kindSnuffler: snufflerFg, kindBurr: burrFg, kindWeaver: weaverFg, kindFilch: filchFg}

	// From the hottest to the coolest.
	fireColors = []gp.Color{hex(0xcfe4ff), hex(0xfff4c0), hex(0xffb020), hex(0xe84010)}

	textColor   = hex(0xe8e4d8)
	dimColor    = hex(0x8c8890)
	dialogColor = hex(0x1a1410)
)

const minContrast = 3 // Of the characters of the player and the creatures to the air, after WCAG.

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
