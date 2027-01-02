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

// lookShaders returns the shaders that show the flashes, waves and shaking of fx. There are no other lights. The
// particles shine by themselves, and the score and dialogs are left out.
func lookShaders(fx *particles.Effects) []gp.Shader {
	isHUD := func(zpx gp.ZPixel, _, _ int) bool { return zpx.Z >= hudZ }
	return []gp.Shader{
		shaders.NewLightShader(shaders.LightOptions{
			Ambient: shaders.RGB{R: 1, G: 1, B: 1},
			Lights:  fx.AddFlashes,
			Every:   lightTicks,
			Skip:    isHUD,
			Glows:   func(zpx gp.ZPixel, _, _ int) bool { return zpx.Z == fxZ },
		}),
		shaders.NewWaveShader(shaders.WaveOptions{Waves: fx.Waves(), Skip: isHUD}),
	}
}

func sin(x float32) float32  { return float32(math.Sin(float64(x))) }
func sqrt(x float32) float32 { return float32(math.Sqrt(float64(x))) }
func floor(x float32) int    { return int(math.Floor(float64(x))) }
