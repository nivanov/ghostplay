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

import "slices"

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

// bump is a block that moves up and back.
type bump struct{ col, row, ticks int }

// offset is how far a bumped block is moved up, in subs.
func (b bump) offset() int {
	t := bumpTicks - b.ticks
	return min(t, b.ticks) * bumpHeight / (bumpTicks / 2)
}

// manyBrick is a brick with many chimes that was hit.
type manyBrick struct{ col, row, ticks int }

// hitBlock is a hit from below by the head, or from the side by a shell.
func (w *world) hitBlock(col, row int, big bool) {
	a := w.here()
	t := a.tileAt(col, row)
	x, y := col*tileSize, row*tileSize
	if !t.bumps() {
		w.emit(evThud, x, y, 0, 0)
		return
	}
	if t == tileBrick && big {
		a.setTile(col, row, tileAir)
		w.emit(evBrickBreak, x, y, w.p.dir, 0)
		w.addPoints(brickPoints, x+tileSize/2, y)
		w.bumpAbove(col, row)
		return
	}
	a.bumps = append(a.bumps, bump{col, row, bumpTicks})
	w.emit(evBump, x, y, 0, 0)
	w.bumpAbove(col, row)
	if !t.full() {
		return
	}
	w.emit(evDrum, x, y, 0, 0)
	after := tilePlain
	switch t {
	case tileDrumChime, tileHiddenChime:
		w.addChime(x+tileSize/2, y)
	case tileDrumPower, tileBrickPower:
		kind := itemLoaf
		if w.ps.form != formSmall {
			kind = itemTinder
		}
		w.spawnItem(kind, col, row)
	case tileBrickComet:
		w.spawnItem(itemComet, col, row)
	case tileBrickLife, tileHiddenLife:
		w.spawnItem(itemHeart, col, row)
	case tileBrickVine:
		w.growVine(col, row)
	case tileBrickMany:
		w.addChime(x+tileSize/2, y)
		i := slices.IndexFunc(a.many, func(m manyBrick) bool { return m.col == col && m.row == row })
		switch {
		case i < 0:
			a.many = append(a.many, manyBrick{col, row, manyChimeTicks})
			after = t
		case a.many[i].ticks > 0:
			after = t
		}
	}
	a.setTile(col, row, after)
}

// bumpAbove is what happens to things on a block that is hit.
func (w *world) bumpAbove(col, row int) {
	a := w.here()
	top := row * tileSize
	block := body{x: col * tileSize, y: top, w: tileSize}
	onIt := func(b *body) bool { return b.y == top && b.x < block.x+block.w && block.x < b.x+b.w }
	for i := range a.enemies {
		e := &a.enemies[i]
		if e.alive() && onIt(&e.body) && e.info().flips {
			w.flip(e, sign(e.midX()-w.p.midX()))
			w.addPoints(e.info().points, e.midX(), e.y)
		}
	}
	for i := range a.items {
		it := &a.items[i]
		if it.emerge == 0 && onIt(&it.body) {
			it.vy = -itemBumpJump
		}
	}
	if a.tileAt(col, row-1) == tileChime {
		a.setTile(col, row-1, tileAir)
		w.addChime(block.x+tileSize/2, top)
	}
}

// updateBlocks moves the bumped blocks and counts the time of the chime bricks.
func (w *world) updateBlocks() {
	a := w.here()
	for i := range a.bumps {
		a.bumps[i].ticks--
	}
	a.bumps = slices.DeleteFunc(a.bumps, func(b bump) bool { return b.ticks < 0 })
	for i := range a.many {
		a.many[i].ticks = max(a.many[i].ticks-1, 0)
	}
}
