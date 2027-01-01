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

// particle is one moving character. The position is the one in the scene, and the speeds are in characters
// per frame. Characters and colors change with the age, from the first to the last one.
type particle struct {
	x, y    float32
	vx, vy  float32
	gravity float32 // Is added to vy on each frame.
	drag    float32 // Part of the speed that is lost on each frame.
	sway    float32 // How far it swings to the sides.
	life    int     // In frames.
	chars   []rune
	colors  []gp.Color
	z       int

	age   int
	phase float32 // Of the swinging.
}

// Update implements [gp.Particle].
func (p *particle) Update(gp.SceneObjectContext) {
	p.age++
	p.vy += p.gravity
	p.vx *= 1 - p.drag
	p.vy *= 1 - p.drag
	p.x += p.vx + p.sway*sin(float32(p.age)*0.25+p.phase)
	p.y += p.vy
}

// X implements [gp.Particle].
func (p *particle) X() int { return floor(p.x) }

// Y implements [gp.Particle].
func (p *particle) Y() int { return floor(p.y) }

// Z implements [gp.Particle].
func (p *particle) Z() int { return p.z }

// Pixel implements [gp.Particle].
func (p *particle) Pixel() gp.Pixel {
	age := min(max(p.age-1, 0), p.life-1)
	if p.age >= p.life {
		return gp.XRayPixel
	}
	return gp.NewPixel(p.chars[age*len(p.chars)/p.life], gradient(p.colors, float32(age)/float32(p.life)))
}

// IsAlive implements [gp.Particle].
func (p *particle) IsAlive() bool { return p.age < p.life }

// flash is a light that goes out by itself.
type flash struct {
	x, y, radius float32
	light        rgb
	age, life    int
}

// wave is a ring that grows around a point. If it has a push, it bends what is behind it.
type wave struct {
	x, y, radius float32 // The radius is the one at the end, in columns.
	light        rgb
	push         float32 // In columns.
	age, life    int
}

// effects has the particles, lights and waves of a scene. It is the emitter of the scene's particle
// sprite. Effects never change the game.
type effects struct {
	gp.BaseParticleEmitter
	tick    int           // Frames since the start.
	queue   []gp.Particle // For the next frame.
	flashes []flash
	waves   []wave
}

func newEffects() *effects {
	fx := &effects{BaseParticleEmitter: gp.NewBaseParticleEmitter("")}
	fx.Resume()
	return fx
}

// newSprite returns the sprite that shows the particles.
func (fx *effects) newSprite() *gp.ParticleSprite {
	return gp.NewParticleSprite([]gp.ParticleEmitter{fx}, gp.ParticleSpriteOptions{ID: "particles"})
}

// Emit implements [gp.ParticleEmitter].
func (fx *effects) Emit(gp.BaseContext) []gp.Particle {
	ps := fx.queue
	fx.queue = nil
	return ps
}

// update has to be called on each frame.
func (fx *effects) update() {
	fx.tick++
	for i := range fx.flashes {
		fx.flashes[i].age++
	}
	fx.flashes = slices.DeleteFunc(fx.flashes, func(f flash) bool { return f.age >= f.life })
	for i := range fx.waves {
		fx.waves[i].age++
	}
	fx.waves = slices.DeleteFunc(fx.waves, func(w wave) bool { return w.age >= w.life })
}

// add adds a particle.
func (fx *effects) add(p particle) {
	p.phase = random(0, 2*math.Pi)
	fx.queue = append(fx.queue, &p)
}

// burst adds n particles like p that fly from its position in all directions, with up to the given speed
// in rows per frame. They live for different times, up to that of p. The speed of p is added.
func (fx *effects) burst(n int, speed float32, p particle) {
	life := float32(p.life)
	vx, vy := p.vx, p.vy
	for range n {
		angle, v := random(0, 2*math.Pi), speed*random(0.25, 1)
		p.vx, p.vy = vx+2*v*cos(angle), vy+v*sin(angle)
		p.life = max(int(life*random(0.5, 1)), 2)
		fx.add(p)
	}
}

func (fx *effects) flash(x, y, radius float32, light rgb, life int) {
	fx.flashes = append(fx.flashes, flash{x: x, y: y, radius: radius, light: light, life: life})
}

func (fx *effects) wave(x, y, radius float32, light rgb, push float32, life int) {
	fx.waves = append(fx.waves, wave{x: x, y: y, radius: radius, light: light, push: push, life: life})
}

// addFlashes adds the light of the flashes to m.
func (fx *effects) addFlashes(m *lightMap) {
	for _, f := range fx.flashes {
		m.add(f.x, f.y, f.radius, f.light.scale(1-float32(f.age)/float32(f.life)))
	}
}

// confetti adds n pieces of paper that fly from a position with about the given speeds, and then sail down.
func (fx *effects) confetti(n int, x, y, vx, vy float32) {
	for range n {
		c := vivid(random(0, 1))
		fx.add(particle{
			x: x + random(-1, 1), y: y, vx: vx * random(0.3, 1.1), vy: vy * random(0.4, 1.1),
			gravity: 0.016, drag: 0.06, sway: 0.12, life: int(random(70, 130)),
			chars: []rune("*'~,*'~,*'~,"), colors: []gp.Color{mix(c, white, 0.4), c, c, mix(c, nightColor, 0.6)}, z: fxZ,
		})
	}
}

// note adds a note that rises from a dancer.
func (fx *effects) note(x, y float32, color gp.Color) {
	fx.add(particle{
		x: x, y: y, vx: random(-0.12, 0.12), vy: random(-0.2, -0.13), sway: 0.1, life: int(random(26, 42)),
		chars:  []rune{gp.Rand([]rune("♪♫"))},
		colors: []gp.Color{white, mix(color, white, 0.3), color, mix(color, nightColor, 0.75)}, z: fxZ,
	})
}
