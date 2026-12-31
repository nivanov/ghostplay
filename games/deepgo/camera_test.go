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

func TestCameraShowsPlayer(t *testing.T) {
	sizes := [][2]int{{80, 24}, {100, 30}, {120, 42}, {200, 60}}
	corners := []pos{{1, 1}, {roundW - 2, 1}, {1, roundH - 2}, {roundW - 2, roundH - 2}}
	for _, size := range sizes {
		for _, corner := range corners {
			s := newTestGame(t).newScene()
			c := newPlayContext(size[0], size[1], s)
			c.wait(1)
			w := s.world()
			sleep(w)
			w.player.at, w.player.to, w.player.ticks = corner, corner, 0
			c.wait(60)
			r := gp.NewRect(corner.x*cellW, corner.y*cellH, gp.MustDim(cellW, cellH))
			view := playRect(c.camera)
			if r.X < view.X || r.XMax() > view.XMax() || r.Y < view.Y || r.YMax() > view.YMax() {
				t.Errorf("%dx%d: the player at %v isn't in %v", size[0], size[1], corner, view)
			}
		}
	}
}

func TestArrow(t *testing.T) {
	view := gp.NewRect(10, 10, gp.MustDim(40, 20))
	for _, tt := range []struct {
		x, y int
		want rune
	}{{0, 18, '◄'}, {80, 18, '►'}, {28, 0, '▲'}, {28, 38, '▼'}} {
		x, y, ch, ok := arrowTo(view, gp.NewRect(tt.x, tt.y, gp.MustDim(cellW, cellH)))
		if !ok || ch != tt.want || !view.Contains(x, y) {
			t.Errorf("at %d,%d: %q at %d,%d, %v", tt.x, tt.y, ch, x, y, ok)
		}
	}
	if _, _, _, ok := arrowTo(view, gp.NewRect(20, 20, gp.MustDim(cellW, cellH))); ok {
		t.Error("an arrow to a thing in the view")
	}
}
