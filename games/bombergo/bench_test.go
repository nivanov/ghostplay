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

// BenchmarkFrame draws the frames of a chain of 10 bombs with a range of 5, in each world. A frame has to take
// less than 10 ms. The slowest frame is reported too.
func BenchmarkFrame(b *testing.B) {
	for nr := 1; nr <= numWorlds; nr++ {
		b.Run(fmt.Sprintf("World%d", nr), func(b *testing.B) {
			var c *testContext
			start := func() {
				c = newChainScene(nr)
			}
			start()
			frames := 0
			slowest := 0.0
			for b.Loop() {
				if frames++; frames%90 == 0 {
					b.StopTimer()
					start()
					b.StartTimer()
				}
				before := b.Elapsed()
				c.frame(gp.KeyUnknown)
				slowest = max(slowest, float64((b.Elapsed()-before).Microseconds())/1000)
			}
			b.ReportMetric(slowest, "ms-max")
		})
	}
}

// newChainScene returns a scene in which a chain of 10 bombs starts at once.
func newChainScene(nr int) *testContext {
	g := newTestGame(normalRules, nr*10-6)
	g.round.powers.Bombs, g.round.powers.Flame, g.round.powers.Detonator = 10, 5, false
	s := newPlayScene(g, g.round.newWorld(3))
	s.input = func(*world) move { return move{} }
	c := newPlayContext(186, 41, s)
	c.skipIntro(s)
	w := s.world
	for i := range 10 {
		cell := w.cell(3+4*(i%5), 3+4*(i/5))
		w.tiles[cell], w.extras.ground[cell] = tileFloor, groundPlain
		w.addBomb(cell, 5, false)
	}
	return c
}
