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

// lightTicks is how often lights and most animations change, in frames.
const lightTicks = 3

// hash returns a number from 0 to 1 that is always the same for a position.
func hash(x, y int) float32 {
	n := uint32(x)*0x9e3779b1 ^ uint32(y)*0x85ebca77
	n = (n ^ n>>15) * 0x2c1b3c6d
	n = (n ^ n>>12) * 0x297a2d39
	return float32((n^n>>15)&0xffff) / 0xffff
}

// noise is like hash, but close positions have similar numbers.
func noise(x, y float32) float32 {
	ix, iy := floor(x), floor(y)
	fx, fy := x-float32(ix), y-float32(iy)
	fx, fy = fx*fx*(3-2*fx), fy*fy*(3-2*fy)
	top := hash(ix, iy)*(1-fx) + hash(ix+1, iy)*fx
	bottom := hash(ix, iy+1)*(1-fx) + hash(ix+1, iy+1)*fx
	return top*(1-fy) + bottom*fy
}

func random(a, b float32) float32 { return gp.RandFloat(a, b) }

// chance returns true with the given probability.
func chance(p float32) bool { return random(0, 1) < p }

func sin(x float32) float32  { return float32(math.Sin(float64(x))) }
func cos(x float32) float32  { return float32(math.Cos(float64(x))) }
func sqrt(x float32) float32 { return float32(math.Sqrt(float64(x))) }
func floor(x float32) int    { return int(math.Floor(float64(x))) }

// irisShader closes the cave in a circle with a glowing edge. When it is closed, it stays closed.
type irisShader struct {
	x, y          float32 // The center in the scene.
	frame, frames int
	isActive      bool
}

const irisEdge = 4 // In columns.

func (s *irisShader) close(x, y float32, frames int) { *s = irisShader{x, y, 0, frames, true} }

// Render implements [gp.Shader].
func (s *irisShader) Render(ctx gp.SceneObjectContext, _ gp.Rect, _ bool) {
	if !s.isActive {
		return
	}
	s.frame = min(s.frame+1, s.frames)
	area := caveRect(ctx.CameraFrame())
	farX := max(s.x-float32(area.X), float32(area.X+area.Width())-s.x)
	farY := 2 * max(s.y-float32(area.Y), float32(area.Y+area.Height())-s.y)
	radius := (1 - float32(s.frame)/float32(s.frames)) * (sqrt(farX*farX+farY*farY) + irisEdge)
	c := ctx.Canvas()
	for x, y := range area.Points() {
		zpx := c.ZPixel(x, y)
		if zpx.Z >= hudZ {
			continue
		}
		dx, dy := float32(x)+0.5-s.x, (float32(y)+0.5-s.y)*2
		switch d := radius - sqrt(dx*dx+dy*dy); {
		case d <= 0:
			c.DrawPixel(bgPx, x, y, zpx.Z)
		case d < irisEdge:
			f := 0.8 * (1 - d/irisEdge)
			bg, _ := zpx.Px.Bg()
			c.DrawPixel(zpx.Px.WithFg(gp.MixColors(zpx.Px.Fg, fireColors[2], f)).WithBg(gp.MixColors(bg, fireColors[3], f)), x, y, zpx.Z)
		}
	}
}
