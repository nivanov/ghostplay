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

// The demo of the title: a recorded win is played again, without sound. The wins
// are embedded with the program (see wins.go).

// demoStages are the levels of the demo, one of world 1, 3 and 5. Those that are
// not there or have no win are left out.
var demoStages = []stage{{1, 1}, {3, 1}, {5, 1}}

const demoRest = 2 * 30 // Frames for which the end of a run is shown.

type demo struct {
	g    *game
	next int // Index of the next stage.
	w    *world
	v    win
	i    int // Next action.
	rest int
	from int // Row of the picture of the level at the top of the window.
	rows int // Height of the window, 0 before it was drawn.
	pic  painter
}

// load starts the next level of the demo. It leaves w nil if there is none.
func (d *demo) load() {
	d.w = nil
	for range demoStages {
		s := demoStages[d.next%len(demoStages)]
		d.next++
		if !d.g.exists(s) {
			continue
		}
		v, err := loadWin(s.id(), 1)
		if err != nil {
			continue
		}
		lv, err := d.g.load(s)
		if err != nil {
			continue
		}
		d.v, d.w, d.i, d.rest = v, newWorld(lv, v.seed, newPlayerState(), 1), 0, 0
		d.from = hudRows + levelH // Set by the first look at the player.
		return
	}
}

// step plays the ticks of a frame.
func (d *demo) step() {
	if d.w == nil {
		d.load()
		return
	}
	for range ticksPerFrame {
		if d.i >= len(d.v.actions) || d.w.status == statusDead || d.w.status == statusWon {
			if d.rest++; d.rest >= demoRest*ticksPerFrame {
				d.load()
			}
			return
		}
		d.w.tick(d.v.actions[d.i])
		d.i++
	}
	d.follow()
}

// follow moves the window with the player, a row in a frame. It shows the
// ground of the level, and goes up only if the player would leave it at the top.
func (d *demo) follow() {
	if d.rows == 0 {
		return
	}
	v := newView(logicalW, hudRows+levelH, d.w.scroll, d.w.here().def.width)
	pl := &d.w.p
	head, feet := v.y(pl.y-pl.h)/2, v.y(pl.y)/2
	low := hudRows + levelH - d.rows
	// Ground of two tiles: one of them is in the window.
	ground := hudRows + levelH - tileLine - d.rows
	want := min(max(min(ground, head-1), 0), low)
	if d.from > low {
		d.from = want
		return
	}
	d.from += min(max(want-d.from, -1), 1)
	// A fast fall or jump moves the window faster: the player stays inside.
	d.from = min(max(d.from, min(feet+1-d.rows, low)), max(head, 0))
}

// draw shows the rows around the player in a window of logicalW columns, with
// its upper left corner at the character x, y.
func (d *demo) draw(p *painter, x, y, height int) {
	d.rows = height
	if d.w == nil {
		return
	}
	d.pic.reset(logicalW, hudRows+levelH, colorDark)
	drawWorld(&d.pic, d.w)
	p.paste(&d.pic, x, y, min(d.from, d.pic.h-height), height)
}

// paste copies height rows of src, from the row from on, to the character x, y.
func (p *painter) paste(src *painter, x, y, from, height int) {
	for row := range height {
		sy, dy := from+row, y+row
		if sy < 0 || sy >= src.h || dy < 0 || dy >= p.h {
			continue
		}
		for col := range src.w {
			dx := x + col
			if dx < 0 || dx >= p.w {
				continue
			}
			p.dots[2*dy*p.w+dx] = src.dots[2*sy*src.w+col]
			p.dots[(2*dy+1)*p.w+dx] = src.dots[(2*sy+1)*src.w+col]
			p.letters[dy*p.w+dx] = src.letters[sy*src.w+col]
		}
	}
}
