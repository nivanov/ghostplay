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
	"math"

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

// WallAction is what a particle does when it gets to a wall. See [Effects.SetWall].
type WallAction uint8

const (
	// PassWall lets the particle fly through walls.
	PassWall WallAction = iota

	// EndAtWall ends the particle at a wall.
	EndAtWall

	// BounceOffWall lets the particle bounce off walls. It loses speed each time.
	BounceOffWall
)

// Particle describes one moving character, for [Effects.Add] and the other methods that add particles. Life,
// Chars and Colors are required.
type Particle struct {
	// X and Y are the position in the scene where it starts.
	X, Y float32

	// VX and VY are the speed in columns and rows per frame.
	VX, VY float32

	// Gravity is added to VY on each frame. It can be negative, for example for smoke.
	Gravity float32

	// Drag is the part of the speed that is lost on each frame.
	Drag float32

	// Sway is how far the particle swings to the sides, for example for leaves and snow.
	Sway float32

	// Life is the number of frames for which it lives.
	Life int

	// Chars are the characters that it shows during its life, one after the other.
	Chars string

	// Colors are the colors that it goes through during its life. See [shaders.Gradient].
	Colors []gp.Color

	// Z is the z-index.
	Z int

	// Wall is what it does at a wall.
	Wall WallAction

	// OnEnd is called with its position at the end of its life, also if a wall ends it. It isn't called for
	// particles that are deleted by [Effects.Clear]. Can be nil.
	OnEnd func(x, y float32)
}

func (p *Particle) check() {
	if p.Life <= 0 || p.Chars == "" || len(p.Colors) == 0 {
		panic(fmt.Sprintf("particles: particle needs a life, characters and colors: %d, %q, %v", p.Life, p.Chars, p.Colors))
	}
}

// LiveParticle is a [Particle] that flies. [Effects.Add] returns it.
type LiveParticle struct {
	spec  Particle // With the current position and speed.
	fx    *Effects
	round int // Round of fx in which it was added.
	chars []rune
	age   int
	phase float32 // Of the swinging.
}

// Update implements [gp.Particle].
func (p *LiveParticle) Update(gp.SceneObjectContext) {
	s := &p.spec
	p.age++
	s.VY += s.Gravity
	s.VX *= 1 - s.Drag
	s.VY *= 1 - s.Drag
	x := s.X + (s.VX + s.Sway*sin(float32(p.age)*0.25+p.phase))
	y := s.Y + s.VY
	switch {
	case s.Wall == EndAtWall && p.fx.isWall(x, y):
		p.age = s.Life // It stays in front of the wall.
	case s.Wall == BounceOffWall:
		if p.fx.isWall(x, s.Y) {
			x, s.VX = s.X, s.VX*-0.5
		}
		if p.fx.isWall(x, y) {
			y, s.VY, s.VX = s.Y, s.VY*-0.4, s.VX*0.6
		}
		s.X, s.Y = x, y
	default:
		s.X, s.Y = x, y
	}
	if p.age == s.Life && s.OnEnd != nil && p.round == p.fx.round {
		s.OnEnd(s.X, s.Y)
	}
}

// X implements [gp.Particle].
func (p *LiveParticle) X() int { return floor(p.spec.X) }

// Y implements [gp.Particle].
func (p *LiveParticle) Y() int { return floor(p.spec.Y) }

// Z implements [gp.Particle].
func (p *LiveParticle) Z() int { return p.spec.Z }

// Pixel implements [gp.Particle].
func (p *LiveParticle) Pixel() gp.Pixel {
	if !p.IsAlive() {
		return gp.XRayPixel
	}
	age := max(p.age-1, 0)
	ch := p.chars[age*len(p.chars)/p.spec.Life]
	if p.fx.glyph != nil {
		var ok bool
		if ch, ok = p.fx.glyph(ch, p.spec.X, p.spec.Y); !ok {
			return gp.XRayPixel
		}
	}
	return gp.NewPixel(ch, shaders.Gradient(p.spec.Colors, float32(age)/float32(p.spec.Life)))
}

// Pos returns the exact position in the scene.
func (p *LiveParticle) Pos() (x, y float32) { return p.spec.X, p.spec.Y }

// Push adds to the speed in columns and rows per frame, for example in the wind.
func (p *LiveParticle) Push(vx, vy float32) {
	p.spec.VX += vx
	p.spec.VY += vy
}

// IsAlive implements [gp.Particle].
func (p *LiveParticle) IsAlive() bool { return p.age < p.spec.Life && p.round == p.fx.round }

func sin(x float32) float32 { return float32(math.Sin(float64(x))) }
func cos(x float32) float32 { return float32(math.Cos(float64(x))) }
func floor(x float32) int   { return int(math.Floor(float64(x))) }
