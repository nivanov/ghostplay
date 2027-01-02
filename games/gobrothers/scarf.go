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

// The scarf: 5 points that follow the neck of the brother. It is straight back
// at full speed, hangs when they stand, and blows in the wind.

const (
	scarfPoints = 5
	scarfGap    = 1.8 // Dots between two points.
)

type scarf struct {
	// Dots relative to the neck, so that the scarf never shakes against the
	// player.
	x, y   [scarfPoints]float32
	frames int
}

// reset lets the scarf hang.
func (s *scarf) reset() {
	for i := range s.x {
		s.x[i], s.y[i] = 0, float32(i)*scarfGap
	}
}

// scarfMove is what moves the scarf in a frame.
type scarfMove struct {
	vx, vy float32 // Speed of the player in dots per frame.
	dir    int     // Where the player looks.
	wind   float32 // To the side.
	// standing is set on the ground without speed. floor is then the lowest
	// place of the scarf below its knot that is above the ground; in the air it
	// is ignored, and 0 in onGround says so.
	standing, onGround bool
	floor              float32
}

// update moves the scarf by a frame.
func (s *scarf) update(m scarfMove) {
	s.frames++
	full := float32(runSpeed*ticksPerFrame*tileCols) / tileSize
	straight := float32(math.Abs(float64(m.vx))) >= full*0.97
	prevX, prevY := float32(0), float32(0)
	back := float32(-m.dir)
	for i := 1; i < scarfPoints; i++ {
		// Each point is drawn back by the movement and down by its weight,
		// and flutters.
		flutter := float32(math.Sin(float64(s.frames)*0.45-float64(i)*1.1)) * 0.35
		tx := s.x[i] - m.vx*0.7 + m.wind*(0.4+flutter)
		ty := s.y[i] - m.vy*0.5 + 0.55 + flutter*min(float32(math.Abs(float64(m.vx+m.wind))), 1)
		if math.Abs(float64(m.vx)) > 0.2 {
			tx -= float32(m.dir) * 0.3
		}
		switch {
		case straight:
			tx, ty = prevX-float32(sign(int(m.vx*100)))*scarfGap, prevY+flutter*0.4
		case m.standing:
			// It lies on the back and swings a little. A wind from the front
			// blows it farther out.
			out := min(float32(i)*1.5, 2.6) + max(m.wind*back, 0)*float32(i)*0.7
			swing := float32(math.Sin(float64(s.frames)*0.17-float64(i)*0.9)) *
				(0.25 + float32(math.Abs(float64(m.wind)))*0.35) * float32(i) / 2
			tx = s.x[i] + (back*max(out+swing, 1)-s.x[i])*0.35
			ty = s.y[i] + (float32(i)*1.5-max(m.wind*back, 0)*float32(i)*0.5-s.y[i])*0.35
		}
		dx, dy := tx-prevX, ty-prevY
		if d := float32(math.Hypot(float64(dx), float64(dy))); d > 0 {
			dx, dy = dx/d*scarfGap, dy/d*scarfGap
		}
		x, y := prevX+dx, prevY+dy
		// Standing, the end lifts off now and then.
		floor := m.floor
		if m.standing {
			wave := max(float32(math.Sin(float64(s.frames)*0.17-float64(i)*0.9)), 0)
			floor -= wave * float32(i) / 3 * (1 + float32(math.Abs(float64(m.wind)))/2)
		}
		if m.onGround && y > floor {
			// What would go into the ground goes on to the back.
			y = floor
			rest := float32(math.Sqrt(float64(max(scarfGap*scarfGap-(y-prevY)*(y-prevY), 0))))
			x = prevX + back*rest
		}
		s.x[i], s.y[i] = x, y
		prevX, prevY = x, y
	}
}

// draw draws the scarf from the neck at a dot of the screen.
func (s *scarf) draw(p *painter, x, y int, c gp.Color) {
	at := func(i int) (int, int) {
		return x + int(math.Round(float64(s.x[i]))), y + int(math.Round(float64(s.y[i])))
	}
	for i := 1; i < scarfPoints; i++ {
		x0, y0 := at(i - 1)
		x1, y1 := at(i)
		n := max(abs(x1-x0), abs(y1-y0), 1)
		col := c
		if i == scarfPoints-1 {
			col = c.Darker(0.2)
		}
		for k := 0; k <= n; k++ {
			p.dot(x0+(x1-x0)*k/n, y0+(y1-y0)*k/n, col)
		}
	}
}
