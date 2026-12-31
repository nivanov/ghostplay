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

// TestSnapWorlds writes pictures of all worlds with a chain of bombs, for a look at them:
//
//	go test ./games/bombergo -run TestSnap -snap /tmp/pictures
func TestSnapWorlds(t *testing.T) {
	if *snapDir == "" {
		t.Skip("needs -snap")
	}
	for world := 1; world <= numWorlds; world++ {
		g := newTestGame(normalRules, world*10-6)
		g.round.powers.Bombs, g.round.powers.Flame, g.round.powers.Detonator = 5, 3, false
		s := newPlayScene(g, g.round.newWorld(3))
		c := newPlayContext(120, 40, s)
		c.skipIntro(s)
		w := s.world
		for i, typ := 0, typePuff; i < 8; i, typ = i+1, typ+1 {
			w.enemies[i] = enemy{place: placeAt(5+2*(i%4), 5+2*(i/4)), typ: typ, dir: direction(i%4 + 1), wait: 1000}
			w.enemies[i].wait = 0
			w.tiles[w.cellOf(w.enemies[i].place)] = tileFloor
		}
		for x := 1; x < 8; x += 2 {
			w.tiles[w.cell(x, 3)] = tileFloor
			w.addBomb(w.cell(x, 3), 60+x, false)
		}
		c.wait(10)
		c.snap(t, fmt.Sprintf("world%d-a", world))
		w.powers.Mystery = 1000
		for i := range 30 {
			c.wait(1)
			if i == 21 || i == 26 {
				c.snap(t, fmt.Sprintf("world%d-b%d", world, i))
			}
		}
	}
}
