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

import gp "github.com/nivanov/ghostplay"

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

// steadySteps is how far a color may move, in parts of 255, before it is written
// to the terminal again.
const steadySteps = 4

// steadyShader keeps a cell as it was shown while its colors move by one step of
// the 64 only. Nobody sees such a step, and clouds, lights and water make many of
// them, so the terminal gets much less to write. Dangers and the HUD pass.
type steadyShader struct {
	last []gp.Pixel // Row by row of the scene.
	w, h int
}

// Render implements [gp.Shader].
func (s *steadyShader) Render(ctx gp.SceneObjectContext, _ gp.Rect, _ bool) {
	c, frame := ctx.Canvas(), ctx.CameraFrame()
	if c.Width() != s.w || c.Height() != s.h {
		s.w, s.h = c.Width(), c.Height()
		s.last = make([]gp.Pixel, s.w*s.h)
	}
	for x, y := range frame.Points() {
		if !c.Rect().Contains(x, y) {
			continue
		}
		zpx := c.ZPixel(x, y)
		px, i := zpx.Px, y*s.w+x
		if zpx.Z < skyTopZ && px != s.last[i] && steadyNear(px, s.last[i]) {
			c.DrawPixel(s.last[i], x, y, zpx.Z)
			continue
		}
		s.last[i] = px
	}
}

// steadyNear reports whether two pixels look the same: one character, and colors
// at most a step apart. The danger color is never replaced.
func steadyNear(a, b gp.Pixel) bool {
	if a.Char != b.Char {
		return false
	}
	near := func(x, y gp.Color) bool {
		return x == y || x != skyDanger && skyNear(x, y)
	}
	abg, ah := a.Bg()
	bbg, bh := b.Bg()
	return ah == bh && near(abg, bbg) && (a.Char == ' ' || near(a.Fg, b.Fg))
}
