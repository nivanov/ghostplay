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

const (
	groundH    = 3  // In rows.
	cloudSpeed = 12 // Clouds move one column each cloudSpeed frames.
	farSpeed   = 16 // And so do the buildings far away.
	farW       = 7  // Width of one of them.
	lipH       = 2  // Height of the end of a pipe.
	dayChange  = 0.008
	discRadius = 4.5 // In rows.
)

// world is everything behind the bird: the sky, a city far away and the ground. The closer something is,
// the faster it moves.
type world struct {
	tick    int     // Frames since the start.
	scroll  int     // How far the bird has flown, in columns.
	time    float32 // See daytimeAt.
	timeEnd float32 // The time of the day slowly changes to it.
	day     daytime
}

func newWorld() *world { return &world{day: daytimeAt(0)} }

// update has to be called on each frame. The world stands still if nobody flies.
func (w *world) update(isFlying bool) {
	w.tick++
	if isFlying {
		w.scroll++
	}
	if w.time < w.timeEnd {
		w.time = min(w.time+dayChange, w.timeEnd)
		w.day = daytimeAt(w.time)
	}
}

// setScore changes the time of the day.
func (w *world) setScore(score int) { w.timeEnd = float32(score / pointsPerDaytime) }

// reset goes back to the first time of the day.
func (w *world) reset() { w.time, w.timeEnd, w.day = 0, 0, daytimeAt(0) }

// skyColor returns the color of the sky without clouds.
func (w *world) skyColor(y, h int) gp.Color {
	return shaders.Gradient([]gp.Color{w.day.top, w.day.middle, w.day.low}, float32(y)/float32(h-groundH))
}

// draw draws the sky and the city that is far away.
func (w *world) draw(c *gp.Canvas) {
	width, h := c.Width(), c.Height()
	discX, discY := float32(width)*0.78, w.day.discY*float32(h-groundH)
	clouds, far := w.scroll/cloudSpeed+w.tick/40, w.scroll/farSpeed
	for y := range h - groundH {
		sky := shaders.ToRGB(w.skyColor(y, h))
		belt := 1 - max(float32(y)/float32(h)-0.25, 0.25-float32(y)/float32(h))*4.5 // Where clouds are.
		for x := range width {
			bg, ch, fg := sky, ' ', white
			dx, dy := (float32(x)+0.5-discX)/2, float32(y)+0.5-discY
			if glow := 1 - sqrt(dx*dx+dy*dy)/(discRadius*3.2); glow > 0 { // Around the sun or the moon.
				bg = bg.Mix(shaders.ToRGB(w.day.disc), 0.38*glow*glow)
			}
			if star := shaders.Hash(x, y); star < 0.014 && y < h*2/3 && w.day.night > 0 {
				ch = []rune("..+*")[int(star*3000)%4]
				twinkle := 0.55 + 0.45*sin(float32(w.tick/4)*0.3+star*9000)
				fg = bg.Mix(shaders.RGB{R: 1, G: 1, B: 0.92}, 0.8*twinkle*w.day.night).Color()
			}
			hasDisc := false
			if top, bottom := w.discAt(dx, dy-0.25), w.discAt(dx, dy+0.25); top > 0 || bottom > 0 {
				ch, hasDisc = '▀', true
				disc := shaders.ToRGB(w.day.disc)
				fg, bg = bg.Mix(disc, top).Color(), bg.Mix(disc, bottom)
			}
			if belt > 0 {
				cx, cy := float32(x+clouds), float32(y)
				v := 0.65*shaders.Noise(cx*0.045, cy*0.22) + 0.35*shaders.Noise(cx*0.12+40, cy*0.5)
				if part := min((v*belt-0.44)*3.4, 0.62); part > 0 {
					bg = bg.Mix(shaders.ToRGB(w.day.cloud), part)
					if hasDisc {
						fg = shaders.Mix(fg, w.day.cloud, part)
					} else {
						ch = ' '
					}
				}
			}
			c.DrawPixel(gp.NewPixelBg(ch, fg, bg.Color()), x, y, skyZ)
		}
	}
	w.drawFarCity(c, far)
}

// discAt returns how much of the sun or the moon is at a position relative to its center, in rows.
func (w *world) discAt(x, y float32) float32 {
	if x*x+y*y > discRadius*discRadius {
		return 0
	}
	if w.day.night == 1 { // The moon has craters.
		for _, p := range [][3]float32{{-1.4, -1.2, 1.1}, {1.6, 0.4, 0.8}, {-0.4, 2.1, 0.9}, {1.2, -2.4, 0.6}} {
			if dx, dy := x-p[0], y-p[1]; dx*dx+dy*dy < p[2]*p[2] {
				return 0.74
			}
		}
	}
	return 1
}

func (w *world) drawFarCity(c *gp.Canvas, far int) {
	h := c.Height()
	wall := shaders.Mix(w.skyColor(h-groundH-4, h), w.day.top, 0.42)
	window := shaders.Mix(wall, lampColor, 0.45*w.day.night)
	for x := range c.Width() {
		i := (x + far) / farW
		height := 7 + int(shaders.Hash(i, 77)*11)
		if h < 50 {
			height = height * 4 / 5
		}
		pos := (x + far) % farW
		if pos == farW-1 && shaders.Hash(i, 78) < 0.5 { // A gap between two towers.
			height = height / 2
		}
		y0 := h - groundH - height
		for y := y0; y < h-groundH; y++ {
			px := gp.NewPixelBg(' ', window, wall)
			if y > y0 && pos%2 == 1 && y%2 == 0 && shaders.Hash(x+far, y) < 0.35 {
				px.Char = '.'
			}
			c.DrawPixel(px, x, y, skyZ)
		}
		if pos == farW/2 && shaders.Hash(i, 79) < 0.3 { // An antenna.
			c.DrawPixel(gp.NewPixel('|', wall), x, y0-1, skyZ)
		}
	}
}

// drawGround draws the grass and the soil below it. They move as fast as the pipes that stand on them.
func (w *world) drawGround(c *gp.Canvas) {
	y0 := c.Height() - groundH
	shade := func(rgb int) gp.Color { return shaders.Mix(hex(rgb), w.day.light, 0.3) }
	grass, blades := shade(0x6cc644), shade(0x3f9a38)
	soil := [2]gp.Color{shade(0x8a5a34), shade(0x744a2c)}
	stone := shade(0xb08a5c)
	for x := range c.Width() {
		pos := x + w.scroll
		top := grass
		if pos/4%2 == 0 {
			top = shaders.Mix(grass, white, 0.14)
		}
		under := soil[0]
		if shaders.Hash(pos, 5) < 0.5 { // Some grass hangs over the edge.
			under = blades
		}
		c.DrawPixel(gp.NewPixelBg('▀', top, under), x, y0, groundZ)
		for dy := 1; dy < groundH; dy++ {
			bg := shaders.Mix(soil[dy-1], gp.ColorBlack, 0.25*shaders.Noise(float32(pos)*0.2, float32(dy)*3))
			px := gp.NewPixelBg(' ', stone, bg)
			if shaders.Hash(pos, dy) < 0.12 {
				px.Char = []rune("o.,")[int(shaders.Hash(pos, dy+9)*3)%3]
			}
			c.DrawPixel(px, x, y0+dy, groundZ)
		}
	}
}

// drawPipes draws a pair of pipes. Their ends are at the rows top and bottom, with the gap between them.
func (w *world) drawPipes(c *gp.Canvas, x, top, bottom int, color gp.Color) {
	color = shaders.Mix(color, w.day.light, 0.18)
	part := func(x, y, width int, color gp.Color) {
		// Two colors for each character, so that the pipe looks round.
		shade := func(i int) gp.Color {
			pos := (float32(i) + 0.5) / float32(2*width)
			if pos < 0.3 {
				return shaders.Mix(color, white, 0.5-1.6*max(pos-0.18, 0.18-pos))
			}
			return shaders.Mix(color, blueBlack, (pos-0.3)*0.85)
		}
		for i := range width {
			c.DrawPixel(gp.NewPixelBg('▌', shade(2*i), shade(2*i+1)), x+i, y, pipeZ)
		}
	}
	const bodyW = pipeW - 1
	for y := range c.Height() - groundH {
		switch {
		case y > top-lipH && y <= top, y >= bottom && y < bottom+lipH:
			part(x-1, y, bodyW+2, shaders.Mix(color, white, 0.12))
		case y == top-lipH, y == bottom+lipH: // The shadow of the end.
			part(x, y, bodyW, shaders.Mix(color, blueBlack, 0.4))
		case y < top || y > bottom:
			part(x, y, bodyW, color)
		}
	}
}

// drawBuilding draws a building. seed decides which windows are lit.
func (w *world) drawBuilding(c *gp.Canvas, x, width, height int, color gp.Color, seed int) {
	y0 := c.Height() - height
	color = shaders.Mix(shaders.Mix(color, blueBlack, 0.25), w.day.light, 0.35)
	roof := shaders.Mix(color, white, 0.25)
	for y := y0; y < c.Height()-groundH; y++ {
		for dx := range width + 1 {
			part := float32(dx) / float32(width)
			bg := shaders.Mix(shaders.Mix(color, white, 0.07), shaders.Mix(color, blueBlack, 0.3), part)
			px := gp.NewPixelBg(' ', roof, bg)
			dy := y - y0
			switch {
			case dy == 0:
				px.Char = '▀'
			case dx > 0 && dx < width && dx%2 == 0 && dy%2 == 0:
				fg := shaders.Mix(bg, blueBlack, 0.35)
				// Now and then somebody turns the light on or off.
				if shaders.Hash(seed+dx*31+dy*7, (w.tick+dx*dy*40)/400) < 0.2+0.45*w.day.night {
					fg = shaders.Mix(bg, shaders.Mix(lampColor, white, 0.3*shaders.Hash(seed+dx, dy)), 0.35+0.6*w.day.night)
				}
				px = gp.NewPixelBg('▄', fg, bg).WithTag(windowTag)
			}
			c.DrawPixel(px, x+dx, y, buildingZ)
		}
	}
	if seed%3 == 0 { // An antenna with a warning light.
		mast := x + width/2
		c.DrawPixel(gp.NewPixel('|', roof), mast, y0-1, buildingZ)
		if (w.tick+seed)%40 < 20 {
			c.DrawPixel(gp.NewPixel('*', hex(0xff4040)), mast, y0-2, buildingZ)
		}
	}
}

const windowTag = 1 // Of the pixels that are windows.
