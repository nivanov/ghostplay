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

// BenchmarkFrame draws a whole cave with all lights and effects. It has to take less than 10 ms.
func BenchmarkFrame(b *testing.B) {
	for _, bb := range []struct {
		name      string
		set, cave int
	}{
		{"Diamonds", 0, 10}, // Cave I.
		{"Amoeba", 0, 7},    // Cave G.
	} {
		b.Run(bb.name, func(b *testing.B) {
			s := newTestGame(b, bb.set, bb.cave, 0).newScene()
			c := newPlayContext(160, 46, s)
			for !s.world.hasPlayer() {
				c.wait(1)
			}
			for b.Loop() {
				if s.fx.Tick()%30 == 0 { // There are always some particles, waves and flashes.
					x, y := s.center(s.world.player)
					s.showExplosion(event{kind: evExplosion, cell: s.world.player}, x, y)
				}
				c.frame(gp.KeyUnknown)
			}
		})
	}
}
