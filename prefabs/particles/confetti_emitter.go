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

const (
	emitFrames = 15   // How many frames the emission takes.
	maxSpeedX  = 1.75 // In characters per frame.
	maxSpeedY  = 1
)

// ConfettiEmitter emits confetti that flies from one position in all directions, for example when
// the player scores. It emits particles for 15 frames and then stops until Reset is called. Like
// all emitters, it is paused at first:
//
//	em := particles.NewConfettiEmitter(func() (x, y int) {
//		return score.Rect().CenterX(), score.Rect().CenterY()
//	}, 10, particles.ConfettiOptions{
//		MaxAge: 15,
//		Colors: ghostplay.ColorsX11Reds,
//		BgFg:   ghostplay.ColorBlack,
//		Char:   func(int) rune { return ghostplay.Rand([]rune("oO0Xx")) },
//	})
//	spr := ghostplay.NewParticleSprite([]ghostplay.ParticleEmitter{em}, ghostplay.ParticleSpriteOptions{})
//
//	// When the player scores:
//	spr.Reset()
//	spr.Resume()
type ConfettiEmitter struct {
	ghostplay.BaseParticleEmitter
	pos     func() (x, y int)
	genSize int
	opts    ConfettiOptions
	age     int
}

// NewConfettiEmitter returns a paused emitter with a random ID that emits genSize particles on each
// frame. pos returns the position where a new particle starts, and is called for each of them. It
// panics if pos is nil, genSize is not positive or the options are invalid.
func NewConfettiEmitter(pos func() (x, y int), genSize int, opts ConfettiOptions) *ConfettiEmitter {
	if pos == nil {
		panic("particles: confetti emitter needs a position function")
	}
	if genSize <= 0 {
		panic(fmt.Sprintf("particles: number of confetti particles per frame must be > 0: %d", genSize))
	}
	opts.check()
	return &ConfettiEmitter{
		BaseParticleEmitter: ghostplay.NewBaseParticleEmitter(""),
		pos:                 pos,
		genSize:             genSize,
		opts:                opts,
	}
}

// Reset implements [ghostplay.ParticleEmitter]. The emission can then start again.
func (e *ConfettiEmitter) Reset() { e.age = 0 }

// Emit implements [ghostplay.ParticleEmitter].
func (e *ConfettiEmitter) Emit(ghostplay.BaseContext) []ghostplay.Particle {
	if e.IsPaused() || e.age == emitFrames {
		return nil
	}
	e.age++
	ps := make([]ghostplay.Particle, e.genSize)
	for i := range ps {
		x, y := e.pos()
		dx, dy := ghostplay.RandFloat(-maxSpeedX, maxSpeedX), ghostplay.RandFloat(-maxSpeedY, maxSpeedY)
		ps[i] = NewConfettiParticle(x, y, dx, dy, e.opts)
	}
	return ps
}
