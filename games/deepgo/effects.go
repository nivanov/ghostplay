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
	"math/rand/v2"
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

// This file has particles, flashes and waves. They have their own random numbers and never change the world.
// A scene calls update once in each frame, and draw or each when it renders.

const maxParticles = 600

// particle is one moving character. The position is the one in the scene, and the speeds are in characters
// per frame. Characters and colors change with the age, from the first to the last one.
type particle struct {
	x, y    float32
	vx, vy  float32
	gravity float32 // Is added to vy on each frame.
	drag    float32 // Part of the speed that is lost on each frame.
	delay   int     // Frames before it appears.
	life    int     // In frames.
	chars   string
	colors  []gp.Color
	stops   bool // It disappears at a wall.

	age int
}

// flash is a light that goes out by itself.
type flash struct {
	x, y, radius float32
	light        rgb
	age, life    int
}

// wave is a ring of light that grows around a point.
type wave struct {
	x, y, radius float32 // The radius is the one at the end, in columns.
	light        rgb
	age, life    int
}

// effects has the particles, flashes and waves of a scene.
type effects struct {
	wall    func(x, y int) bool // Whether there is a wall at a character. Can be nil.
	rng     *rand.Rand
	parts   []particle
	flashes []flash
	waves   []wave
}

func newEffects() *effects { return &effects{rng: rand.New(rand.NewPCG(7, 11))} }

// random returns a number from a to b.
func (fx *effects) random(a, b float32) float32 { return a + (b-a)*fx.rng.Float32() }

// chance returns true with the given probability.
func (fx *effects) chance(p float32) bool { return fx.rng.Float32() < p }

// clear deletes all effects.
func (fx *effects) clear() { fx.parts, fx.flashes, fx.waves = fx.parts[:0], nil, nil }

// update moves all effects on by one frame.
func (fx *effects) update() {
	n := 0
	for i := range fx.parts {
		p := fx.parts[i]
		if p.delay > 0 {
			p.delay--
		} else {
			p.age++
			p.vy += p.gravity
			p.vx *= 1 - p.drag
			p.vy *= 1 - p.drag
			p.x += p.vx
			p.y += p.vy
			if p.age >= p.life || p.stops && fx.wall != nil && fx.wall(floor(p.x), floor(p.y)) {
				continue
			}
		}
		fx.parts[n] = p
		n++
	}
	fx.parts = fx.parts[:n]
	for i := range fx.flashes {
		fx.flashes[i].age++
	}
	fx.flashes = slices.DeleteFunc(fx.flashes, func(f flash) bool { return f.age >= f.life })
	for i := range fx.waves {
		fx.waves[i].age++
	}
	fx.waves = slices.DeleteFunc(fx.waves, func(w wave) bool { return w.age >= w.life })
}

// add adds a particle. It needs a life, chars and colors.
func (fx *effects) add(p particle) {
	if len(fx.parts) < maxParticles && p.life > 0 && p.chars != "" && len(p.colors) > 0 {
		p.age = 0
		fx.parts = append(fx.parts, p)
	}
}

// burst adds n particles like p that fly from its position in all directions, with up to the given speed in
// rows per frame. They live for different times, up to that of p. The speed of p is added.
func (fx *effects) burst(n int, speed float32, p particle) {
	life := float32(p.life)
	vx, vy := p.vx, p.vy
	for range n {
		angle, v := fx.random(0, 2*math.Pi), speed*fx.random(0.25, 1)
		p.vx, p.vy = vx+2*v*cos(angle), vy+v*sin(angle)
		p.life = max(int(life*fx.random(0.5, 1)), 2)
		fx.add(p)
	}
}

// gather adds n particles like p that fly to its position from the given distance in rows.
func (fx *effects) gather(n int, dist float32, p particle) {
	x, y, life := p.x, p.y, float32(p.life)
	for range n {
		angle, d := fx.random(0, 2*math.Pi), dist*fx.random(0.5, 1)
		p.x, p.y = x+2*d*cos(angle), y+d*sin(angle)
		p.vx, p.vy = (x-p.x)/life, (y-p.y)/life
		fx.add(p)
	}
}

// sparkle adds a star that twinkles once, after delay frames.
func (fx *effects) sparkle(x, y float32, delay int, colors []gp.Color) {
	fx.add(particle{x: x, y: y, delay: delay, life: 10, chars: "+*+.", colors: colors})
}

// flash adds a light with a radius in columns that goes out in life frames.
func (fx *effects) flash(x, y, radius float32, light rgb, life int) {
	fx.flashes = append(fx.flashes, flash{x: x, y: y, radius: radius, light: light, life: life})
}

// wave adds a ring of light that grows to the radius in life frames.
func (fx *effects) wave(x, y, radius float32, light rgb, life int) {
	fx.waves = append(fx.waves, wave{x: x, y: y, radius: radius, light: light, life: life})
}

const waveWidth = 4 // In columns, to both sides.

// addLights adds the light of the flashes and waves to m.
func (fx *effects) addLights(m *lightMap) {
	for _, f := range fx.flashes {
		m.add(f.x, f.y, f.radius, f.light.scale(1-float32(f.age)/float32(f.life)))
	}
	a := m.area
	for _, w := range fx.waves {
		part := float32(w.age+1) / float32(w.life)
		r := w.radius * (1 - (1-part)*(1-part)) // It slows down.
		for y := max(floor(w.y-(r+waveWidth)/2), a.Y); y <= min(floor(w.y+(r+waveWidth)/2), a.YMax()); y++ {
			for x := max(floor(w.x-r-waveWidth), a.X); x <= min(floor(w.x+r+waveWidth), a.XMax()); x++ {
				dx, dy := float32(x)+0.5-w.x, (float32(y)+0.5-w.y)*2
				d := sqrt(dx*dx + dy*dy)
				if edge := 1 - max(d-r, r-d)/waveWidth; edge > 0 {
					m.addAt(x, y, w.light.scale(edge*(1-part)))
				}
			}
		}
	}
}

// each calls f for all particles that can be seen.
func (fx *effects) each(f func(x, y int, ch rune, color gp.Color)) {
	for i := range fx.parts {
		p := &fx.parts[i]
		if p.delay > 0 {
			continue
		}
		part := float32(max(p.age-1, 0)) / float32(p.life)
		// The characters are picked by runes, so they don't have to be ASCII.
		runes, n := 0, 0
		for range p.chars {
			runes++
		}
		want := min(int(part*float32(runes)), runes-1)
		for _, ch := range p.chars {
			if n == want {
				f(floor(p.x), floor(p.y), ch, gradient(p.colors, part))
				break
			}
			n++
		}
	}
}

// draw draws the particles. They keep the background that is there.
func (fx *effects) draw(c *gp.Canvas, z int) {
	area := c.Rect()
	fx.each(func(x, y int, ch rune, color gp.Color) {
		if area.Contains(x, y) {
			c.DrawPixel(gp.NewPixel(ch, color), x, y, z)
		}
	})
}
