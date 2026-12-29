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

package analyzer

import (
	"fmt"
	"slices"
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

// Verdict is what the analyzer found out about a map.
type Verdict uint8

const (
	// Unknown is for a map without a win that was found, but also without a proof that there is none.
	Unknown Verdict = iota
	// Winnable is for a map with a win that was played from the start to the door.
	Winnable
	// Impossible is for a map with a proof that nobody can win it.
	Impossible
)

// KeyPress is a key that the player presses in a tick. The first tick is 1.
type KeyPress struct {
	Tick int
	Key  Key
}

// Result is the result for a map.
type Result struct {
	Verdict Verdict
	Reason  string // Why the map isn't Winnable.
	Yams    int    // Yams in the map.
	Fewest  int    // The lowest number of yams that were left in a game.

	// The win, if the map is Winnable.
	Seed  uint64
	Keys  []KeyPress
	Ticks int
}

// attempt is how much work the analyzer puts into a search.
type attempt struct {
	seed               uint64
	beam, tries, steps int
}

// attempts are made until one of them wins. Different seeds change how long the guards keep their yams.
var attempts = []attempt{
	{seed: 1, beam: 8, tries: 4, steps: 2000},
	{seed: 2, beam: 32, tries: 6, steps: 4000},
	{seed: 3, beam: 128, tries: 8, steps: 8000},
}

// Analyze plays the map until it finds a win, and plays that win again from the start to check it.
func Analyze(l *Level) (Result, error) {
	var v View
	l.Start(1).Look(&v)
	r := Result{Yams: v.YamsLeft, Fewest: v.YamsLeft}
	if reason := findProof(l, &v); reason != "" {
		r.Verdict, r.Reason = Impossible, reason
		return r, nil
	}
	plan := newPlanner(&v.Grid, l.Door)
	for _, a := range attempts {
		s := solver{level: l, beam: a.beam, tries: a.tries, steps: a.steps, sweeps: 10, plan: plan}
		win, fewest := s.solve(a.seed)
		r.Fewest = min(r.Fewest, fewest)
		if win == nil {
			continue
		}
		r.Verdict, r.Seed, r.Ticks = Winnable, a.seed, win.tick
		for p := win.before; p != nil; p = p.before {
			r.Keys = append(r.Keys, KeyPress{Tick: p.tick, Key: p.key})
		}
		slices.Reverse(r.Keys)
		return r, r.check(l)
	}
	r.Reason = fmt.Sprintf("no win found, at least %d of %d yams were left", r.Fewest, r.Yams)
	return r, nil
}

// Proof returns why nobody can win the map, or "" if there is no proof. It is fast, because it doesn't play.
func Proof(l *Level) string {
	var v View
	l.Start(1).Look(&v)
	return findProof(l, &v)
}

// check plays the win from the start of the level, only with its keys.
func (r *Result) check(l *Level) error {
	g := l.Start(r.Seed)
	var v View
	keys := r.Keys
	for tick := 1; tick <= r.Ticks; tick++ {
		k := KeyNone
		if len(keys) > 0 && keys[0].Tick == tick {
			k, keys = keys[0].Key, keys[1:]
		}
		g.Press(k)
	}
	if g.Look(&v); !v.Won || v.Lost || v.YamsLeft > 0 || v.Ticks != r.Ticks || len(keys) > 0 {
		return fmt.Errorf("%s: the win can't be repeated: won %t, lost %t, %d yams left after %d ticks",
			l.Name, v.Won, v.Lost, v.YamsLeft, v.Ticks)
	}
	return nil
}

// findProof returns why nobody can win the map, or "" if it finds no proof. It uses ways that allow more than
// the game does. A guard can also take a yam away, so only yams that no guard can get to count.
func findProof(l *Level, v *View) string {
	w := newWays(&v.Grid)
	byPlayer := w.reach(v.Player.id())
	byGuard := w.reach(l.Guards[0].id(), l.Guards[1].id())
	touched := func(reached *[numPlaces]bool, cell int) bool {
		return slices.ContainsFunc(touching(cell), func(p int) bool { return reached[p] })
	}
	at := func(cell int) string { return fmt.Sprintf("column %d, row %d", cell/Height, cell%Height) }

	if !byPlayer[l.Door.id()] {
		return "there is no way to the door"
	}
	var yams []int // Those that only the player can take.
	for _, yam := range yamsOf(&v.Grid) {
		if touched(byGuard, yam) {
			continue
		}
		if !touched(byPlayer, yam) {
			return fmt.Sprintf("nobody can get to the yam in %s", at(yam))
		}
		yams = append(yams, yam)
	}
	after := make([]*[numPlaces]bool, len(yams))
	for i, yam := range yams {
		after[i] = w.reach(touching(yam)...)
		if !after[i][l.Door.id()] {
			return fmt.Sprintf("there is no way to the door from the yam in %s", at(yam))
		}
		for j, other := range yams[:i] {
			if !touched(after[i], other) && !touched(after[j], yam) {
				return fmt.Sprintf("the player can't take both the yam in %s and the one in %s", at(other), at(yam))
			}
		}
	}
	return ""
}

// reach returns the places that an actor can get to, if all shafts can be open.
func (w *ways) reach(from ...int) *[numPlaces]bool {
	reached := new([numPlaces]bool)
	for _, p := range from {
		reached[p] = true
	}
	for open := slices.Clone(from); len(open) > 0; {
		p := open[len(open)-1]
		open = open[:len(open)-1]
		add := func(to int) {
			if !reached[to] {
				reached[to] = true
				open = append(open, to)
			}
		}
		for _, e := range w.out[p] {
			if e.cost > 0 {
				add(int(e.to))
			}
		}
		for i := range w.shafts {
			if s := &w.shafts[i]; s.from == p {
				add(s.to)
			}
		}
	}
	return reached
}
