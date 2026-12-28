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

// Package particles has ready-made particles and emitters for particle effects. Show them with a
// [ghostplay.ParticleSprite].
package particles

import (
	"fmt"
	"math"

	"github.com/nivanov/ghostplay"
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

// ConfettiOptions has the settings of a [ConfettiParticle]. All of them except Z are required.
type ConfettiOptions struct {
	// MaxAge is how many frames a particle is visible.
	MaxAge int

	// Colors are the colors to pick from. Each particle gets one of them at random.
	Colors []ghostplay.Color

	// BgFg is the color that a particle fades out to, usually the background color of the scene.
	BgFg ghostplay.Color

	// Char returns the character for the given age, which is from 1 to MaxAge. It is called on each
	// frame, so it can also return a random one.
	Char func(age int) rune

	// Z is the z-index.
	Z int
}

func (o ConfettiOptions) check() {
	if o.MaxAge <= 0 {
		panic(fmt.Sprintf("particles: maximum age of confetti must be > 0: %d", o.MaxAge))
	}
	if len(o.Colors) == 0 {
		panic("particles: confetti needs at least one color")
	}
	if o.Char == nil {
		panic("particles: confetti needs a Char function")
	}
}

// ConfettiParticle is a piece of confetti. It flies away from its initial position, slows down and
// fades out. [ConfettiEmitter] creates these particles.
type ConfettiParticle struct {
	opts         ConfettiOptions
	x, y         int               // Initial position.
	distX, distY float32           // How far it would fly without slowing down.
	partX, partY float32           // How much of distX and distY is done, from 0 to 1.
	colors       []ghostplay.Color // By age, starting from 1.
	age          int
}

// The speed of a particle as a part of its initial speed, by partX and partY.
var (
	speedX = ghostplay.LagrangePoly([][2]float32{{0, 1}, {0.25, 0.5}, {1, 0.3}})
	speedY = ghostplay.LagrangePoly([][2]float32{{0, 1}, {0.25, 0.4}, {1, 0.2}})
)

// NewConfettiParticle returns a particle that starts at (x, y). dx and dy are its initial speed in
// characters per frame. It panics if the options are invalid.
func NewConfettiParticle(x, y int, dx, dy float32, opts ConfettiOptions) *ConfettiParticle {
	opts.check()
	return &ConfettiParticle{
		opts:   opts,
		x:      x,
		y:      y,
		distX:  dx * float32(opts.MaxAge),
		distY:  dy * float32(opts.MaxAge),
		colors: ghostplay.ColorGradient(ghostplay.Rand(opts.Colors), opts.BgFg, opts.MaxAge),
	}
}

// Update implements [ghostplay.Particle].
func (p *ConfettiParticle) Update(ghostplay.SceneObjectContext) {
	p.age++
	p.partX += speedX(p.partX) / float32(p.opts.MaxAge)
	p.partY += speedY(p.partY) / float32(p.opts.MaxAge)
}

// X implements [ghostplay.Particle].
func (p *ConfettiParticle) X() int { return p.x + round(p.distX*p.partX) }

// Y implements [ghostplay.Particle].
func (p *ConfettiParticle) Y() int { return p.y + round(p.distY*p.partY) }

// Z implements [ghostplay.Particle].
func (p *ConfettiParticle) Z() int { return p.opts.Z }

// Pixel implements [ghostplay.Particle].
func (p *ConfettiParticle) Pixel() ghostplay.Pixel {
	age := min(max(p.age, 1), p.opts.MaxAge)
	return ghostplay.NewPixel(p.opts.Char(age), p.colors[age-1])
}

// IsAlive implements [ghostplay.Particle].
func (p *ConfettiParticle) IsAlive() bool { return p.age < p.opts.MaxAge }

func round(f float32) int { return int(math.Floor(float64(f) + 0.5)) }
