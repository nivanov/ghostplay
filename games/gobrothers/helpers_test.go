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

// testLevel builds a level from the lower rows of a map. Rows are padded to the
// same width, and a rope far to the right gives the level its end.
func testLevel(t *testing.T, header string, lower ...string) *level {
	t.Helper()
	width := 60
	for _, s := range lower {
		width = max(width, len(s)+20)
	}
	all := slices.Concat(make([]string, rows-len(lower)), lower)
	for i := range all {
		all[i] += strings.Repeat(" ", width-len(all[i]))
	}
	all[0] = all[0][:width-1] + "|"
	data := "name: Test\nkind: surface\ntime: 400\nworld: 1\n" + header + "\nmap:\n" + strings.Join(all, "\n") + "\n"
	lv, err := parseLevel("levels/test.txt", data)
	if err != nil {
		t.Fatal(err)
	}
	return lv
}

// testWorld starts a test level with a player of a form.
func testWorld(t *testing.T, f form, lower ...string) *world {
	t.Helper()
	p := newPlayerState()
	p.form = f
	return newWorld(testLevel(t, "", lower...), 1, p, 1)
}

// flat is a floor that is long enough for all movement tests.
var flat = []string{
	"  @",
	strings.Repeat("#", 100),
}

var (
	idle  = action{}
	right = action{dir: 1}
	left  = action{dir: -1}
	run   = action{dir: 1, run: true}
	jump  = action{jump: true}
	duck  = action{duck: true}
)

// steps runs n ticks with the same keys and returns all events.
func steps(w *world, in action, n int) []event {
	var all []event
	for range n {
		all = append(all, w.tick(in)...)
	}
	return all
}

// until runs ticks until ok is true. It returns the number of ticks.
func until(t *testing.T, w *world, in action, limit int, ok func() bool) int {
	t.Helper()
	for i := 1; i <= limit; i++ {
		w.tick(in)
		if ok() {
			return i
		}
	}
	t.Fatalf("not reached in %d ticks; player at %d,%d status %d", limit, w.p.x/unit, w.p.y/unit, w.status)
	return 0
}

func count(events []event, kind eventKind) int {
	n := 0
	for _, e := range events {
		if e.kind == kind {
			n++
		}
	}
	return n
}

// place puts the player on the floor at a column.
func place(w *world, col int) { w.p.x = col*tileSize + (tileSize-w.p.w)/2 }

// tiles turns a distance in subs into tiles.
func tiles(subs int) float64 { return float64(subs) / tileSize }
