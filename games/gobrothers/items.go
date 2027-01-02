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

// itemKind is a thing that comes out of a block.
type itemKind uint8

const (
	itemGone itemKind = iota
	itemLoaf
	itemTinder
	itemComet
	itemHeart
)

// item is a thing to collect that is not part of the map.
type item struct {
	body
	kind   itemKind
	dir    int
	emerge int // Ticks until it is out of its block.
}

// spawnItem lets a thing come out of the block at a cell.
func (w *world) spawnItem(kind itemKind, col, row int) {
	it := item{kind: kind, dir: 1, emerge: itemEmerge}
	it.w, it.h = itemWidth, itemHeight
	it.x, it.y = col*tileSize+(tileSize-itemWidth)/2, row*tileSize+itemHeight
	a := w.here()
	a.items = append(a.items, it)
	w.emit(evItemAppear, it.midX(), row*tileSize, int(kind), 0)
}

// updateItems moves the things to collect.
func (w *world) updateItems() {
	a := w.here()
	for i := range a.items {
		it := &a.items[i]
		if it.emerge > 0 {
			it.emerge--
			it.y -= itemHeight / itemEmerge
			if it.emerge == 0 {
				switch it.kind {
				case itemLoaf, itemHeart:
					it.vx = loafSpeed
				case itemComet:
					it.vx, it.vy = cometSpeed, -cometHopSpeed
				}
			}
			continue
		}
		if it.kind == itemTinder {
			if !a.supported(&it.body) {
				it.fall(itemGravity, enemyMaxFall)
				a.moveY(&it.body)
			}
			continue
		}
		speed := abs(it.vx)
		if _, hit := a.moveX(&it.body); hit {
			it.dir = -it.dir
		}
		it.vx = it.dir * speed
		landed, _ := a.moveY(&it.body)
		if landed && it.kind == itemComet {
			it.vy = -cometHopSpeed
		}
		it.fall(itemGravity, enemyMaxFall)
		if w.scroll-it.x > dropDistance || it.y-it.h > rows*tileSize {
			it.kind = itemGone
		}
	}
}

// take is the player picking up a thing.
func (w *world) take(it *item) {
	p := &w.p
	x, y := it.midX(), it.y
	switch it.kind {
	case itemLoaf:
		w.emit(evLoaf, x, y, 0, 0)
		if w.ps.form == formSmall {
			w.grow(formBig)
		}
		w.addPoints(itemPoints, x, y)
	case itemTinder:
		w.emit(evTinder, x, y, 0, 0)
		switch w.ps.form {
		case formSmall:
			w.grow(formBig)
		case formBig:
			w.ps.form = formTinder
		}
		w.addPoints(itemPoints, x, y)
	case itemComet:
		w.emit(evComet, x, y, 0, 0)
		p.comet = cometTicks
		w.addPoints(itemPoints, x, y)
	case itemHeart:
		w.emit(evHeart, x, y, 0, 0)
		w.addLife(x, y)
	}
	it.kind = itemGone
}

// pickUps is everything that the player touches that does not hurt: things,
// chimes, the halfway point, the rope and the lever.
func (w *world) pickUps() {
	p, a := &w.p, w.here()
	for i := range a.items {
		it := &a.items[i]
		if it.kind != itemGone && it.emerge < itemEmerge/2 && p.overlaps(&it.body) {
			w.take(it)
		}
	}
	for row := (p.y - p.h) >> 16; row <= (p.y-1)>>16; row++ {
		for col := p.x >> 16; col <= (p.x+p.w-1)>>16; col++ {
			switch a.tileAt(col, row) {
			case tileChime:
				a.setTile(col, row, tileAir)
				w.addChime(col*tileSize+tileSize/2, row*tileSize)
			case tileBronze:
				if p.y > row*tileSize+bronzeSurfaceLow {
					w.die(deathBronze)
					return
				}
			case tileRope:
				// The rope is thin: the middle of the cell.
				if mid := col*tileSize + tileSize/2; p.x < mid+unit && mid-unit < p.x+p.w && !w.timeRunsOut() {
					w.grabRope(col, row)
					return
				}
			case tileLever:
				if !w.timeRunsOut() {
					w.pullLever(col, row)
					return
				}
			}
		}
	}
	if def := a.def; def.hasHalf && !w.ps.halfway && p.midX() >= def.halfway.col*tileSize {
		w.ps.halfway = true
		w.emit(evHalfway, p.midX(), p.y, 0, 0)
	}
}
