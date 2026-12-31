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
	"strings"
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

func TestKickAndPoints(t *testing.T) {
	// One to four creatures in a row. The first one is dazzled and kicked into the others.
	for n, want := range []int{200, 600, 1500, 3000, 3000} {
		n++
		w := simWorld("@ " + strings.Repeat("s ", n) + "  b#")
		freeze(w, n) // A far creature, so the round goes on.
		ids := make([]int, n)
		for i := range ids {
			ids[i] = i
		}
		freeze(w, ids...)
		w.cells[1][2*n+4] = cellRock
		tickN(w, 2, goRight)
		ev := tickN(w, 2, goRight)
		find(t, ev, evKick)
		ev = append(ev, until(t, w, evScore, 30)...)
		if e := find(t, ev, evScore); e.n != n || e.points != want || w.score != want {
			t.Errorf("%d creatures: %d, %d points", n, e.n, e.points)
		}
		if b := find(t, ev, evBurst); b.n != n || count(ev, evTake) != n-1 {
			t.Errorf("%d creatures: burst of %d", n, b.n)
		}
	}
}

func TestBurstAtOnce(t *testing.T) {
	w := simWorld("@ s#s")
	freeze(w, 0, 1)
	ev := tickN(w, 3, goRight)
	if count(ev, evKick) != 1 || find(t, ev, evBurst).n != 1 || w.score != 200 {
		t.Errorf("%v", ev)
	}
}

func TestSlideBurnsAndBreaks(t *testing.T) {
	w := simWorld("@ s   T s", "#########")
	w.cells[1][5] = cellWeb
	freeze(w, 0, 1)
	tickN(w, 3, goRight)
	ev := until(t, w, evBurst, 20)
	if count(ev, evBurnWeb) != 1 || count(ev, evPropBreaks) != 1 {
		t.Errorf("%v", ev)
	}
}

func TestSlideTakesAwakeCreature(t *testing.T) {
	w := simWorld("@ s  s#")
	freeze(w, 0)
	tickN(w, 3, goRight)
	if e := find(t, until(t, w, evBurst, 20), evBurst); e.n != 2 {
		t.Errorf("%v", e)
	}
}
