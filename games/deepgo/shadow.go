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

// This file has the shadows. The light of the lantern doesn't go through earth, and creatures throw
// shadows.

const creatureShade = 0.3 // Part of the light that passes a creature.

// shadeBox is the body of a creature that is in the way of the light, in characters.
type shadeBox struct{ x0, y0, x1, y1 float32 }

// shadows knows what is in the way of the light.
type shadows struct {
	solid [roundH][roundW]bool
	boxes []shadeBox
}

// reset reads the cells of a world. It deletes the boxes.
func (s *shadows) reset(w *world) {
	for y := range roundH {
		for x := range roundW {
			c := w.cells[y][x]
			s.solid[y][x] = !c.isOpen()
		}
	}
	s.boxes = s.boxes[:0]
}

// addBody adds the body of a creature that is drawn at (x, y). It is a bit smaller than its cell.
func (s *shadows) addBody(x, y int) {
	s.boxes = append(s.boxes, shadeBox{float32(x) + 0.5, float32(y), float32(x+cellW) - 0.5, float32(y + cellH)})
}

// seen returns how much of the light from (lx, ly) gets to the character (x, y), from 0 to 1.
func (s *shadows) seen(lx, ly float32, x, y int) float32 {
	px, py := float32(x)+0.5, float32(y)+0.5
	if !s.reaches(px/cellW, py/cellH, lx/cellW, ly/cellH) {
		return 0
	}
	dx, dy := lx-px, ly-py
	for _, b := range s.boxes {
		if px >= b.x0 && px < b.x1 && py >= b.y0 && py < b.y1 {
			continue // The creature itself is lit.
		}
		if segmentHits(px, py, dx, dy, b) {
			return creatureShade
		}
	}
	return 1
}

// reaches reports whether the light at (x1, y1) gets to the point (x0, y0), both in cells. A wall is lit on
// the side that faces the light, also where the light only grazes it: then the way is free from the open cell
// in front of it.
func (s *shadows) reaches(x0, y0, x1, y1 float32) bool {
	x, y := int(x0), int(y0)
	if !s.solid[y][x] || x == int(x1) && y == int(y1) {
		return s.isClear(x0, y0, x1, y1)
	}
	front := func(dx, dy int) bool {
		nx, ny := x+dx, y+dy
		return nx >= 0 && ny >= 0 && nx < roundW && ny < roundH && !s.solid[ny][nx] &&
			s.isClear(x0+float32(dx), y0+float32(dy), x1, y1)
	}
	sx, sy := sign(int(x1)-x), sign(int(y1)-y)
	return sx != 0 && front(sx, 0) || sy != 0 && front(0, sy)
}

// isClear walks from cell to cell along a line, both ends in cells. The cells at both ends don't count.
func (s *shadows) isClear(x0, y0, x1, y1 float32) bool {
	x, y, endX, endY := int(x0), int(y0), int(x1), int(y1)
	dx, dy := x1-x0, y1-y0
	stepX, stepY := 1, 1
	// How much of the line is left to the next border in x and y, and from one border to the next.
	nextX, nextY, deltaX, deltaY := float32(1e9), float32(1e9), float32(1e9), float32(1e9)
	if dx != 0 {
		deltaX = 1 / max(dx, -dx)
		if dx > 0 {
			nextX = (float32(x+1) - x0) * deltaX
		} else {
			stepX, nextX = -1, (x0-float32(x))*deltaX
		}
	}
	if dy != 0 {
		deltaY = 1 / max(dy, -dy)
		if dy > 0 {
			nextY = (float32(y+1) - y0) * deltaY
		} else {
			stepY, nextY = -1, (y0-float32(y))*deltaY
		}
	}
	for range roundW + roundH {
		if nextX < nextY {
			x, nextX = x+stepX, nextX+deltaX
		} else {
			y, nextY = y+stepY, nextY+deltaY
		}
		if x == endX && y == endY || min(nextX-deltaX, nextY-deltaY) > 1 {
			return true
		}
		if x < 0 || y < 0 || x >= roundW || y >= roundH || s.solid[y][x] {
			return false
		}
	}
	return true
}

// segmentHits reports whether the line from (px, py) with the length (dx, dy) goes through the box.
func segmentHits(px, py, dx, dy float32, b shadeBox) bool {
	t0, t1 := float32(0), float32(1)
	clip := func(p, d, lo, hi float32) bool {
		if d == 0 {
			return p >= lo && p < hi
		}
		a, c := (lo-p)/d, (hi-p)/d
		if a > c {
			a, c = c, a
		}
		t0, t1 = max(t0, a), min(t1, c)
		return t0 < t1
	}
	return clip(px, dx, b.x0, b.x1) && clip(py, dy, b.y0, b.y1)
}
