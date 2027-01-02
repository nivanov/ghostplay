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
	"slices"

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

// What changes the finished picture: the ring of the bell that bends it, the
// circle that opens and closes, shaking, and the loss of color.

// circleWave is the ring of the bell: a wave of light from a point of the area.
type circleWave struct {
	x, y     int     // Dots of the area.
	age      int     // Frames.
	strength float32 // From the grip on the rope, up to 1.
	on       bool
}

const (
	waveSpeed = 4  // Dots per frame.
	waveFront = 4  // Half of the width of the part that bends.
	waveLife  = 75 // Frames.
)

// ring bends the dots at the front by 1 character and makes what is behind it
// brighter.
func (c *circleWave) draw(p *painter, v view, copyBuf *[]gp.Color) {
	if !c.on {
		return
	}
	cx, cy := v.x0+c.x-v.left, v.top*2+c.y
	r := c.age * waveSpeed
	// The light behind the front fades out at the end.
	bright := c.strength * 0.3 * min(float32(waveLife-c.age)/25, 1)
	*copyBuf = append((*copyBuf)[:0], p.dots...)
	letters := slices.Clone(p.letters)
	var from, to gp.Color
	for y := hudRows * 2; y < p.h*2; y++ {
		dy := y - cy
		for x := v.x0; x < v.x0+v.cols; x++ {
			dx := x - cx
			d2 := dx*dx + dy*dy
			if d2 > (r+waveFront)*(r+waveFront) {
				continue
			}
			d := int(math.Sqrt(float64(d2)))
			src := x
			if d >= r-waveFront && dx != 0 {
				src = min(max(x-sign(dx), v.x0), v.x0+v.cols-1)
				p.dots[y*p.w+x] = (*copyBuf)[y*p.w+src]
				p.letters[y/2*p.w+x] = letters[y/2*p.w+src]
			}
			if eightBit || bright <= 0 {
				continue
			}
			if col := p.dots[y*p.w+x]; col != from || to == (gp.Color{}) {
				from, to = col, brighter(col, bright)
			}
			p.dots[y*p.w+x] = to
			if d >= r-1 && d <= r+1 {
				p.dots[y*p.w+x] = gp.MixColors(to, colorCore, c.strength*0.8)
			}
		}
	}
}

// brighter makes a color stronger and lighter.
func brighter(c gp.Color, by float32) gp.Color {
	g := luma(c)
	f := func(v uint8) uint8 {
		s := float32(v) + (float32(v)-g)*by*1.5
		return lightChannel(s + (255-s)*by*0.5)
	}
	return gp.NewColor(f(c.R), f(c.G), f(c.B))
}

func luma(c gp.Color) float32 {
	return 0.3*float32(c.R) + 0.59*float32(c.G) + 0.11*float32(c.B)
}

// drained takes a part of the color out, from 0 to 1.
func drained(c gp.Color, part float32) gp.Color {
	g := luma(c) * 0.9
	f := func(v uint8) uint8 { return lightChannel(float32(v) + (g-float32(v))*part) }
	return gp.NewColor(f(c.R), f(c.G), f(c.B))
}

// drain takes color out of the dots and letters of a rectangle of dots.
func (p *painter) drain(x, y, w, h int, part float32) {
	x1, y1 := min(x+w, p.w), min(y+h, p.h*2)
	x, y = max(x, 0), max(y, hudRows*2)
	for row := y; row < y1; row++ {
		for i := x; i < x1; i++ {
			c := &p.dots[row*p.w+i]
			*c = drained(*c, part)
			if l := &p.letters[row/2*p.w+i]; l.ch != 0 && row%2 == 0 {
				l.fg = drained(l.fg, part)
			}
		}
	}
}

// silenceRings takes the color out of what the rings of silence pass.
func silenceRings(p *painter, v view, w *world) {
	if eightBit {
		return
	}
	for i := range w.here().shots {
		s := &w.here().shots[i]
		if s.kind != shotRing {
			continue
		}
		x, y := v.x(s.x), v.y(s.y-s.h)
		width, h := dotOf(s.w), dotOf(s.h)
		// The box and what it has just left behind, which comes back.
		tail := 18
		if s.vx > 0 {
			p.drain(x-2, y-3, width+4, h+6, 0.9)
			p.drain(x-2-tail, y-2, tail, h+4, 0.5)
		} else {
			p.drain(x-2, y-3, width+4, h+6, 0.9)
			p.drain(x+width+2, y-2, tail, h+4, 0.5)
		}
	}
}

const (
	colorNear = 6 * tileDots  // Full color around the player in world 8.
	colorFar  = 10 * tileDots // No color from here on.
	graySteps = 6
)

// grayWorld is the last world: no colors, except around the player. spread is
// how far the color has come back after the Hush has fallen.
func grayWorld(p *painter, v view, w *world, spread int) {
	px, py := v.x(w.p.midX()), v.y(w.p.y-w.p.h/2)
	var from, to gp.Color
	last := -1
	gray := func(c gp.Color, dx, dy int) gp.Color {
		d2 := dx*dx + dy*dy
		near, far := colorNear+spread, colorFar+spread
		step := graySteps
		switch {
		case d2 <= near*near:
			return c
		case d2 < far*far:
			step = (int(math.Sqrt(float64(d2)))-near)*graySteps/(far-near) + 1
		}
		if c != from || step != last {
			from, last, to = c, step, drained(c, float32(min(step, graySteps))/graySteps)
		}
		return to
	}
	for y := hudRows * 2; y < p.h*2; y++ {
		for x := v.x0; x < v.x0+v.cols; x++ {
			i := y*p.w + x
			p.dots[i] = gray(p.dots[i], x-px, y-py)
			if l := &p.letters[y/2*p.w+x]; l.ch != 0 && y%2 == 0 {
				l.fg = gray(l.fg, x-px, y-py)
			}
		}
	}
}

// iris is a circle that opens or closes around a point of the screen in dots.
type iris struct {
	age, frames int
	closing     bool
}

// open starts a circle that opens.
func (r *iris) open(frames int) { *r = iris{frames: frames} }

// close starts a circle that closes, and stays closed until the next open.
func (r *iris) close(frames int) { *r = iris{frames: frames, closing: true} }

func (r *iris) update() {
	if r.age < r.frames {
		r.age++
	}
}

func (r *iris) active() bool { return r.closing || r.age < r.frames }

func (r *iris) draw(p *painter, v view, cx, cy int) {
	if !r.active() || r.frames == 0 {
		return
	}
	part := float64(r.age) / float64(r.frames)
	if r.closing {
		part = 1 - part
	}
	radius := int(part * math.Hypot(float64(max(cx-v.x0, v.x0+v.cols-cx)), float64(max(cy, p.h*2-cy))))
	for y := hudRows * 2; y < p.h*2; y++ {
		for x := v.x0; x < v.x0+v.cols; x++ {
			if dx, dy := x-cx, y-cy; dx*dx+dy*dy >= radius*radius {
				p.dots[y*p.w+x] = colorDark
				p.letters[y/2*p.w+x].ch = 0
			}
		}
	}
}

// shakePicture moves the level by 1 character to the side.
func shakePicture(p *painter, v view, dx int) {
	for y := hudRows * 2; y < p.h*2; y++ {
		row := p.dots[y*p.w+v.x0 : y*p.w+v.x0+v.cols]
		shiftRow(row, dx)
	}
	for y := hudRows; y < p.h; y++ {
		shiftRow(p.letters[y*p.w+v.x0:y*p.w+v.x0+v.cols], dx)
	}
}

// shiftRow moves a row by 1 to the side. The cell at the edge stays.
func shiftRow[T any](row []T, dx int) {
	if dx > 0 {
		copy(row[1:], row)
	} else {
		copy(row, row[1:])
	}
}
