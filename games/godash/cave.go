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

import "hash/adler32"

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

// cells is the map of a cave, row by row. The left and right side of the map are connected: next to the end
// of a row is the start of the next one, as in the memory of the original game. So the index of the cell to
// the right is always 1 more.
type cells [mapSize]element

// build returns the map at the start of a level, from 0, and the random numbers that come after those that
// were used to fill it.
func (c *cave) build(level int) (*cells, c64Rand) {
	m := &cells{}
	rng := c64Rand{b: c.seed[level] & 255, a: c.seed[level] >> 8 & 255}
	for i := mapW; i < mapSize-mapW; i++ {
		n := rng.next()
		m[i] = c.initialFill
		for _, f := range c.randomFill {
			if n < f.below {
				m[i] = f.el
			}
		}
	}
	for x := range mapW {
		m[x], m[mapSize-1-x] = elSteel, elSteel
	}
	for y := range mapH {
		m[y*mapW], m[y*mapW+mapW-1] = elSteel, elSteel
	}
	for _, o := range c.objects {
		o.draw(m)
	}
	return m, rng
}

// put writes an element. If x is outside of the map, it goes on in the row above or below. What is above or
// below the map isn't drawn.
func (m *cells) put(x, y int, e element) {
	if i := y*mapW + x; i >= 0 && i < mapSize {
		m[i] = e
	}
}

func (o *object) draw(m *cells) {
	a := o.args
	switch o.kind {
	case objPoint:
		m.put(a[0], a[1], o.el)
	case objLine:
		drawLine(m, a[0], a[1], a[2], a[3], o.el)
	case objRectangle, objFillRect:
		x1, y1, x2, y2 := min(a[0], a[2]), min(a[1], a[3]), max(a[0], a[2]), max(a[1], a[3])
		for y := y1; y <= y2; y++ {
			for x := x1; x <= x2; x++ {
				switch {
				case x == x1 || x == x2 || y == y1 || y == y2:
					m.put(x, y, o.el)
				case o.kind == objFillRect:
					m.put(x, y, o.fill)
				}
			}
		}
	case objRaster:
		for i := range a[3] {
			for j := range a[2] {
				m.put(a[0]+j*max(a[4], 1), a[1]+i*max(a[5], 1), o.el)
			}
		}
	case objAdd:
		for i := range m { // Also finds the elements that it has added itself.
			if m[i] == o.el {
				m.put(i%mapW+a[0], i/mapW+a[1], o.fill)
			}
		}
	}
}

// drawLine uses the algorithm of Bresenham. Lines that aren't straight are drawn from the end with the lower
// coordinate, and half a step is rounded up.
func drawLine(m *cells, x1, y1, x2, y2 int, e element) {
	isSteep := abs(y2-y1) > abs(x2-x1)
	if isSteep {
		x1, y1, x2, y2 = y1, x1, y2, x2
	}
	if x1 > x2 {
		x1, y1, x2, y2 = x2, y2, x1, y1
	}
	dx, dy := x2-x1, abs(y2-y1)
	step := -1
	if y1 < y2 {
		step = 1
	}
	y, rest := y1, 0
	for x := x1; x <= x2; x++ {
		if isSteep {
			m.put(y, x, e)
		} else {
			m.put(x, y, e)
		}
		if rest += dy; 2*rest >= dx {
			y += step
			rest -= dx
		}
	}
}

// checksum returns the number that replays have for the map.
func (m *cells) checksum() int32 {
	var chars [mapSize]byte
	for i, e := range m {
		chars[i] = infos[e].char
	}
	return int32(adler32.Checksum(chars[:]))
}

func abs(n int) int { return max(n, -n) }
