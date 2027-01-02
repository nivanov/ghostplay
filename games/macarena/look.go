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

	gp "github.com/nivanov/ghostplay"
	"github.com/nivanov/ghostplay/prefabs/particles"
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

// lookShaders returns the shaders that light a scene and show the waves of fx. lamps adds the lights of the
// scene. The particles shine by themselves, and the texts are left out.
func lookShaders(fx *particles.Effects, lamps func(m *shaders.LightMap)) []gp.Shader {
	isHUD := func(zpx gp.ZPixel, _, _ int) bool { return zpx.Z >= hudZ }
	return []gp.Shader{
		shaders.NewLightShader(shaders.LightOptions{
			Ambient: shaders.RGB{R: 1, G: 1, B: 1},
			Lights: func(m *shaders.LightMap) {
				lamps(m)
				fx.AddFlashes(m)
			},
			Every: lightTicks,
			Skip:  isHUD,
			Glows: func(zpx gp.ZPixel, _, _ int) bool { return zpx.Z == fxZ },
		}),
		shaders.NewWaveShader(shaders.WaveOptions{Waves: fx.Waves(), Skip: isHUD}),
	}
}

// confetti adds n pieces of confetti that start at x, y with up to the given speed.
func confetti(fx *particles.Effects, n int, x, y, vx, vy float32) {
	for range n {
		c := vivid(gp.RandFloat(0, 1))
		fx.Add(particles.Particle{
			X: x + gp.RandFloat(-1, 1), Y: y, VX: vx * gp.RandFloat(0.3, 1.1), VY: vy * gp.RandFloat(0.4, 1.1),
			Gravity: 0.016, Drag: 0.06, Sway: 0.12, Life: int(gp.RandFloat(70, 130)), Chars: "*'~,*'~,*'~,",
			Colors: []gp.Color{shaders.Mix(c, white, 0.4), c, c, shaders.Mix(c, nightColor, 0.6)}, Z: fxZ,
		})
	}
}

// note adds a note that rises from x, y.
func note(fx *particles.Effects, x, y float32, color gp.Color) {
	fx.Add(particles.Particle{
		X: x, Y: y, VX: gp.RandFloat(-0.12, 0.12), VY: gp.RandFloat(-0.2, -0.13), Sway: 0.1,
		Life:   int(gp.RandFloat(26, 42)),
		Chars:  string(gp.Rand([]rune("♪♫"))),
		Colors: []gp.Color{white, shaders.Mix(color, white, 0.3), color, shaders.Mix(color, nightColor, 0.75)}, Z: fxZ,
	})
}

func sin(x float32) float32  { return float32(math.Sin(float64(x))) }
func cos(x float32) float32  { return float32(math.Cos(float64(x))) }
func sqrt(x float32) float32 { return float32(math.Sqrt(float64(x))) }
func floor(x float32) int    { return int(math.Floor(float64(x))) }
