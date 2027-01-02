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

// The air that bends by 1 character around a bolt and a gust, and the shaking of
// the picture.

type warpPoint struct {
	x, y, radius float32 // x and radius in columns, y in rows.
	age, life    int
}

// warpShader moves characters. Things that kill are never moved.
type warpShader struct {
	look   *stormLook
	points []warpPoint // Gone after their life.
	gusts  []skyPoint  // Of this frame, set by the scene.
	buf    []gp.PosPixel
}

// bend makes the air around a point bend for some frames.
func (s *warpShader) bend(x, y, radius float32, life int) {
	if len(s.points) < 16 {
		s.points = append(s.points, warpPoint{x, y, radius, 0, max(life, 1)})
	}
}

func (s *warpShader) update() {
	n := 0
	for _, p := range s.points {
		if p.age++; p.age < p.life {
			s.points[n] = p
			n++
		}
	}
	s.points = s.points[:n]
}

// offset returns by how many columns the cell at (x, y) shows another one.
func (s *warpShader) offset(x, y int) int {
	phase := float32(s.look.frame/(2*skyStep)) * 1.2
	var d float32
	add := func(px, py, radius, power float32) {
		dx, dy := float32(x)+0.5-px, (float32(y)+0.5-py)*2
		q := (dx*dx + dy*dy) / (radius * radius)
		if q < 1 {
			d += skySin(skySqrt(q)*radius*0.9-phase) * (1 - q) * power
		}
	}
	for _, p := range s.points {
		add(p.x, p.y, p.radius, 1.7*(1-float32(p.age)/float32(p.life)))
	}
	for _, g := range s.gusts {
		add(g.x, g.y, 9, 1.3)
	}
	switch {
	case d > 0.5:
		return 1
	case d < -0.5:
		return -1
	}
	return 0
}

// Render implements [gp.Shader].
func (s *warpShader) Render(ctx gp.SceneObjectContext, _ gp.Rect, _ bool) {
	shake, amount := s.look.fx.shaking()
	if !shake && len(s.points) == 0 && len(s.gusts) == 0 {
		return
	}
	c, area := ctx.Canvas(), ctx.CameraFrame()
	s.buf = s.buf[:0] // All pixels are read before the first one is changed.
	for x, y := range area.Points() {
		at := c.ZPixel(x, y)
		if at.Z >= skyTopZ || skyDeadly(at.Px) {
			continue
		}
		dx := s.offset(x, y)
		if shake {
			// Bands of rows move to a side. A light shake moves only a few of them.
			if h := skyHash(y/3, s.look.frame/(2*skyStep)); h < amount*0.4 {
				dx--
			} else if h > 1-amount*0.4 {
				dx++
			}
		}
		if dx == 0 || !area.Contains(x+dx, y) {
			continue
		}
		from := c.ZPixel(x+dx, y)
		if from.Z >= skyTopZ || skyDeadly(from.Px) {
			continue
		}
		s.buf = append(s.buf, gp.PosPixel{Px: from.Px, X: x, Y: y})
	}
	for _, p := range s.buf {
		c.DrawPixel(p.Px, p.X, p.Y, c.ZPixel(p.X, p.Y).Z)
	}
}

// skyDeadly reports whether a pixel has the color of things that kill.
func skyDeadly(px gp.Pixel) bool {
	if px.Char != ' ' && px.Fg == skyDanger {
		return true
	}
	bg, ok := px.Bg()
	return ok && bg == skyDanger
}
