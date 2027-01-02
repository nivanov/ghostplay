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

// body is a box that moves. x is its left edge and y its lower edge (the feet),
// so it covers [x, x+w) and [y-h, y). All values are in subs.
type body struct {
	x, y, vx, vy, w, h int
}

// overlaps reports whether two boxes share a point.
func (b *body) overlaps(o *body) bool {
	return b.x < o.x+o.w && o.x < b.x+b.w && b.y-b.h < o.y && o.y-o.h < b.y
}

// midX returns the horizontal center.
func (b *body) midX() int { return b.x + b.w/2 }

// tileAt returns a tile of the area. Left and right of the area is ground, above
// and below it is air.
func (a *area) tileAt(col, row int) tile {
	if col < 0 || col >= a.def.width {
		return tileGround
	}
	if row < 0 || row >= rows {
		return tileAir
	}
	return a.tiles[row*a.def.width+col]
}

// solidIn reports whether a solid tile overlaps the box [x, x+w) x [y-h, y).
func (a *area) solidIn(x, y, w, h int) bool {
	for row := (y - h) >> 16; row <= (y-1)>>16; row++ {
		for col := x >> 16; col <= (x+w-1)>>16; col++ {
			if a.tileAt(col, row).solid() {
				return true
			}
		}
	}
	return false
}

// solidRow reports whether a solid tile of the row lies in [x, x+w).
func (a *area) solidRow(x, w, row int) bool {
	for col := x >> 16; col <= (x+w-1)>>16; col++ {
		if a.tileAt(col, row).solid() {
			return true
		}
	}
	return false
}

// supported reports whether the body stands on a tile.
func (a *area) supported(b *body) bool {
	return b.y&(tileSize-1) == 0 && a.solidRow(b.x, b.w, b.y>>16)
}

// moveX moves the body by vx and stops it at a wall. It returns the column of
// the wall that was hit.
func (a *area) moveX(b *body) (col int, hit bool) {
	if b.vx == 0 {
		return 0, false
	}
	nx := b.x + b.vx
	if b.vx > 0 {
		col = (nx + b.w - 1) >> 16
	} else {
		col = nx >> 16
	}
	for row := (b.y - b.h) >> 16; row <= (b.y-1)>>16; row++ {
		if !a.tileAt(col, row).solid() {
			continue
		}
		if b.vx > 0 {
			b.x = col<<16 - b.w
		} else {
			b.x = (col + 1) << 16
		}
		return col, true
	}
	b.x = nx
	return 0, false
}

// moveY moves the body by vy. It lands on a tile or hits its head and then
// stops there with vy 0.
func (a *area) moveY(b *body) (landed, bumped bool) {
	ny := b.y + b.vy
	switch {
	case b.vy >= 0:
		row := ny >> 16
		if b.y <= row<<16 && a.solidRow(b.x, b.w, row) {
			b.y, b.vy = row<<16, 0
			return true, false
		}
	default:
		row := (ny - b.h) >> 16
		if a.solidRow(b.x, b.w, row) {
			b.y, b.vy = (row+1)<<16+b.h, 0
			return false, true
		}
	}
	b.y = ny
	return false, false
}

// fall adds gravity, up to a highest speed.
func (b *body) fall(gravity, highest int) { b.vy = min(b.vy+gravity, highest) }

func abs(n int) int { return max(n, -n) }

func sign(n int) int {
	switch {
	case n > 0:
		return 1
	case n < 0:
		return -1
	}
	return 0
}
