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

// Particle is one moving pixel of a particle effect, such as an explosion or confetti.
//
// An effect has three parts. A [ParticleEmitter] creates particles, each particle moves and changes
// by itself, and a [ParticleSprite] with one or more emitters updates and draws the particles. A type
// of particle can be used by several emitters.
//
// This particle falls down for 20 frames:
//
//	type drop struct{ x, y, age int }
//
//	func (d *drop) Update(ghostplay.SceneObjectContext) { d.y++; d.age++ }
//	func (d *drop) X() int                              { return d.x }
//	func (d *drop) Y() int                              { return d.y }
//	func (d *drop) Z() int                              { return 1 }
//	func (d *drop) Pixel() ghostplay.Pixel              { return ghostplay.NewPixel('|', ghostplay.ColorBlue1) }
//	func (d *drop) IsAlive() bool                       { return d.age < 20 }
type Particle interface {
	// Update is called on each frame, also on the one when the particle was emitted. ctx is the
	// context of the sprite.
	Update(ctx SceneObjectContext)

	// X returns the current x-coordinate in the scene.
	X() int

	// Y returns the current y-coordinate in the scene.
	Y() int

	// Z returns the current z-index.
	Z() int

	// Pixel returns the pixel to draw. The sprite calls it once on each frame on which it is drawn.
	Pixel() Pixel

	// IsAlive reports whether the particle is still needed. The sprite checks it on each frame
	// before Update, and drops a dead particle. So a particle that dies in Update is still drawn on
	// that frame.
	IsAlive() bool
}
