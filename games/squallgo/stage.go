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
	"embed"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

//go:embed stages/*.txt
var stageFiles embed.FS

// squad is a line of a stage file.
type squad struct {
	start, gap int // In ticks.
	path       int // Index into paths.
	ring       int
	kinds      []creatureKind
}

// stage is a stage that was read from its file, or made for the endless mode.
// It doesn't change, and all copies of a world share it.
type stage struct {
	number     int // 1 to 30, or the number of the endless stage.
	endless    bool
	kind       stageKind
	boss       bossKind
	region     int // 1 to 5, for colors and music.
	difficulty int // s in the formulas of the rules.
	name, hint string

	crown            bool
	turn             [3]int // Ticks for a turn of each ring, negative for the other way.
	step             [3]bool
	drift            int
	radiusX, radiusY [3]fix
	offset           [3]int32 // Angle of the first slot of each ring at the start.
	pairs            bool     // Gustlings dive in pairs.
	beam             bool
	bell             int // Ticks between two strikes of the bell that dives wait for, or 0.
	squads           []squad
}

var defaultTurn = [3]int{turnTicks, turnTicks, turnTicks}

var creatureNames = [creatureKinds]string{"drizzlet", "gustling", "murk", "hailback", "stormcrown"}

var ringNames = [3]string{"inner", "middle", "outer"}

var bossNames = [...]string{"", "Old Kettle", "The Chandelier", "Mother Murk", "Coil and Coda", "The Eye"}

// loadStage returns stage 1 to 30. An error is a mistake in an embedded file.
func loadStage(n int) (*stage, error) {
	if n < 1 || n > 30 {
		return nil, fmt.Errorf("no stage %d", n)
	}
	st := &stage{turn: defaultTurn, radiusX: ringRadiusX, radiusY: ringRadiusY}
	switch {
	case n%6 == 0:
		st.kind, st.boss = stageBoss, bossKind(n/6)
		st.name = bossNames[n/6]
	case n%6 == 3:
		st.kind, st.name = stageCalm, "Calm"
	default:
		file := fmt.Sprintf("stages/%02d.txt", n)
		data, err := stageFiles.ReadFile(file)
		if err != nil {
			return nil, err
		}
		if st, err = parseStage(file, string(data)); err != nil {
			return nil, err
		}
	}
	st.number, st.region, st.difficulty = n, (n-1)/6+1, n
	return st, nil
}

// token is a word of a stage file with its column, from 1.
type token struct {
	text string
	col  int
}

func tokens(s string, col int) []token {
	var all []token
	for i := 0; i < len(s); {
		if s[i] == ' ' || s[i] == '\t' || s[i] == '\r' {
			i++
			continue
		}
		j := i
		for j < len(s) && s[j] != ' ' && s[j] != '\t' && s[j] != '\r' {
			j++
		}
		all = append(all, token{s[i:j], col + i})
		i = j
	}
	return all
}

// parseStage reads a storm. Errors have the form "file:line:column: message".
func parseStage(file, text string) (*stage, error) {
	st := &stage{turn: defaultTurn, drift: eyeDrift, radiusX: ringRadiusX, radiusY: ringRadiusY}
	line := 0
	fail := func(col int, format string, args ...any) (*stage, error) {
		return nil, fmt.Errorf("%s:%d:%d: %s", file, line, col, fmt.Sprintf(format, args...))
	}
	for _, s := range strings.Split(text, "\n") {
		line++
		trimmed := strings.TrimSpace(s)
		if trimmed == "" || trimmed[0] == '#' {
			continue
		}
		if key, value, ok := strings.Cut(s, ":"); ok {
			name := strings.TrimSpace(key)
			col := len(key) + 2 + len(value) - len(strings.TrimLeft(value, " \t"))
			words := tokens(value, len(key)+2)
			value = strings.TrimSpace(value)
			keyCol := 1 + len(key) - len(strings.TrimLeft(key, " \t"))
			// numbers reads between lo and hi whole numbers.
			numbers := func(words []token, lo, hi int) ([]int, error) {
				if len(words) < lo || len(words) > hi {
					_, err := fail(col, "%s needs %d to %d numbers", name, lo, hi)
					return nil, err
				}
				var all []int
				for _, w := range words {
					n, err := strconv.Atoi(w.text)
					if err != nil {
						_, err = fail(w.col, "%q is not a number", w.text)
						return nil, err
					}
					all = append(all, n)
				}
				return all, nil
			}
			yes := func() (bool, error) {
				if value != "yes" && value != "no" {
					_, err := fail(col, "%s is yes or no", name)
					return false, err
				}
				return value == "yes", nil
			}
			var err error
			var n []int
			switch name {
			case "name":
				st.name = value
			case "hint":
				if len([]rune(value)) > 50 {
					return fail(col, "hint is longer than 50 characters")
				}
				st.hint = value
			case "crown":
				st.crown, err = yes()
			case "beam":
				st.beam, err = yes()
			case "pairs":
				if value != "gustling" {
					return fail(col, "only gustlings dive in pairs")
				}
				st.pairs = true
			case "bell":
				if n, err = numbers(words, 1, 1); err == nil {
					st.bell = n[0]
				}
			case "drift":
				if n, err = numbers(words, 1, 1); err == nil {
					st.drift = n[0]
				}
			case "turn":
				ring := 0
				for _, w := range words {
					if w.text == "step" && ring > 0 {
						st.step[ring-1] = true
						continue
					}
					sec, e := strconv.Atoi(w.text)
					if e != nil || sec == 0 || ring > 2 {
						return fail(w.col, "bad turn %q", w.text)
					}
					st.turn[ring] = sec * tickRate
					ring++
				}
				if ring != 3 {
					return fail(col, "turn needs 3 rings")
				}
			case "radius":
				if n, err = numbers(words, 6, 6); err == nil {
					for r := range 3 {
						st.radiusX[r], st.radiusY[r] = toFix(n[2*r]), toFix(n[2*r+1])
					}
				}
			case "offset":
				if n, err = numbers(words, 3, 3); err == nil {
					for r := range 3 {
						st.offset[r] = degrees(n[r])
					}
				}
			default:
				return fail(keyCol, "unknown key %q", name)
			}
			if err != nil {
				return nil, err
			}
			continue
		}
		w := tokens(s, 1)
		if len(w) != 6 {
			return fail(w[0].col, "a squad has start, path, creature, count, gap and ring")
		}
		var q squad
		var err error
		if q.start, err = strconv.Atoi(w[0].text); err != nil || q.start < 0 {
			return fail(w[0].col, "bad start %q", w[0].text)
		}
		var ok bool
		if q.path, ok = pathIndex(w[1].text); !ok {
			return fail(w[1].col, "unknown path %q", w[1].text)
		}
		// A list of creatures with commas is repeated over the squad.
		var mix []creatureKind
		col := w[2].col
		for _, word := range strings.Split(w[2].text, ",") {
			kind := creatureKinds
			for k, name := range creatureNames[:stormcrown] {
				if word == name {
					kind = creatureKind(k)
				}
			}
			if kind == creatureKinds {
				return fail(col, "unknown creature %q", word)
			}
			mix = append(mix, kind)
			col += len(word) + 1
		}
		count, err := strconv.Atoi(w[3].text)
		if err != nil || count < squadMin || count > squadMax {
			return fail(w[3].col, "a squad has %d to %d creatures", squadMin, squadMax)
		}
		for i := range count {
			q.kinds = append(q.kinds, mix[i%len(mix)])
		}
		if q.gap, err = strconv.Atoi(w[4].text); err != nil || q.gap < 0 {
			return fail(w[4].col, "bad gap %q", w[4].text)
		}
		if q.ring = slices.Index(ringNames[:], w[5].text); q.ring < 0 {
			return fail(w[5].col, "unknown ring %q", w[5].text)
		}
		if word, err := st.addSquad(q); err != nil {
			return fail(w[word].col, "%v", err)
		}
	}
	if st.name == "" {
		line = 1
		return fail(1, "missing name")
	}
	return st, nil
}

// addSquad adds a squad if it fits to the others. Stage files and made stages
// pass the same checks. With an error it returns the word of the stage file line
// that is wrong.
func (st *stage) addSquad(q squad) (int, error) {
	if n := len(q.kinds); n < squadMin || n > squadMax {
		return 3, fmt.Errorf("a squad has %d to %d creatures", squadMin, squadMax)
	}
	slots := len(q.kinds)
	for _, o := range st.squads {
		if o.ring == q.ring {
			slots += len(o.kinds)
		}
		if o.path == q.path && max(q.start-o.start, o.start-q.start) < squadApart {
			return 0, fmt.Errorf("2 squads on the path %s less than %d ticks apart", paths[q.path].name, squadApart)
		}
	}
	if slots > ringSlots[q.ring] {
		return 3, fmt.Errorf("too many creatures for the %s ring", ringNames[q.ring])
	}
	// A Murk is 2 dots wider than the others, and needs room.
	wide := q.ring == 2 || q.ring == 1 && st.radiusY[1] > ringRadiusY[1]
	if !wide && slices.Contains(q.kinds, murk) {
		return 2, fmt.Errorf("a murk has no room in the %s ring", ringNames[q.ring])
	}
	st.squads = append(st.squads, q)
	return 0, nil
}
