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
	"slices"

	gp "github.com/nivanov/ghostplay"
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

// LightMap has the light for each character of an area of the scene. A [LightShader] makes one and passes it
// to a function that adds the lights. To use one without the shader, call [LightMap.Reset] first. The zero
// value has an empty area.
type LightMap struct {
	area  gp.Rect
	px    []RGB // Row by row.
	isLit bool  // Light was added after the last reset.
}

// Reset sets the area, and the same light everywhere.
func (m *LightMap) Reset(area gp.Rect, light RGB) {
	m.area, m.isLit = area, false
	m.px = slices.Grow(m.px[:0], area.Area())[:area.Area()]
	for i := range m.px {
		m.px[i] = light
	}
}

// Area returns the area of the scene that the map covers.
func (m *LightMap) Area() gp.Rect { return m.area }

// At returns the light of a character. It is black outside of the area.
func (m *LightMap) At(x, y int) RGB {
	if !m.area.Contains(x, y) {
		return RGB{}
	}
	return m.px[m.index(x, y)]
}

// AddAt adds light to one character, for lights that aren't round. It does nothing outside of the area.
func (m *LightMap) AddAt(x, y int, light RGB) {
	if m.area.Contains(x, y) {
		i := m.index(x, y)
		m.px[i] = m.px[i].Add(light)
		m.isLit = m.isLit || light != (RGB{})
	}
}

// Add adds a round light, which is the brightest at its center (x, y). The radius is in columns. The center
// can be outside of the area.
func (m *LightMap) Add(x, y, radius float32, light RGB) {
	a := m.area
	for py := max(floor(y-radius/2), a.Y); py <= min(floor(y+radius/2), a.YMax()); py++ {
		for px := max(floor(x-radius), a.X); px <= min(floor(x+radius), a.XMax()); px++ {
			dx, dy := float32(px)+0.5-x, (float32(py)+0.5-y)*2
			if d := 1 - (dx*dx+dy*dy)/(radius*radius); d > 0 {
				i := m.index(px, py)
				m.px[i] = m.px[i].Add(light.Scale(d * d))
				m.isLit = m.isLit || light != (RGB{})
			}
		}
	}
}

func (m *LightMap) index(x, y int) int { return (y-m.area.Y)*m.area.Width() + x - m.area.X }
