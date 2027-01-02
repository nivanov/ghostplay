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

// What the effects of a level that is played do: they follow the events of the
// world, and they are drawn between the parts of the picture.

const (
	irisStartFrames = 24
	irisFlueFrames  = flueTicks / 2 / ticksPerFrame
	grayFrames      = 24 // The fade after a lost life.
	shakeFrames     = 6
	spreadSpeed     = 4 // Dots per frame of the color that comes back.
)

// effects are the effects of a playScene. The zero pointer is valid for
// drawing: it draws none.
type effects struct {
	fxState
	scarf  scarf
	wave   circleWave
	iris   iris
	shift  int // Columns by which loops have set the view back.
	shake  int // Frames of shaking that are left.
	lost   int // Frames since a life was lost, from 1, or 0.
	freed  int // Frames since the bell of a castle was freed, from 1, or 0.
	frames int
	light  lightMap
	dots   []gp.Color // Copy of the picture for the wave.
}

func newEffects() *effects {
	f := &effects{fxState: newFxState()}
	f.scarf.reset()
	return f
}

// reset removes all effects at the start of a level, and opens the circle.
func (f *effects) reset() {
	light, dots := f.light, f.dots
	*f = *newEffects()
	f.light, f.dots = light, dots
	f.iris.open(irisStartFrames)
}

// dotX and dotY turn the position of an event, in units, into dots of the area.
func dotX(units int32) int { return floorDiv(int(units)*tileCols, tileUnits) }

// events starts the effects of the events of a tick.
func (f *effects) events(w *world, events []event) {
	a := w.here()
	dust := gp.MixColors(themeFor(w.lv.world, a.def.kind).ground, colorWhite, 0.55)
	for _, e := range events {
		x, y := dotX(e.x), dotX(e.y)
		switch e.kind {
		case evLand:
			if e.b > 2 {
				f.dust(x-2, y, 3, -0.4, dust)
				f.dust(x+2, y, 3, 0.4, dust)
			}
			f.press(x, y/tileDots)
		case evSkid:
			f.dust(x+int(e.a)*3, y, 6, float32(e.a)*0.9, dust)
		case evBump:
			f.arcs = append(f.arcs, arc{x: x + tileCols/2, y: y - 1, color: colorWhite})
		case evDrum:
			f.arcs = append(f.arcs, arc{x: x + tileCols/2, y: y - 4, color: colorCore})
		case evChime:
			f.arcs = append(f.arcs, arc{x: x, y: y + 2, color: colorGold, all: true})
		case evRing:
			f.arcs = append(f.arcs, arc{x: x, y: y - 3, color: colorDim, all: true})
		case evBrickBreak:
			f.brick(x, y, int(e.a))
		case evPoints:
			if len(f.points) < 8 {
				f.points = append(f.points, flying{x: x, y: y, n: int(e.a)})
			}
		case evFlue:
			if e.a == 0 {
				f.iris.close(irisFlueFrames)
			} else {
				f.iris.open(irisFlueFrames)
			}
		case evPuff:
			for range 14 {
				f.add(particle{
					x: float32(x) + f.spread(5), y: float32(y) + f.spread(3),
					vx: f.spread(0.5), vy: -0.2 - f.rand.Float32()*0.5,
					size: 1 + f.rand.IntN(2), life: 10 + f.rand.IntN(12), color: hex(0x6a6470),
				})
			}
		case evStomp:
			f.dust(x, y, 4, 0, colorWhite)
		case evWardenHop:
			f.shakeFor(w)
			f.dust(x-9, y, 6, -0.7, dust)
			f.dust(x+9, y, 6, 0.7, dust)
		case evBridgeTile:
			f.add(particle{
				x: float32(x), y: float32(y), gravity: 0.2, vx: f.spread(0.2), size: 3,
				life: 30, color: colorStone,
			})
			f.add(particle{
				x: float32(x + 3), y: float32(y), gravity: 0.15, vx: f.spread(0.3), size: 3,
				life: 30, color: colorIron,
			})
		case evSplash:
			if a.def.bridge.width > 0 && w.status == statusLever {
				f.splash(x, y, 40, colorBronze, colorCore)
				f.shakeFor(w)
			} else {
				f.splash(x, y, 14, hex(0x9fd3ee), colorWhite)
			}
		case evBellFree:
			br := a.def.bridge
			bx, by := x, y
			if br.width > 0 {
				// Near the lever, so that it is in the view.
				bx, by = (br.col+br.width-5)*tileCols, (br.row+1)*tileDots
			}
			f.bell, f.freed = risingBell{x: bx, y: by, on: true}, 1
		case evRopeBell:
			f.ringBell(w, x, y, int(e.a))
		case evLostLife:
			f.lost = 1
		case evLoopBack:
			f.shift += int(e.b) * tileCols
			f.setBack(int(e.b) * tileCols)
		}
	}
}

// shakeFor starts shaking, but never while the player runs.
func (f *effects) shakeFor(w *world) {
	if !running(w) {
		f.shake = shakeFrames
	}
}

func running(w *world) bool { return abs(w.p.vx) > walkSpeed }

// ringBell starts the wave from the belfry of the rope near a dot.
func (f *effects) ringBell(w *world, x, y, grade int) {
	a := w.here()
	def := a.def
	col := floorDiv(x, tileCols)
	for d := range 3 {
		for _, c := range []int{col - d, col + d} {
			for row := range rows {
				if a.tileAt(c, row) == tileRope && c >= 0 && c < def.width {
					f.wave = circleWave{x: c*tileCols + tileCols/2, y: row*tileDots - 5, on: true,
						strength: float32(grade+1) / float32(len(ropeGrades)+1)}
					return
				}
			}
		}
	}
	f.wave = circleWave{x: x, y: y - 24, on: true, strength: float32(grade+1) / float32(len(ropeGrades)+1)}
}

// press bends the ground below the feet.
func (f *effects) press(x, row int) {
	if n := len(f.bends); n > 0 && f.bends[n-1].row == row && abs(f.bends[n-1].x-x) < 4 {
		f.bends[n-1].age = 0
		return
	}
	if len(f.bends) < 12 {
		f.bends = append(f.bends, bend{x: x, row: row})
	}
}

// wind is the wind in a world outdoors, which blows the scarf.
func wind(w *world) float32 {
	if k := w.here().def.kind; k != kindSurface && k != kindTreetops && k != kindClouds {
		return 0
	}
	strength := [numWorlds]float32{0.5, 0.4, 0.8, 0.5, 0.6, -0.7, -1.4, 0}
	return strength[min(max(w.lv.world, 1), numWorlds)-1]
}

// update moves the effects by a frame of play.
func (f *effects) update(w *world) {
	f.frames++
	pl := &w.p
	a := w.here()
	f.fxState.update(func(x, y int) bool {
		return a.tileAt(floorDiv(x, tileCols), floorDiv(y, tileDots)).solid()
	})
	// Dots per frame.
	perFrame := func(v int) float32 { return float32(v*ticksPerFrame*tileCols) / tileSize }
	vx, vy := perFrame(pl.vx), perFrame(pl.vy)
	if w.status != statusPlay || w.freeze > 0 {
		vx, vy = 0, 0
	}
	f.scarf.update(scarfMotion(w, vx, vy, wind(w)))

	x, y := dotOf(pl.midX()), dotOf(pl.y)
	if pl.onGround && w.status == statusPlay && w.freeze == 0 && pl.vx != 0 {
		f.press(x, y/tileDots)
		ground := gp.MixColors(themeFor(w.lv.world, a.def.kind).ground, colorWhite, 0.55)
		switch {
		case pl.skidding:
			f.dust(x+sign(pl.vx)*4, y, 2, vx*0.6, ground)
		case abs(pl.vx) >= runSpeed && f.frames%3 == 0:
			// The dust stays behind.
			f.dust(x-sign(pl.vx)*3, y, 2, 0, ground)
		}
	}
	if pl.comet > 0 && w.status != statusDead {
		f.tail = append([][2]int{{x, dotOf(pl.y - pl.h/2)}}, f.tail...)
		f.tail = f.tail[:min(len(f.tail), tailLength)]
	} else {
		f.tail = f.tail[:0]
	}

	f.iris.update()
	if f.wave.on {
		f.wave.age++
		f.wave.on = f.wave.age < waveLife
	}
	if f.shake > 0 {
		f.shake--
		if running(w) {
			f.shake = 0
		}
	}
	if f.lost > 0 {
		f.lost++
	}
	if f.freed > 0 {
		f.freed++
	}
}

// blowInWind moves only the scarf: the world stands still in the pause.
func (f *effects) blowInWind(w *world) {
	w8 := wind(w)
	if w8 == 0 {
		w8 = 0.5
	}
	gust := float32(math.Sin(float64(f.scarf.frames)/17))*0.4 + 1
	f.scarf.update(scarfMotion(w, 0, 0, w8*gust))
}

// scarfMotion is what moves the scarf of the player of a world.
func scarfMotion(w *world, vx, vy, wind float32) scarfMove {
	pl := &w.p
	pose, step := playerLook(w)
	_, knot := scarfKnot(pose, w.ps.form != formSmall, w.quest == 2, pl.dir < 0, step)
	ground := pl.onGround && w.status != statusFlue
	return scarfMove{
		vx: vx, vy: vy, dir: pl.dir, wind: wind,
		onGround: ground, standing: ground && vx == 0,
		// The dot above the feet stays free: the scarf ends above the ground.
		floor: float32(max(-knot-2, 0)),
	}
}

// columns is the number of columns by which the view was set back.
func (f *effects) columns() int {
	if f == nil {
		return 0
	}
	return f.shift
}

// behind draws what is behind the player: the tail of the comet, the lines of
// speed and the scarf.
func (f *effects) behind(p *painter, v view, w *world) {
	if f == nil || w.status == statusDead || w.status == statusFlue {
		return
	}
	pl := &w.p
	f.drawTail(p, v)
	x, feet := v.x(pl.x)+floorDiv(dotOf(pl.w)-tileCols, 2), v.y(pl.y)
	if pl.onGround && w.status == statusPlay && abs(pl.vx) >= runSpeed {
		// Two short faint lines that follow, above the head and at the heels,
		// away from the scarf.
		dir := sign(pl.vx)
		back := x + 3 - dir*7
		flick := f.frames / 2 % 2
		high := tileDots // Of the picture, which is taller than the box.
		if w.ps.form != formSmall {
			high *= 2
		}
		for i, dy := range []int{high, 1} {
			for k := range 5 - i - flick {
				sx := back - dir*(k+i*2)
				p.dot(sx, feet-dy, gp.MixColors(p.at(sx, feet-dy), colorText, 0.45))
			}
		}
	}
	if !hiddenPlayer(w) {
		pose, step := playerLook(w)
		dx, dy := scarfKnot(pose, w.ps.form != formSmall, w.quest == 2, pl.dir < 0, step)
		f.scarf.draw(p, x+dx, feet+dy, brotherColors(w.quest, w.ps.form)['f'])
	}
}

// hiddenPlayer reports whether the player blinks right now.
func hiddenPlayer(w *world) bool {
	return w.freeze == 0 && w.p.safe > 0 && w.p.safe/4%2 == 0
}

// changing reports whether the world stands still because the player grows or
// shrinks.
func changing(w *world) bool {
	return w.freeze > 0 && (w.status == statusPlay || w.status == statusVine)
}

// drawChanging draws the player who grows or shrinks in 3 steps, with the feet
// on dot row feet.
func drawChanging(p *painter, x, feet int, w *world, pose playerPose, colors map[rune]gp.Color) {
	small := w.ps.form == formSmall
	total := growFreeze
	if small {
		total = hitFreeze
		if w.freeze/3%2 == 1 {
			return // Blinks.
		}
	}
	step := min((total-w.freeze)*growSteps/total, growSteps-1)
	height := 8 + step*2 // 8, 10, 12 dots.
	if small {
		height = 10 - step*2
	}
	const tmpH = 16
	tmp := painter{outline: p.outline}
	tmp.reset(tileCols+2, tmpH/2, gp.Color{})
	drawBrother(&tmp, 1, tmpH, pose, true, w.p.dir < 0, 0, colors)
	full := 2 * tileDots
	for dy := range height {
		from := tmpH - full + dy*full/height
		for dx := range tileCols + 2 {
			if c := tmp.at(dx, from); c != (gp.Color{}) {
				p.dot(x-1+dx, feet-height+dy, c)
			}
		}
	}
}

// smoke draws faint smoke above the flues that can be entered.
func drawSmoke(p *painter, v view, w *world) {
	for _, l := range w.here().def.entrances() {
		x, y := v.x0+l.at.col*tileCols+tileCols-v.left, v.top*2+l.at.row*tileDots-1
		if l.lying {
			x, y = v.x0+l.at.col*tileCols-2-v.left, v.top*2+l.at.row*tileDots+4
		}
		for i := range 3 {
			age := (w.ticks/3 + i*8) % 24
			px := x - 1 + [4]int{0, 1, 0, -1}[(age/4+i)%4]
			py := y - age/2
			part := 0.55 - float32(age)/60
			for dx := range 1 + age/10 {
				if sx := px + dx; sx >= v.x0 && sx < v.x0+v.cols && py >= hudRows*2 {
					p.dot(sx, py, gp.MixColors(p.at(sx, py), colorText, part))
				}
			}
		}
	}
}

// grade changes the colors of the finished level: world 8 and the fade of a
// lost life. The player is drawn again after the fade by the caller, which is
// why it returns whether it has faded.
func (f *effects) grade(p *painter, v view, w *world) bool {
	if eightBit {
		return false
	}
	spread := 0
	if f != nil && f.freed > 0 {
		spread = f.freed * spreadSpeed
	}
	if w.lv.world == numWorlds && (f != nil || !w.here().boss.freed) {
		grayWorld(p, v, w, spread)
	}
	if f == nil || f.lost == 0 {
		return false
	}
	part := min(float32(f.lost)/grayFrames, 1)
	p.drain(v.x0, hudRows*2, v.cols, p.h*2, part)
	return true
}

// boost is the light that comes back to a castle when its bell is free.
func (f *effects) boost() float32 {
	if f == nil {
		return 0
	}
	return float32(min(f.freed, bellRise)) / bellRise * 0.3
}

// illuminate lights what has been drawn so far.
func (f *effects) illuminate(p *painter, v view, w *world) {
	if f == nil {
		applyLight(p, v, w, 0, 0, new(lightMap))
		return
	}
	applyLight(p, v, w, f.shift, f.boost(), &f.light)
}

// finish draws what moves or covers the whole picture.
func (f *effects) finish(p *painter, v view, w *world) {
	if f == nil {
		return
	}
	f.wave.draw(p, v, &f.dots)
	if f.shake > 0 {
		shakePicture(p, v, f.shake%2*2-1)
	}
	f.iris.draw(p, v, v.x(w.p.midX()), v.y(w.p.y-w.p.h/2))
}
