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

// The backdrop: the sky in bands that are the same in each column, so that it
// costs nothing when it scrolls, far hills at a quarter and near ones at half
// of the speed of the level in flat colors, and what hangs in the dark. The
// shapes depend only on the world, the kind of the area and the position, so
// they are the same each time. Nothing here has a texture in each character.

const skyBands = 8

// skyColor returns the color of the sky in dot row y with the horizon in row
// horizon.
func skyColor(th theme, y, horizon int) gp.Color {
	band := min(max(y*skyBands/max(horizon, 1), 0), skyBands-1)
	return mix(th.skyTop, th.skyLow, band, skyBands-1)
}

// drawSky fills the picture with the bands of the sky.
func drawSky(p *painter, v view, th theme) {
	horizon := (v.top + levelH) * 2
	for y := range p.h * 2 {
		p.fill(0, y, p.w, 1, skyColor(th, y, horizon))
	}
}

// drawBackdrop draws everything behind the level. shift is the number of
// columns by which the view was set back in loops, so that nothing jumps then.
func drawBackdrop(p *painter, v view, w *world, th theme, shift int) {
	def := w.here().def
	world := min(max(w.lv.world, 1), numWorlds)
	drawSky(p, v, th)
	cam := v.left + shift
	switch def.kind {
	case kindSurface, kindTreetops:
		drawSun(p, v, world, th)
		drawHills(p, v, world, th, cam)
	case kindClouds:
		cloud := gp.MixColors(th.skyLow, colorWhite, 0.45)
		drawLayer(p, v, cam/4, v.top*2+50, cloud, cloudProfile(90, 5))
		drawLayer(p, v, cam/2, v.top*2+74, gp.MixColors(cloud, colorWhite, 0.4), cloudProfile(64, 6))
	case kindUnderground, kindWarp:
		rock := worldThemes[world-1].ground
		drawCave(p, v, cam, gp.MixColors(th.skyTop, rock, 0.22), gp.MixColors(th.skyTop, rock, 0.4))
		drawWallLamps(p, v, w, shift)
	case kindCastle:
		drawHall(p, v, th, cam)
		drawWallLamps(p, v, w, shift)
		drawLoopLamps(p, v, w)
	case kindWater:
		drawSea(p, v, th, cam, w.ticks)
	}
	drawWaterParts(p, v, w, th)
}

// hash returns a number from 0 to n-1 for a position.
func hash(x, seed, n int) int {
	h := uint32(x)*2654435761 ^ uint32(seed)*2246822519
	h ^= h >> 15
	h *= 2654435761
	h ^= h >> 13
	return int(h % uint32(n))
}

// wave is a sine with a period in dots and an amplitude.
func wave(x int, period, amp float64) float64 { return math.Sin(float64(x)*2*math.Pi/period) * amp }

// mod is the remainder that is never negative.
func mod(a, b int) int { return a - floorDiv(a, b)*b }

// drawLayer fills a silhouette: height gives the dots above base at a position
// of the layer. It goes on to the lower edge of the picture.
func drawLayer(p *painter, v view, cam, base int, c gp.Color, height func(x int) int) {
	for col := range v.cols {
		h := height(cam + col)
		if h <= 0 {
			continue
		}
		p.fill(v.x0+col, base-h, 1, p.h*2-base+h, c)
	}
}

// horizonDot is the dot row of the ground of a normal level, on which the hills
// stand.
func horizonDot(v view) int { return v.top*2 + 11*tileDots }

// drawHills draws the two layers of hills of a world.
func drawHills(p *painter, v view, world int, th theme, cam int) {
	far, near := cam/4, cam/2
	base := horizonDot(v)
	switch world {
	case 2:
		drawLayer(p, v, far, base, th.hillFar, func(x int) int { return 13 + int(wave(x, 131, 2)) + hash(x/5, 1, 2) })
		drawSails(p, v, far, base-12, th.hillFar)
		drawLayer(p, v, near, base, th.hillNear, func(x int) int {
			h := 5 + hash(x/3, 2, 2)
			// Clumps of reeds.
			if i := mod(x, 23); i < 7 && i%2 == 0 {
				h += 4 + hash(x, 3, 6)
			}
			return h
		})
	case 3:
		drawRoofs(p, v, far, base, th.hillFar, 20, 26, 12, 31)
		drawWindows(p, v, far, base, th.accent.Darker(0.45))
		drawRoofs(p, v, near, base, th.hillNear, 16, 10, 9, 32)
		drawLanterns(p, v, near, base, th.accent)
	case 4:
		drawLayer(p, v, far, base, th.hillFar, func(x int) int { return 24 + int(wave(x, 173, 6)+wave(x, 67, 2)) + hash(x/4, 4, 2) })
		drawTrees(p, v, near, base, th.hillNear)
		drawLayer(p, v, near, base, th.hillNear, func(x int) int { return 5 + hash(x/5, 5, 2) })
	case 5:
		drawLayer(p, v, far, base, th.hillFar, firs(13, 14, 18, 7))
		drawLayer(p, v, near, base, th.hillNear, firs(21, 5, 20, 8))
	case 6:
		drawLayer(p, v, far, base, th.hillFar, func(x int) int {
			i, n := mod(x, 27), floorDiv(x, 27)
			h := 18 + hash(n, 9, 9)
			if i >= 5 && i < 9 { // A chimney.
				h += 12 + hash(n, 10, 7)
			}
			return h
		})
		drawCranes(p, v, near, base, th.hillNear)
		drawLayer(p, v, near, base, th.hillNear, func(x int) int { return 7 + hash(floorDiv(x, 14), 11, 7) + mod(x, 14)/7 })
	case 7:
		// The sea is flat, with a few crests.
		sea := base - 17
		drawLayer(p, v, far, base, th.hillFar, func(int) int { return 17 })
		p.fill(v.x0, sea, v.cols, 1, gp.MixColors(th.hillFar, th.skyLow, 0.6))
		for col := range v.cols {
			x := far + col
			if row := mod(x, 11); hash(floorDiv(x, 11), 12, 3) == 0 && row < 4 {
				p.fill(v.x0+col, sea+3+hash(floorDiv(x, 11), 13, 9), 1, 1, gp.MixColors(th.hillFar, th.skyLow, 0.7))
			}
		}
		drawLayer(p, v, near, base, th.hillNear, func(x int) int {
			n := floorDiv(x, 46)
			if hash(n, 14, 5) < 2 {
				return 2 // The sea between the cliffs.
			}
			h := 22 + hash(n, 15, 9) + hash(x/4, 16, 4)
			if i := mod(x, 46); i < 4 {
				h -= (4 - i) * 3
			}
			return h
		})
	case 8:
		drawLayer(p, v, far, base, th.hillFar, func(x int) int {
			i, n := mod(x, 15), floorDiv(x, 15)
			if i >= 11 {
				return 9
			}
			// Broken tops.
			return 18 + hash(n, 17, 22) + hash(x/3, 18, 5)
		})
		drawLayer(p, v, near, base, th.hillNear, func(x int) int {
			i, n := mod(x, 22), floorDiv(x, 22)
			switch {
			case i >= 17:
				return 3
			case hash(n, 19, 3) == 0:
				return 7 + i/2 // A fallen wall.
			}
			h := 10 + hash(n, 20, 16) + hash(x/2, 21, 3)
			if i%6 == 2 {
				h -= 4
			}
			return h
		})
	default:
		drawLayer(p, v, far, base, th.hillFar, func(x int) int { return 27 + int(wave(x, 149, 8)+wave(x, 59, 3)) + hash(x/4, 22, 2) })
		drawLayer(p, v, near, base, th.hillNear, func(x int) int { return 13 + int(wave(x+40, 103, 6)+wave(x, 43, 2.5)) + hash(x/3, 23, 2) })
	}
}

// drawTrees draws the trees of the orchard: round crowns on thin trunks.
func drawTrees(p *painter, v view, cam, base int, c gp.Color) {
	const every = 23
	for n := floorDiv(cam-every, every); n*every-cam < v.cols+every; n++ {
		x := n*every + hash(n, 6, 7) - cam
		r := 6 + hash(n, 7, 3)
		top := base - 13 - r - hash(n, 8, 4)
		for dx := -r; dx <= r; dx++ {
			if x+dx < 0 || x+dx >= v.cols {
				continue
			}
			h := int(math.Sqrt(float64(r*r-dx*dx)) + 0.5)
			p.fill(v.x0+x+dx, top-h*4/5, 1, h*8/5+hash(x+dx+cam, 9, 2), c)
			if abs(dx) <= 1 {
				p.fill(v.x0+x+dx, top, 1, base-top, c)
			}
		}
	}
}

// firs is a forest: a tree each period dots, at least base high and up to
// more higher.
func firs(period, base, tall, seed int) func(int) int {
	return func(x int) int {
		n, i := floorDiv(x, period), mod(x, period)
		d := abs(i - period/2)
		h := tall - 4 + hash(n, seed, 9) - d*3
		// Steps of the branches.
		h -= d % 2 * 2
		return base + max(h, 0)
	}
}

// cloudProfile is a row of puffs.
func cloudProfile(period, r int) func(int) int {
	return func(x int) int {
		n, i := floorDiv(x, period), mod(x, period)
		wide := period/2 + hash(n, r, period/4)
		if i >= wide {
			return 0
		}
		return r + int(wave(i, float64(wide)*2, float64(r))+wave(i, 11, 2))
	}
}

// drawRoofs draws houses with pitched roofs.
func drawRoofs(p *painter, v view, cam, base int, c gp.Color, width, low, more, seed int) {
	drawLayer(p, v, cam, base, c, func(x int) int {
		n, i := floorDiv(x, width), mod(x, width)
		if i == width-1 {
			return low / 2
		}
		return low + hash(n, seed, more) + min(i, width-2-i)*2/3
	})
}

// drawWindows lights a few windows of the far houses.
func drawWindows(p *painter, v view, cam, base int, c gp.Color) {
	for n := floorDiv(cam, 20); n*20 < cam+v.cols; n++ {
		if hash(n, 33, 3) != 0 {
			continue
		}
		x := v.x0 + n*20 + 5 + hash(n, 34, 8) - cam
		if x >= v.x0 && x+2 <= v.x0+v.cols {
			p.fill(x, base-16-hash(n, 35, 6), 2, 2, c)
		}
	}
}

// drawLanterns hangs paper lanterns on a string over the near houses. The
// string is the same in each column, so it costs nothing when it scrolls.
func drawLanterns(p *painter, v view, cam, base int, accent gp.Color) {
	cord := base - 36
	p.fill(v.x0, cord, v.cols, 1, hex(0x3a3058))
	for n := floorDiv(cam, 24); n*24-cam < v.cols; n++ {
		x := v.x0 + n*24 + hash(n, 36, 8) - cam
		if x < v.x0 || x+3 > v.x0+v.cols {
			continue
		}
		drop := 2 + hash(n, 37, 3)
		c := accent.Darker(0.15)
		if hash(n, 38, 3) == 0 {
			c = hex(0xe4572e)
		}
		p.fill(x+1, cord+1, 1, drop-1, colorDark)
		p.fill(x, cord+drop, 3, 3, c)
	}
}

// drawSails draws windmills on the far bank of the marsh.
func drawSails(p *painter, v view, cam, base int, c gp.Color) {
	const every = 58
	for n := floorDiv(cam-14, every); n*every-cam < v.cols+14; n++ {
		x := n*every + 20 + hash(n, 39, 16) - cam
		dot := func(dx, dy int) {
			if x+dx >= 0 && x+dx < v.cols {
				p.dot(v.x0+x+dx, base+dy, c)
			}
		}
		for dy := range 17 {
			for dx := -1 - (16-dy)/6; dx <= 1+(16-dy)/6; dx++ {
				dot(dx, dy-16)
			}
		}
		// Four sails, turned by 45 degrees.
		for i := 1; i < 12; i++ {
			for _, d := range [4][2]int{{1, 1}, {-1, 1}, {1, -1}, {-1, -1}} {
				dot(d[0]*i, d[1]*i-16)
				if i > 4 {
					dot(d[0]*i+d[0], d[1]*i-16)
					dot(d[0]*i+2*d[0], d[1]*i-16)
				}
			}
		}
	}
}

// drawCranes draws the cranes of the yards.
func drawCranes(p *painter, v view, cam, base int, c gp.Color) {
	const every = 97
	clip := func(x, y, w, h int) {
		x0, x1 := max(x, 0), min(x+w, v.cols)
		if x1 > x0 {
			p.fill(v.x0+x0, y, x1-x0, h, c)
		}
	}
	for n := floorDiv(cam-40, every); n*every-cam < v.cols+40; n++ {
		x := n*every + 30 - cam
		top := base - 40 - hash(n, 40, 6)
		clip(x, top, 2, base-top)
		clip(x-9, top, 39, 2)
		clip(x-9, top+2, 5, 4)
		clip(x+25, top+2, 1, 12)
		clip(x+23, top+14, 5, 3)
	}
}

// drawSun puts a sun or a moon into the sky of some worlds. It stands still.
func drawSun(p *painter, v view, world int, th theme) {
	var c gp.Color
	switch world {
	case 1:
		c = hex(0xfff1b8)
	case 3:
		c = hex(0xe8e6f0)
	case 5:
		c = hex(0xfdfbf0)
	default:
		return
	}
	cx, cy := v.x0+v.cols*3/4, v.top*2+13
	const r = 5
	for dy := -r; dy <= r; dy++ {
		for dx := -r; dx <= r; dx++ {
			if dx*dx+dy*dy <= r*r && (world != 3 || (dx+3)*(dx+3)+(dy+2)*(dy+2) > r*r) {
				p.dot(cx+dx, cy+dy, c)
			}
		}
	}
}

// drawCave draws rocks from the floor and from the ceiling.
func drawCave(p *painter, v view, cam int, far, near gp.Color) {
	spikes := func(period, base, seed int) func(int) int {
		return func(x int) int {
			n, i := floorDiv(x, period), mod(x, period)
			return base + max(hash(n, seed, 14)-abs(i-period/2), 0) + hash(x/3, seed+1, 2)
		}
	}
	base := horizonDot(v)
	for i, l := range []struct {
		cam, period int
		c           gp.Color
	}{{cam / 4, 29, far}, {cam / 2, 41, near}} {
		down := spikes(l.period, 3+i*2, 41+i*4)
		for col := range v.cols {
			p.fill(v.x0+col, 0, 1, v.top*2+down(l.cam+col), l.c)
		}
		drawLayer(p, v, l.cam, base, l.c, spikes(l.period+6, 12-i*6, 43+i*4))
	}
}

// drawHall draws the dark wall of a castle with arched windows and pillars.
func drawHall(p *painter, v view, th theme, cam int) {
	stone := hex(0x4a4652)
	far := gp.MixColors(th.skyTop, stone, 0.35)
	near := gp.MixColors(th.skyTop, stone, 0.6)
	top := v.top * 2
	// Windows: a glimpse of fire below.
	glow := gp.MixColors(th.skyTop, colorBronze, 0.22)
	for col := range v.cols {
		x := v.x0 + col
		if i := mod(cam/4+col, 34); i < 9 {
			arch := max(abs(i-4)-1, 0)
			p.fill(x, top+16+arch*2, 1, 30-arch*2, glow)
		} else if i == 9 || i == 33 {
			p.fill(x, top+14, 1, 34, far)
		}
		if i := mod(cam/2+col, 53); i < 8 {
			p.fill(x, 0, 1, p.h*2, far)
			if i == 0 || i == 7 {
				p.fill(x, 0, 1, p.h*2, near)
			}
			p.fill(x, top+6, 1, 3, near)
			p.fill(x, horizonDot(v)-6, 1, 6, near)
		}
	}
}

// lamp is a lamp in the dark, at a position in dots of the area.
type lamp struct {
	x, y  int
	chain int // Dots of chain above it.
}

const lampEvery = 11 * tileDots

// wallLamps returns the lamps that hang in the visible part of an area below
// the ground or of a castle. Places with a tile have none. In the loops of a
// castle, which have their own, there are none.
func wallLamps(v view, w *world, shift int) []lamp {
	def := w.here().def
	var all []lamp
	// The places are those of the shifted view, so that they stay in a loop.
	cam := v.left + shift
	for n := floorDiv(cam, lampEvery); n*lampEvery < cam+v.cols; n++ {
		x := n*lampEvery + lampEvery/2 - shift
		col := floorDiv(x, tileCols)
		if col < 1 || col >= def.width-1 || inLoop(def, col) {
			continue
		}
		at := func(row int) tile { return w.here().tiles[row*def.width+col] }
		if at(0) != tileAir || at(1) != tileAir || at(2) != tileAir {
			continue
		}
		all = append(all, lamp{x: x, y: 2*tileDots + 2, chain: 2*tileDots + 2})
	}
	return all
}

// inLoop reports whether a column is near a loop.
func inLoop(def *areaDef, col int) bool {
	for _, l := range def.loops {
		if col >= l.from-viewTiles && col < l.to+viewTiles {
			return true
		}
	}
	return false
}

// loopLamps returns the lamps along the ways of the loops. Those of the right
// way swing. Their places repeat with the length of the loop, so that the
// picture is the same after the view is set back.
func loopLamps(v view, w *world) []lamp {
	def := w.here().def
	var all []lamp
	for _, l := range def.loops {
		length := (l.to - l.from) * tileCols
		n := max(length/(5*tileCols), 1)
		for way, r := range l.ways {
			for k := -2; k <= n+2; k++ {
				x := l.from*tileCols + floorDiv(k*length, n) + tileCols/2
				if x < v.left-3 || x > v.left+v.cols+3 {
					continue
				}
				col := min(max(x/tileCols, 0), def.width-1)
				// Rooms with doors follow on each other, so their lamps keep
				// away from the ends, which have to look the same.
				if l.notes != nil && (col < l.from+10 || col >= l.to-7) {
					continue
				}
				if w.here().tiles[r[0]*def.width+col] != tileAir {
					continue
				}
				lm := lamp{x: x, y: r[0]*tileDots + 3, chain: 3}
				if way == l.right {
					lm.x += swing(w.ticks)
				}
				all = append(all, lm)
			}
		}
	}
	return all
}

// swing is how far a swinging lamp is to the side.
func swing(ticks int) int { return [8]int{0, 1, 2, 1, 0, -1, -2, -1}[ticks/8%8] }

// drawLamp draws a hanging lamp in the color of the world.
func drawLamp(p *painter, v view, l lamp, accent gp.Color) {
	x, y := v.x0+l.x-v.left, v.top*2+l.y
	if x < v.x0+1 || x >= v.x0+v.cols-1 {
		return
	}
	p.fill(x, y-l.chain, 1, l.chain, colorIron)
	p.fill(x-1, y, 3, 1, colorIron)
	p.fill(x-1, y+1, 3, 2, accent)
	p.dot(x, y+1, colorWhite)
}

func drawWallLamps(p *painter, v view, w *world, shift int) {
	for _, l := range wallLamps(v, w, shift) {
		drawLamp(p, v, l, worldThemes[min(max(w.lv.world, 1), numWorlds)-1].accent)
	}
}

func drawLoopLamps(p *painter, v view, w *world) {
	for _, l := range loopLamps(v, w) {
		drawLamp(p, v, l, worldThemes[min(max(w.lv.world, 1), numWorlds)-1].accent)
	}
}

// drawSea draws rocks and weed under water, darker to the bottom, the surface
// and a few caustics.
func drawSea(p *painter, v view, th theme, cam, ticks int) {
	base := horizonDot(v)
	drawLayer(p, v, cam/4, base, th.hillFar, func(x int) int { return 16 + int(wave(x, 97, 7)+wave(x, 37, 3)) })
	drawLayer(p, v, cam/2, base, th.hillNear, func(x int) int {
		h := 5 + int(wave(x, 61, 3)) + hash(x/3, 51, 2)
		if i := mod(x, 29); i < 9 && i%3 == 0 { // Weed.
			h += 7 + hash(floorDiv(x, 29)*3+i, 52, 9)
		}
		return h
	})
	surface := v.top*2 + surfaceRow*tileDots
	p.fill(v.x0, 0, v.cols, surface, gp.MixColors(th.skyTop, colorWhite, 0.3))
	for col := range v.cols {
		if mod(cam+col+ticks/10, 14) < 7 {
			p.fill(v.x0+col, surface, 1, 1, gp.MixColors(th.skyTop, colorWhite, 0.55))
		}
	}
	drawCaustics(p, v, cam, ticks, surface+3, base)
}

// drawCaustics draws short lights that wander, in at most 2% of the characters.
func drawCaustics(p *painter, v view, cam, ticks, from, to int) {
	n := p.w * p.h / 200 // Each is 2 characters wide.
	span := max((to-from)*2/3, 1)
	for i := range n {
		x := mod(hash(i, 53, 4096)-cam+ticks/(6+i%5), max(v.cols-1, 1))
		y := from + hash(i, 54, span)
		if (ticks/20+i)%4 == 0 {
			continue
		}
		c := gp.MixColors(p.at(v.x0+x, y), colorWhite, 0.22)
		p.fill(v.x0+x, y, 2, 1, c)
	}
}

// drawWaterParts tints the parts of an area that are under water, outside of
// water levels.
func drawWaterParts(p *painter, v view, w *world, th theme) {
	def := w.here().def
	if def.kind == kindWater {
		return
	}
	for _, a := range def.waters {
		x0 := max(v.x0+a.from*tileCols-v.left, v.x0)
		x1 := min(v.x0+(a.to+1)*tileCols-v.left, v.x0+v.cols)
		top := v.top*2 + a.row*tileDots
		blue := gp.MixColors(th.skyLow, hex(0x0d3b66), 0.7)
		if x1 > x0 {
			p.fill(x0, top, x1-x0, p.h*2-top, blue)
			p.fill(x0, top, x1-x0, 1, gp.MixColors(blue, colorWhite, 0.45))
		}
	}
}
