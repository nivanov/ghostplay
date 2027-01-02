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
	"math/rand/v2"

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

// Rain with wind. Gustlings bend it, it can hang still in the air, and it can
// write a text.

const (
	maxDrops   = 300
	bendRadius = 11 // In columns, around a Gustling.
)

type rainDrop struct {
	x, y  float32
	speed float32 // In rows per frame.
	near  bool
}

// rainLetter is a drop that falls to its place in a text and becomes a letter.
type rainLetter struct {
	ch    rune
	x, y  int
	delay int
	at    float32 // Row where it is now.
}

type rainView struct {
	view    fieldView
	drops   []rainDrop
	wind    float32 // Columns per frame, drifts by itself.
	gusts   []skyPoint
	still   int // Frames in which the rain hangs in the air.
	frame   int
	letters []rainLetter
	falling bool // The letters fall away.
	rng     *rand.Rand
}

func newRainView() *rainView { return &rainView{rng: rand.New(rand.NewPCG(rand.Uint64(), 2))} }

// hang stops the rain for some frames, after the death of a Stormcrown.
func (r *rainView) hang(frames int) { r.still = max(r.still, frames) }

// bend sets the places of the Gustlings, which turn the rain around them.
func (r *rainView) bend(gusts []skyPoint) { r.gusts = append(r.gusts[:0], gusts...) }

// write makes drops fall that form the lines of a text, centered at column cx
// from row y down, with an empty row between the lines.
func (r *rainView) write(cx, y int, lines ...string) {
	r.letters, r.falling = r.letters[:0], false
	for i, line := range lines {
		runes := []rune(line)
		for j, ch := range runes {
			if ch == ' ' {
				continue
			}
			row := y + 2*i
			d := r.rng.IntN(22) + i*8
			r.letters = append(r.letters, rainLetter{ch: ch, x: cx - len(runes)/2 + j, y: row, delay: d,
				at: float32(row - 8 - r.rng.IntN(9))})
		}
	}
}

// release lets the letters of the text fall into the sea.
func (r *rainView) release() { r.falling = true }

// writing reports whether a text is on the screen.
func (r *rainView) writing() bool { return len(r.letters) > 0 }

func (r *rainView) spawn(d *rainDrop, anywhere bool) {
	water := float32(max(r.view.water(), 1))
	d.x = r.rng.Float32() * float32(r.view.w)
	d.y = -r.rng.Float32() * 4
	if anywhere {
		d.y = r.rng.Float32() * water
	}
	d.near = r.rng.IntN(4) == 0
	d.speed = 0.55 + r.rng.Float32()*0.25
	if d.near {
		d.speed *= 1.45
	}
}

// update moves the rain by one frame. It calls splash for some of the drops that
// fall into the sea.
func (r *rainView) update(v fieldView, splash func(x float32)) {
	if v != r.view {
		r.view = v
		n := min(v.w*v.h/34, maxDrops)
		r.drops = make([]rainDrop, n)
		for i := range r.drops {
			r.spawn(&r.drops[i], true)
		}
	}
	r.frame++
	r.updateLetters()
	if r.still > 0 {
		r.still--
		return
	}
	r.wind = 0.22 + 0.16*skySin(float32(r.frame)*0.006) + 0.07*skySin(float32(r.frame)*0.023)
	water := float32(v.water())
	// Each half of the drops moves in every other frame, twice as far. The rain
	// looks the same, and half as many cells change.
	for i := r.frame & 1; i < len(r.drops); i += 2 {
		d := &r.drops[i]
		dx, dy := r.wind*d.speed*1.4, d.speed
		for _, g := range r.gusts {
			// The air turns around a Gustling. y counts double.
			gx, gy := d.x-g.x, (d.y-g.y)*2
			if q := gx*gx + gy*gy; q < bendRadius*bendRadius {
				f := (1 - skySqrt(q)/bendRadius) * 0.22
				dx += -gy*f*0.6 + gx*f*0.3
				dy += gx * f * 0.25
			}
		}
		d.x += 2 * dx
		d.y += 2 * dy
		if d.x < 0 {
			d.x += float32(v.w)
		} else if d.x >= float32(v.w) {
			d.x -= float32(v.w)
		}
		if d.y >= water {
			if splash != nil && r.rng.IntN(14) == 0 {
				splash(d.x)
			}
			r.spawn(d, false)
		}
	}
}

func (r *rainView) updateLetters() {
	n := 0
	for _, l := range r.letters {
		switch {
		case r.falling:
			if l.delay > 0 {
				l.delay -= 3
			} else {
				l.at += 1.4
			}
		case l.delay > 0:
			l.delay--
		default:
			l.at = min(l.at+1.2, float32(l.y))
		}
		if !r.falling || l.at < float32(r.view.water()) {
			r.letters[n] = l
			n++
		}
	}
	r.letters = r.letters[:n]
}

// draw draws the drops and the text. The rain is dim, so that it hides nothing.
func (r *rainView) draw(c *gp.Canvas, sky *skyView) {
	t := sky.theme
	far := t.horizon.mix(skyBlue, 0.22).mix(t.cloud, 0.15).color()
	near := t.horizon.mix(skyBlue, 0.42).color()
	slant := r.wind * 1.4 // Columns per row.
	ch := '|'
	switch {
	case slant > 0.28:
		ch = '\\'
	case slant < -0.28:
		ch = '/'
	}
	water := r.view.water()
	for _, d := range r.drops {
		x, y := skyFloor(d.x), skyFloor(d.y)
		if y >= water {
			continue
		}
		k, col := ch, far
		for _, g := range r.gusts {
			gx, gy := d.x-g.x, (d.y-g.y)*2
			if gx*gx+gy*gy < bendRadius*bendRadius*0.6 {
				k = '-'
				if gx*gy > 0 {
					k = '/'
				} else if gx*gx < gy*gy {
					k = '~'
				}
			}
		}
		if d.near {
			col = near
		} else if k == '|' || k == '\\' {
			if slant < 0.12 && slant > -0.12 {
				k = ':'
			}
		}
		if r.still > 0 { // Drops that hang shine like beads.
			k, col = '\'', near
			if d.near {
				col = t.horizon.mix(skyWhite, 0.45).color()
			}
		}
		c.DrawPixel(gp.NewPixel(k, col), x, y, zRain)
	}
	text := skyWhite.mix(skyBlue, 0.3).color()
	trail := t.horizon.mix(skyBlue, 0.55).color()
	for _, l := range r.letters {
		y := skyFloor(l.at)
		switch {
		case l.delay > 0 && !r.falling:
		case y == l.y && !r.falling:
			c.DrawPixel(gp.NewPixel(l.ch, text), l.x, y, zEffects)
		default:
			c.DrawPixel(gp.NewPixel('|', trail), l.x, y, zEffects)
			c.DrawPixel(gp.NewPixel('\'', trail), l.x, y-1, zEffects)
		}
	}
}
