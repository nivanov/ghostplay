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

import "testing"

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

// The rooms below 6-1 are a row: each of the first two has a flue into the
// next one.
func TestRoomsInARow61(t *testing.T) {
	lv, err := loadLevel("6-1")
	if err != nil {
		t.Fatal(err)
	}
	for i, from := range []string{"one", "two"} {
		next := []string{"two", "three"}[i]
		w := newWorld(lv, 1, newPlayerState(), 1)
		for a, d := range lv.areas {
			if d.name == from {
				w.enterArea(a, 2, 5)
			}
		}
		flue := lv.areas[w.cur].links
		var at point
		for _, l := range flue {
			if lv.areas[l.area].name == next {
				at = point{l.at.col, l.at.row - 1}
			}
		}
		in, ok := searchTo(w, at, func(w *world) bool { return w.here().def.name == next && w.status == statusPlay })
		if !ok {
			t.Fatalf("room %s is not reached from room %s", next, from)
		}
		if _, ok := searchTo(in, point{11, 10}, func(w *world) bool { return w.cur == 0 && w.status == statusPlay }); !ok {
			t.Errorf("room %s can't be left", next)
		}
	}
}
