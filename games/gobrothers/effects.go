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
	"fmt"
	"math"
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

// The effects that live for some frames: particles, arcs of sound, points that
// fly up, ground that bends, the tail of the comet and the freed bell. All
// positions are dots of the area, with the row 0 of the level at 0, and the
// effects have their own random numbers and never change the world.

// particle is a crumb, a piece of a brick, dust, soot or a drop.
type particle struct {
	x, y, vx, vy float32
	gravity      float32
	size         int
	age, life    int
	color        gp.Color
	bounce       bool // Bounces on the ground.
}

// arc is a thin line of sound in the air.
type arc struct {
	x, y, age int
	all       bool // A whole circle, else the upper half.
	color     gp.Color
}

// flying is a number of points that goes up.
type flying struct{ x, y, n, age int }

// bend is ground that was stepped on.
type bend struct{ x, row, age int }

// risingBell is the bell that is free again.
type risingBell struct {
	x, y, age int
	on        bool
}

const (
	maxParticles = 160
	arcFrames    = 8
	pointFrames  = 30
	bendFrames   = 12
	tailLength   = 14
	bellRise     = 60 // Frames to the top.
)

// fxState is everything that the effects keep.
type fxState struct {
	rand      *rand.Rand
	particles []particle
	arcs      []arc
	points    []flying
	bends     []bend
	tail      [][2]int // Where the player was, the newest first.
	bell      risingBell
}

func newFxState() fxState { return fxState{rand: rand.New(rand.NewPCG(1, 2))} }

// spread returns a number from -s to s.
func (f *fxState) spread(s float32) float32 { return (f.rand.Float32()*2 - 1) * s }

func (f *fxState) add(p particle) {
	if len(f.particles) < maxParticles {
		f.particles = append(f.particles, p)
	}
}

// dust is a puff of a few dots that drifts by vx.
func (f *fxState) dust(x, y, n int, vx float32, c gp.Color) {
	for range n {
		f.add(particle{
			x: float32(x) + f.spread(2), y: float32(y) - f.rand.Float32()*1.5,
			vx: vx + f.spread(0.3), vy: -0.15 - f.rand.Float32()*0.35, gravity: 0.03,
			size: 1, life: 8 + f.rand.IntN(8), color: c,
		})
	}
}

// brick breaks into 4 large pieces and 12 crumbs.
func (f *fxState) brick(x, y, dir int) {
	for i := range 4 {
		dx, dy := i%2, i/2
		f.add(particle{
			x: float32(x + dx*3), y: float32(y + dy*3),
			vx: float32(dx*2-1)*0.8 + float32(dir)*0.4, vy: -2.6 + float32(dy)*1.1, gravity: 0.22,
			size: 3, life: 45, color: colorBrick, bounce: true,
		})
	}
	for i := range 12 {
		c := colorBrick
		if i%2 == 0 {
			c = colorMortar
		}
		f.add(particle{
			x: float32(x) + 3 + f.spread(3), y: float32(y) + 3 + f.spread(3),
			vx: f.spread(1.8), vy: -1 - f.rand.Float32()*2.2, gravity: 0.22,
			size: 1, life: 25 + f.rand.IntN(25), color: c, bounce: true,
		})
	}
}

// splash throws drops up.
func (f *fxState) splash(x, y, n int, c, core gp.Color) {
	for i := range n {
		col := c
		if i%3 == 0 {
			col = core
		}
		f.add(particle{
			x: float32(x) + f.spread(8), y: float32(y),
			vx: f.spread(1.3), vy: -1 - f.rand.Float32()*2.5, gravity: 0.18,
			size: 1 + i%4/3, life: 20 + f.rand.IntN(20), color: col,
		})
	}
}

// update moves all effects by a frame. solid reports whether a dot of the area
// is inside of the ground.
func (f *fxState) update(solid func(x, y int) bool) {
	keep := f.particles[:0]
	for _, q := range f.particles {
		if q.age++; q.age >= q.life {
			continue
		}
		q.vy += q.gravity
		nx, ny := q.x+q.vx, q.y+q.vy
		if q.bounce && q.vy > 0 && solid(floor32(nx), floor32(ny)+q.size-1) {
			q.vy, q.vx, ny = -q.vy*0.5, q.vx*0.7, q.y
			if q.vy > -0.6 {
				q.vy, q.gravity, q.vx = 0, 0, 0
			}
		}
		q.x, q.y = nx, ny
		keep = append(keep, q)
	}
	f.particles = keep
	f.arcs = ageOut(f.arcs, arcFrames, func(a *arc) *int { return &a.age })
	f.points = ageOut(f.points, pointFrames, func(a *flying) *int { return &a.age })
	f.bends = ageOut(f.bends, bendFrames, func(a *bend) *int { return &a.age })
	if f.bell.on {
		f.bell.age++
	}
}

// ageOut adds a frame to the age of each and drops the old ones.
func ageOut[T any](all []T, life int, age func(*T) *int) []T {
	keep := all[:0]
	for _, a := range all {
		if p := age(&a); *p+1 < life {
			*p++
			keep = append(keep, a)
		}
	}
	return keep
}

func floor32(f float32) int { return int(math.Floor(float64(f))) }

// setBack moves everything by dx dots, when a loop sets the world back.
func (f *fxState) setBack(dx int) {
	for i := range f.particles {
		f.particles[i].x -= float32(dx)
	}
	for i := range f.arcs {
		f.arcs[i].x -= dx
	}
	for i := range f.points {
		f.points[i].x -= dx
	}
	for i := range f.bends {
		f.bends[i].x -= dx
	}
	for i := range f.tail {
		f.tail[i][0] -= dx
	}
	f.bell.x -= dx
}

// drawBends shows the ground that was stepped on. Right under the feet the
// upper edge is pressed down by a dot. Where the player has left, the ground is
// whole again, and blades that lean, darker and lighter than the cap, stand up
// again until the bend is over.
func (f *fxState) drawBends(p *painter, v view, w *world) {
	a := w.here()
	feet := dotOf(w.p.midX())
	// cell reports whether x of row is the upper edge of ground.
	cell := func(x, row int) (sx, sy int, ok bool) {
		col := floorDiv(x, tileCols)
		sx, sy = v.x0+x-v.left, v.top*2+row*tileDots
		ok = a.tileAt(col, row) == tileGround && a.tileAt(col, row-1) == tileAir && sx >= v.x0 && sx < v.x0+v.cols
		return sx, sy, ok
	}
	for _, b := range f.bends {
		for dx := -3; dx < 3; dx++ {
			x := b.x + dx
			sx, sy, ok := cell(x, b.row)
			// Blades stand at every second dot, and the ends come up first.
			if !ok || mod(x, 2) != 0 || (b.age >= bendFrames/2 && (dx < -1 || dx > 0)) {
				continue
			}
			c := p.at(sx, sy)
			p.dot(sx, sy, c.Darker(0.35*(1-float32(b.age)/bendFrames)))
			if nx, ny, ok := cell(x+1, b.row); ok && b.age < bendFrames*2/3 {
				p.dot(nx, ny, p.at(nx, ny).Lighter(0.18))
			}
		}
	}
	if !w.p.onGround || w.p.y%tileSize != 0 || w.status != statusPlay {
		return
	}
	for x := feet - 2; x < feet+2; x++ {
		if sx, sy, ok := cell(x, w.p.y/tileSize); ok {
			p.dot(sx, sy, p.at(sx, sy-1))
		}
	}
}

// drawTail draws the tail of the comet in the colors of all worlds.
func (f *fxState) drawTail(p *painter, v view) {
	for i := len(f.tail) - 1; i > 0; i-- {
		c := worldThemes[i%numWorlds].accent
		if eightBit {
			c = colorGold
		}
		// Thick at the player and thin at its end, with a few loose sparks.
		size := 3 - i*3/tailLength
		q := f.tail[i]
		x, y := v.x0+q[0]-v.left, v.top*2+q[1]
		p.fill(x, y-size/2, size+1, size, c)
		if i%3 == 0 {
			p.dot(x+i%2, y+4-i%2*8, c)
		}
	}
}

// drawFront draws the particles, the arcs, the points and the bell.
func (f *fxState) drawFront(p *painter, v view) {
	screen := func(x, y int) (int, int) { return v.x0 + x - v.left, v.top*2 + y }
	inside := func(x, y int) bool { return x >= v.x0 && x < v.x0+v.cols && y >= hudRows*2 }
	for _, q := range f.particles {
		x, y := screen(floor32(q.x), floor32(q.y))
		if inside(x, y) {
			p.fill(x, y, min(q.size, v.x0+v.cols-x), q.size, q.color)
		}
	}
	for _, a := range f.arcs {
		cx, cy := screen(a.x, a.y)
		// Two thin arcs, one behind the other, that grow.
		for ring, r := range [2]int{4 + a.age*2, 1 + a.age*2} {
			c := a.color
			if ring == 1 {
				c = c.Darker(0.3)
			}
			for i := range 25 {
				if i%4 == 3 {
					continue
				}
				angle := math.Pi * (1 + float64(i)/24) // The upper half.
				if a.all {
					angle = 2 * math.Pi * float64(i) / 25
				} else if i < 4 || i > 20 {
					continue
				}
				x, y := cx+int(math.Round(math.Cos(angle)*float64(r))), cy+int(math.Round(math.Sin(angle)*float64(r)))
				if inside(x, y) {
					p.dot(x, y, c)
				}
			}
		}
	}
	if f.bell.on {
		f.drawBell(p, v)
	}
	for _, q := range f.points {
		x, y := screen(q.x, q.y-8-q.age/2)
		s := fmt.Sprint(q.n)
		if x -= len(s) / 2; inside(x, y) && x+len(s) <= v.x0+v.cols {
			p.text(x, y/2, s, colorWhite)
		}
	}
}

// drawBell draws the freed bell that swings up from below the bridge.
func (f *fxState) drawBell(p *painter, v view) {
	b := f.bell
	t := min(b.age, bellRise)
	// Fast at first and slow at the top.
	rise := 60 * (bellRise*bellRise - (bellRise-t)*(bellRise-t)) / (bellRise * bellRise)
	x, y := v.x0+b.x-v.left, v.top*2+b.y-rise
	art := []string{
		"     dd     ",
		"    gggg    ",
		"   gwgggg   ",
		"   gwgggg   ",
		"  gwggggdg  ",
		"  gggggggg  ",
		" gggggggggg ",
		"dddddddddddd",
		"     cc     ",
	}
	// The lower rows swing farther.
	s := swing(b.age * 2)
	colors := map[rune]gp.Color{'g': colorGold, 'w': colorWhite, 'd': hex(0xb8862f), 'c': colorIron}
	for dy, line := range art {
		p.sprite(x-6+s*dy/5, y+dy, []string{line}, colors, false, false)
	}
	// It rings.
	if b.age > bellRise/2 && b.age%24 < arcFrames*2 {
		for _, side := range []int{-1, 1} {
			r := 9 + b.age%24
			for i := -3; i <= 3; i++ {
				p.dot(x+side*(r-i*i/4), y+4+i*2, colorCore)
			}
		}
	}
}
