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

// Clear deletes the waves and ends the shaking.
func (w *Waves) Clear() { w.waves, w.shake = nil, 0 }
