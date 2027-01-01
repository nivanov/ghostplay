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
	"github.com/nivanov/ghostplay/games/snake/palette"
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

// garden is the ground on which a snake moves. A cell is 2 columns wide and 1 row high. Where the snake
// has been, the ground glows for a while.
type garden struct {
	field gp.Rect // In characters.
	tick  int
	warm  map[gp.Int2]int // The tick when the snake was in a cell for the last time.
}

const warmTime = 24 // In frames.

func newGarden(field gp.Rect) *garden { return &garden{field: field, warm: map[gp.Int2]int{}} }

// update has to be called on each frame.
func (g *garden) update(cells []gp.Int2) {
	g.tick++
	for cell, tick := range g.warm {
		if g.tick-tick > warmTime {
			delete(g.warm, cell)
		}
	}
	for _, cell := range cells {
		g.warm[cell] = g.tick
	}
}

var (
	soilColors = [2]gp.Color{
		mix(hex(0x0b0e20), palette.C3, 0.10), mix(hex(0x0f1328), palette.C3, 0.15),
	}
	grassColor = mix(hex(0x1c2444), palette.C3, 0.35)
	warmColor  = mix(hex(0x101430), vivid(palette.C3), 0.45)
)

func (g *garden) draw(c *gp.Canvas) {
	for x, y := range g.field.Intersect(c.Rect()).Points() {
		cx, cy := x/2, y
		bg := soilColors[(cx/2+cy/2)&1]
		bg = mix(bg, soilColors[0], 0.7*noise(float32(cx)*0.13, float32(cy)*0.2))
		if tick, ok := g.warm[gp.Int2{X: cx, Y: cy}]; ok {
			bg = mix(warmColor, bg, float32((g.tick-tick)/2*2)/warmTime)
		}
		ch := ' '
		if h := hash(x, y); h < 0.045 {
			ch = []rune(`.,'"`)[int(h*1000)%4]
		}
		c.DrawPixel(gp.NewPixelBg(ch, grassColor, bg), x, y, floorZ)
	}
}

// drawYam draws a yam with a leaf above it. It is 2 columns wide.
func drawYam(c *gp.Canvas, field gp.Rect, x, y, tick int) {
	pulse := 0.5 + 0.5*sin(float32(tick/2)*0.35)
	bg := mix(yamColor, white, 0.3*pulse)
	fg := mix(yamColor, gp.ColorBlack, 0.55)
	c.DrawPixel(gp.NewPixelBg('(', fg, bg), x, y, yamZ)
	c.DrawPixel(gp.NewPixelBg(')', fg, mix(bg, yamColor, 0.5)), x+1, y, yamZ)
	if y > field.Y && c.Rect().Contains(x+1, y-1) && c.ZPixel(x+1, y-1).Z < snakeZ {
		c.DrawPixel(gp.NewPixel(',', leafColor), x+1, y-1, yamZ)
	}
}

// yamLight adds the light of a yam.
func yamLight(m *lightMap, x, y, tick int) {
	m.add(float32(x)+1, float32(y)+0.5, 15, toRGB(yamColor).scale(0.6+0.2*sin(float32(tick)*0.17)))
}

// swallowed are the yams that move through a snake, as their distances to the head in cells.
type swallowed []float32

// update moves the yams to the tail of a snake of the given length.
func (s *swallowed) update(length int) {
	kept := (*s)[:0]
	for _, pos := range *s {
		if pos += 0.8; pos < float32(length) {
			kept = append(kept, pos)
		}
	}
	*s = kept
}

// snakeLook is how a snake is drawn.
type snakeLook struct {
	dir     gp.Int2 // Where the head looks.
	tick    int
	yams    swallowed
	isDead  bool
	gone    int // How many cells have exploded, from the head on.
	isParty bool
}

// drawSnake draws a snake with round scales, a pattern that fades to the tail, and a head with eyes.
func drawSnake(c *gp.Canvas, field gp.Rect, cells []gp.Int2, l snakeLook) {
	n := len(cells)
	for i := n - 1; i >= l.gone; i-- { // The head is over everything else.
		cell := cells[i]
		part := float32(i) / float32(max(n-1, 1))
		color := gradient(bodyColors, part)
		if l.isParty {
			color = gp.ColorFromHSB(float32(math.Mod(float64(i)*0.03+float64(l.tick)*0.02, 1)), 0.7, 1)
		}
		if i%4 >= 2 {
			color = mix(color, gp.ColorBlack, 0.22)
		}
		color = mix(color, blueBlack, 0.4*part*part)
		if shine := (l.tick - i) % 70; shine >= 0 && shine < 3 {
			color = mix(color, white, 0.4)
		}
		for _, pos := range l.yams {
			if d := pos - float32(i); -1.5 < d && d < 1.5 {
				color = mix(color, mix(yamColor, white, 0.5), 1-max(d, -d)/1.5)
			}
		}
		if i == 0 {
			color = headColor
		}
		if l.isDead {
			color = mix(color, hex(0x50505c), min(float32(l.tick)/10, 0.85))
		}
		// The upper half is in the light, so that the body looks round.
		px := gp.NewPixelBg('▀', mix(color, white, 0.16), mix(color, gp.ColorBlack, 0.20))
		if i == n-1 && n > 1 {
			px = gp.NewPixel('▄', mix(color, gp.ColorBlack, 0.1)) // The tip of the tail.
		}
		pxs := []gp.Pixel{px, px}
		if i == 0 {
			drawFace(c, field, cell, pxs, color, l)
		}
		c.DrawPixels(pxs, cell.X*2, cell.Y, snakeZ)
	}
}

// drawFace puts eyes on the head, and draws the tongue in front of it now and then.
func drawFace(c *gp.Canvas, field gp.Rect, cell gp.Int2, pxs []gp.Pixel, color gp.Color, l snakeLook) {
	eye := func(i int, ch rune) { pxs[i] = gp.NewPixelBg(ch, hex(0x10101c), color) }
	pxs[0], pxs[1] = gp.NewPixelBg(' ', color, color), gp.NewPixelBg(' ', color, color)
	isBlinking := l.tick%110 > 105
	x, y, tongue := cell.X*2, cell.Y, '-'
	switch {
	case l.isDead:
		eye(0, 'x')
		eye(1, 'x')
		return
	case l.dir.X > 0:
		eye(1, ':')
		x += 2
	case l.dir.X < 0:
		eye(0, ':')
		x--
	case l.dir.Y < 0:
		eye(0, '\'')
		eye(1, '\'')
		y, tongue = y-1, '\''
	default:
		eye(0, '.')
		eye(1, '.')
		y, tongue = y+1, '.'
	}
	if isBlinking {
		for i := range pxs {
			pxs[i] = gp.NewPixelBg('-', hex(0x10101c), color)
		}
	}
	if l.tick%36 < 7 && field.Contains(x, y) && c.Rect().Contains(x, y) && c.ZPixel(x, y).Z < snakeZ {
		if l.tick%36 >= 2 && l.tick%36 < 5 && l.dir.X != 0 {
			tongue = '~'
		}
		c.DrawPixel(gp.NewPixel(tongue, tongueColor), x, y, snakeZ)
	}
}

// eatEffects shows that a yam at x, y is eaten.
func eatEffects(fx *effects, x, y int) {
	cx, cy := float32(x)+1, float32(y)+0.5
	light := toRGB(yamColor)
	fx.flash(cx, cy, 26, light.scale(1.3), 12)
	fx.wave(cx, cy, 22, light.scale(0.8), 1.2, 14)
	fx.burst(22, 0.5, particle{
		x: cx, y: cy, gravity: 0.02, drag: 0.05, life: 26, chars: "@O*o+..",
		colors: []gp.Color{white, yamColor, yamColor, mix(yamColor, blueBlack, 0.7)}, z: fxZ,
	})
}

// growEffects shows that a new yam appears at x, y.
func growEffects(fx *effects, x, y int) {
	cx, cy := float32(x)+1, float32(y)+0.5
	fx.gather(14, 4, particle{
		x: cx, y: cy, life: 14, chars: ".+*", colors: []gp.Color{soilColors[1], yamColor, white}, z: fxZ,
	})
	fx.flash(cx, cy, 20, toRGB(yamColor).scale(0.6), 16)
}

// explodeCell lets one cell of a dead snake explode.
func explodeCell(fx *effects, cell gp.Int2, color gp.Color) {
	cx, cy := float32(cell.X*2)+1, float32(cell.Y)+0.5
	fx.flash(cx, cy, 16, toRGB(fireColors[2]).scale(0.5), 8)
	fx.burst(6, 0.4, particle{
		x: cx, y: cy, gravity: 0.025, drag: 0.03, life: 26, chars: "#@*+..",
		colors: []gp.Color{white, color, color, fireColors[3], fireColors[4]}, z: fxZ,
	})
}
