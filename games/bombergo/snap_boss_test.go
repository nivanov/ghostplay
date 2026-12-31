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

// TestSnapBosses writes pictures of all bosses in all their states:
//
//	go test ./games/bombergo -run TestSnapBosses -snap /tmp/pictures
func TestSnapBosses(t *testing.T) {
	if *snapDir == "" {
		t.Skip("needs -snap")
	}
	states := []struct {
		name string
		set  func(w *world, b *boss)
	}{
		{"moves", func(*world, *boss) {}},
		{"warns", func(w *world, b *boss) { w.aimBoss(); b.phase, b.left = bossWarns, bossWarnTicks/4 }},
		{"attacks", func(w *world, b *boss) {
			w.aimBoss()
			b.phase, b.left = bossAttacks, bossStrikeTicks
			for i, aim := range w.extras.aim {
				if aim > 0 && aim < 40 {
					w.extras.aim[i], w.extras.strike[i] = 0, 30
				}
			}
		}},
		{"rests", func(_ *world, b *boss) { b.phase = bossRests }},
		{"damaged", func(_ *world, b *boss) { b.health = 1 }},
		{"dying", func(_ *world, b *boss) { b.health, b.dying = 0, bossDeathTicks*3/4 }},
		{"jumps", func(w *world, b *boss) { b.jumpTo, b.jump = w.cell(12, 3), bossFlashTicks }},
	}
	for n := 1; n <= numWorlds; n++ {
		for _, st := range states {
			g := newTestGame(normalRules, 10*n)
			g.round.leg = legBoss
			s := newPlayScene(g, g.round.newWorld(3))
			s.input = func(*world) move { return move{} }
			c := newPlayContext(104, 36, s)
			c.skipIntro(s)
			c.wait(70)
			w := s.world
			s.paused = false
			// The world stands still, so that the state stays.
			s.stop = 1000
			w.player.place = placeAt(3, 5)
			b := &w.extras.boss
			b.place = placeAt(8, 5)
			st.set(w, b)
			c.wait(9)
			c.snap(t, fmt.Sprintf("boss%d-%s", n, st.name))
		}
	}
}
