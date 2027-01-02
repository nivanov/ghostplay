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

// Light. On the surface, light from things that move is added in at most 8
// steps within its radius. Below the ground and in castles there is a light map
// over the whole level with 16 steps, with lamps, eels, sparks, the comet and
// the molten bronze. With 8-bit colors there is neither.

const (
	surfaceSteps = 8
	mapSteps     = 16
	outerSteps   = 19 // Below this the map takes 2 steps at once.
	mostLight    = 1.25
)

// eightBit is set if the terminal has only 256 colors. Then there is no light
// map, and color effects are left out. Tests change it.
var eightBit = gp.Uses8BitColors()

// rgb is a color as light, from 0 to 1 per lightChannel.
type rgb struct{ r, g, b float32 }

func lightOf(c gp.Color) rgb { return rgb{float32(c.R) / 255, float32(c.G) / 255, float32(c.B) / 255} }

func lightChannel(f float32) uint8 { return uint8(min(max(f, 0), 255) + 0.5) }

// glow is a light at a dot of the screen.
type glow struct {
	x, y, r int
	power   float32 // Brightness that it adds in the middle.
	color   rgb
	moving  bool
}

// dim reports whether an area is lit by a light map.
func dim(k levelKind) bool { return k == kindUnderground || k == kindCastle || k == kindWarp }

// lights returns the lights of the visible part of the area.
func lights(v view, w *world, shift int) []glow {
	a := w.here()
	def := a.def
	var all []glow
	add := func(x, y, r int, power float32, c gp.Color, moving bool) {
		if x > v.x0-r && x < v.x0+v.cols+r {
			all = append(all, glow{x, y, r, power, lightOf(c), moving})
		}
	}
	accent := worldThemes[min(max(w.lv.world, 1), numWorlds)-1].accent
	for i := range a.shots {
		s := &a.shots[i]
		x, y := v.x(s.x)+dotOf(s.w)/2, v.y(s.y-s.h)+dotOf(s.h)/2
		switch s.kind {
		case shotSpark:
			add(x, y, 14, 0.8, colorGlow, true)
		case shotRing:
			if dim(def.kind) {
				add(x, y, 10, 0.4, colorWhite, true)
			}
		}
	}
	for i := range a.enemies {
		e := &a.enemies[i]
		switch {
		case e.state == stateGone || e.hidden():
		case e.kind == enemyEel:
			add(v.x(e.midX()), v.y(e.y-e.h)+2, 13, 0.7, hex(0xfff0a0), true)
		case e.kind == enemyEmber:
			add(v.x(e.midX()), v.y(e.y-e.h/2), 11, 0.6, colorBronze, true)
		}
	}
	if w.p.comet > 0 && w.status != statusDead {
		add(v.x(w.p.midX()), v.y(w.p.y-w.p.h/2), 20, 0.4, worldThemes[w.p.comet/10%numWorlds].accent, true)
	}
	if !dim(def.kind) || w.dark() {
		return all
	}
	for _, l := range append(wallLamps(v, w, shift), loopLamps(v, w)...) {
		add(v.x0+l.x-v.left, v.top*2+l.y+1, 26, 0.55, accent, false)
	}
	// The bronze lights what is above it, from every second tile.
	first := max(v.left/tileCols-2, 0)
	last := min((v.left+v.cols)/tileCols+2, def.width-1)
	for col := first; col <= last; col++ {
		if (col+shift/tileCols)%2 != 0 {
			continue
		}
		for row := 1; row < rows; row++ {
			if a.tiles[row*def.width+col] == tileBronze {
				add(v.x0+col*tileCols+tileCols-v.left, v.top*2+row*tileDots, 20, 0.5, colorBronze, false)
				break
			}
		}
	}
	return all
}

// lightMap is the buffer of the light of the dark, one value for each dot.
type lightMap []rgb

// applyLight lights the level, in the rows below the status line. Letters keep
// their color, so that eyes still glow when the lamps are out.
func applyLight(p *painter, v view, w *world, shift int, boost float32, buf *lightMap) {
	kind := w.here().def.kind
	if eightBit {
		if w.dark() {
			p.darken(v.x0, hudRows, v.cols, p.h-hudRows, 0.75)
		}
		return
	}
	all := lights(v, w, shift)
	switch {
	case dim(kind) || w.dark():
		ambient := float32(0.72)
		if kind == kindCastle {
			ambient = 0.76
		}
		if w.dark() {
			ambient = 0.16
		}
		darkLight(p, v, min(ambient+boost, 1), all, buf)
	default:
		for _, g := range all {
			if g.moving {
				addLight(p, v, g)
			}
		}
	}
}

// falloff is the part of a light at the distance from its middle, from 1 to 0.
func falloff(dx, dy, r int) float32 {
	d := float32(dx*dx+dy*dy) / float32(r*r)
	return max(1-d, 0)
}

// addLight adds a light in steps.
func addLight(p *painter, v view, g glow) {
	for y := max(g.y-g.r, hudRows*2); y < min(g.y+g.r+1, p.h*2); y++ {
		for x := max(g.x-g.r, v.x0); x < min(g.x+g.r+1, v.x0+v.cols); x++ {
			step := int(falloff(x-g.x, y-g.y, g.r)*surfaceSteps + 0.5)
			if step == 0 {
				continue
			}
			k := g.power * 0.5 * float32(step) / surfaceSteps * 255
			c := &p.dots[y*p.w+x]
			*c = gp.NewColor(
				lightChannel(float32(c.R)+k*g.color.r),
				lightChannel(float32(c.G)+k*g.color.g),
				lightChannel(float32(c.B)+k*g.color.b))
		}
	}
}

// quantize rounds a value of the light map to one of its 16 steps to full
// light. In the outer part of the lights, where a step can hardly be seen on
// the dark wall, it takes 2 steps at once, which sends far fewer bytes while
// the level scrolls.
func quantize(f float32) float32 {
	k := min(f, mostLight) * mapSteps
	if k < outerSteps {
		return float32(int(k/2+0.5)*2) / mapSteps
	}
	return float32(int(k+0.5)) / mapSteps
}

// darkLight multiplies the level with a light map: the ambient light and the
// lights.
func darkLight(p *painter, v view, ambient float32, all []glow, buf *lightMap) {
	n := p.w * p.h * 2
	if cap(*buf) < n {
		*buf = make(lightMap, n)
	}
	m := (*buf)[:n]
	base := rgb{ambient, ambient, ambient}
	for i := range m {
		m[i] = base
	}
	for _, g := range all {
		// A lamp is warm: its color counts for half.
		c := rgb{0.5 + g.color.r/2, 0.5 + g.color.g/2, 0.5 + g.color.b/2}
		for y := max(g.y-g.r, hudRows*2); y < min(g.y+g.r+1, p.h*2); y++ {
			for x := max(g.x-g.r, v.x0); x < min(g.x+g.r+1, v.x0+v.cols); x++ {
				if f := falloff(x-g.x, y-g.y, g.r) * g.power; f > 0 {
					l := &m[y*p.w+x]
					l.r += f * c.r
					l.g += f * c.g
					l.b += f * c.b
				}
			}
		}
	}
	var last rgb
	var from, to gp.Color
	// The brightest channel chooses the step and the others follow it, so that
	// all change at the same place. Steps of their own would show as stripes of
	// other hues.
	least := quantize(ambient)
	steps := func(l rgb) (r, g, b float32) {
		lead := max(l.r, l.g, l.b)
		k := quantize(lead)
		if lead <= ambient {
			return k, k, k
		}
		channel := func(f float32) float32 {
			tint := float32(int((f-ambient)/(lead-ambient)*8+0.5)) / 8
			return least + (k-least)*tint
		}
		return channel(l.r), channel(l.g), channel(l.b)
	}
	for y := hudRows * 2; y < p.h*2; y++ {
		for x := v.x0; x < v.x0+v.cols; x++ {
			i := y*p.w + x
			if c, l := p.dots[i], m[i]; c != from || l != last {
				from, last = c, l
				r, g, b := steps(l)
				to = gp.NewColor(
					lightChannel(float32(c.R)*r),
					lightChannel(float32(c.G)*g),
					lightChannel(float32(c.B)*b))
			}
			p.dots[i] = to
		}
	}
}
