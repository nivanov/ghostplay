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

package particles

import (
	"fmt"
	"iter"
	"math"
	"slices"

	gp "github.com/nivanov/ghostplay"
	"github.com/nivanov/ghostplay/prefabs/shaders"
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

// flash is a light that goes out by itself.
type flash struct {
	x, y, radius float32
	light        shaders.RGB
	age, life    int
}

// Effects has the particles, flashes, waves and the shaking of a scene. It is the emitter of a
// [gp.ParticleSprite], which [Effects.NewSprite] returns. The flashes and waves need shaders:
//
//	effects := particles.NewEffects()
//	isHUD := func(zpx gp.ZPixel, _, _ int) bool { return zpx.Z >= hudZ }
//	light := shaders.NewLightShader(shaders.LightOptions{
//		Ambient: shaders.RGB{R: 0.8, G: 0.8, B: 0.86},
//		Lights:  effects.AddFlashes, // Or a function that also adds other lights.
//		Skip:    isHUD,
//	})
//	waves := shaders.NewWaveShader(shaders.WaveOptions{Waves: effects.Waves(), Skip: isHUD})
//
//	objs := []gp.SceneObject{
//		gp.NewUpdateSprite(func(gp.SceneObjectContext) { effects.Update() }),
//		effects.NewSprite("particles"),
//		gp.NewOffScreenSprite("shaders", []gp.Shader{light, waves}),
//	}
//
//	// When something explodes at x, y:
//	orange := shaders.RGB{R: 1, G: 0.5, B: 0.1}
//	effects.Flash(x, y, 40, orange, 12)
//	effects.Wave(x, y, 50, orange, 2, 18)
//	effects.Shake(8)
//	effects.Burst(30, 0.6, particles.Particle{
//		X: x, Y: y, Gravity: 0.02, Life: 26, Chars: "@*+.", Colors: []gp.Color{gp.ColorWhite, gp.ColorRed}, Z: 5,
//	})
//
// Positions are in characters of the scene, and can be between two of them. A row is as high as two columns
// are wide, so bursts and lights look round.
//
// Call [Effects.Update] once on each frame. Create it with [NewEffects].
type Effects struct {
	gp.BaseParticleEmitter
	wall    func(x, y int) bool
	glyph   func(ch rune, x, y float32) (rune, bool)
	tick    int
	round   int           // Changes when all effects are deleted.
	queue   []gp.Particle // For the next frame.
	flashes []flash
	waves   shaders.Waves
}

// NewEffects returns effects that are not paused.
func NewEffects() *Effects {
	e := &Effects{BaseParticleEmitter: gp.NewBaseParticleEmitter("")}
	e.Resume()
	return e
}

// NewSprite returns a sprite that shows the particles. It has a random ID if id is empty. Use only one for
// each Effects.
func (e *Effects) NewSprite(id string) *gp.ParticleSprite {
	return gp.NewParticleSprite([]gp.ParticleEmitter{e}, gp.ParticleSpriteOptions{ID: id})
}

// SetWall sets the function that reports whether there is a wall at a position in the scene. It is for
// particles with a [WallAction]. Without it, or if it is nil, there are no walls.
func (e *Effects) SetWall(isWall func(x, y int) bool) { e.wall = isWall }

// SetGlyph sets a function that gets the character of each particle before it is drawn, with the exact position
// in the scene. It returns the character to draw, or false to hide the particle. Use it for particles that are
// behind something, or for block characters that move in smaller steps than a whole character. It can be nil.
func (e *Effects) SetGlyph(glyph func(ch rune, x, y float32) (rune, bool)) { e.glyph = glyph }

func (e *Effects) isWall(x, y float32) bool { return e.wall != nil && e.wall(floor(x), floor(y)) }

// Emit implements [gp.ParticleEmitter]. While the emitter is paused, new particles wait.
func (e *Effects) Emit(gp.BaseContext) []gp.Particle {
	if e.IsPaused() {
		return nil
	}
	ps := e.queue
	e.queue = nil
	return ps
}

// Update makes flashes, waves and the shaking older by one frame. The sprite updates the particles.
func (e *Effects) Update() {
	e.tick++
	e.waves.Update()
	for i := range e.flashes {
		e.flashes[i].age++
	}
	e.flashes = slices.DeleteFunc(e.flashes, func(f flash) bool { return f.age >= f.life })
}

// Tick returns how often Update was called. It is a clock for other animations of the scene.
func (e *Effects) Tick() int { return e.tick }

// Clear deletes all effects, also the particles that already fly. The tick stays.
func (e *Effects) Clear() {
	e.round++
	e.queue, e.flashes = nil, nil
	e.waves.Clear()
}

// Add adds a particle, which appears on the next frame. It panics if the particle has no life, characters or
// colors. The result is only needed to follow or push the particle.
func (e *Effects) Add(p Particle) *LiveParticle {
	p.check()
	live := &LiveParticle{spec: p, fx: e, round: e.round, chars: []rune(p.Chars), phase: gp.RandFloat(0, 2*math.Pi)}
	e.queue = append(e.queue, live)
	return live
}

// AddAtMost calls add, which adds particles to e, keeps only the first n of them and returns those. It is for
// games that limit how many particles there are:
//
//	live = slices.DeleteFunc(live, func(p *particles.LiveParticle) bool { return !p.IsAlive() })
//	live = append(live, effects.AddAtMost(maxParticles-len(live), func() { effects.Burst(40, 0.5, spark) })...)
func (e *Effects) AddAtMost(n int, add func()) []*LiveParticle {
	old := len(e.queue)
	add()
	e.queue = e.queue[:min(old+max(n, 0), len(e.queue))]
	live := make([]*LiveParticle, 0, len(e.queue)-old)
	for _, p := range e.queue[old:] {
		live = append(live, p.(*LiveParticle))
	}
	return live
}

// Burst adds n particles like p that fly from its position in all directions, with up to the given speed in
// rows per frame. The speed of p is added to it. They live for different times, from half the life of p to
// all of it.
func (e *Effects) Burst(n int, speed float32, p Particle) {
	p.check()
	vx, vy, life := p.VX, p.VY, float32(p.Life)
	for range n {
		angle, v := gp.RandFloat(0, 2*math.Pi), speed*gp.RandFloat(0.25, 1)
		p.VX, p.VY = vx+2*v*cos(angle), vy+v*sin(angle)
		p.Life = max(int(life*gp.RandFloat(0.5, 1)), 2)
		e.Add(p)
	}
}

// Gather adds n particles like p that fly to its position from all sides, and get there at the end of their
// life. They start at different distances, up to dist in rows. Gravity and drag should be 0.
func (e *Effects) Gather(n int, dist float32, p Particle) {
	p.check()
	x, y, life := p.X, p.Y, float32(p.Life)
	for range n {
		angle, d := gp.RandFloat(0, 2*math.Pi), dist*gp.RandFloat(0.5, 1)
		p.X, p.Y = x+2*d*cos(angle), y+d*sin(angle)
		p.VX, p.VY = (x-p.X)/life, (y-p.Y)/life
		e.Add(p)
	}
}

// Sparkle adds a star that twinkles once.
func (e *Effects) Sparkle(x, y float32, colors []gp.Color, z int) {
	e.Add(Particle{X: x, Y: y, VY: -0.04, Life: 14, Chars: ".+*+.", Colors: colors, Z: z})
}

// Firework adds a rocket that starts at a position and explodes in a random color after a while. rocket has
// the colors of the rocket.
func (e *Effects) Firework(x, y float32, rocket []gp.Color, z int) {
	c := gp.ColorFromHSB(gp.RandFloat(0, 1), 0.8, 1)
	e.Add(Particle{
		X: x, Y: y, VX: gp.RandFloat(-0.15, 0.15), VY: gp.RandFloat(-1.1, -0.8), Drag: 0.02, Life: int(gp.RandFloat(16, 26)),
		Chars: "|", Colors: rocket, Z: z,
		OnEnd: func(x, y float32) {
			e.Flash(x, y, 36, shaders.ToRGB(c).Scale(0.9), 14)
			e.Burst(46, 0.55, Particle{
				X: x, Y: y, Gravity: 0.008, Drag: 0.05, Life: 44, Chars: "@**++..",
				Colors: []gp.Color{gp.ColorWhite, c, c, c.Darker(0.8)}, Z: z,
			})
		},
	})
}

// Flash adds a round light that goes out in life frames. The radius is in columns. It panics if life is not
// positive.
func (e *Effects) Flash(x, y, radius float32, light shaders.RGB, life int) {
	if life <= 0 {
		panic(fmt.Sprintf("particles: life of a flash must be > 0: %d", life))
	}
	e.flashes = append(e.flashes, flash{x: x, y: y, radius: radius, light: light, life: life})
}

// NumFlashes returns the number of flashes.
func (e *Effects) NumFlashes() int { return len(e.flashes) }

// Flash is the state of a flash in the current frame. See [Effects.Flashes].
type Flash struct {
	// X and Y are the center.
	X, Y float32

	// Radius is in columns.
	Radius float32

	// Light is the light at the center now.
	Light shaders.RGB
}

// Flashes iterates over the flashes, for games whose lights have shadows. Others call [Effects.AddFlashes].
func (e *Effects) Flashes() iter.Seq[Flash] {
	return func(yield func(Flash) bool) {
		for _, f := range e.flashes {
			if !yield(Flash{X: f.x, Y: f.y, Radius: f.radius, Light: f.light.Scale(1 - float32(f.age)/float32(f.life))}) {
				return
			}
		}
	}
}

// Wave adds a shock wave. See [shaders.Waves.Add].
func (e *Effects) Wave(x, y, radius float32, light shaders.RGB, push float32, life int) {
	e.waves.Add(x, y, radius, light, push, life)
}

// Shake lets the picture shake for some frames. See [shaders.Waves.Shake].
func (e *Effects) Shake(frames int) { e.waves.Shake(frames) }

// Waves returns the waves and the shaking, for a [shaders.WaveShader].
func (e *Effects) Waves() *shaders.Waves { return &e.waves }

// AddFlashes adds the light of the flashes to a map. Call it in the Lights function of a
// [shaders.LightShader].
func (e *Effects) AddFlashes(m *shaders.LightMap) {
	for f := range e.Flashes() {
		m.Add(f.X, f.Y, f.Radius, f.Light)
	}
}
