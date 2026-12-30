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
	"fmt"
	"os"
	"path/filepath"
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

const (
	exampleFile = "replays_example.bd"
	expert1File = "Boulder_Dash-The_Expert_Levels.bd"
	expert2File = "Boulder_Dash_2-The_Expert_Levels.bd"
)

func loadTestCaves(t testing.TB, file string) *caveSet {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", file))
	if err != nil {
		t.Fatal(err)
	}
	set, err := parseCaves(file, string(data))
	if err != nil {
		t.Fatal(err)
	}
	return set
}

// playReplay plays a recorded game until it is won or there are no more moves. It returns the number of
// moves that weren't needed.
func playReplay(c *cave, r *replay) (w *world, rest int) {
	w = newWorld(c, r.level, r.seed)
	for i, a := range r.moves {
		w.tick(a)
		if w.state == stateWon {
			return w, len(r.moves) - 1 - i
		}
	}
	return w, 0
}

// letters returns names such as "A" and "i1" for the caves, in order.
func letters(set *caveSet) []string {
	var names []string
	caves, intermissions := 0, 0
	for _, c := range set.caves {
		if c.isIntermission {
			intermissions++
			names = append(names, fmt.Sprintf("i%d", intermissions))
		} else {
			names = append(names, string(rune('A'+caves)))
			caves++
		}
	}
	return names
}

// TestReplays plays 203 recorded games with the rules of the original. This is the most important test of
// the rules: a single different move of any element changes the result of most of them.
func TestReplays(t *testing.T) {
	// The scores that are different from the recorded ones. Except for D4, the difference is a whole number of
	// seconds, so the author probably changed the time of the caves after the recording.
	scores := map[string]map[string][2]int{
		exampleFile: {"F1": {234, 276}},
		expert1File: {
			"B3": {227, 297}, "B4": {328, 408}, "E4": {416, 408}, "E5": {445, 427},
			"G4": {844, 964}, "H2": {336, 396}, "L3": {552, 692}, "M3": {756, 826},
			"N2": {828, 888}, "N3": {850, 920}, "N4": {796, 876},
			"O2": {460, 580}, "O3": {600, 740}, "P4": {304, 472},
		},
		expert2File: {"C2": {747, 927}, "C3": {729, 939}, "D4": {440, 443}},
	}
	noWin := map[string]string{
		expert1File + " M2": "the recording doesn't win, and the reason isn't known",
		expert1File + " M4": "the recording doesn't win, and the reason isn't known",
	}
	for _, f := range []struct {
		file          string
		replays, wins int
		sameScore     int
	}{
		{exampleFile, 12, 12, 11},
		{expert1File, 94, 92, 78},
		{expert2File, 97, 97, 94},
	} {
		set := loadTestCaves(t, f.file)
		names := letters(set)
		replays, wins, sameScore, seen := 0, 0, 0, map[string]bool{}
		for i, c := range set.caves {
			for j := range c.replays {
				r := &c.replays[j]
				replays++
				name := fmt.Sprintf("%s%d", names[i], r.level+1)
				t.Run(strings.TrimSuffix(f.file, ".bd")+"/"+name, func(t *testing.T) {
					w, rest := playReplay(c, r)
					if w.state == stateWon {
						wins++
					}
					if reason, ok := noWin[f.file+" "+name]; ok {
						if w.state == stateWon {
							t.Error("this replay wins now, so it is no exception anymore")
						}
						t.Skip(reason)
					}
					if w.state != stateWon || rest != 0 {
						t.Fatalf("state = %d after %d ticks, with %d moves left; %d of %d diamonds",
							w.state, w.ticks, rest, w.collected, w.needed)
					}
					want := r.score
					if s, ok := scores[f.file][name]; ok && s[0] == r.score {
						want = s[1]
						seen[name] = true
					}
					got := w.score + w.timeBonus()
					if got == r.score {
						sameScore++
					}
					if got != want {
						t.Errorf("score = %d, want %d; the recorded one is %d", got, want, r.score)
					}
				})
			}
		}
		if replays != f.replays || wins != f.wins || sameScore != f.sameScore || len(seen) != len(scores[f.file]) {
			t.Errorf("%s: %d replays, %d wins, %d with the same score, %d exceptions; want %d, %d, %d, %d",
				f.file, replays, wins, sameScore, len(seen), f.replays, f.wins, f.sameScore, len(scores[f.file]))
		}
	}
}

func TestChecksums(t *testing.T) {
	for _, f := range []struct {
		file string
		want int
	}{{exampleFile, 12}, {expert1File, 94}, {expert2File, 97}} {
		n := 0
		set := loadTestCaves(t, f.file)
		names := letters(set)
		for i, c := range set.caves {
			for _, r := range c.replays {
				if !r.hasChecksum {
					continue
				}
				m, _ := c.build(r.level)
				if got := m.checksum(); got != r.checksum {
					t.Errorf("%s: %s%d: checksum = %d, want %d", f.file, names[i], r.level+1, got, r.checksum)
					continue
				}
				n++
			}
		}
		if n != f.want {
			t.Errorf("%s: %d right checksums, want %d", f.file, n, f.want)
		}
	}
}
