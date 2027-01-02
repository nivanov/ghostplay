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

// Draws the area of the player: sky, tiles, lifts, items, enemies, shots and the
// player, the dim part left of the logical view and the curtains.

// mix returns the color at step i of n between a and b.
func mix(a, b gp.Color, i, n int) gp.Color { return gp.MixColors(a, b, float32(i)/float32(n)) }

const dimLeft = 0.4 // The part left of the logical view has 60% brightness.

// drawWorld draws a world. The picture has the size of the terminal, and the
// rows of the status line are left to the caller.
func drawWorld(p *painter, w *world) view { return drawScene(p, w, nil) }

// drawScene draws a world with the effects of a scene, which may be nil.
func drawScene(p *painter, w *world, fx *effects) view {
	a := w.here()
	def := a.def
	v := newView(p.w, p.h, w.scroll, def.width)
	th := themeFor(w.lv.world, def.kind)
	p.outline = outlineOf(th)
	drawBackdrop(p, v, w, th, fx.columns())
	if lightning(w.lv.world, w.ticks) && (def.kind == kindSurface || def.kind == kindTreetops) {
		flashSky(p, v, th)
	}
	drawWeather(p, v, w, fx.columns())

	// Eels are behind the flues, and the player is behind them while in one.
	drawEnemies(p, v, w, true)
	if w.status == statusFlue && !w.trip.hidden {
		drawPlayer(p, v, w)
	}
	drawTiles(p, v, w, th)
	drawDoors(p, v, w)
	drawEntrances(p, v, w)
	if fx != nil {
		fx.drawBends(p, v, w)
	}
	drawSmoke(p, v, w)
	for i := range a.lifts {
		if l := &a.lifts[i]; !l.gone {
			drawLift(p, v.x(l.x), v.y(l.y), dotOf(l.w), th)
		}
	}
	// Light falls on the backdrop and the tiles, so that everything that moves
	// keeps its colors. Only with the lamps out it is dark, too.
	if !w.dark() {
		fx.illuminate(p, v, w)
		drawUnlit(p, v, w)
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
	fx.behind(p, v, w)
	if w.status != statusFlue {
		drawPlayer(p, v, w)
	}
	if w.dark() {
		fx.illuminate(p, v, w)
		drawGlowing(p, v, w, fx)
	}
	if fx != nil {
		fx.drawFront(p, v)
	}
	silenceRings(p, v, w)
	if fx.grade(p, v, w) {
		drawPlayer(p, v, w) // The player keeps their colors.
	}
	fx.finish(p, v, w)

	if lx := v.logicalX(); lx > v.x0 {
		p.darken(v.x0, hudRows, lx-v.x0, p.h-hudRows, dimLeft)
	}
	drawCurtains(p, v)
	return v
}

// drawRising draws an item that comes out of its block: its upper h dots.
func drawRising(p *painter, kind itemKind, x, blockTop, h, ticks int) {
	tmp := painter{outline: p.outline}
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
		// The area goes on as it ends.
		return a.tiles[min(row, rows-1)*def.width+min(max(col, 0), def.width-1)]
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
			x := x
			for _, b := range a.bumps {
				if b.col == col && b.row == row {
					y -= dotOf(b.offset())
					if t == tilePlain || t == tileDrumChime || t == tileDrumPower {
						x += [4]int{0, 1, 0, -1}[b.ticks/2%4] // A drum vibrates.
					}
				}
			}
			if t == tileRope && !belfry {
				belfry = true
				swing := 0
				if (w.status == statusRope || w.status == statusCount) && (w.p.x+w.p.w)>>16 == col {
					swing = [4]int{-1, 0, 1, 0}[w.ticks/8%4]
				}
				drawBelfrySwing(p, x, y, th, swing)
			}
			if t == tileSpring && w.p.spring > 0 && w.p.springAt == (point{col, row}) {
				drawSpring(p, x, y, th, dotOf(w.springDepth()))
				continue
			}
			n := around{at(col, row-1), at(col, row+1), at(col-1, row), at(col+1, row)}
			drawTileAt(p, t, n, x, y, th, w.ticks)
		}
		// Below the level the ground goes on, and pits stay open.
		if t := at(col, rows-1); t.solid() || t == tileBronze {
			y := (v.top + levelH) * 2
			c := th.set.ground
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
		if (e.kind == enemyEel) != eels || e.state == stateGone || e.hidden() {
			continue
		}
		x, reach := v.x(e.x), tileCols*3
		if e.kind == enemyWheel || e.kind == enemyWheelLong {
			reach += dotOf(e.reach())
		}
		if x > v.x0+v.cols+reach || x < v.x0-reach {
			continue
		}
		if e.kind == enemyWarden {
			look := wardenLook{world: w.lv.world, mouth: w.mouthOpen(), revealed: a.boss.revealed}
			drawWardenLook(p, e, x, v.y(e.y), dotOf(e.w), w.ticks+i*3, look)
			continue
		}
		drawEnemy(p, e, x, v.y(e.y), dotOf(e.w), w.ticks+i*3)
	}
}

// drawUnlit draws again what keeps its colors but was drawn before the light:
// the chimes, which are tiles, and the eels, which are behind their flues and
// would be washed out by their own lamps.
func drawUnlit(p *painter, v view, w *world) {
	a := w.here()
	def := a.def
	for col := max(v.left/tileCols, 0); col <= min((v.left+v.cols-1)/tileCols, def.width-1); col++ {
		for row := range rows {
			if a.tiles[row*def.width+col] == tileChime {
				drawChime(p, v.x0+col*tileCols-v.left, v.top*2+row*tileDots, w.ticks)
			}
		}
	}
	tmp := painter{outline: p.outline}
	for i := range a.enemies {
		e := &a.enemies[i]
		if e.kind != enemyEel || e.state == stateGone || e.hidden() {
			continue
		}
		// A picture of its own around the eel.
		const wide, high = 4 * tileCols, 4 * tileDots
		x, feet := v.x(e.x), v.y(e.y)
		left, top := x-tileCols, feet-high+tileDots/2
		if left+wide < v.x0 || left >= v.x0+v.cols {
			continue
		}
		tmp.reset(wide, high/2, gp.Color{})
		drawEnemy(&tmp, e, x-left, feet-top, dotOf(e.w), w.ticks+i*3)
		for j, c := range tmp.dots {
			sx, sy := left+j%wide, top+j/wide
			if c == (gp.Color{}) || sx < v.x0 || sx >= v.x0+v.cols || sy < hudRows*2 {
				continue
			}
			// The flue stays in front.
			row := floorDiv(sy-v.top*2, tileDots)
			if row < 0 || !a.tileAt(floorDiv(sx-v.x0+v.left, tileCols), row).solid() {
				p.dot(sx, sy, c)
			}
		}
	}
}

// drawPlayer draws the brother, with the pose from the state of the world.
func drawPlayer(p *painter, v view, w *world) {
	pl := &w.p
	if w.status == statusDead {
		return
	}
	if hiddenPlayer(w) {
		return // Blinks after a hit.
	}
	pose, step := playerLook(w)
	colors := brotherColors(w.quest, w.ps.form)
	if pl.comet > 0 && !eightBit {
		colors['a'] = worldThemes[pl.comet/10%numWorlds].accent
		colors['f'] = worldThemes[(pl.comet/10+3)%numWorlds].accent
	}
	// Anchored at the left edge of the box, so that it keeps its place while the
	// view follows.
	x := v.x(pl.x) + floorDiv(dotOf(pl.w)-tileCols, 2)
	feet := v.y(pl.y)
	if pl.spring > 0 {
		feet += dotOf(w.springDepth())
	}
	if changing(w) {
		drawChanging(p, x, feet, w, pose, colors)
		return
	}
	drawBrother(p, x, feet, pose, w.ps.form != formSmall, pl.dir < 0, step, colors)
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

// flashSky is the lightning of the storm: the sky is light for 2 frames, and
// the hills stand dark before it.
func flashSky(p *painter, v view, th theme) {
	horizon := (v.top + levelH) * 2
	for y := hudRows * 2; y < p.h*2; y++ {
		sky := skyColor(th, y, horizon)
		light := gp.MixColors(sky, colorWhite, 0.35)
		for x := v.x0; x < v.x0+v.cols; x++ {
			if c := &p.dots[y*p.w+x]; *c == sky {
				*c = light
			}
		}
	}
}

// dimmed is how much of the player shows in the dark.
const dimmed = 0.45

// drawGlowing draws what still shows when the lamps are out: the eyes, the rim
// of the bell of a Warden, the rings and the sparks, and dimly the player with
// the scarf in its color.
func drawGlowing(p *painter, v view, w *world, fx *effects) {
	a := w.here()
	var tmp painter
	// lit copies the dots of tmp that have one of the colors.
	lit := func(colors ...gp.Color) {
		for i, c := range tmp.dots {
			if slices.Contains(colors, c) {
				p.dots[i] = c
			}
		}
	}
	for i := range a.enemies {
		e := &a.enemies[i]
		if e.state == stateGone || e.hidden() {
			continue
		}
		x, feet := v.x(e.x), v.y(e.y)
		tmp.reset(p.w, p.h, gp.Color{})
		switch e.kind {
		case enemyWarden:
			look := wardenLook{world: w.lv.world, mouth: w.mouthOpen(), revealed: a.boss.revealed}
			drawWardenLook(&tmp, e, x, feet, dotOf(e.w), w.ticks+i*3, look)
			lit(colorCore)
		case enemyWheel, enemyWheelLong:
			drawEnemy(&tmp, e, x, feet, dotOf(e.w), w.ticks+i*3)
			pict := &enemyPictures[e.kind]
			lit(hex(pict.main), hex(pict.second))
		default:
			drawEnemy(&tmp, e, x, feet, dotOf(e.w), w.ticks+i*3)
			lit(eyeColor)
		}
	}
	for i := range a.shots {
		s := &a.shots[i]
		drawShot(p, s.kind, v.x(s.x), v.y(s.y-s.h), dotOf(s.w), dotOf(s.h), w.ticks)
	}
	tmp.reset(p.w, p.h, gp.Color{})
	fx.behind(&tmp, v, w)
	if w.status != statusFlue {
		drawPlayer(&tmp, v, w)
	}
	scarf := brotherColors(w.quest, w.ps.form)['f']
	for i, c := range tmp.dots {
		switch {
		case c == (gp.Color{}):
		case c == scarf:
			p.dots[i] = c
		default:
			p.dots[i] = gp.MixColors(p.dots[i], c, dimmed)
		}
	}
}
