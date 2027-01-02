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

// flueWorld has an upright flue at column 5 and a lying one in its room.
func flueWorld(t *testing.T, f form) *world {
	t.Helper()
	return mapWorld(t, f, mapLevel(t, "flue: 5 room r 2",
		room("room: r underground\nlying: 12 9 3\nexit: 12 main 30", 16,
			"", "", "################", "################"),
		"     []                       []",
		"  @  ()    c                  ()",
		"#################################################"))
}

// onRim puts the player on top of the flue at a column.
func onRim(w *world, col, row int) {
	w.p.x, w.p.y = (col+1)*tileSize-w.p.w/2, row*tileSize
	w.setScroll(w.p.x - arrivalLead)
}

func TestFlueAndBack(t *testing.T) {
	for _, f := range []form{formSmall, formBig} {
		w := flueWorld(t, f)
		onRim(w, 5, 10)
		w.tick(idle)
		enemy := w.here().enemies[0]
		time := w.time
		events := w.tick(duck)
		if w.status != statusFlue || count(events, evFlue) != 1 || count(events, evPuff) != 1 {
			t.Fatalf("status %d", w.status)
		}
		ticks := until(t, w, idle, 100, func() bool { return w.status == statusPlay })
		if ticks != flueTicks || w.cur != 1 || w.scroll != 0 || w.time != time {
			t.Fatalf("%d ticks, area %d, scroll %d, time %d", ticks, w.cur, w.scroll, w.time)
		}
		// No flue in column 2 of the room: in from the top.
		until(t, w, idle, 120, func() bool { return w.p.onGround })
		if w.p.x>>16 != 2 || w.p.y != 11*tileSize {
			t.Fatalf("landed at %d,%d", w.p.x, w.p.y)
		}
		if w.areas[0].enemies[0] != enemy {
			t.Error("the enemy outside moved")
		}
		// The timer goes on in the room.
		steps(w, idle, timerTicks)
		if w.time >= time {
			t.Error("the timer stands")
		}
		until(t, w, right, 200, func() bool { return w.status == statusFlue })
		if w.p.x+w.p.w > 12*tileSize+w.p.w/(flueTicks/2) {
			t.Fatal("entered inside of the mouth")
		}
		until(t, w, right, 100, func() bool { return w.status == statusPlay })
		if w.cur != 0 || w.p.y != 10*tileSize || w.p.x+w.p.w/2 != 31*tileSize || !w.p.onGround {
			t.Fatalf("out at %d,%d in area %d", w.p.x/unit, w.p.y/unit, w.cur)
		}
		if w.scroll != w.p.x-arrivalLead {
			t.Errorf("scroll %d", w.scroll)
		}
		steps(w, idle, 5)
		if !w.p.onGround || w.p.y != 10*tileSize {
			t.Error("does not stay on the rim")
		}
	}
}

func TestFlueNeedsTheMiddle(t *testing.T) {
	w := flueWorld(t, formSmall)
	onRim(w, 5, 10)
	w.p.x = 5*tileSize - unit
	w.tick(duck)
	if w.status != statusPlay {
		t.Error("entered from the edge")
	}
	// A flue without a link is not entered.
	onRim(w, 30, 10)
	w.tick(duck)
	if w.status != statusPlay {
		t.Error("entered a flue that leads nowhere")
	}
	if n := len(w.here().def.entrances()); n != 1 {
		t.Errorf("%d entrances with smoke", n)
	}
}

func TestOutOfALyingFlue(t *testing.T) {
	w := mapWorld(t, formBig, mapLevel(t, "flue: 5 room r 10",
		room("room: r underground\nlying: 10 9 3\nexit: 10 main 3", 16, "", "", "################", "################"),
		"     []", "  @  ()", "##########"))
	onRim(w, 5, 10)
	w.tick(duck)
	until(t, w, idle, 100, func() bool { return w.status == statusPlay })
	if w.cur != 1 || w.p.x+w.p.w != 10*tileSize || w.p.y != 11*tileSize || !w.p.onGround {
		t.Fatalf("out at %d,%d in area %d", w.p.x/unit, w.p.y/unit, w.cur)
	}
}

func TestWarp(t *testing.T) {
	w := mapWorld(t, formSmall, mapLevel(t, "warp: 5 4", "", "     []", "  @  ()", "########"))
	if w.nextLevel() != "1-2" {
		t.Errorf("next is %s", w.nextLevel())
	}
	onRim(w, 5, 10)
	w.tick(duck)
	events := steps(w, idle, flueTicks)
	if w.status != statusWon || w.nextLevel() != "4-1" || count(events, evWarp) != 1 {
		t.Errorf("status %d, next %s", w.status, w.nextLevel())
	}
}

func TestBonusRoomOfTheFirstLevel(t *testing.T) {
	lv, err := loadLevel("1-1")
	if err != nil {
		t.Fatal(err)
	}
	w := mapWorld(t, formSmall, lv)
	l := lv.areas[0].entrances()[0]
	onRim(w, l.at.col, l.at.row)
	w.tick(duck)
	until(t, w, idle, 100, func() bool { return w.status == statusPlay && w.p.onGround })
	if w.cur != 1 {
		t.Fatal("not in the room")
	}
	// Down from the top and to the right into the lying flue.
	until(t, w, right, 600, func() bool { return w.status == statusFlue })
	until(t, w, idle, 100, func() bool { return w.status == statusPlay })
	steps(w, idle, 10)
	if w.cur != 0 || !w.p.onGround || w.p.x>>16 < 148 || w.p.x>>16 > 149 {
		t.Errorf("back at column %d of area %d", w.p.x>>16, w.cur)
	}
}

// vineWorld has a vine brick at column 5, four rows above the floor.
func vineWorld(t *testing.T) *world {
	t.Helper()
	return mapWorld(t, formSmall, mapLevel(t, "vine: 5 8 sky 3",
		room("room: sky clouds\nback: main 8", 30, "   ======", "", ""),
		"     v", "", "", "  @", "############"))
}

func TestVine(t *testing.T) {
	w := vineWorld(t)
	place(w, 5)
	events := steps(w, jump, 60)
	if count(events, evVine) != 1 {
		t.Fatal("no vine")
	}
	steps(w, idle, 8*tileSize/vineGrowSpeed)
	if w.here().tileAt(5, 7) != tileVine || w.here().tileAt(5, 0) != tileVine {
		t.Fatal("the vine did not grow to the top")
	}
	// On top of the brick, up the vine.
	place(w, 5)
	w.p.y = 8 * tileSize
	w.tick(action{climb: true})
	if w.status != statusVine {
		t.Fatalf("status %d", w.status)
	}
	until(t, w, action{climb: true}, 300, func() bool { return w.cur == 1 })
	if w.status != statusPlay || w.p.x>>16 != 3 || w.p.y != 10*tileSize {
		t.Fatalf("in the clouds at %d,%d", w.p.x/unit, w.p.y/unit)
	}
	lives := w.ps.lives
	until(t, w, left, 300, func() bool { return w.cur == 0 })
	if w.status != statusPlay || w.ps.lives != lives || w.p.x>>16 != 8 {
		t.Fatalf("status %d, lives %d", w.status, w.ps.lives)
	}
	until(t, w, idle, 200, func() bool { return w.p.onGround })
}

func TestVineDownAndOff(t *testing.T) {
	w := vineWorld(t)
	w.growVine(5, 8)
	steps(w, idle, 8*tileSize/vineGrowSpeed)
	grab := func() {
		place(w, 5)
		w.p.y, w.p.onGround, w.status = 6*tileSize, false, statusPlay
		w.tick(action{climb: true})
		if w.status != statusVine {
			t.Fatalf("status %d", w.status)
		}
	}
	grab()
	y := w.p.y
	w.tick(duck)
	if w.p.y != y+climbSpeed {
		t.Errorf("climbed down %d", w.p.y-y)
	}
	until(t, w, duck, 100, func() bool { return w.status == statusPlay })
	if !w.p.onGround || w.p.y != 8*tileSize {
		t.Errorf("at %d", w.p.y)
	}
	grab()
	w.tick(action{dir: 1, climb: true})
	w.tick(action{climb: true})
	if w.status != statusPlay || w.p.onGround {
		t.Error("did not let go")
	}
	grab()
	w.tick(jump)
	if w.status != statusPlay || w.p.vy >= 0 {
		t.Error("did not jump off")
	}
}
