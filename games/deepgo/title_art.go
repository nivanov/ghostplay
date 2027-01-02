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

// This file draws the title screen: the night, the cut through the earth and the name that is dug into it.

// letters are the strokes of the name, on a grid that is 4 wide and 6 high.
var letters = map[rune][][]point{
	'D': {{{0, 0}, {0, 6}, {2.7, 6}, {4, 4.6}, {4, 1.4}, {2.7, 0}, {0, 0}}},
	'E': {{{4, 0}, {0, 0}, {0, 6}, {4, 6}}, {{0, 3}, {3, 3}}},
	'P': {{{0, 6}, {0, 0}, {3, 0}, {4, 1}, {4, 2.2}, {3, 3.2}, {0, 3.2}}},
	'G': {{{4, 1}, {3, 0}, {1.2, 0}, {0, 1.4}, {0, 4.6}, {1.2, 6}, {2.8, 6}, {4, 4.8}, {4, 3.2}, {2.2, 3.2}}},
	'O': {{{1.3, 0}, {2.7, 0}, {4, 1.4}, {4, 4.6}, {2.7, 6}, {1.3, 6}, {0, 4.6}, {0, 1.4}, {1.3, 0}}},
}

const titleName = "DEEPGO"

// titleLayout is where the parts of the title screen are, in rows.
type titleLayout struct {
	w, h    int
	ground  int // The row of the grass. The sky is above it.
	logoY   int // The first row of the name.
	logoH   int
	menu    gp.Rect // The dark band with the texts.
	demo    gp.Rect // The window into the round of the bot. It can be empty.
	unit    float32 // The size of a grid step of the letters, in half rows.
	hasHelp bool
}

func layoutTitle(w, h int) titleLayout {
	l := titleLayout{w: w, h: h, ground: 1, hasHelp: h >= 32}
	switch {
	case h >= 50:
		l.ground = 5
	case h >= 34:
		l.ground = 3
	}
	// The name is 36.8 units wide and 7.3 high.
	high := max(8, float32(h)*0.28)
	l.unit = min(float32(w-6)/36.8, high*2/7.3)
	l.logoH = int(7.3*l.unit/2 + 0.99)
	l.logoY = l.ground + 2
	menuH := 5
	if l.hasHelp {
		menuH = 6
	}
	y := l.logoY + l.logoH
	l.menu = gp.NewRect(0, y, gp.MustDim(w, menuH))
	y += menuH
	if rows := min(h-y, roundH*cellH); rows >= 4 {
		cols := min(w, sceneW)
		l.demo = gp.NewRect((w-cols)/2, y+(h-y-rows)/2, gp.MustDim(cols, rows))
	}
	return l
}

// nameBurrow returns the tunnels of the name for a layout.
func nameBurrow(l titleLayout) *burrow {
	b := newBurrow(l.w, l.h*2)
	u := l.unit
	radius := max(0.65*u, 1.1)
	width := 6*(4*u+2*radius) + 5*u
	x := (float32(l.w)-width)/2 + radius
	y := float32(l.logoY*2) + radius
	length := float32(0)
	for _, ch := range titleName {
		for _, stroke := range letters[ch] {
			path := make([]point, len(stroke))
			for i, p := range stroke {
				path[i] = point{x + p.x*u, y + p.y*u}
			}
			length = b.dig(length, radius, path...)
		}
		x += 4*u + 2*radius + u
	}
	return b
}

// drawCut draws the night sky and the earth with the name in it. age is in frames.
func drawCut(c *gp.Canvas, l titleLayout, b *burrow, age int, dug, lit float32) {
	t := slowFrame(age)
	flicker := 0.94 + 0.08*noise(t/17, 0.5)
	deep := shaders.ToRGB(hex(0x120a0a))
	for y := range l.h {
		for x := range l.w {
			var half [2]shaders.RGB
			for i := range half {
				sy := y*2 + i
				if y < l.ground {
					half[i] = nightColor.Mix(shaders.ToRGB(hex(0x222650)), float32(sy)/float32(l.ground*2))
					continue
				}
				// The earth gets darker with the depth, in layers that wave.
				depth := float32(sy-l.ground*2) / float32((l.h-l.ground)*2)
				layer := floor((float32(sy) + 5*noise(float32(x)/19, 3.5)) / 9)
				dark, light := soilDark.Mix(deep, depth), soilLight.Mix(deep, depth*0.8)
				dark = dark.Scale(0.88 + 0.24*hash(layer, 5))
				light = light.Scale(0.88 + 0.24*hash(layer, 5))
				half[i] = b.shade(x, sy, soil(x, sy, dark, light), dug, lit, flicker)
			}
			halves(c, x, y, half[0], half[1])
			if y > l.ground && y < l.menu.Y && b.dist[min(y*2, b.h-1)*l.w+x] > 3 {
				decorate(c, x, y)
			}
		}
	}
	drawSurface(c, l, age)
}

// decorate puts stones and roots into the earth.
func decorate(c *gp.Canvas, x, y int) {
	switch n := hash(x+311, y+17); {
	case n < 0.012:
		put(c, x, y, []rune("~{}()")[int(hash(x, y+5)*5)], hex(0x86704a))
	case n < 0.05:
		put(c, x, y, '.', hex(0x7c5c40))
	}
}

// drawSurface draws the stars, the moon, a lamp post and the grass.
func drawSurface(c *gp.Canvas, l titleLayout, age int) {
	t := slowFrame(age)
	for y := range l.ground {
		for x := range l.w {
			if hash(x+5, y+77) > 0.035 {
				continue
			}
			glow := 0.25 + 0.75*noise(t/50+9*hash(x, y), float32(x))
			ch := '.'
			if hash(x, y+3) < 0.2 {
				ch = '+'
			}
			put(c, x, y, ch, nightColor.Mix(shaders.RGB{R: 0.9, G: 0.92, B: 1}, glow).Color())
		}
	}
	if l.ground >= 3 {
		write(c, l.w*4/5, 0, " _", hex(0xf0ead0))
		write(c, l.w*4/5, 1, "( )", hex(0xf0ead0))
		x := l.w / 7
		write(c, x, l.ground-3, "<>", lanternColor)
		write(c, x, l.ground-2, "||", hex(0x8c7a60))
		write(c, x, l.ground-1, "||", hex(0x8c7a60))
	}
	grass := []rune(`,'"v;.`)
	for x := range l.w {
		ch := grass[int(hash(x, 909)*float32(len(grass)))%len(grass)]
		bg := soilLight.Scale(0.8)
		c.DrawPixel(gp.NewPixelBg(ch, mix(hex(0x3f6a35), hex(0x9ccb5a), hash(x, 41)), bg.Color()), x, l.ground, 0)
	}
}

// drawDigger draws the lamplighter where they dig, with the scarf behind them.
func drawDigger(c *gp.Canvas, p point, dx float32, frame int) {
	x, y := floor(p.x)-2, floor(p.y/2)-1
	a := playerArt
	if dx < -0.3 {
		a = a.mirrored()
	}
	a.draw(c, x, y, playerZ, func(ch rune, _, row int) gp.Color {
		switch {
		case ch == 'o':
			return lanternColor
		case row == 1 && ch == '|':
			return scarfColor
		}
		return hoodColor
	})
	back := -1
	from := x
	if dx < -0.3 {
		back, from = 1, x+cellW-1
	}
	for i := range 3 {
		put(c, from+back*(i+1), y+1, []rune(`~-~`)[(i+frame/6)%3], scarfColor)
	}
}
