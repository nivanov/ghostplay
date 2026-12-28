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

// ParticleEmitter creates the particles of a particle effect. See [Particle] for how the parts of an
// effect work together.
//
// To make one, embed [BaseParticleEmitter] and define Emit, and also Reset if the emitter has a
// state. This one emits a particle on each of the first 10 frames:
//
//	type rain struct {
//		ghostplay.BaseParticleEmitter
//		age int
//	}
//
//	func (r *rain) Reset() { r.age = 0 }
//	func (r *rain) Emit(ghostplay.BaseContext) []ghostplay.Particle {
//		if r.IsPaused() || r.age == 10 {
//			return nil
//		}
//		r.age++
//		return []ghostplay.Particle{&drop{x: r.age}}
//	}
//
//	em := &rain{BaseParticleEmitter: ghostplay.NewBaseParticleEmitter("rain")}
type ParticleEmitter interface {
	Asset

	// ID returns the unique ID.
	ID() string

	// Reset sets the emitter back to its initial state. It doesn't pause or resume it.
	Reset()

	// Pause stops the emission. Particles that were already emitted are not affected.
	Pause()

	// Resume continues the emission. To start from the beginning, call Reset first.
	Resume()

	// Toggle resumes the emission if it is paused, and pauses it otherwise.
	Toggle()

	// IsPaused reports whether the emission is paused.
	IsPaused() bool

	// Emit returns the new particles for the current frame, which can be none. The sprite calls it
	// on each frame, also when the emitter is paused, so Emit has to check IsPaused.
	Emit(ctx BaseContext) []Particle
}

// BaseParticleEmitter has all methods of [ParticleEmitter] except Emit, and is embedded in the types
// of emitters. It is paused until Resume is called. Create it with [NewBaseParticleEmitter].
type BaseParticleEmitter struct {
	GameObject
	active bool
}

// NewBaseParticleEmitter returns a paused emitter with the given ID and tags. If id is empty, the
// emitter gets a random one.
func NewBaseParticleEmitter(id string, tags ...string) BaseParticleEmitter {
	return BaseParticleEmitter{GameObject: NewGameObject(id, tags...)}
}

// Origin implements [Asset].
func (e *BaseParticleEmitter) Origin() string { return codeOrigin }

// Reset does nothing.
func (e *BaseParticleEmitter) Reset() {}

// Pause implements [ParticleEmitter].
func (e *BaseParticleEmitter) Pause() { e.active = false }

// Resume implements [ParticleEmitter].
func (e *BaseParticleEmitter) Resume() { e.active = true }

// Toggle implements [ParticleEmitter].
func (e *BaseParticleEmitter) Toggle() { e.active = !e.active }

// IsPaused implements [ParticleEmitter].
func (e *BaseParticleEmitter) IsPaused() bool { return !e.active }
