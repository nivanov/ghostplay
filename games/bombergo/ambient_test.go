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
	"reflect"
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

func TestAmbientStaysBelowBudget(t *testing.T) {
	for nr := 1; nr <= numWorlds; nr++ {
		g := newTestGame(normalRules, nr*10-6)
		s := newPlayScene(g, fxWorld(nr))
		s.input = func(*world) move { return move{} }
		c := newPlayContext(120, 40, s)
		c.skipIntro(s)
		s.phase = phaseDone
		before, most := fxCopy(s.world), 0
		for i := range 180 {
			if i%40 == 0 { // Waves push it around.
				s.showEffects(c, event{kind: evExplosion, cell: s.world.cell(5, 5), n: 3})
			}
			c.wait(1)
			n := len(s.extras().air)
			most = max(most, n)
			if area := s.frame.Width() * s.frame.Height(); 100*n > 3*area {
				t.Fatalf("world %d: %d things in the air of %d characters", nr, n, area)
			}
		}
		if most < 10 {
			t.Errorf("world %d: only %d things in the air", nr, most)
		}
		if !reflect.DeepEqual(before, fxCopy(s.world)) {
			t.Errorf("world %d: the air changed the world", nr)
		}
	}
}

func TestAmbientFlamesLeaveTraces(t *testing.T) {
	for _, nr := range []int{1, 3} {
		v := fxView(fxWorld(nr), false)
		cell := v.world.cell(3, 1)
		v.world.tiles[cell] = tileFloor
		v.world.flames[cell] = flameSteps
		v.update()
		x, y := v.world.xy(cell)
		if v.marks.at(x*tileW+tileW/2, y*tileH+1) == 0 || v.marks.fresh[cell] != v.tick {
			t.Errorf("world %d: no soot", nr)
		}
		v.world.flames[cell] = 0
		v.update()
		if got := v.extras().puddle[cell]; got != (nr == 3) {
			t.Errorf("world %d: puddle %v", nr, got)
		}
	}
}

func TestAmbientMysteryTrail(t *testing.T) {
	v := fxView(fxWorld(1), false)
	v.world.powers.Mystery = 1000
	for range 8 * ghostEvery {
		v.update()
		v.world.player.u = (v.world.player.u + 1) % tileUnit
	}
	for i, g := range v.extras().ghosts {
		if !g.set {
			t.Errorf("copy %d is missing", i)
		}
	}
	v.world.powers.Mystery = 0
	for range 4 * ghostEvery {
		v.update()
	}
	if v.extras().ghosts[0].set {
		t.Error("a trail without Mystery")
	}
}
