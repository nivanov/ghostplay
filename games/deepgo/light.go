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

// addLight adds a round light, which is wider than the one of [shaders.LightMap.Add]. The radius is in columns.
// seen returns how much of the light gets to a character, from 0 to 1. It can be nil.
func addLight(m *shaders.LightMap, x, y, radius float32, light shaders.RGB, seen func(x, y int) float32) {
	a := m.Area()
	if radius <= 0 {
		return
	}
	for py := max(floor(y-radius/2), a.Y); py <= min(floor(y+radius/2), a.YMax()); py++ {
		for px := max(floor(x-radius), a.X); px <= min(floor(x+radius), a.XMax()); px++ {
			dx, dy := float32(px)+0.5-x, (float32(py)+0.5-y)*2
			d := 1 - (dx*dx+dy*dy)/(radius*radius)
			if d <= 0 {
				continue
			}
			f := d * (2 - d)
			if seen != nil {
				f *= seen(px, py)
			}
			m.AddAt(px, py, light.Scale(f))
		}
	}
}

// hash returns a number from 0 to 1 that is always the same for a place.
func hash(x, y int) float32 {
	h := uint32(x)*374761393 + uint32(y)*668265263
	h = (h ^ h>>13) * 1274126177
	return float32((h^h>>16)&0xffff) / 0x10000
}

// noise is like hash, but close places have similar numbers.
func noise(x, y float32) float32 {
	ix, iy := floor(x), floor(y)
	fx, fy := x-float32(ix), y-float32(iy)
	fx, fy = fx*fx*(3-2*fx), fy*fy*(3-2*fy)
	top := hash(ix, iy)*(1-fx) + hash(ix+1, iy)*fx
	bottom := hash(ix, iy+1)*(1-fx) + hash(ix+1, iy+1)*fx
	return top*(1-fy) + bottom*fy
}

func sin(x float32) float32  { return float32(math.Sin(float64(x))) }
func cos(x float32) float32  { return float32(math.Cos(float64(x))) }
func sqrt(x float32) float32 { return float32(math.Sqrt(float64(x))) }
func floor(x float32) int    { return int(math.Floor(float64(x))) }
