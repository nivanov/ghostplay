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
	minFloorH  = 8    // In rows.
	wallTicks  = 3    // How often the lights on the wall move, in frames.
	horizon    = 8    // Rows from the floor up to where its lines would meet.
	tileW      = 1.05 // Width of a tile one row below the horizon, in columns.
	lampSwing  = 9    // How far the lamps move to the sides, in columns.
	dancerW    = 3
	dancerH    = 3
	dancerTag  = 1 // Of the pixels of the dancers.
	reflection = 3 // In rows.
)

// layout has the positions of everything for a size of the screen.
type layout struct {
	w, h   int
	floorY int // The first row of the floor.
	feetY  int // Row of the feet of the dancers.
	dist   int // Between two dancers.
	ballR  float32
	ballY  float32 // Of the center. Both are in rows.
}

func newLayout(w, h int) layout {
	floorH := max(h*3/10, minFloorH)
	l := layout{w: w, h: h, floorY: h - floorH, dist: min(max(w/8, 12), 20)}
	l.feetY = l.floorY + (floorH-minFloorH)/3
	l.ballR = min(max(float32(h-23)/7, 0)+1.5, 4)
	l.ballY = l.ballR + min(float32(h-23)/12, 2)
	return l
}

// dancerX returns the center of a dancer.
func (l layout) dancerX(i int) int { return l.w/2 + (i-numDancers/2)*l.dist }

// club is everything around the dancers. Each dancer that starts dancing makes it brighter.
type club struct {
	layout
	tick    int
	bars    [numBands]float32   // Height of the bars of the equalizer, from 0 to 1.
	peaks   [numBands]float32   // The small lines above them, which fall down slowly.
	spots   [numDancers]float32 // Brightness of the spotlights, from 0 to 1.
	energy  float32             // From 0 if nobody dances to 1 if everybody does.
	beats   int                 // Since the start.
	beatAge int                 // Frames since the last one.
}

// update has to be called on each frame.
func (cl *club) update(levels *[numBands]float32, isBeat bool, isDancing [numDancers]bool) {
	cl.tick++
	cl.beatAge++
	if isBeat {
		cl.beats++
		cl.beatAge = 0
	}
	for i, v := range levels {
		cl.bars[i] = max(v, cl.bars[i]-0.07)
		cl.peaks[i] = max(cl.bars[i], cl.peaks[i]-0.012)
	}
	n := 0
	for i, on := range isDancing {
		if on {
			n++
			cl.spots[i] = min(cl.spots[i]+0.12, 1)
		} else {
			cl.spots[i] = max(cl.spots[i]-0.06, 0)
		}
	}
	cl.energy += (float32(n)/numDancers - cl.energy) * 0.1
}

// pulse is 1 at a beat, and 0 shortly before the next one.
func (cl *club) pulse() float32 { return max(1-float32(cl.beatAge)/14, 0) }

func (cl *club) draw(c *gp.Canvas) {
	cl.drawWall(c)
	cl.drawBars(c)
	cl.drawFloor(c)
	cl.drawSpecks(c)
	cl.drawTruss(c)
	cl.drawBall(c)
	for i := range numDancers {
		darken(c, gp.NewRect(cl.dancerX(i)-dancerW/2, cl.feetY-dancerH+1, gp.MustDim(dancerW, dancerH)), 0.55)
	}
}

// wallTick is like tick, but changes only every few frames.
func (cl *club) wallTick() float32 { return float32(cl.tick / wallTicks * wallTicks) }

// darken makes the background of an area darker, so that what is in front of it is easy to see. It gets
// brighter again around the area.
func darken(c *gp.Canvas, area gp.Rect, strength float32) {
	const edgeW, edgeH = 4, 2
	all := gp.NewRect(area.X-edgeW, area.Y-edgeH, gp.MustDim(area.Width()+2*edgeW, area.Height()+2*edgeH))
	for x, y := range all.Intersect(c.Rect()).Points() {
		dx := float32(max(area.X-x, x-area.XMax(), 0)) / (edgeW + 1)
		dy := float32(max(area.Y-y, y-area.YMax(), 0)) / (edgeH + 1)
		if f := strength * max(1-sqrt(dx*dx+dy*dy), 0); f > 0 {
			zpx := c.ZPixel(x, y)
			c.DrawPixel(shaders.Shade(zpx.Px, shaders.ToRGB(zpx.Px.Fg).Scale(1-f), shaders.BgOf(zpx.Px).Scale(1-f)), x, y, clubZ)
		}
	}
}

// lampX returns the position of a lamp on the ceiling.
func (cl *club) lampX(i int) float32 {
	return float32(cl.dancerX(i)) + 0.5 + lampSwing*sin(cl.wallTick()*0.035+float32(i)*1.7)
}

// drawWall draws the wall and the beams of the spotlights in front of it.
func (cl *club) drawWall(c *gp.Canvas) {
	for y := range cl.floorY {
		wall := shaders.ToRGB(shaders.Gradient(wallColors, float32(y)/float32(cl.floorY)))
		part := float32(y) / float32(cl.feetY)
		width := 1 + 6*part // To each side.
		for x := range cl.w {
			bg := wall
			for i, spot := range cl.spots {
				if spot == 0 {
					continue
				}
				mid := cl.lampX(i)*(1-part) + (float32(cl.dancerX(i))+0.5)*part
				d := (float32(x) + 0.5 - mid) / width
				if light := 1 - d*d; light > 0 {
					bg = bg.Add(shaders.ToRGB(dancerColors[i]).Scale(light * spot * (0.42 - 0.24*part)))
				}
			}
			bgColor := bg.Color()
			c.DrawPixel(gp.NewPixelBg(' ', bgColor, bgColor), x, y, clubZ)
		}
	}
}

// drawBars draws the equalizer.
func (cl *club) drawBars(c *gp.Canvas) {
	maxH := min(float32(cl.floorY)*0.62, 14)
	strength := 0.28 + 0.34*cl.energy
	for x := range cl.w {
		// The low tones are in the center, and the high ones at both sides.
		pos := x - cl.w/2
		if pos < 0 {
			pos = -pos - 1
		}
		barW := max((cl.w/2+numBands/2-1)/(numBands/2), 3)
		if pos%barW == barW-1 {
			continue // A gap between two bars.
		}
		i := min(pos/barW*2, numBands-1)
		height := cl.bars[i] * maxH
		for dy := range int(maxH) + 1 {
			y := cl.floorY - 1 - dy
			fill := min(height-float32(dy), 1)
			zpx := c.ZPixel(x, y)
			bg := shaders.BgOf(zpx.Px)
			bar := bg.Mix(shaders.ToRGB(shaders.Gradient(barColors, float32(dy)/maxH)), strength).Color()
			switch step := int(fill*8 + 0.5); {
			case step >= 8:
				c.DrawPixel(gp.NewPixelBg(' ', bar, bar), x, y, clubZ)
			case step > 0:
				c.DrawPixel(gp.NewPixelBg([]rune(" ▁▂▃▄▅▆▇")[step], bar, bg.Color()), x, y, clubZ)
			case dy == floor(cl.peaks[i]*maxH) && dy > 0:
				c.DrawPixel(gp.NewPixelBg('▁', bar, bg.Color()), x, y, clubZ)
			}
		}
	}
}

// drawFloor draws the tiles, which have other colors on each beat.
func (cl *club) drawFloor(c *gp.Canvas) {
	pulse := float32(int(cl.pulse()*7)) / 7
	dark := shaders.ToRGB(wallColors[1])
	for y := cl.floorY; y < cl.h; y++ {
		scale := float32(y-cl.floorY) + 0.5 + horizon // Close tiles are larger.
		row := 46 / scale
		for x := range cl.w {
			col := (float32(x) + 0.5 - float32(cl.w)/2) / (scale * tileW)
			ix, iy := floor(col+0.5), floor(row)
			color := shaders.ToRGB(tileColors[int(shaders.Hash(ix+cl.beats*3, iy-cl.beats*5)*4.99)])
			light := 0.13 + 0.1*cl.energy
			if (ix+iy+cl.beats)%2 == 0 {
				light += (0.12 + 0.3*cl.energy) * (0.35 + 0.65*pulse)
			}
			if edge := col + 0.5 - float32(ix); edge*scale*tileW < 1 { // The line between two tiles.
				light *= 0.35
			}
			light *= 1 - 0.25*(row-float32(iy)) // Tiles shine a bit more in front.
			bg := dark.Mix(color, light).Color()
			c.DrawPixel(gp.NewPixelBg(' ', bg, bg), x, y, clubZ)
		}
	}
}

// drawSpecks draws the light that the mirror ball throws on the wall and the floor.
func (cl *club) drawSpecks(c *gp.Canvas) {
	const rows, cols = 7, 16
	turn := cl.wallTick() * 0.012
	for i := range rows {
		for j := range cols {
			angle := 2*math.Pi*(float32(j)+0.5*float32(i%2))/cols + turn
			front := cos(angle)
			if front <= 0.05 {
				continue
			}
			x := float32(cl.w)*(0.5+0.62*sin(angle)) - 0.5
			y := floor(cl.ballY + float32(cl.h)*(float32(i)+0.3)/rows*(0.72+0.28*front))
			left := floor(x)
			part := x - float32(left)
			for dx, f := range []float32{1 - part, 1, part} { // Two columns wide, and it moves smoothly.
				if px := left + dx; px >= 0 && px < cl.w && y < cl.h {
					zpx := c.ZPixel(px, y)
					light := shaders.RGB{R: 0.85, G: 0.9, B: 1}.Scale(f * min(front*2, 1) * (0.1 + 0.14*cl.energy))
					c.DrawPixel(shaders.Shade(zpx.Px, shaders.ToRGB(zpx.Px.Fg).Add(light), shaders.BgOf(zpx.Px).Add(light)), px, y, clubZ)
				}
			}
		}
	}
}

// drawTruss draws the lamps below the ceiling.
func (cl *club) drawTruss(c *gp.Canvas) {
	metal := hex(0x2c2c44)
	for x := range cl.w {
		c.DrawPixel(gp.NewPixelBg('▀', metal, shaders.BgOf(c.ZPixel(x, 0).Px).Color()), x, 0, clubZ)
	}
	for i, spot := range cl.spots {
		x := floor(cl.lampX(i))
		for dx := -1; dx <= 1; dx++ {
			light := shaders.Mix(metal, shaders.Mix(dancerColors[i], white, 0.5), 0.15+0.85*spot)
			c.DrawPixel(gp.NewPixelBg('▀', hex(0x50506c), light), x+dx, 0, clubZ)
		}
	}
}

// drawBall draws the mirror ball, with two colored dots for each character.
func (cl *club) drawBall(c *gp.Canvas) {
	r := cl.ballR
	mid := float32(cl.w) / 2
	turn := cl.wallTick() * 0.03
	for y := range floor(cl.ballY - r) {
		c.DrawPixel(gp.NewPixel('|', hex(0x707090)), cl.w/2, y, clubZ)
	}
	dot := func(x, y int, behind shaders.RGB) shaders.RGB { // y is in half rows.
		dx, dy := (float32(x)+0.5-mid)/2, (float32(y)+0.5)/2-cl.ballY
		d := (dx*dx + dy*dy) / (r * r)
		if d > 1 {
			return behind
		}
		lat := float32(math.Asin(float64(dy / r)))
		lon := float32(math.Asin(float64(min(max(dx/(r*cos(lat)), -1), 1)))) + turn
		facets := 2 + r*1.6
		ix, iy := floor(lon*facets), floor(lat*facets)
		glint := shaders.Hash(ix, iy)
		shade := shaders.RGB{R: 0.5, G: 0.54, B: 0.68}.Scale(0.45 + 0.75*glint)
		if shaders.Hash(ix, iy+int(cl.wallTick())/6) > 0.88 {
			shade = shaders.RGB{R: 1, G: 1, B: 1}
		} else if glint > 0.6 { // It mirrors the spotlights.
			i := (ix%numDancers + numDancers) % numDancers
			shade = shade.Mix(shaders.ToRGB(dancerColors[i]), 0.6*cl.spots[i])
		}
		return shade.Scale(1.15 - 0.6*d + 0.2*(-dy/r))
	}
	for y := floor(cl.ballY - r); y <= floor(cl.ballY+r); y++ {
		for x := floor(mid - 2*r); x <= floor(mid+2*r); x++ {
			if y < 0 {
				continue
			}
			behind := shaders.BgOf(c.ZPixel(x, y).Px)
			top, bottom := dot(x, 2*y, behind), dot(x, 2*y+1, behind)
			if top != behind || bottom != behind {
				c.DrawPixel(gp.NewPixelBg('▀', top.Color(), bottom.Color()), x, y, clubZ)
			}
		}
	}
}

// drawReflections mirrors the dancers in the floor. They have to be on the canvas already.
func (cl *club) drawReflections(c *gp.Canvas) {
	for i := range numDancers {
		for dy := range reflection {
			for x := cl.dancerX(i) - dancerW/2; x <= cl.dancerX(i)+dancerW/2; x++ {
				px, y := c.ZPixel(x, cl.feetY-dy).Px, cl.feetY+1+dy
				if px.Tag != dancerTag || y >= cl.h {
					continue
				}
				bg := shaders.BgOf(c.ZPixel(x, y).Px)
				fg := bg.Mix(shaders.ToRGB(px.Fg), 0.5-0.13*float32(dy))
				c.DrawPixel(gp.NewPixelBg(mirrored(px.Char), fg.Color(), bg.Color()), x, y, clubZ)
			}
		}
	}
}

// mirrored returns a character upside down.
func mirrored(ch rune) rune {
	switch ch {
	case '/':
		return '\\'
	case '\\':
		return '/'
	case '^':
		return 'v'
	case 'v':
		return '^'
	case '.':
		return '\''
	default:
		return ch
	}
}

// addLights adds the light around the dancers.
func (cl *club) addLights(m *shaders.LightMap) {
	for i, spot := range cl.spots {
		if spot > 0 {
			light := shaders.ToRGB(dancerColors[i]).Scale(spot * (0.45 + 0.35*cl.pulse()))
			m.Add(float32(cl.dancerX(i))+0.5, float32(cl.feetY)+0.5, 10, light)
		}
	}
}
