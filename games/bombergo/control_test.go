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

// ctlRun runs a control and its world for a number of ticks.
func ctlRun(c *control, w *world, n int) {
	for range n {
		w.tick(c.next(w))
	}
}

func ctlWorld(t *testing.T, rows ...string) *world {
	t.Helper()
	return testWorld(t, normalRules, 1, rows...)
}

func ctlAt(t *testing.T, w *world, x, y int) {
	t.Helper()
	if w.player.place != placeAt(x, y) {
		t.Errorf("player at %+v, want the center of %d, %d", w.player.place, x, y)
	}
}

func TestControlStandingPress(t *testing.T) {
	w := ctlWorld(t, "", "#@...b")
	var c control
	c.press(dirUp, w) // The border.
	if in := c.next(w); in.dir != dirNone || in.look != dirUp {
		t.Errorf("blocked key gives %+v", in)
	}
	if in := c.next(w); in != (move{}) {
		t.Errorf("the key isn't forgotten: %+v", in)
	}
	c.press(dirRight, w)
	ctlRun(&c, w, 200)
	ctlAt(t, w, 4, 1) // It runs to the center before the brick and stands.
	if c != (control{}) {
		t.Errorf("not everything is forgotten: %+v", c)
	}
}

func TestControlOppositeWorksAtOnce(t *testing.T) {
	w := ctlWorld(t, "", "#@")
	var c control
	c.press(dirRight, w)
	ctlRun(&c, w, 10)
	x, _ := exUnits(w.player.place)
	c.press(dirLeft, w)
	ctlRun(&c, w, 1)
	ctlRun(&c, w, 1)
	if got, _ := exUnits(w.player.place); got >= x {
		t.Errorf("still at %d after %d", got, x)
	}
}

func TestControlTurnAtTheNextOpening(t *testing.T) {
	w := ctlWorld(t, "", "#@")
	var c control
	c.press(dirRight, w)
	ctlRun(&c, w, 8) // On the way to the pillar at 2, 2.
	for w.player.x != 2 {
		ctlRun(&c, w, 1)
	}
	c.press(dirDown, w)
	ctlRun(&c, w, 1)
	if c.run != dirRight || c.turn != dirDown {
		t.Fatalf("run %d and turn %d", c.run, c.turn)
	}
	ctlRun(&c, w, 100)
	if c.run != dirDown || w.player.x != 3 || w.player.y < 3 {
		t.Errorf("run %d at %+v", c.run, w.player.place)
	}
}

func TestControlWantedTurn(t *testing.T) {
	for _, c := range []struct {
		name      string
		keys      []direction // Pressed during a run to the right from 2, 1.
		run, turn direction
	}{
		{"replaced", []direction{dirDown, dirUp}, dirRight, dirUp},
		{"deleted by the run key", []direction{dirDown, dirRight}, dirRight, dirNone},
		{"deleted by the opposite", []direction{dirDown, dirLeft}, dirLeft, dirNone},
	} {
		t.Run(c.name, func(t *testing.T) {
			w := ctlWorld(t, "", "#.@")
			var ctl control
			ctl.press(dirRight, w)
			for _, d := range c.keys {
				ctl.press(d, w)
			}
			if ctl.run != c.run || ctl.turn != c.turn {
				t.Errorf("run %d, turn %d", ctl.run, ctl.turn)
			}
		})
	}
}

func TestControlTurnAtTheEndOfTheWay(t *testing.T) {
	// The turn down is only open at x = 5, the tile before the brick.
	w := ctlWorld(t, "", "#@...b", "#.#.#.")
	w.tiles[w.cell(3, 2)] = tileBrick
	var c control
	c.press(dirRight, w)
	for w.player.x != 4 {
		ctlRun(&c, w, 1)
	}
	c.press(dirDown, w) // Blocked everywhere on the way.
	ctlRun(&c, w, 100)
	ctlAt(t, w, 4, 1)
	if c != (control{}) {
		t.Errorf("not forgotten: %+v", c)
	}
}

func TestControlStop(t *testing.T) {
	w := ctlWorld(t, "", "#@")
	var c control
	c.press(dirRight, w)
	ctlRun(&c, w, 5)
	c.press(dirDown, w)
	c.stop()
	at := w.player.place
	ctlRun(&c, w, 30)
	if w.player.place != at || at.isCenter() || c.run != dirNone || c.turn != dirNone {
		t.Errorf("%+v then %+v, %+v", at, w.player.place, c)
	}
}

func TestControlActionsKeepTheRun(t *testing.T) {
	w := ctlWorld(t, "", "#@")
	var c control
	c.press(dirRight, w)
	c.bomb, c.detonate, c.throw = true, true, true
	in := c.next(w)
	if !in.bomb || !in.detonate || !in.throw || in.dir != dirRight {
		t.Errorf("move %+v", in)
	}
	w.tick(in)
	if in := c.next(w); in.bomb || in.detonate || in.throw || in.dir != dirRight {
		t.Errorf("next move %+v", in)
	}
}

func TestControlReset(t *testing.T) {
	w := ctlWorld(t, "", "#@")
	var c control
	c.press(dirRight, w)
	c.press(dirDown, w)
	c.bomb = true
	c.reset()
	if c != (control{}) || c.next(w) != (move{}) {
		t.Errorf("%+v", c)
	}
}

// A held key repeats. Repeating it must do the same as one press.
func TestControlRepeatedKey(t *testing.T) {
	for _, ms := range []int{33, 90} {
		for _, k := range []struct {
			name string
			keys []direction // The first at tick 0, the second at tick 30, which is then repeated.
		}{
			{"run", []direction{dirRight, dirRight}},
			{"turn", []direction{dirRight, dirDown}},
			{"opposite", []direction{dirRight, dirLeft}},
			{"blocked", []direction{dirUp, dirUp}},
		} {
			run := func(repeat bool) (path []place) {
				w := ctlWorld(t, "", "#@")
				var c control
				every := ms * ticksPerSecond
				next := 0
				for n := range 300 {
					switch {
					case n == 0:
						c.press(k.keys[0], w)
					case n == 30:
						c.press(k.keys[1], w)
						next = n*1000 + every
					case repeat && n > 30 && n*1000 >= next:
						c.press(k.keys[1], w)
						next += every
					}
					w.tick(c.next(w))
					path = append(path, w.player.place)
				}
				return path
			}
			once, held := run(false), run(true)
			for n := range once {
				if once[n] != held[n] {
					t.Errorf("%s at %d ms: tick %d at %+v, with one press %+v", k.name, ms, n, held[n], once[n])
					break
				}
			}
		}
	}
}
