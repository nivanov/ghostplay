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

package shaders

import (
	"fmt"
	"iter"
	"slices"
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

// wave is a ring that grows around a point.
type wave struct {
	x, y, radius float32 // The radius is the one at the end.
	light        RGB
	push         float32
	age, life    int
}

// Waves has the shock waves and the shaking of a scene, which a [WaveShader] shows. Call [Waves.Update] once
// on each frame. The zero value is ready to use.
type Waves struct {
	waves []wave
	shake int // Frames for which the picture still shakes.
	tick  int
}

// Add adds a ring of light that grows to the given radius in life frames. Both the radius and push are in
// columns. push is how far the ring moves what is behind it, and can be 0. It panics if life is not positive.
func (w *Waves) Add(x, y, radius float32, light RGB, push float32, life int) {
	if life <= 0 {
		panic(fmt.Sprintf("shaders: life of a wave must be > 0: %d", life))
	}
	w.waves = append(w.waves, wave{x: x, y: y, radius: radius, light: light, push: push, life: life})
}

// Shake lets the picture shake for some frames. If it already shakes for longer, nothing changes.
func (w *Waves) Shake(frames int) { w.shake = max(w.shake, frames) }

// Update makes the waves and the shaking older by one frame.
func (w *Waves) Update() {
	w.tick++
	w.shake = max(w.shake-1, 0)
	for i := range w.waves {
		w.waves[i].age++
	}
	w.waves = slices.DeleteFunc(w.waves, func(w wave) bool { return w.age >= w.life })
}

// LimitShake ends the shaking after at most the given number of frames. 0 ends it at once.
func (w *Waves) LimitShake(frames int) { w.shake = min(w.shake, max(frames, 0)) }

// IsShaking reports whether the picture shakes.
func (w *Waves) IsShaking() bool { return w.shake > 0 }

// Len returns the number of waves.
func (w *Waves) Len() int { return len(w.waves) }

// Wave is the state of a wave in the current frame. See [Waves.All].
type Wave struct {
	// X and Y are the center.
	X, Y float32

	// Front is how far the ring is from the center, in columns.
	Front float32

	// Push is how far the ring moves what is behind it now, in columns. It gets weaker with time.
	Push float32

	// Light is the light of the ring now.
	Light RGB
}

// state returns where the ring is now, and its strength, which goes from 1 to 0.
func (w *wave) state() (front, strength float32) {
	strength = 1 - float32(w.age+1)/float32(w.life)
	return w.radius * (1 - strength*strength), strength // It slows down.
}

// All iterates over the waves, for example to let them blow leaves away.
func (w *Waves) All() iter.Seq[Wave] {
	return func(yield func(Wave) bool) {
		for i := range w.waves {
			v := &w.waves[i]
			front, strength := v.state()
			if !yield(Wave{X: v.x, Y: v.y, Front: front, Push: v.push * strength, Light: v.light.Scale(strength)}) {
				return
			}
		}
	}
}

// At returns how far the waves and the shaking move the character at a position of the scene, in columns and
// rows, and the light that they add to it. It is for shaders that do more than a [WaveShader].
func (w *Waves) At(x, y int) (dx, dy float32, light RGB) {
	if w.shake > 0 {
		dx = float32(floor(3*Hash(y, w.tick/2))-1) * min(1, float32(w.shake)/4)
	}
	for i := range w.waves {
		v := &w.waves[i]
		r, strength := v.state()
		px, py := float32(x)+0.5-v.x, (float32(y)+0.5-v.y)*2
		d := sqrt(px*px + py*py)
		edge := 1 - max(d-r, r-d)/waveWidth
		if edge <= 0 || d == 0 {
			continue
		}
		edge *= strength
		light = light.Add(v.light.Scale(edge))
		dx += v.push * edge * px / d
		dy += v.push * edge * py / d / 2
	}
	return dx, dy, light
}

// Clear deletes the waves and ends the shaking.
func (w *Waves) Clear() { w.waves, w.shake = nil, 0 }
