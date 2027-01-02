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

// The weather of each world: pollen, mist, lanterns in the wind, falling
// leaves, snow, soot, rain with lightning and ash that stands still in the air.
// It covers at most 2% of the characters, it is behind everything that moves,
// and it depends only on the ticks of the world and the view.

const (
	lightningEvery = 300 // Ticks. A flash is 4 ticks, 2 frames.
	lightningTicks = 4
)

// lightning reports whether the sky of the storm flashes in this tick.
func lightning(world, ticks int) bool { return world == 7 && ticks%lightningEvery < lightningTicks }

// weatherCount is the number of pieces of weather in a picture. A piece changes
// at most 2 characters.
func weatherCount(p *painter) int { return p.w * p.h / 130 }

// drawWeather draws the weather over the backdrop of a level outdoors.
func drawWeather(p *painter, v view, w *world, shift int) {
	switch w.here().def.kind {
	case kindSurface, kindTreetops, kindClouds:
	default:
		return
	}
	world := min(max(w.lv.world, 1), numWorlds)
	t, cam := w.ticks, v.left+shift
	height := max(horizonDot(v)-hudRows*2, 1)
	width := max(v.cols, 1)
	// at places piece i that moves by vx and vy dots in 64 ticks and stays
	// behind the view by depth halves.
	at := func(i, vx, vy, depth int) (x, y int) {
		x = mod(hash(i, 61, 8192)+t*(vx+i%5)/64-cam*depth/2, width)
		y = mod(hash(i, 62, 8192)+t*(vy+i%7*vy/16)/64, height)
		return v.x0 + x, hudRows*2 + y
	}
	sway := func(i, period int) int { return [8]int{0, 1, 2, 1, 0, -1, -2, -1}[(t/period+i)%8] }
	n := weatherCount(p)
	switch world {
	case 1: // Pollen.
		for i := range n / 3 {
			x, y := at(i, 10, 3, 2)
			p.dot(x, y+sway(i, 12), hex(0xfff3b0))
		}
	case 2: // Mist in low streaks.
		for i := range n / 5 {
			x, y := at(i, 8, 0, 1)
			y = horizonDot(v) - 4 - hash(i, 63, 24)
			for dx := range 7 + i%6 {
				if x+dx < v.x0+v.cols {
					p.dot(x+dx, y, gp.MixColors(p.at(x+dx, y), colorWhite, 0.3))
				}
			}
		}
	case 3: // Lanterns in the wind.
		for i := range max(n/12, 3) {
			x, y := at(i, 14, -6, 1)
			y += sway(i, 16)
			p.fill(x, y, 2, 2, hex(0xffb347))
			p.dot(x, y+2, hex(0x9c4a2a))
		}
	case 4: // Falling leaves.
		colors := [3]gp.Color{hex(0xf25f5c), hex(0xffd166), hex(0x9c7a2a)}
		for i := range n / 2 {
			x, y := at(i, 12, 18, 2)
			x += sway(i, 7)
			p.dot(x, y, colors[i%3])
			p.dot(x+(t/9+i)%2, y+1, colors[i%3])
		}
	case 5: // Snow.
		for i := range n {
			x, y := at(i, 6, 20, 1+i%2)
			p.dot(x+sway(i, 14)/2, y, colorWhite)
		}
	case 6: // Soot.
		for i := range n / 2 {
			x, y := at(i, -14, 12, 2)
			c := hex(0x0c0808)
			if i%6 == 0 {
				c = hex(0xff7b3a) // A spark of the furnaces.
			}
			p.dot(x+sway(i, 10)/2, y, c)
		}
	case 7: // Rain.
		for i := range n {
			x, y := at(i, -40, 190, 2)
			c := gp.MixColors(p.at(x, y), hex(0xbfd8e6), 0.45)
			p.dot(x, y, c)
			p.dot(x, y+1, c)
		}
	case 8: // Ash that stands still: it moves only with the level.
		for i := range n {
			x := v.x0 + mod(hash(i, 64, 8192)-cam, width)
			y := hudRows*2 + hash(i, 65, height)
			p.dot(x, y, hex(0x8a8a92))
		}
	}
}
