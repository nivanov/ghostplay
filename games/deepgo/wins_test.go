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
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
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

// This file records the wins of the made rounds and replays them. Record round NN, or all, with
//
//	go test ./games/deepgo -run TestRecordWins -record=NN
//
// A file testdata/wins/NN.txt has a line with the seed of the world, and then the actions of the ticks: u, l,
// d, r for a direction, . for nothing, t before a direction for a throw, each with a count if it repeats.

var record = flag.String("record", "", "round to record a win for, or all")

const (
	winSeeds    = 40
	winMaxTicks = 8 * 60 * ticksPerSecond
)

type win struct {
	seed    uint64
	actions []action
}

const dirLetters = ".uldr"

func (a action) token() string {
	s := dirLetters[a.dir : a.dir+1]
	if a.isThrow {
		return "t" + s
	}
	return s
}

func (v win) encode() string {
	var out, line strings.Builder
	fmt.Fprintf(&out, "seed %d\n", v.seed)
	for i := 0; i < len(v.actions); {
		n := 1
		for i+n < len(v.actions) && v.actions[i+n] == v.actions[i] {
			n++
		}
		s := v.actions[i].token()
		if n > 1 {
			s += strconv.Itoa(n)
		}
		if line.Len()+len(s) > 100 {
			out.WriteString(strings.TrimSpace(line.String()) + "\n")
			line.Reset()
		}
		line.WriteString(s + " ")
		i += n
	}
	out.WriteString(strings.TrimSpace(line.String()) + "\n")
	return out.String()
}

func decodeWin(text string) (win, error) {
	var v win
	first, rest, _ := strings.Cut(text, "\n")
	if _, err := fmt.Sscanf(first, "seed %d", &v.seed); err != nil {
		return v, fmt.Errorf("first line: %w", err)
	}
	for _, f := range strings.Fields(rest) {
		var a action
		s, isThrow := strings.CutPrefix(f, "t")
		a.isThrow = isThrow
		d := -1
		if s != "" {
			d = strings.IndexByte(dirLetters, s[0])
		}
		if d < 0 {
			return v, fmt.Errorf("bad action %q", f)
		}
		a.dir = dir(d)
		n := 1
		if len(s) > 1 {
			var err error
			if n, err = strconv.Atoi(s[1:]); err != nil {
				return v, fmt.Errorf("bad action %q", f)
			}
		}
		for range n {
			v.actions = append(v.actions, a)
		}
	}
	return v, nil
}

// playBot lets the bot play a round until it is over.
func playBot(r *round, seed uint64, maxTicks int) (win, *world) {
	w, b := newWorld(r, seed), newBot(seed)
	v := win{seed: seed}
	for range maxTicks {
		if w.phase == phaseWon || w.phase == phaseLost {
			break
		}
		a := b.next(w)
		v.actions = append(v.actions, a)
		w.tick(a)
	}
	return v, w
}

func winFile(number int) string {
	return filepath.Join("testdata", "wins", fmt.Sprintf("%02d.txt", number))
}

// filchRounds are the rounds that are about the Filch.
var filchRounds = []int{13, 14, 18}

// steals returns how often a Filch takes the lantern in a recorded win.
func steals(r *round, v win) int {
	w, n := newWorld(r, v.seed), 0
	for _, a := range v.actions {
		for _, e := range w.tick(a) {
			if e.kind == evSteal {
				n++
			}
		}
	}
	return n
}

func TestRecordWins(t *testing.T) {
	if *record == "" {
		t.Skip("no -record flag")
	}
	// Each file is read on its own, so that a bad one doesn't stop the others.
	files, err := filepath.Glob(filepath.Join("rounds", "*.txt"))
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range files {
		number, _ := strconv.Atoi(strings.TrimSuffix(filepath.Base(file), ".txt"))
		if *record != "all" && *record != strconv.Itoa(number) && *record != fmt.Sprintf("%02d", number) {
			continue
		}
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		r, err := parseRound(file, string(data))
		if err != nil {
			t.Error(err)
			continue
		}
		var best win
		lives, seeds, rank := 0, 0, 0
		// A win without a death is the best one. In the rounds that are about the Filch, it shows a theft too.
		want := startLives * 2
		if slices.Contains(filchRounds, r.number) {
			want++
		}
		for seed := uint64(1); seed <= winSeeds && rank < want; seed++ {
			v, w := playBot(r, seed, winMaxTicks)
			seeds++
			if w.phase != phaseWon {
				continue
			}
			n := w.lives * 2
			if slices.Contains(filchRounds, r.number) && steals(r, v) > 0 {
				n++
			}
			if n > rank {
				best, lives, rank = v, w.lives, n
			}
		}
		if lives == 0 {
			t.Errorf("round %d: no win with %d seeds", r.number, seeds)
			continue
		}
		t.Logf("round %d: seed %d, %d deaths, %d ticks, %d seeds tried", r.number, best.seed, startLives-lives,
			len(best.actions), seeds)
		if err := os.MkdirAll(filepath.Dir(winFile(r.number)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(winFile(r.number), []byte(best.encode()), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestWins(t *testing.T) {
	rounds, err := loadRounds()
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range rounds {
		t.Run(fmt.Sprintf("%02d", r.number), func(t *testing.T) {
			data, err := os.ReadFile(winFile(r.number))
			if err != nil {
				t.Fatalf("no recorded win: %v", err)
			}
			v, err := decodeWin(string(data))
			if err != nil {
				t.Fatal(err)
			}
			w := newWorld(r, v.seed)
			for _, a := range v.actions {
				w.tick(a)
			}
			if w.phase != phaseWon {
				t.Fatalf("the round is not won: phase %d, %d creatures left", w.phase, w.creaturesLeft())
			}
			if slices.Contains(filchRounds, r.number) && steals(r, v) == 0 {
				t.Error("no Filch takes the lantern")
			}
		})
	}
}

func TestWinEncoding(t *testing.T) {
	v := win{seed: 7, actions: []action{{}, {}, {dir: dirUp}, {dir: dirRight, isThrow: true}, {isThrow: true}}}
	got, err := decodeWin(v.encode())
	if err != nil || got.seed != v.seed || !slices.Equal(got.actions, v.actions) {
		t.Fatalf("got %v %v from %q", got, err, v.encode())
	}
}
