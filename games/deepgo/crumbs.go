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

import "github.com/nivanov/ghostplay/prefabs/shaders"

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

// This file has the crumbs of earth that stay. They fall, pile up on the floor of the tunnels, and are
// kicked aside by anything that runs through.

const (
	maxCrumbs = 400
	pileH     = 3 // Crumbs in one character before the next one rests on top.
)

type crumb struct {
	x, y, vx, vy float32 // In characters of the scene.
	color        shaders.RGB
	rests        bool
}

// crumbs are all crumbs of a round. When there are too many, the oldest one goes.
type crumbs struct {
	list []crumb
	next int                           // The oldest one, once the list is full.
	pile [roundH * cellH][sceneW]uint8 // Resting crumbs in each character.
}

func (s *crumbs) add(c crumb) {
	if len(s.list) < maxCrumbs {
		s.list = append(s.list, c)
		return
	}
	s.list[s.next] = c
	s.next = (s.next + 1) % maxCrumbs
}

func (s *crumbs) clear() { s.list, s.next = s.list[:0], 0 }

// jump throws all resting crumbs up, as after the landing of a slab.
func (s *crumbs) jump(fx *effects) {
	for i := range s.list {
		c := &s.list[i]
		c.rests, c.vy, c.vx = false, -fx.random(0.25, 0.7), fx.random(-0.25, 0.25)
	}
}

// kick throws aside the resting crumbs in the box, to the side to which the thing goes.
func (s *crumbs) kick(fx *effects, x, y int, vx float32) {
	for i := range s.list {
		c := &s.list[i]
		if c.rests && int(c.x) >= x && int(c.x) < x+cellW && int(c.y) >= y && int(c.y) < y+cellH {
			c.rests = false
			c.vx, c.vy = vx*fx.random(0.2, 0.9)+fx.random(-0.25, 0.25), -fx.random(0.15, 0.5)
		}
	}
}

// update moves the crumbs on by one frame. isWall reports whether there is no room at a character.
func (s *crumbs) update(isWall func(x, y int) bool) {
	s.pile = [roundH * cellH][sceneW]uint8{}
	for i := range s.list {
		if c := &s.list[i]; c.rests {
			if x, y := int(c.x), int(c.y); !isWall(x, y) {
				s.pile[y][x]++
			}
		}
	}
	holds := func(x, y int) bool { return isWall(x, y) || s.pile[y][x] >= pileH }
	n := 0
	for i := range s.list {
		c := s.list[i]
		x, y := int(c.x), int(c.y)
		if isWall(x, y) { // A slab or the like is there now.
			continue
		}
		switch {
		case c.rests:
			if !holds(x, y+1) {
				c.rests = false
				s.pile[y][x]--
			}
		default:
			c.vy = min(c.vy+0.07, 0.9)
			c.vx *= 0.94
			if nx := c.x + c.vx; nx >= 0 && !isWall(int(nx), y) {
				c.x = nx
			} else {
				c.vx *= -0.4
			}
			x = int(c.x)
			ny := c.y + c.vy
			switch {
			case c.vy < 0 && ny >= 0 && !isWall(x, int(ny)):
				c.y = ny
			case c.vy < 0:
				c.vy = 0
			case holds(x, y+1) && int(ny) > y:
				c.y, c.vx, c.vy, c.rests = float32(y)+0.5, 0, 0, true
				s.pile[y][x]++
			default:
				c.y = min(ny, float32(y+1))
			}
		}
		s.list[n] = c
		n++
	}
	if n < len(s.list) {
		s.list, s.next = s.list[:n], 0
	}
}

// glyph returns the character for a crumb, which depends on how many are with it.
func (s *crumbs) glyph(c *crumb) rune {
	if !c.rests {
		return '·'
	}
	switch s.pile[int(c.y)][int(c.x)] {
	case 0, 1:
		return '.'
	case 2:
		return ':'
	}
	return '▂'
}
