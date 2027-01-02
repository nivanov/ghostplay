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

import (
	"strings"
	"testing"
)

// stageTable is a second copy of the table of the storms in spec.md: slots of the
// inner, middle and outer ring, then Drizzlets, Gustlings, Murks and Hailbacks.
var stageTable = map[int]struct {
	name  string
	rings [3]int
	kinds [4]int
}{
	1:  {"First Drops", [3]int{0, 12, 0}, [4]int{12, 0, 0, 0}},
	2:  {"Pinwheel", [3]int{6, 10, 0}, [4]int{10, 6, 0, 0}},
	4:  {"Two Winds", [3]int{6, 0, 14}, [4]int{12, 8, 0, 0}},
	5:  {"Squall Line", [3]int{4, 10, 6}, [4]int{10, 8, 2, 0}},
	7:  {"Hailstones", [3]int{4, 10, 0}, [4]int{10, 0, 0, 4}},
	8:  {"Anvil", [3]int{4, 8, 8}, [4]int{8, 6, 0, 6}},
	10: {"Crosswind", [3]int{6, 0, 14}, [4]int{6, 10, 0, 4}},
	11: {"Shutters", [3]int{6, 8, 8}, [4]int{8, 6, 0, 8}},
	13: {"Blind Alley", [3]int{4, 12, 0}, [4]int{12, 0, 4, 0}},
	14: {"Lighthouse", [3]int{6, 6, 10}, [4]int{8, 6, 4, 4}},
	16: {"Soup", [3]int{6, 4, 10}, [4]int{14, 0, 6, 0}},
	17: {"Slow Bell", [3]int{6, 8, 10}, [4]int{6, 8, 4, 6}},
	19: {"Live Wire", [3]int{6, 6, 10}, [4]int{10, 8, 0, 4}},
	20: {"Whirligig", [3]int{6, 8, 8}, [4]int{8, 14, 0, 0}},
	22: {"Ironclad", [3]int{6, 8, 8}, [4]int{8, 0, 2, 12}},
	23: {"Downpour", [3]int{6, 10, 10}, [4]int{20, 6, 0, 0}},
	25: {"Eyewall", [3]int{6, 12, 6}, [4]int{8, 8, 0, 8}},
	26: {"Undertow", [3]int{6, 10, 12}, [4]int{10, 8, 6, 4}},
	28: {"All Hands", [3]int{6, 10, 14}, [4]int{12, 8, 4, 6}},
	29: {"Last Light", [3]int{6, 12, 16}, [4]int{10, 10, 6, 8}},
}

func TestStageTable(t *testing.T) {
	if len(stageTable) != 20 {
		t.Fatalf("%d storms", len(stageTable))
	}
	for n := 1; n <= 30; n++ {
		st, err := loadStage(n)
		if err != nil {
			t.Fatal(err)
		}
		want, storm := stageTable[n]
		if storm != (st.kind == stageStorm) || (n%6 == 0) != (st.kind == stageBoss) || st.region != (n-1)/6+1 || st.difficulty != n {
			t.Errorf("stage %d: kind %d, region %d", n, st.kind, st.region)
		}
		if st.kind == stageBoss && st.boss != bossKind(n/6) {
			t.Errorf("stage %d: boss %d", n, st.boss)
		}
		if !storm {
			continue
		}
		var rings [3]int
		var kinds [4]int
		for _, q := range st.squads {
			rings[q.ring] += len(q.kinds)
			for _, k := range q.kinds {
				kinds[k]++
			}
		}
		if st.name != want.name || rings != want.rings || kinds != want.kinds || st.crown != (n > 1) || st.hint == "" {
			t.Errorf("stage %d %q: rings %v, kinds %v, crown %v", n, st.name, rings, kinds, st.crown)
		}
	}
}

func TestStageParserErrors(t *testing.T) {
	const ok = "name: A\n0 hook-left drizzlet 5 10 middle\n"
	if _, err := parseStage("x", ok); err != nil {
		t.Fatal(err)
	}
	for text, want := range map[string]string{
		ok + "wind: 3":                              "x:3:1: unknown key",
		ok + "0 loop drizzlet 5 10 inner":           "x:3:3: unknown path",
		ok + "0 wave-left crow 5 10 inner":          "x:3:13: unknown creature",
		ok + "0 wave-left drizzlet,crow 5 10 inner": "x:3:22: unknown creature",
		ok + "0 wave-left drizzlet 5 10 top":        "x:3:27: unknown ring",
		"0 hook-left drizzlet 5 10 middle\n":        "x:1:1: missing name",
		ok + "hint: " + strings.Repeat("a", 51):     "x:3:7: hint",
		ok + "0 wave-left drizzlet 7 10 inner":      "x:3:22: too many creatures",
		ok + "0 wave-left drizzlet 2 10 inner":      "x:3:22: a squad has",
		ok + "0 wave-left drizzlet 9 10 outer":      "x:3:22: a squad has",
		ok + "59 hook-left drizzlet 3 10 inner":     "x:3:1: 2 squads",
		ok + "turn: 24 24":                          "x:3:7: turn needs",
		ok + "turn: 24 x 24":                        "x:3:10: bad turn",
		ok + "drift: x":                             "x:3:8: \"x\" is not",
		ok + "radius: 1 2":                          "x:3:9: radius needs",
		ok + "crown: maybe":                         "x:3:8: crown is",
		ok + "0 wave-left murk 3 10 middle":         "x:3:13: a murk",
		ok + "pairs: murk":                          "x:3:8: only",
		ok + "x wave-left drizzlet 5 10 inner":      "x:3:1: bad start",
		ok + "0 wave-left drizzlet 5 -1 inner":      "x:3:24: bad gap",
		ok + "0 wave-left drizzlet 5":               "x:3:1: a squad has",
	} {
		if _, err := parseStage("x", text); err == nil || !strings.HasPrefix(err.Error(), want) {
			t.Errorf("%q: %v, want %q", text, err, want)
		}
	}
}

func TestStagePaths(t *testing.T) {
	for i := range paths {
		p := &paths[i]
		var onField fix
		for j := 1; j < len(p.pts); j++ {
			q := p.pts[j]
			if !inField(q) {
				continue
			}
			onField += p.dist[j] - p.dist[j-1]
			// The skiff reaches up to row 67. A creature reaches 3 dots down.
			if q.y > toFix(62) {
				t.Errorf("%s comes in on top of the skiff at %d, %d", p.name, q.x.dots(), q.y.dots())
				break
			}
		}
		if ticks := int(onField / perTick(pathSpeed)); ticks < 2*tickRate {
			t.Errorf("%s is %d ticks on the field", p.name, ticks)
		}
	}
}
