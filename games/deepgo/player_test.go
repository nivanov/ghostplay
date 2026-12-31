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
	"slices"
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

func TestStepTimes(t *testing.T) {
	w := simWorld("@ .$%*")
	w.cells[1][7] = cellWeb
	for i, want := range []struct {
		ticks, score int
		cell         cell
	}{{2, 0, cellAir}, {3, 1, cellEarth}, {3, 26, cellGold}, {2, 26, cellGas}, {3, 526, cellRelicEarth}, {4, 526, cellWeb}} {
		to := pos{i + 2, 1}
		if c := w.at(to); c != want.cell || !w.canAct() {
			t.Fatalf("step %d: cell %d, can act %v", i, c, w.canAct())
		}
		tickN(w, want.ticks, goRight) // The first tick starts the step.
		if w.player.at == to {
			t.Fatalf("step %d: too fast", i)
		}
		w.tick(action{})
		if w.player.at != to || w.score != want.score || w.at(to) == cellWeb {
			t.Fatalf("step %d: at %v, score %d", i, w.player.at, w.score)
		}
	}
	if !w.relicFound {
		t.Error("no relic")
	}
}

func TestStepsWithoutPause(t *testing.T) {
	w := simWorld("@    ")
	for i := range 8 {
		if w.tick(goRight); w.player.at.x != 1+i/2 {
			t.Fatalf("tick %d: at %v", i, w.player.at)
		}
		if w.canAct() != (i%2 == 1) {
			t.Fatalf("tick %d: canAct %v", i, w.canAct())
		}
	}
}

func TestBlocked(t *testing.T) {
	for _, c := range []string{"#", "=", "T"} {
		w := simWorld("@" + c)
		tickN(w, 5, goRight)
		if w.player.at != (pos{1, 1}) || w.player.to != w.player.at {
			t.Errorf("%s: the player moved", c)
		}
		if w.tick(action{dir: dirLeft}); w.player.look != dirLeft {
			t.Errorf("%s: no look", c)
		}
	}
}

func TestGoldTrail(t *testing.T) {
	w := simWorld("@$$$")
	ev := tickN(w, 10, goRight)
	var n []int
	for _, e := range ev {
		if e.kind == evGold {
			n = append(n, e.n)
		}
	}
	if !slices.Equal(n, []int{1, 2, 3}) {
		t.Errorf("trail %v", n)
	}
}
