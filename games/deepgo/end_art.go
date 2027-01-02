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

// This file draws the two end screens.

// picture is a thing that is larger than a cell. A space is transparent. The characters face right.
type picture []string

func (p picture) width() int {
	w := 0
	for _, row := range p {
		w = max(w, len([]rune(row)))
	}
	return w
}

// draw draws the picture, mirrored if it faces left. look returns the character and the color to use.
func (p picture) draw(c *gp.Canvas, x, y int, isLeft bool, look func(ch rune) (rune, gp.Color)) {
	w := p.width()
	for dy, row := range p {
		for dx, ch := range []rune(row) {
			if ch == ' ' {
				continue
			}
			if isLeft {
				dx = w - 1 - dx
				switch m, ok := mirroredArt[ch]; {
				case ok:
					ch = m
				case ch == '`':
					ch = '\''
				case ch == '\'':
					ch = '`'
				}
			}
			ch, fg := look(ch)
			put(c, x+dx, y+dy, ch, fg)
		}
	}
}

// The creatures as they sit at the lantern, in the order of the kinds. An 'o' is an eye.
var sittingArt = [...]picture{
	kindSnuffler: {
		`  .---.`,
		` /  o  '--.`,
		`(      .--O`,
		` (_uu_/`,
	},
	kindBurr: {
		`  \ \|/ /`,
		` -- o o --`,
		` --  -  --`,
		`  / /|\ \`,
	},
	kindWeaver: {
		`    ____`,
		`  _/ oo \_`,
		` / \____/ \`,
		`/  /    \  \`,
	},
	kindFilch: {
		` /\___/\`,
		`(  o o  )`,
		` >  ^  <  _`,
		`(_/---\_)~~)`,
	},
}

// The lantern that stands on the floor, and its two flames.
var standingLantern = picture{
	`  .--.`,
	` _|__|_`,
	` |    |`,
	` |    |`,
	` |____|`,
}

var flames = [...]picture{{` /\ `, ` \/ `}, {` )\ `, `(  )`}}

// drawOver draws the creatures that warm themselves at the lantern.
func (s *endScene) drawOver(c *gp.Canvas) {
	w, h := c.Width(), c.Height()
	t := slowFrame(s.age)
	flicker := 0.9 + 0.14*noise(t/13, 2.5)

	// The cave, between the name and the results.
	caveRows := min(h-13, 24)
	top := 7 + max((h-13-caveRows)/2, 0)
	floorRow := top + caveRows - 1
	cx, cy := w/2, float32(floorRow*2)
	rx, ry := min(float32(w)*0.48, 62), float32(caveRows*2-1)
	reach := min(float32(w)*0.42, 52)
	for y := range h {
		for x := range w {
			var half [2]shaders.RGB
			for i := range half {
				sy := y*2 + i
				dx, dy := float32(x-cx)+0.5, float32(sy)+0.5-cy
				lx, ly := dx/reach, (dy+5)/(reach*0.75)
				light := max(0, 1-sqrt(lx*lx+ly*ly)) * flicker
				ex, ey := dx/rx, dy/ry
				wobble := 0.22*(noise(float32(x)/6, float32(sy)/6)-0.5) + 0.1*(noise(float32(x)/2, float32(sy)/2)-0.5)
				switch {
				case dy < 0 && ex*ex*ex*ex+ey*ey+wobble < 0.92:
					half[i] = holeColor.Add(emberColor.Scale(0.42 * light * light))
				case dy >= 0 && ex*ex < 1:
					half[i] = soil(x, sy, soilDark, soilLight).Scale(0.35 + 0.9*light).Add(emberColor.Scale(0.35 * light))
					if dy < 1 {
						half[i] = soilLight.Scale(0.5 + light).Add(emberColor.Scale(0.5 * light))
					}
				default:
					half[i] = soil(x, sy, soilDark, soilLight).Scale(0.38).Add(emberColor.Scale(0.55 * light * light))
					if y < 7 {
						half[i] = half[i].Scale(max(0.15, float32(sy-6)/8)) // Behind the name it is darker.
					}
				}
			}
			halves(c, x, y, half[0], half[1])
			if y >= top && hash(x+311, y+17) < 0.015 {
				dx, dy := float32(x-cx)/rx, (float32(y*2)-cy)/ry
				if dx*dx*dx*dx+dy*dy > 1.1 {
					put(c, x, y, []rune("~{}()")[int(hash(x, y+5)*5)], hex(0x6e5438))
				}
			}
		}
	}
	c.DrawImage(s.title, (w-s.title.Width())/2, max(top-8, 1), moverZ)

	lx, ly := cx-4, floorRow-len(standingLantern)
	standingLantern.draw(c, lx, ly, false, func(ch rune) (rune, gp.Color) { return ch, hex(0xc8963c) })
	flames[(s.age/8)%2].draw(c, lx+2, ly+2, false, func(ch rune) (rune, gp.Color) {
		return ch, shaders.Gradient([]gp.Color{lanternColor, hex(0xff9a30)}, noise(t/9, float32(len(string(ch)))+float32(ch)))
	})

	// Two creatures on each side. They breathe, and close their eyes in the warmth.
	gap := min(1+(w-80)/16, 6)
	seats := [...]struct {
		kind kind
		x    int
	}{
		{kindFilch, cx - 5 - gap - 12}, {kindSnuffler, cx - 5 - 2*gap - 25},
		{kindBurr, cx + 5 + gap}, {kindWeaver, cx + 5 + 2*gap + 13},
	}
	for i, seat := range seats {
		isLeft := seat.x > cx
		phase := s.age + i*47
		y := floorRow - len(sittingArt[seat.kind])
		isShut := (phase/90)%3 != 0
		fg := mix(kindColors[seat.kind], hex(0xffb060), 0.12+0.1*(flicker-0.9))
		sittingArt[seat.kind].draw(c, seat.x, y, isLeft, func(ch rune) (rune, gp.Color) {
			switch {
			case ch == 'o' && isShut:
				return '-', fg
			case ch == 'o' || ch == 'O':
				return ch, whiteColor
			}
			return ch, fg
		})
		if isShut && (phase/40)%3 == i%3 {
			put(c, seat.x+5, y-1, 'z', dimColor)
		}
	}

	if s.age%9 == 0 {
		s.fx.add(particle{
			x: float32(cx) + s.fx.random(-2, 2), y: float32(ly), vx: s.fx.random(-0.04, 0.04),
			vy: -s.fx.random(0.05, 0.11), life: 80, chars: "*''..", colors: []gp.Color{lanternColor, hex(0x80300c)},
		})
	}
	s.fx.draw(c, fxZ)

	centered(c, 0, w, floorRow+2, s.results()...)
	if s.age >= endKeyDelay {
		centered(c, 0, w, floorRow+4, keyHelp([2]string{"Enter", "New game"}, [2]string{"Space", "Title"})...)
	}
}

// The times of the won screen, in frames.
const (
	sunFrames   = 4 * gp.FPS
	lightStart  = 3 * gp.FPS
	lightFrames = 4 * gp.FPS
)

// sunrise is where the parts of the won screen are.
type sunrise struct {
	horizon int // The row of the grass.
	band    int // The rows of each region under it.
}

// The lamplighter who has come out of the earth.
var risingLamplighter = picture{
	`    _/\`,
	`   /   \`,
	`  ( o o )`,
	` ~~\_-_/   _`,
	`~~ /| |\__()`,
	`    / \`,
}

// planWin makes the tunnels of the won screen: a shaft, and a way into each region.
func planWin(w, h int) (sunrise, *burrow) {
	p := sunrise{horizon: max(10, h*2/5)}
	p.band = (h - p.horizon - 1) / 4
	b := newBurrow(w, h*2)
	cx, top := float32(w/2), float32(p.horizon*2+2)
	b.dig(0, 2.2, point{cx, top - 2}, point{cx, float32(h * 2)})
	for i := range 4 {
		y := float32((p.horizon+1+i*p.band)*2+p.band) + 1
		for _, side := range [...]float32{-1, 1} {
			at := func(f, dy float32) point {
				return point{cx + side*f*float32(w)/2, y + dy*float32(p.band)/3}
			}
			k := float32(i)*3.7 + side
			b.dig(y-top, 1.2, at(0, 0), at(0.2, noise(k, 1)*3-1.5), at(0.45, noise(k, 2)*3-1.5),
				at(0.65, noise(k, 3)*3-1.5), at(0.72+0.2*noise(k, 4), noise(k, 5)*3-1.5))
		}
	}
	return p, b
}

// drawWin draws the sunrise, and the light that runs down through the regions.
func (s *endScene) drawWin(c *gp.Canvas) {
	w, h := c.Width(), c.Height()
	if dim := c.Dim(); s.way == nil || s.wayDim != dim {
		s.wayDim = dim
		s.wayPlan, s.way = planWin(w, h)
	}
	p, t := s.wayPlan, slowFrame(s.age)
	dawn := min(t/sunFrames, 1)
	lit := s.way.len * 1.05 * min(max((t-lightStart)/lightFrames, 0), 1)
	flicker := 0.94 + 0.08*noise(t/17, 0.5)

	// The sky turns from night to morning, and the sun comes up behind hills.
	zenith := shaders.ToRGB(hex(0x070914)).Mix(shaders.ToRGB(hex(0x243c70)), dawn)
	low := shaders.ToRGB(hex(0x1c1e48)).Mix(shaders.ToRGB(hex(0xd86838)), dawn)
	radius := min(float32(p.horizon)*0.55, 13)
	sunX, sunY := float32(w)*0.8, float32(p.horizon*2)+radius*(1-1.7*dawn)
	for y := range h {
		for x := range w {
			var half [2]shaders.RGB
			for i := range half {
				sy := y*2 + i
				if y < p.horizon {
					f := float32(sy) / float32(p.horizon*2)
					col := zenith.Mix(low, f*f)
					dx, dy := float32(x)+0.5-sunX, float32(sy)+0.5-sunY
					switch d := sqrt(dx*dx + dy*dy); {
					case d < radius:
						col = shaders.ToRGB(hex(0xffe8a0)).Mix(shaders.ToRGB(hex(0xff9840)), max(0, dy/radius))
					case d < radius*2.6:
						col = col.Add(emberColor.Scale(0.4 * dawn * (1 - (d-radius)/(radius*1.6))))
					}
					hill := float32(p.horizon*2) - 1 - 4*noise(float32(x)/11, 8.5) - 2*noise(float32(x)/4, 2.5)
					if float32(sy) > hill {
						col = shaders.ToRGB(hex(0x0c0e18)).Mix(shaders.ToRGB(hex(0x2c2030)), dawn)
					}
					half[i] = col
					continue
				}
				i2 := min(max((y-p.horizon-1)/max(p.band, 1), 0), 3)
				k := colorsOf(i2 + 1)
				dark, light := shaders.ToRGB(k.dark), shaders.ToRGB(k.light)
				reached := min(max((lit-float32(sy-p.horizon*2-2))/8, 0), 1)
				earth := soil(x, sy, dark, light).Scale(0.3 + 0.65*reached)
				half[i] = s.way.shade(x, sy, earth, farAway/2, lit, flicker)
				dist, at := s.way.cell(x, sy)
				if dist <= 0 {
					// The tunnels stay dark at their walls, so that the earth of each region is seen around them.
					half[i] = holeColor
					if at <= lit {
						f := min(-dist/1.1, 1)
						half[i] = holeColor.Mix(emberColor, 0.35).Mix(flameColor, f*f).Scale(flicker)
					}
				}
				if dist > 0 && (sy-p.horizon*2-2)%(p.band*2) == 0 {
					half[i] = half[i].Scale(0.6) // The line between two regions.
				}
			}
			halves(c, x, y, half[0], half[1])
			switch {
			case y < p.horizon*2/3 && hash(x+5, y+77) < 0.03*(1-dawn):
				put(c, x, y, '.', hex(0xa8acc8))
			case y > p.horizon && hash(x+311, y+17) < 0.02:
				if dist, _ := s.way.cell(x, y*2); dist > 1 {
					i := min((y-p.horizon-1)/max(p.band, 1), 3)
					k := colorsOf(i + 1)
					bits := earthBits[i]
					put(c, x, y, bits[int(hash(x, y+5)*float32(len(bits)))%len(bits)], mix(k.light, k.accent, 0.5))
				}
			}
		}
	}
	for x := range w {
		bg := shaders.ToRGB(hex(0x2a3a20))
		grass := []rune(`,'"v;.`)
		ch := grass[int(hash(x, 909)*float32(len(grass)))%len(grass)]
		c.DrawPixel(gp.NewPixelBg(ch, mix(hex(0x4a6a38), hex(0xc8d860), hash(x, 41)*dawn), bg.Color()), x, p.horizon, 0)
	}
	for i := range 4 {
		y := p.horizon + 1 + i*p.band
		if lit > float32((y-p.horizon)*2) {
			k := colorsOf(i + 1)
			write(c, 2, y, regions[i].name, k.accent)
		}
	}

	// The lamplighter climbs out of the shaft.
	climb := min(max((t-gp.FPS)/(2*gp.FPS), 0), 1)
	rows := len(risingLamplighter)
	shown := int(float32(rows)*climb + 0.5)
	risingLamplighter[:shown].draw(c, w/2-6, p.horizon-shown, false, func(ch rune) (rune, gp.Color) {
		switch ch {
		case '~':
			return ch, scarfColor
		case '(', ')':
			return ch, lanternColor
		case 'o':
			return ch, lanternColor
		}
		return ch, hoodColor
	})

	// The words.
	y := max((p.horizon-rows-6)/2, 0)
	if s.title != nil && w >= s.title.Width()+4 && p.horizon >= rows+11 {
		c.DrawImage(s.title, (w-s.title.Width())/2, y, moverZ)
		y += s.title.Height() + 1
	} else {
		centered(c, 0, w, y, span{"T H E   D E E P   I S   Q U I E T", lanternColor})
		y += 1
	}
	centered(c, 0, w, y, s.results()...)
	if s.age >= endKeyDelay {
		centered(c, 0, w, y+1, keyHelp([2]string{"Enter", "Endless rounds"}, [2]string{"Space", "Title"})...)
	}
}
