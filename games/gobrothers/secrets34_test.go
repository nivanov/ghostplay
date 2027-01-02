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

// standAt puts the player on a cell of the map of a level, with the view
// behind them.
func standAt(t *testing.T, id string, col, row int) *world {
	t.Helper()
	lv, err := loadLevel(id)
	if err != nil {
		t.Fatal(err)
	}
	w := newWorld(lv, 1, newPlayerState(), 1)
	w.p = newPlayer(point{col, row}, formSmall)
	w.setScroll(w.p.x - scrollLead)
	return w
}

// The hidden lives of worlds 3 can be reached: over the awning of 3-1, and on
// the upper floor of 3-2.
func TestSecretLivesWorld3(t *testing.T) {
	for _, tc := range []struct {
		id          string
		from, block point
	}{
		{"3-1", point{119, 10}, point{127, 0}},
		{"3-2", point{126, 6}, point{133, 3}},
	} {
		w := standAt(t, tc.id, tc.from.col, tc.from.row)
		_, ok := searchTo(w, point{tc.block.col, tc.block.row + 1}, func(w *world) bool {
			return w.here().tileAt(tc.block.col, tc.block.row) == tilePlain
		})
		if !ok {
			t.Errorf("%s: the life at column %d can't be had", tc.id, tc.block.col)
		}
	}
}
