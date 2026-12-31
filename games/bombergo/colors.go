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

type rgb struct{ r, g, b float32 }

func toRGB(c gp.Color) rgb {
	return rgb{float32(c.R) / 255, float32(c.G) / 255, float32(c.B) / 255}
}

func (a rgb) add(b rgb) rgb            { return rgb{a.r + b.r, a.g + b.g, a.b + b.b} }
func (a rgb) mul(b rgb) rgb            { return rgb{a.r * b.r, a.g * b.g, a.b * b.b} }
func (a rgb) scale(f float32) rgb      { return rgb{a.r * f, a.g * f, a.b * f} }
func (a rgb) mix(b rgb, f float32) rgb { return a.scale(1 - f).add(b.scale(f)) }
func (a rgb) limit(v float32) rgb      { return rgb{min(a.r, v), min(a.g, v), min(a.b, v)} }

// color returns the closest color out of 64 steps per channel. The engine only sends characters that have
// changed to the terminal, so without the steps the slightest flicker would send all of them.
func (a rgb) color() gp.Color {
	f := func(v float32) uint8 { return uint8(min(max(int(v*63.75+0.5)*4, 0), 255)) }
	return gp.NewColor(f(a.r), f(a.g), f(a.b))
}

// gradient returns the color at a position from 0 to 1.
func gradient(colors []gp.Color, pos float32) gp.Color {
	if len(colors) == 1 {
		return colors[0]
	}
	f := min(max(pos, 0), 1) * float32(len(colors)-1)
	i := min(int(f), len(colors)-2)
	return gp.MixColors(colors[i], colors[i+1], f-float32(i))
}

func hex(rgb int) gp.Color { return gp.ColorFromRGB(rgb) }

func mix(a, b gp.Color, f float32) gp.Color { return gp.MixColors(a, b, f) }

var (
	bgPx = gp.NewPixelBg(' ', gp.ColorBlack, gp.ColorBlack)

	white       = hex(0xffffff)
	ink         = hex(0x0a0a12) // Eyes and outlines.
	screenColor = hex(0x0b0814) // Of the title and the end screens.
	textColor   = hex(0xf2ecdf)
	dimColor    = hex(0x9088a8)
	lampColor   = hex(0xffd75e)
	alarmColor  = hex(0xff4030)
	openColor   = hex(0x58f08c)

	helmetColor = hex(0xffb52e)
	faceColor   = hex(0xffd9b0)
	scarfColor  = hex(0xff3d4f)
	suitColor   = hex(0x3f8cff)
	bootColor   = hex(0xc9cfe0)

	fireColors  = []gp.Color{white, hex(0xfff0a0), hex(0xffb428), hex(0xf05a14), hex(0x8a1a0c)}
	smokeColors = []gp.Color{hex(0x6a6470), hex(0x4a4650), hex(0x2c2a32)}
)

// enemyColors are the colors of the bodies of the 8 types.
var enemyColors = [numTypes + 1]gp.Color{
	typePuff:  hex(0xff9a3c),
	typeDrip:  hex(0x45c8ff),
	typeKeg:   hex(0xd98c4a),
	typeGrin:  hex(0xff6f91),
	typeGloop: hex(0x8fe04a),
	typeWisp:  hex(0xd9d2ff),
	typeFang:  hex(0xff5a36),
	typeSpark: hex(0xffe640),
}

// powerColors are the colors of the power-ups, and powerSymbols what is on them.
var (
	powerColors = [numPowers]gp.Color{
		powerBomb: hex(0xb9c4ff), powerFlame: hex(0xff7a2e), powerSpeed: hex(0x4fe0ff), powerWallPass: hex(0xd6a26a),
		powerDetonator: hex(0xff5050), powerBombPass: hex(0x9d8cff), powerFlamePass: hex(0xffc93c),
		powerMystery: hex(0xff7ae0), powerKick: hex(0x7df07a), powerThrow: hex(0xf2f2f2),
	}
	powerSymbols = [numPowers]string{
		powerBomb: "@+", powerFlame: "<>", powerSpeed: ">>", powerWallPass: "[]", powerDetonator: "()",
		powerBombPass: "@>", powerFlamePass: "/\\", powerMystery: "??", powerKick: "-@", powerThrow: "@^",
	}
)

// look has the colors of a world.
type look struct {
	world  int
	name   string
	floor  [2]gp.Color // Of the two kinds of tiles in the checkerboard.
	speck  gp.Color    // Small things on the floor.
	pillar gp.Color
	trim   gp.Color // Moss, rivets, ice, neon or cracks on the pillars.
	brick  gp.Color
	mortar gp.Color
	light  rgb // Of the world, for the parts of the picture that it shines on.
	base   rgb // Light everywhere.
	accent gp.Color
	glow   gp.Color // A second accent.
}

const numFloors = 2

var looks = func() [numWorlds + 1]*look {
	var ls [numWorlds + 1]*look
	for i, l := range []look{
		{name: "Overgrown garden", speck: hex(0x3f7a3a), pillar: hex(0x8a9a86), trim: hex(0x4f8f3c), brick: hex(0xa85a32), base: rgb{0.72, 0.74, 0.70}, accent: hex(0xffd9a0), glow: hex(0xc8f56a)},
		{name: "Foundry", speck: hex(0x5a3a30), pillar: hex(0x6e6a72), trim: hex(0xb8b2bc), brick: hex(0x7a4a3a), base: rgb{0.76, 0.68, 0.66}, accent: hex(0xff7a2a), glow: hex(0xffc060)},
		{name: "Frozen lab", speck: hex(0x35607e), pillar: hex(0x9cc4dc), trim: hex(0xe6f7ff), brick: hex(0x5c86a8), base: rgb{0.66, 0.74, 0.84}, accent: hex(0xbfe6ff), glow: hex(0x7dffd0)},
		{name: "Neon city", speck: hex(0x2e2656), pillar: hex(0x3a3460), trim: hex(0x2ce6f0), brick: hex(0x5a2e72), base: rgb{0.72, 0.68, 0.84}, accent: hex(0xff3cac), glow: hex(0x2ce6f0)},
		{name: "The void", speck: hex(0x5a4a90), pillar: hex(0x4a4458), trim: hex(0x9a6cff), brick: hex(0x34304a), base: rgb{0.80, 0.76, 0.92}, accent: hex(0x9a6cff), glow: hex(0xff6ad5)},
	} {
		l.world = i + 1
		floor := hex([]int{0x16301c, 0x241a18, 0x12283a, 0x120e22, 0x0a0812}[i])
		l.floor = [numFloors]gp.Color{floor, mix(floor, white, 0.04)}
		l.mortar = l.brick.Darker(0.45)
		l.light = toRGB(l.accent)
		if gp.Uses8BitColors() { // The palette has few dark colors, so the floor is one plain color.
			dark := hex([]int{0x1c1c1c, 0x303030, 0x00005f, 0x121212, 0x000000}[i])
			l.floor = [numFloors]gp.Color{dark, dark}
			l.brick = l.brick.Lighter(0.1)
			l.mortar = l.brick.Darker(0.4)
			l.pillar = l.pillar.Lighter(0.15)
		}
		ls[i+1] = &l
	}
	return ls
}()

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

// hash returns a number from 0 to 1 that is always the same for a position.
func hash(x, y int) float32 {
	n := uint32(x)*0x9e3779b1 ^ uint32(y)*0x85ebca77
	n = (n ^ n>>15) * 0x2c1b3c6d
	n = (n ^ n>>12) * 0x297a2d39
	return float32((n^n>>15)&0xffff) / 0xffff
}

// noise is like hash, but close positions have similar numbers.
func noise(x, y float32) float32 {
	ix, iy := floor(x), floor(y)
	fx, fy := x-float32(ix), y-float32(iy)
	fx, fy = fx*fx*(3-2*fx), fy*fy*(3-2*fy)
	top := hash(ix, iy)*(1-fx) + hash(ix+1, iy)*fx
	bottom := hash(ix, iy+1)*(1-fx) + hash(ix+1, iy+1)*fx
	return top*(1-fy) + bottom*fy
}

func random(a, b float32) float32 { return gp.RandFloat(a, b) }

// chance returns true with the given probability.
func chance(p float32) bool { return random(0, 1) < p }

func sin(x float32) float32  { return float32(math.Sin(float64(x))) }
func cos(x float32) float32  { return float32(math.Cos(float64(x))) }
func sqrt(x float32) float32 { return float32(math.Sqrt(float64(x))) }
func floor(x float32) int    { return int(math.Floor(float64(x))) }
