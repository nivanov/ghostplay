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

// This file has what the full screens share: earth in half rows, tunnels that are dug into it, and texts.

var (
	nightColor = shaders.ToRGB(hex(0x070914))
	holeColor  = shaders.ToRGB(hex(0x0c0a08))
	soilDark   = shaders.ToRGB(hex(0x2a1b12))
	soilLight  = shaders.ToRGB(hex(0x533823))
	flameColor = shaders.ToRGB(hex(0xffd98a))
	emberColor = shaders.ToRGB(hex(0xc8641c))
)

// slowFrame returns the frame for slow lights, which change 10 times per second at most.
func slowFrame(age int) float32 { return float32(age - age%(gp.FPS/10)) }

// soil returns the color of earth at a place in half rows. It is always the same there.
func soil(x, sy int, dark, light shaders.RGB) shaders.RGB {
	f := 0.55*noise(float32(x)/7, float32(sy)/4) + 0.3*noise(float32(x)/2.3, float32(sy)/1.7) + 0.15*hash(x, sy)
	return dark.Mix(light, f)
}

// halves draws a character whose upper and lower half have their own colors.
func halves(c *gp.Canvas, x, y int, top, bottom shaders.RGB) {
	t, b := top.Color(), bottom.Color()
	if t == b {
		c.DrawPixel(gp.NewPixelBg(' ', t, t), x, y, 0)
		return
	}
	c.DrawPixel(gp.NewPixelBg('▀', t, b), x, y, 0)
}

// put draws a character on the background that is there.
func put(c *gp.Canvas, x, y int, ch rune, fg gp.Color) {
	if c.Rect().Contains(x, y) {
		c.DrawPixel(gp.NewPixel(ch, fg), x, y, moverZ)
	}
}

// write draws a text from a place on. Spaces have the background alone, so that the line reads as one.
func write(c *gp.Canvas, x, y int, text string, fg gp.Color) {
	i := 0
	for _, ch := range text {
		put(c, x+i, y, ch, fg)
		i++
	}
}

// span is a part of a line of text that has one color.
type span struct {
	text  string
	color gp.Color
}

// centered draws the spans as one line in the middle of the columns from x to x+w.
func centered(c *gp.Canvas, x, w, y int, spans ...span) {
	n := 0
	for _, s := range spans {
		n += len([]rune(s.text))
	}
	x += max((w-n)/2, 0)
	for _, s := range spans {
		write(c, x, y, s.text, s.color)
		x += len([]rune(s.text))
	}
}

// keyHelp returns the spans of keys and what they do.
func keyHelp(pairs ...[2]string) []span {
	var spans []span
	for i, p := range pairs {
		if i > 0 {
			spans = append(spans, span{"   ", textColor})
		}
		spans = append(spans, span{"[" + p[0] + "] ", lanternColor}, span{p[1], textColor})
	}
	return spans
}

// point is a place in half rows, which are about as high as a column is wide.
type point struct{ x, y float32 }

// burrow is a set of tunnels that are dug along paths. For each half row it keeps how far from the tunnel it
// is, and after how many half rows of digging it is open.
type burrow struct {
	w, h  int // In columns and half rows.
	dist  []float32
	at    []float32
	len   float32 // The length of all paths.
	paths [][]point
}

const farAway = 1e9

func newBurrow(w, h int) *burrow {
	b := &burrow{w: w, h: h, dist: make([]float32, w*h), at: make([]float32, w*h)}
	for i := range b.dist {
		b.dist[i], b.at[i] = farAway, farAway
	}
	return b
}

// dig adds a path with tunnels of the given radius. start is the length of digging that is over when the path
// begins. It returns the length that is over at its end.
func (b *burrow) dig(start, radius float32, path ...point) float32 {
	b.paths = append(b.paths, path)
	reach := radius + 4 // For the glow around it.
	for i := 1; i < len(path); i++ {
		p, q := path[i-1], path[i]
		dx, dy := q.x-p.x, q.y-p.y
		n := sqrt(dx*dx + dy*dy)
		if n == 0 {
			continue
		}
		for y := max(floor(min(p.y, q.y)-reach), 0); y <= min(floor(max(p.y, q.y)+reach), b.h-1); y++ {
			for x := max(floor(min(p.x, q.x)-reach), 0); x <= min(floor(max(p.x, q.x)+reach), b.w-1); x++ {
				cx, cy := float32(x)+0.5, float32(y)+0.5
				t := min(max(((cx-p.x)*dx+(cy-p.y)*dy)/(n*n), 0), 1)
				ex, ey := cx-p.x-t*dx, cy-p.y-t*dy
				d := sqrt(ex*ex+ey*ey) - radius
				k := y*b.w + x
				b.dist[k] = min(b.dist[k], d)
				if d <= 0 {
					b.at[k] = min(b.at[k], start+t*n)
				}
			}
		}
		start += n
	}
	b.len = max(b.len, start)
	return start
}

// cell returns the distance to the tunnel and the length of digging that opens a half row. Outside of the
// burrow, both are far away.
func (b *burrow) cell(x, y int) (dist, at float32) {
	if x < 0 || y < 0 || x >= b.w || y >= b.h {
		return farAway, farAway
	}
	return b.dist[y*b.w+x], b.at[y*b.w+x]
}

// shade returns the color of a half row of earth with the tunnels in it. dug and lit are the lengths of the
// paths that are dug and filled with light. flicker is near 1.
func (b *burrow) shade(x, y int, earth shaders.RGB, dug, lit, flicker float32) shaders.RGB {
	dist, at := b.cell(x, y)
	if at <= dug {
		if at > lit || lit <= 0 {
			return holeColor
		}
		// Bright in the middle of the tunnel, amber at its walls.
		f := min(max(-dist/1.3, 0), 1)
		c := emberColor.Mix(flameColor, f).Scale(flicker)
		if lit-at < 6 { // The front of the light.
			c = c.Mix(shaders.RGB{R: 1, G: 1, B: 0.9}, 1-(lit-at)/6)
		}
		return c
	}
	if dist > 4 {
		return earth
	}
	if _, near := b.cell(x, y-1); near <= dug {
		earth = earth.Scale(0.55) // The floor of a tunnel has a dark edge.
	} else if _, near := b.cell(x, y+1); near <= dug {
		earth = earth.Scale(0.7)
	}
	// Light in the tunnel shines into the earth around it.
	best := float32(farAway)
	for _, v := range [...][2]int{{-2, 0}, {2, 0}, {0, -2}, {0, 2}, {0, 0}, {-1, -1}, {1, 1}, {1, -1}, {-1, 1}} {
		if _, near := b.cell(x+v[0], y+v[1]); near < best {
			best = near
		}
	}
	if best <= min(dug, lit) {
		earth = earth.Add(emberColor.Scale(0.45 * flicker * max(0, 1-max(dist, 0)/3)))
	}
	return earth
}

// head returns where the digging is after the given length, and the direction there.
func (b *burrow) head(dug float32) (p point, dx, dy float32) {
	start := float32(0)
	for _, path := range b.paths {
		for i := 1; i < len(path); i++ {
			from, to := path[i-1], path[i]
			vx, vy := to.x-from.x, to.y-from.y
			n := sqrt(vx*vx + vy*vy)
			if n == 0 {
				continue
			}
			p, dx, dy = to, vx/n, vy/n
			if dug < start+n {
				t := max(dug-start, 0) / n
				return point{from.x + vx*t, from.y + vy*t}, dx, dy
			}
			start += n
		}
	}
	return p, dx, dy
}
