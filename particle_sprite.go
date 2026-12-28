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

package ghostplay

import "slices"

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

// ParticleSpriteOptions has the settings of a [ParticleSprite]. All of them are optional.
type ParticleSpriteOptions struct {
	ID         string // Random if empty.
	Collidable bool   // Whether the sprite has a collision shape, which is its Rect.
	Shaders    []Shader
	Tags       []string

	// OnStart is called on the frame when the first particles are emitted, and again each time the
	// effect starts after it has ended.
	OnStart func(ctx SceneObjectContext)

	// OnEnd is called each time the effect ends, on the first frame without live particles.
	OnEnd func(ctx SceneObjectContext)
}

// ParticleSprite is a sprite that shows a particle effect. See [Particle] for how the parts of an
// effect work together. Create it with [NewParticleSprite].
//
// Emitters that embed [BaseParticleEmitter] are paused at first. To play the effect from the
// beginning, for example when the player presses a key:
//
//	spr.Reset()
//	spr.Resume()
//
// The position, size and z-index of the sprite come from its particles, so they can't be set.
type ParticleSprite struct {
	BaseSceneObject
	emitters  []ParticleEmitter
	opts      ParticleSpriteOptions
	particles []Particle
	rect      Rect
	z         int
}

// NewParticleSprite returns a sprite that shows the particles of the given emitters. It panics if
// there are no emitters or the ID is invalid. See [NewBaseSceneObject].
func NewParticleSprite(emitters []ParticleEmitter, opts ParticleSpriteOptions) *ParticleSprite {
	if len(emitters) == 0 {
		panic("ghostplay: particle sprite needs at least one emitter")
	}
	return &ParticleSprite{
		BaseSceneObject: NewBaseSceneObject(opts.ID, opts.Tags...),
		emitters:        slices.Clone(emitters),
		opts:            opts,
	}
}

// SetOnStart sets the OnStart option. It can be nil.
func (s *ParticleSprite) SetOnStart(f func(ctx SceneObjectContext)) { s.opts.OnStart = f }

// SetOnEnd sets the OnEnd option. It can be nil.
func (s *ParticleSprite) SetOnEnd(f func(ctx SceneObjectContext)) { s.opts.OnEnd = f }

// Reset sets all emitters back to their initial state. It doesn't pause or resume them, and the
// particles that were already emitted stay.
func (s *ParticleSprite) Reset() {
	for _, em := range s.emitters {
		em.Reset()
	}
}

// Pause pauses all emitters. The particles that were already emitted stay and still move.
func (s *ParticleSprite) Pause() {
	for _, em := range s.emitters {
		em.Pause()
	}
}

// Resume resumes all emitters. To start from the beginning, call [ParticleSprite.Reset] first.
func (s *ParticleSprite) Resume() {
	for _, em := range s.emitters {
		em.Resume()
	}
}

// Toggle resumes the emitters that are paused and pauses the others.
func (s *ParticleSprite) Toggle() {
	for _, em := range s.emitters {
		em.Toggle()
	}
}

// IsPaused reports whether all emitters are paused.
func (s *ParticleSprite) IsPaused() bool {
	return !slices.ContainsFunc(s.emitters, func(em ParticleEmitter) bool { return !em.IsPaused() })
}

// HasLiveParticles reports whether the effect had any particles left at the last Update.
func (s *ParticleSprite) HasLiveParticles() bool { return len(s.particles) > 0 }

// Rect implements [SceneObject]. It is the smallest rectangle that contains all particles, or an
// empty one at (0, 0) if there are none.
func (s *ParticleSprite) Rect() Rect { return s.rect }

// Z implements [SceneObject]. It is the lowest z-index of the particles, or 0 if there are none.
func (s *ParticleSprite) Z() int { return s.z }

// CollisionRect implements [SceneObject].
func (s *ParticleSprite) CollisionRect() (Rect, bool) { return s.rect, s.opts.Collidable }

// Shaders implements [SceneObject].
func (s *ParticleSprite) Shaders() []Shader { return s.opts.Shaders }

// Update implements [SceneObject]. It drops dead particles, adds the new ones from the emitters and
// updates all of them.
func (s *ParticleSprite) Update(ctx SceneObjectContext) {
	wasActive := s.HasLiveParticles()
	s.particles = slices.DeleteFunc(s.particles, func(p Particle) bool { return !p.IsAlive() })
	for _, em := range s.emitters {
		s.particles = append(s.particles, em.Emit(ctx)...)
	}

	s.rect, s.z = Rect{}, 0
	for i, p := range s.particles {
		p.Update(ctx)
		s.rect = s.rect.Union(NewRect(p.X(), p.Y(), Dim{1, 1}))
		if i == 0 || p.Z() < s.z {
			s.z = p.Z()
		}
	}

	callback := s.opts.OnStart
	if wasActive {
		callback = s.opts.OnEnd
	}
	if s.HasLiveParticles() != wasActive && callback != nil {
		callback(ctx)
	}
}

// Render implements [SceneObject]. It draws the particles.
func (s *ParticleSprite) Render(ctx SceneObjectContext) {
	for _, p := range s.particles {
		ctx.Canvas().DrawPixel(p.Pixel(), p.X(), p.Y(), p.Z())
	}
}
