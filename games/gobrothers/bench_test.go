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
	"fmt"
	"testing"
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

// busy fills a running level with what costs most: 12 enemies, 2 sparks, a
// broken brick, weather and a comet, and plays one frame.
func busy(c *testContext, i int) {
	s := c.g.play
	w := s.w
	a := w.here()
	w.time = 400 // A benchmark takes longer than a level.
	// Keep the run inside of the level.
	if w.p.x > 90*tileSize {
		w.p.x, w.scroll = 10*tileSize, 3*tileSize
	}
	a.enemies = a.enemies[:0]
	for k := range 12 {
		e := w.newEnemy(spawn{kind: enemyKind(k % 2), at: point{w.scroll/tileSize + 2 + k, 10 - k%3*3}})
		e.state = stateWalking
		a.enemies = append(a.enemies, e)
	}
	a.shots = a.shots[:0]
	for k := range 2 {
		sp := shot{kind: shotSpark}
		sp.w, sp.h = sparkSize, sparkSize
		sp.x, sp.y = w.p.x+(k+2)*tileSize, (9-k*2)*tileSize
		a.shots = append(a.shots, sp)
	}
	if i%20 == 0 {
		x := int32(w.p.x/unit + 3*tileUnits)
		s.fx.events(w, []event{
			{kind: evBrickBreak, x: x, y: 7 * tileUnits, a: 1},
			{kind: evDrum, x: x, y: 7 * tileUnits},
			{kind: evPoints, x: x, y: 7 * tileUnits, a: brickPoints},
		})
	}
	c.wait(1)
}

func BenchmarkFrame(b *testing.B) {
	for _, size := range []struct{ w, h int }{{96, 41}, {200, 60}} {
		for i, kind := range areaKinds {
			world := []int{7, 1, 5, 2, 8}[i] // Rain, snow and the gray of world 8.
			b.Run(fmt.Sprintf("%dx%d/%s-%d", size.w, size.h, kind, world), func(b *testing.B) {
				c := runContext(b, runLevel(b, world, kind), size.w, size.h)
				n := 0
				for b.Loop() {
					busy(c, n)
					n++
				}
				if c.g.play.w.status != statusPlay {
					b.Fatalf("the level is not played anymore: status %d", c.g.play.w.status)
				}
			})
		}
	}
}

// The title loads a level and its recorded inputs on the frame of a change.
func BenchmarkDemoLoad(b *testing.B) {
	d := demo{g: newGame(openSave(""), silence{})}
	for b.Loop() {
		d.load()
		if d.w == nil {
			b.Fatal("no demo")
		}
	}
}
