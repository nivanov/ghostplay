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

import gp "github.com/nivanov/ghostplay"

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

// Draws the area of the player: sky, tiles, lifts, items, enemies, shots and the
// player, the dim part left of the logical view and the curtains.

// mix returns the color at step i of n between a and b.
func mix(a, b gp.Color, i, n int) gp.Color { return gp.MixColors(a, b, float32(i)/float32(n)) }

const dimLeft = 0.4 // The part left of the logical view has 60% brightness.

// drawWorld draws a world. The picture has the size of the terminal, and the
// rows of the status line are left to the caller.
func drawWorld(p *painter, w *world) view {
	a := w.here()
	def := a.def
	v := newView(p.w, p.h, w.scroll, def.width)
	th := themeFor(w.lv.world, def.kind)
	drawSky(p, v, th)

	// Eels are behind the flues, and the player is behind them while in one.
	drawEnemies(p, v, w, true)
	if w.status == statusFlue {
		drawPlayer(p, v, w)
	}
	drawTiles(p, v, w, th)
	for i := range a.lifts {
		if l := &a.lifts[i]; !l.gone {
			drawLift(p, v.x(l.x), v.y(l.y), dotOf(l.w), th)
		}
	}
	for i := range a.items {
		it := &a.items[i]
		x := v.x(it.x) + floorDiv(dotOf(it.w)-tileCols, 2)
		if it.emerge > 0 {
			// Only what is above the block shows.
			done := itemEmerge - it.emerge
			h := tileDots * done / itemEmerge
			// The upper edge of the block that it comes out of.
			top := v.y(it.y + done*(itemHeight/itemEmerge) - itemHeight)
			drawRising(p, it.kind, x, top, h, w.ticks)
			continue
		}
		drawItem(p, it.kind, x, v.y(it.y), w.ticks)
	}
	drawEnemies(p, v, w, false)
	for i := range a.shots {
		s := &a.shots[i]
		drawShot(p, s.kind, v.x(s.x), v.y(s.y-s.h), dotOf(s.w), dotOf(s.h), w.ticks)
	}
	if w.status != statusFlue {
		drawPlayer(p, v, w)
	}

	if lx := v.logicalX(); lx > v.x0 {
		p.darken(v.x0, hudRows, lx-v.x0, p.h-hudRows, dimLeft)
	}
	drawCurtains(p, v)
	return v
}

// drawRising draws an item that comes out of its block: its upper h dots.
func drawRising(p *painter, kind itemKind, x, blockTop, h, ticks int) {
	var tmp painter
	tmp.reset(tileCols, tileDots/2, gp.Color{})
	drawItem(&tmp, kind, 0, tileDots, ticks)
	for dy := range min(h, tileDots) {
		for dx := range tileCols {
			if c := tmp.at(dx, dy); c != (gp.Color{}) {
				p.dot(x+dx, blockTop-h+dy, c)
			}
		}
	}
}

// drawTiles draws the visible columns of the tiles, with bumped blocks moved up,
// and the earth below the level.
func drawTiles(p *painter, v view, w *world, th theme) {
	a := w.here()
	def := a.def
	first := max(v.left/tileCols, 0)
	last := min((v.left+v.cols-1)/tileCols, def.width-1)
	at := func(col, row int) tile {
		if row < 0 {
			return tileAir
		}
		return a.tiles[row*def.width+col]
	}
	for col := first; col <= last; col++ {
		x := v.x0 + col*tileCols - v.left
		belfry := false
		for row := range rows {
			t := at(col, row)
			if t == tileAir {
				continue
			}
			y := v.top*2 + row*tileDots
			for _, b := range a.bumps {
				if b.col == col && b.row == row {
					y -= dotOf(b.offset())
				}
			}
			if t == tileRope && !belfry {
				belfry = true
				drawBelfry(p, x, y, th)
			}
			drawTile(p, t, at(col, row-1), x, y, th, w.ticks)
		}
		// Below the level the ground goes on, and pits stay open.
		if t := at(col, rows-1); t.solid() || t == tileBronze {
			y := (v.top + levelH) * 2
			c := th.ground
			if t == tileBronze {
				c = colorBronze
			}
			p.fill(x, y, tileCols, p.h*2-y, c.Darker(0.2))
		}
	}
}

// drawEnemies draws the eels or all other enemies.
func drawEnemies(p *painter, v view, w *world, eels bool) {
	a := w.here()
	for i := range a.enemies {
		e := &a.enemies[i]
		if (e.kind == enemyEel) != eels || e.state == stateGone {
			continue
		}
		x := v.x(e.x)
		if x > v.x0+v.cols+tileCols*2 || x < v.x0-tileCols*3 {
			continue
		}
		drawEnemy(p, e, x, v.y(e.y), dotOf(e.w), w.ticks+i*3)
	}
}

// drawPlayer draws the brother, with the pose from the state of the world.
func drawPlayer(p *painter, v view, w *world) {
	pl := &w.p
	if w.status == statusDead {
		return
	}
	if pl.safe > 0 && pl.safe/4%2 == 0 {
		return // Blinks after a hit.
	}
	pose := poseStand
	switch {
	case w.status == statusDying:
		pose = poseLost
	case pl.ducking:
		pose = poseDuck
	case !pl.onGround && w.status != statusRope:
		pose = poseJump
	case pl.skidding:
		pose = poseSkid
	case pl.vx != 0:
		pose = poseRun
	}
	colors := brotherColors(w.quest, w.ps.form)
	if pl.comet > 0 {
		colors['a'] = worldThemes[pl.comet/6%numWorlds].accent
		colors['f'] = worldThemes[(pl.comet/6+3)%numWorlds].accent
	}
	// Anchored at the left edge of the box, so that it keeps its place while the
	// view follows.
	x := v.x(pl.x) + floorDiv(dotOf(pl.w)-tileCols, 2)
	drawBrother(p, x, v.y(pl.y), pose, w.ps.form != formSmall, pl.dir < 0, pl.x/(tileSize/2), colors)
}

// drawCurtains fills the sides of a picture that is narrower than the terminal.
func drawCurtains(p *painter, v view) {
	for x := range p.w {
		if x >= v.x0 && x < v.x0+v.cols {
			continue
		}
		c := colorCurtain
		if x%4 >= 2 {
			c = colorFold
		}
		p.fill(x, 0, 1, p.h*2, c)
	}
}
