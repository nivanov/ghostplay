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
	"math/rand/v2"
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

// mapLevel builds a level from header lines, the lower rows of the map and any
// rooms after it.
func mapLevel(t *testing.T, header, rooms string, lower ...string) *level {
	t.Helper()
	width := 60
	for _, s := range lower {
		width = max(width, len(s)+20)
	}
	all := make([]string, rows-len(lower), rows)
	all = append(all, lower...)
	for i := range all {
		all[i] += strings.Repeat(" ", width-len(all[i]))
	}
	all[0] = all[0][:width-1] + "|"
	data := "name: Test\nkind: surface\ntime: 400\nworld: 1\nnext: 1-2\n" + header +
		"\nmap:\n" + strings.Join(all, "\n") + "\n\n" + rooms
	lv, err := parseLevel("levels/test.txt", data)
	if err != nil {
		t.Fatal(err)
	}
	return lv
}

// room returns the text of a room of a width, from its lower rows.
func room(header string, width int, lower ...string) string {
	all := make([]string, rows-len(lower), rows)
	all = append(all, lower...)
	for i := range all {
		all[i] += strings.Repeat(" ", width-len(all[i]))
	}
	return header + "\n" + strings.Join(all, "\n") + "\n\n"
}

func mapWorld(t *testing.T, f form, lv *level) *world {
	t.Helper()
	p := newPlayerState()
	p.form = f
	return newWorld(lv, 1, p, 1)
}

// waysLevel is a map with all lifts, springs, flues and a vine, for random play.
func waysLevel(t *testing.T) *level {
	t.Helper()
	header := `flue: 6 room r 2
warp: 40 3
vine: 12 7 sky 3
lift: 14 9 3 vertical -6
lift: 18 7 3 horizontal 6
lift: 27 5 2 up
lift: 30 5 2 down
lift: 33 10 3 falling
lift: 20 10 2 pair 24 10 3`
	rooms := room("room: r underground\nlying: 12 9 3\nexit: 12 main 46\nlift: 4 9 2 vertical -4", 16,
		"X", "X", "X", "X", "################", "################") +
		room("room: sky clouds\nback: main 3\nlift: 8 8 3 horizontal 10", 40,
			"   ooo", "=======", "")
	return mapLevel(t, header, rooms,
		"                   r",
		"            v",
		"",
		"      []                                []    []",
		"  @   ()  c     y    f   c    y    r    ()    ()  y   c",
		"##############     ####      ####    ##############################",
		"##############     ####      ####    ##############################")
}

// Random play from the places where the lifts, flues, springs and the vine are,
// because play from random places seldom finds them.
func TestRandomPlayAtTheWays(t *testing.T) {
	seeds := 300
	if testing.Short() {
		seeds = 30
	}
	lv := waysLevel(t)
	starts := []func(*world){
		func(w *world) { onRim(w, 6, 9) },
		func(w *world) { onRim(w, 40, 9) },
		func(w *world) {
			place(w, 16) // The spring.
			w.p.y = 10 * tileSize
		},
		func(w *world) {
			w.growVine(12, 7)
			steps(w, idle, 300)
			place(w, 12)
			w.p.y = 7 * tileSize
		},
		func(w *world) { w.dropIn(1, 7) },
		func(w *world) { w.dropIn(2, 9) },
	}
	for i := range newWorld(lv, 1, newPlayerState(), 1).here().lifts {
		starts = append(starts, func(w *world) { ontoLift(w, i, w.here().lifts[i].x>>16) })
	}
	for seed := range uint64(seeds) {
		p := newPlayerState()
		p.form = form(seed % 3)
		w := newWorld(lv, seed, p, 1+int(seed%2))
		starts[seed%uint64(len(starts))](w)
		r := rand.New(rand.NewPCG(seed, 2))
		var in action
		for i := range 1500 {
			if i == 0 || r.IntN(15) == 0 {
				in = action{dir: r.IntN(3) - 1, jump: r.IntN(3) == 0, run: r.IntN(2) == 0,
					duck: r.IntN(4) == 0, climb: r.IntN(3) == 0}
			}
			w.tick(in)
			checkWorld(t, w)
		}
	}
}
