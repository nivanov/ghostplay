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
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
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

// Wins, the bot and the tools of a map author. All commands run from the root
// of the repository. <id> is a level such as 3-2, or all (then add -timeout 1h).
//
//	go test ./games/gobrothers
//		Plays all recorded wins again and checks the rules for maps. A message
//		of a map check names the file and the column.
//	go test ./games/gobrothers -run Maps -v
//		The map checks, with the list of levels that have no file or no win.
//	go test ./games/gobrothers -run Show -show <id> [-quest 2] -v
//		Prints the level with the way of the bot (dots), the seconds at which
//		it reached each part, where it got stuck (%) and the furthest column.
//	go test ./games/gobrothers -run Search -search <id> [-quest 2] -v
//		Lets the bot find a win and writes it to testdata/wins. Do this after
//		each change of a map. Add -fallback for a win with the keys of the
//		controls without key releases (1-1, 2-3, 3-1, 4-3, 5-4).
//	go test ./games/gobrothers -run Rule4 -rule4 <id> [-quest 2] -v
//		Starts the bot at 20 random places of the recorded win. From each one
//		it has to reach the end or lose a life, else the place is a trap.
//	go test ./games/gobrothers -run Worse -worse <id> [-quest 2] -v
//		20 games of the worse bot, the lives that it lost and where.
//
// If the bot can't win: look at -show, and check the place in the map. A gap or
// a wall may be too wide or too high, or there is no way back from it.

var (
	searchFlag   = flag.String("search", "", "find a win of this `level` or all and write it to testdata/wins")
	showFlag     = flag.String("show", "", "print this `level` with the way of the bot")
	rule4Flag    = flag.String("rule4", "", "look for traps in this `level` or all")
	worseFlag    = flag.String("worse", "", "count the lives that the worse bot loses in this `level` or all")
	questFlag    = flag.Int("quest", 1, "quest for -search, -show, -rule4 and -worse")
	fallbackFlag = flag.Bool("fallback", false, "use only the keys of the fallback for -search and -show")
)

// botPlans is the number of plans after which a search gives up.
const botPlans = 1500

// fallbackLevels have a win with the keys of the fallback alone.
var fallbackLevels = []string{"1-1", "2-3", "3-1", "4-3", "5-4"}

func fallbackName(level string) string { return "testdata/wins/" + level + ".fallback.txt" }

// levelIDs returns the levels that have a file, in their order.
func levelIDs(t *testing.T) []string {
	t.Helper()
	files, err := levelFiles.ReadDir("levels")
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, f := range files {
		ids = append(ids, strings.TrimSuffix(f.Name(), ".txt"))
	}
	return ids
}

// forLevels runs f for the level of a flag, or for all levels side by side.
func forLevels(t *testing.T, flagValue string, f func(t *testing.T, lv *level)) {
	t.Helper()
	if flagValue == "" {
		t.Skip("runs only with its flag")
	}
	ids := []string{flagValue}
	if flagValue == "all" {
		ids = levelIDs(t)
	}
	for _, id := range ids {
		t.Run(id, func(t *testing.T) {
			if flagValue == "all" {
				t.Parallel()
			}
			lv, err := loadLevel(id)
			if err != nil {
				t.Fatal(err)
			}
			f(t, lv)
		})
	}
}

// playWin plays a recorded win with the real rules.
func playWin(t *testing.T, v win) *world {
	t.Helper()
	lv, err := loadLevel(v.level)
	if err != nil {
		t.Fatal(err)
	}
	w := newWorld(lv, v.seed, newPlayerState(), v.quest)
	// Rule 3: the ground that a jump lands on was in the view at the jump.
	jumpView, jumpArea := 0, -1
	for i, in := range v.actions {
		events := w.tick(in)
		if w.swimming() {
			jumpArea = -1 // The jump ended in a pool.
		}
		for _, e := range events {
			switch e.kind {
			case evJumpSmall, evJumpBig:
				jumpView, jumpArea = w.scroll+viewTiles*tileSize, w.cur
			case evLand:
				if jumpArea == w.cur {
					if left := groundStart(w); left*tileSize >= jumpView {
						t.Errorf("%s: column %d: the landing of a jump (tick %d) was not in the view, which ended at column %d",
							v.level, left, i, jumpView/tileSize)
					}
				}
				jumpArea = -1
			}
		}
		if w.status == statusDying || w.status == statusDead {
			t.Fatalf("%s: a life is lost in tick %d at column %d", v.level, i, w.p.x/tileSize)
		}
	}
	return w
}

// groundStart returns the first column of the ledge that the player stands on.
func groundStart(w *world) int {
	col, row := w.p.x>>16, w.p.y>>16
	a := w.here()
	for !a.tileAt(col, row).solid() && col < (w.p.x+w.p.w-1)>>16 {
		col++
	}
	for col > 0 && a.tileAt(col-1, row).solid() && !a.tileAt(col-1, row-1).solid() {
		col--
	}
	return col
}

func TestRecordedWins(t *testing.T) {
	entries, err := winFiles.ReadDir("testdata/wins")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		t.Run(e.Name(), func(t *testing.T) {
			t.Parallel()
			data, err := winFiles.ReadFile("testdata/wins/" + e.Name())
			if err != nil {
				t.Fatal(err)
			}
			v, err := parseWin(string(data))
			if err != nil {
				t.Fatal(err)
			}
			name := "testdata/wins/" + e.Name()
			if v.quest != 1 && v.quest != 2 {
				t.Fatalf("no quest %d", v.quest)
			}
			if name != winName(v.level, v.quest) && (name != fallbackName(v.level) || v.quest != 1) {
				t.Errorf("the file is for level %s, quest %d", v.level, v.quest)
			}
			w := playWin(t, v)
			if w.status != statusWon {
				t.Errorf("not won, status %d at column %d. Record it again with -search %s",
					w.status, w.p.x/tileSize, v.level)
			}
			if name == fallbackName(v.level) {
				if at := fallbackKeys(w.lv, v); at >= 0 {
					t.Errorf("impossible fallback input at tick %d", at)
				}
			}
			if w.warp != 0 {
				t.Errorf("the win takes the warp to world %d, it has to finish the level", w.warp)
			}
			if v.String() != strings.ReplaceAll(string(data), "\r\n", "\n") {
				t.Error("writing it again gives another text")
			}
		})
	}
}

// Each level that has a file needs a win in both quests.
func TestAllWins(t *testing.T) {
	ids := levelIDs(t)
	var missing []string
	need := func(name string) {
		if _, err := winFiles.ReadFile(name); err != nil {
			missing = append(missing, strings.TrimPrefix(name, "testdata/wins/"))
		}
	}
	for _, id := range ids {
		need(winName(id, 1))
		need(winName(id, 2))
		if slices.Contains(fallbackLevels, id) {
			need(fallbackName(id))
		}
	}
	if len(missing) > 0 {
		t.Errorf("no recorded win: %s", strings.Join(missing, " "))
	}
}

// fallbackKeys returns the first tick of the actions that no key presses give
// in the controls without key releases, or -1. At most one key is pressed in
// each frame.
func fallbackKeys(lv *level, v win) int {
	w := newWorld(lv, v.seed, newPlayerState(), v.quest)
	end := 0 // Keys do nothing after the rope or the lever.
	for end < len(v.actions) && endOf(w) == stepOn {
		w.tick(v.actions[end])
		end++
	}
	// All states that the control can be in after the frames so far.
	states := map[control]bool{{}: true}
	for at := 0; at < end; at += ticksPerFrame {
		next := map[control]bool{}
		for c := range states {
		keys:
			for key := range fallKeys {
				d := botKeys{c: c, n: at}
				d.press(key)
				for _, in := range v.actions[at:min(at+ticksPerFrame, end)] {
					if d.tick() != in {
						continue keys
					}
				}
				// A key that can't count as repeated anymore is forgotten.
				if now := d.now(); now.Sub(d.c.lastAt) >= repeatGap && (d.c.repeated || now.Sub(d.c.pressedAt) > firstRepeat) {
					d.c.last, d.c.pressedAt, d.c.lastAt, d.c.repeated = 0, time.Time{}, time.Time{}, false
				}
				next[d.c] = true
			}
		}
		if len(next) == 0 {
			return at
		}
		states = next
	}
	return -1
}

// solve lets the bot play a level, with other seeds if one doesn't work.
func solve(lv *level, quest int, fallback bool, seeds int) (v win, best botResult) {
	for seed := uint64(1); seed <= uint64(seeds); seed++ {
		b := newBot(newWorld(lv, seed, newPlayerState(), quest), seed, fallback)
		r := b.run(botPlans)
		if seed == 1 || r.won || r.col > best.col {
			v = win{level: lv.id, seed: seed, quest: quest, actions: slices.Clone(r.actions)}
			best = r
		}
		if r.won {
			break
		}
	}
	return v, best
}

func TestSearch(t *testing.T) {
	forLevels(t, *searchFlag, func(t *testing.T, lv *level) {
		start := time.Now()
		v, r := solve(lv, *questFlag, *fallbackFlag, 2)
		if !r.won {
			t.Fatalf("levels/%s.txt: no win. Furthest column %d, gave up at column %d row %d of %s. Look at -show %s",
				lv.id, r.col, r.stuck.col, r.stuck.row, r.area, lv.id)
		}
		if w := playWin(t, v); w.status != statusWon || w.warp != 0 {
			t.Fatalf("the actions of the bot do not win: status %d", w.status)
		}
		name := winName(v.level, v.quest)
		if *fallbackFlag {
			name = fallbackName(v.level)
		}
		if err := os.WriteFile(name, []byte(v.String()), 0o644); err != nil {
			t.Fatal(err)
		}
		t.Logf("%s: won after %.1f seconds of play, %d plans, found in %v", name,
			float64(len(v.actions))/ticksPerSecond, r.plans, time.Since(start).Round(time.Millisecond))
	})
}

func TestShow(t *testing.T) {
	forLevels(t, *showFlag, func(t *testing.T, lv *level) {
		v, r := solve(lv, *questFlag, *fallbackFlag, 1)
		t.Log("\n" + showWay(lv, v, r))
	})
}

// levelRows returns the rows of the areas of a level file as they are written.
func levelRows(t testing.TB, id string) [][]string {
	data, err := levelFiles.ReadFile("levels/" + id + ".txt")
	if err != nil {
		t.Fatal(err)
	}
	p := &parser{file: id, lv: &level{}}
	p.split(string(data))
	var all [][]string
	for _, a := range p.areas {
		all = append(all, a.rows)
	}
	return all
}

// showWay draws the areas of a level with the way of the bot.
func showWay(lv *level, v win, r botResult) string {
	p := &parser{file: lv.id, lv: &level{}}
	data, err := levelFiles.ReadFile("levels/" + lv.id + ".txt")
	if err != nil {
		return err.Error()
	}
	p.split(string(data))
	maps := make([][][]byte, len(p.areas))
	times := make([][]int, len(p.areas)) // Ticks at which a column was first reached.
	for i, a := range p.areas {
		for _, row := range a.rows {
			maps[i] = append(maps[i], []byte(row))
		}
		times[i] = make([]int, lv.areas[i].width)
	}
	mark := func(area, col, row int, c byte) {
		if row >= 0 && row < rows && col >= 0 && col < len(maps[area][row]) && (maps[area][row][col] == ' ' || c != '.') {
			maps[area][row][col] = c
		}
	}
	w := newWorld(lv, v.seed, newPlayerState(), v.quest)
	for i, in := range v.actions {
		w.tick(in)
		if w.status != statusPlay {
			continue
		}
		col, row := cellOf(w)
		mark(w.cur, col, row, '.')
		if times[w.cur][col] == 0 {
			times[w.cur][col] = i + 1
		}
	}
	var b strings.Builder
	if !r.won {
		i := max(slices.IndexFunc(lv.areas, func(a *areaDef) bool { return a.name == r.area }), 0)
		mark(i, r.stuck.col, r.stuck.row, '%')
		fmt.Fprintf(&b, "NOT WON: furthest column %d, gave up at column %d row %d of %s (%%)\n",
			r.col, r.stuck.col, r.stuck.row, r.area)
	} else {
		fmt.Fprintf(&b, "won after %.1f seconds\n", float64(len(v.actions))/ticksPerSecond)
	}
	const part = 80
	for i, a := range p.areas {
		for from := 0; from < lv.areas[i].width; from += part {
			to := min(from+part, lv.areas[i].width)
			fmt.Fprintf(&b, "\n%s, columns %d to %d\n", a.name, from, to-1)
			for c := from; c < to; c += 10 {
				fmt.Fprintf(&b, "%-10d", c)
			}
			b.WriteString("\n")
			for _, row := range maps[i] {
				fmt.Fprintf(&b, "%s\n", row[from:to])
			}
			// Seconds at which each tenth column was reached first.
			for c := from; c < to; c += 10 {
				s := "-"
				for x := c; x < min(c+10, to); x++ {
					if n := times[i][x]; n > 0 {
						s = fmt.Sprintf("%.1fs", float64(n)/ticksPerSecond)
						break
					}
				}
				fmt.Fprintf(&b, "%-10s", s)
			}
			b.WriteString("\n")
		}
	}
	return b.String()
}

// A player on the very edge may already be doomed. Check every sequence
// of bot moves for half a second, with the real seed and no pruning.
func forcedLoss(w *world, stepsLeft int) bool {
	if stepsLeft == 0 || w.time*timerTicks-w.clock <= stepsLeft*botStep {
		return false
	}
	for _, m := range botMoves {
		c := w.clone()
		end := runStep(c, nil, m, false, nil)
		if end == stepGoal || end == stepOn && !forcedLoss(c, stepsLeft-1) {
			return false
		}
	}
	return true
}

func TestRule4(t *testing.T) {
	forLevels(t, *rule4Flag, func(t *testing.T, lv *level) {
		v, err := loadWin(lv.id, *questFlag)
		if err != nil {
			t.Fatalf("record a win first: %v", err)
		}
		r := rng{1}
		places := 0
		for attempts := 0; places < 20 && attempts < 400; attempts++ {
			// A random place: a part of the win, then random keys.
			w := newWorld(lv, v.seed, newPlayerState(), v.quest)
			cut := r.between(0, len(v.actions)-1)
			for _, in := range v.actions[:cut] {
				w.tick(in)
			}
			var in action
			for i := 0; i < 4*ticksPerSecond && w.status == statusPlay; i++ {
				if i%12 == 0 {
					in = botMoves[r.between(0, len(botMoves)-1)].act
				}
				w.tick(in)
			}
			if w.status != statusPlay {
				continue
			}
			places++
			col, row := cellOf(w)
			area := lv.areas[w.cur].name
			res := newBot(w.clone(), r.next(), false).run(botPlans / 2)
			if !res.won && !res.dead && !forcedLoss(w, 5) {
				t.Errorf("levels/%s.txt: column %d: place %d (row %d of %s) is a trap or too hard: the bot stayed alive at column %d",
					lv.id, col, places, row, area, res.stuck.col)
			}
		}
		if places < 20 {
			t.Errorf("only %d playable positions sampled", places)
		}
	})
}

func TestWorse(t *testing.T) {
	forLevels(t, *worseFlag, func(t *testing.T, lv *level) {
		lost, won := 0, 0
		places := map[string]int{} // Lives lost in each stretch of 10 columns.
		for game := range 20 {
			all, ok := worseGame(lv, *questFlag, uint64(game+1))
			lost += len(all)
			for _, l := range all {
				places[fmt.Sprintf("%s %d+", lv.areas[l.area].name, l.col/10*10)]++
			}
			if ok {
				won++
			}
		}
		t.Logf("%s quest %d: %d lives lost in 20 games, %d games won", lv.id, *questFlag, lost, won)
		t.Logf("%s quest %d: places (area and column): lives: %v", lv.id, *questFlag, places)
	})
}

// hardMaps are small places that the bot has to get through. The rows are the
// lower ones of a map.
var hardMaps = []struct {
	name     string
	fallback bool
	head     string // Lines of the header, such as lifts and loops.
	rows     []string
}{
	{name: "gaps of 7 with a run", rows: []string{
		"                                                   |",
		"  @                                                |",
		"#################       ###########       #################",
	}},
	{name: "stairs with a gap between them", rows: []string{
		"             XX    XX",
		"            XXX    XXX",
		"           XXXX    XXXX",
		"          XXXXX    XXXXX",
		"         XXXXXX    XXXXXX",
		"        XXXXXXX    XXXXXXX",
		"       XXXXXXXX    XXXXXXXX          |",
		"  @   XXXXXXXXX    XXXXXXXXX         |",
		"##################    ######################",
	}},
	{name: "shells and walkers", rows: []string{
		"                                              |",
		"  @           r   c c   c       f     r c     |",
		"#########################X##############X#########",
	}},
	{name: "vertical shaft", rows: []string{
		"                    X",
		"                    X",
		"                 ===X",
		"                    X",
		"                    X",
		"                    X",
		"           ===      X",
		"                    X",
		"                    X            |",
		"  @                 X            |",
		"########################################",
	}},
	{name: "tall flues", rows: []string{
		"                      []        []",
		"            []        ()        ()",
		"            ()        ()   []   ()",
		"            ()    []  ()   ()   ()       |",
		"  @         ()    ()  ()   ()   ()       |",
		"###################################################",
	}},
	{name: "dead end that needs going back", rows: []string{
		"                                        |",
		"                                        |",
		"           =====================",
		"                  X",
		"  @               X",
		"###############################################",
	}},
	{name: "pillars over nothing", rows: []string{
		"                                                   |",
		"  @                                                |",
		"########   X    X   X     X    XX      X     ###########",
	}},
	{name: "ice and a low ceiling", rows: []string{
		"             XXXXXXXXXXXXXX",
		"",
		"",
		"                                                |",
		"  @                                             |",
		"IIIIIIIIIIIIIIII    IIII    IIII   IIIIII    IIIIIIIIIIII",
	}},
	{name: "gap of 7 with the keys of the fallback", fallback: true, rows: []string{
		"                                      |",
		"  @             c                     |",
		"########################       ###################",
	}},
	{name: "going back with the keys of the fallback", fallback: true, rows: []string{
		"                                        |",
		"                                        |",
		"           =====================",
		"                  X",
		"  @               X",
		"###############################################",
	}},
	{name: "lifts in pairs over a gap", head: "lift: 24 9 3 pair 31 9 2\n", rows: []string{
		"  @                                                |",
		"######################               ######################",
	}},
	{name: "lifts that go up and down", head: "lift: 24 9 3 up\nlift: 30 5 3 down\n", rows: []string{
		"  @                                                |",
		"######################             ########################",
	}},
	{name: "a loop of 3 ways", head: "loop: 30 60 at 45 right 2 ways 2-4 6-7 9-10\n", rows: []string{
		"                                                                                    |",
		"                                                                                    |",
		"                                                                                    |",
		"                                   XXXXXXXXXXXXXX                XXXXXXXXXXXXXX     |",
		"                                                                                    |",
		"                                                                                    |",
		"                                 XXXXXXXXXXXXXXXX              XXXXXXXXXXXXXXXX     |",
		"                              XX                            XX                      |",
		"  @                                                                                 |",
		"##########################################################################################",
		"##########################################################################################",
	}},
}

// hardLevel builds a level from header lines and the lower rows of a map.
func hardLevel(t *testing.T, head string, lower []string) *level {
	t.Helper()
	width := 60
	for _, s := range lower {
		width = max(width, len(s))
	}
	all := slices.Concat(make([]string, rows-len(lower)), lower)
	for i := range all {
		all[i] += strings.Repeat(" ", width-len(all[i]))
	}
	data := "name: Test\nkind: surface\ntime: 400\nworld: 1\n" + head + "\nmap:\n" + strings.Join(all, "\n") + "\n"
	lv, err := parseLevel("levels/test.txt", data)
	if err != nil {
		t.Fatal(err)
	}
	return lv
}

func TestBotHardMaps(t *testing.T) {
	for _, m := range hardMaps {
		t.Run(m.name, func(t *testing.T) {
			t.Parallel()
			lv := hardLevel(t, m.head, m.rows)
			w := newWorld(lv, 1, newPlayerState(), 1)
			r := newBot(w, 1, m.fallback).run(botPlans)
			if !r.won {
				t.Fatalf("not won: furthest column %d, gave up at %d,%d after %d plans", r.col, r.stuck.col, r.stuck.row, r.plans)
			}
			again := newWorld(lv, 1, newPlayerState(), 1)
			for _, in := range r.actions {
				again.tick(in)
			}
			if again.status != statusWon {
				t.Errorf("the actions do not win again: status %d", again.status)
			}
			if m.fallback {
				if at := fallbackKeys(lv, win{seed: 1, quest: 1, actions: r.actions}); at >= 0 {
					t.Errorf("tick %d: no key press of the fallback gives these actions", at)
				}
			}
		})
	}
}

// A copy into a used world is a copy of its own. A new slice, map or pointer in
// the world has to be copied in copyInto, and then named here.
func TestCopyInto(t *testing.T) {
	shared := map[string]bool{"lv": true, "def": true, "tiles": true}
	copied := map[string]bool{"areas": true, "events": true, "enemies": true, "shots": true,
		"items": true, "lifts": true, "bumps": true, "many": true}
	var check func(typ reflect.Type)
	check = func(typ reflect.Type) {
		for i := range typ.NumField() {
			f := typ.Field(i)
			switch f.Type.Kind() {
			case reflect.Slice, reflect.Map, reflect.Pointer, reflect.Chan, reflect.Func, reflect.Interface:
				if !shared[f.Name] && !copied[f.Name] {
					t.Errorf("%s.%s: copy it in copyInto", typ.Name(), f.Name)
				}
			case reflect.Struct:
				check(f.Type)
			}
		}
	}
	check(reflect.TypeFor[world]())
	check(reflect.TypeFor[area]())

	lv, err := loadLevel("1-1")
	if err != nil {
		t.Fatal(err)
	}
	w, c := newWorld(lv, 1, newPlayerState(), 1), &world{}
	steps(w, run, 120)
	w.copyInto(c)
	steps(c, jump, 30)
	w.copyInto(c)
	a := w.clone()
	for range 300 {
		w.tick(run)
		c.tick(run)
	}
	steps(a, run, 300)
	if w.p != c.p || w.p != a.p || !slices.Equal(w.here().enemies, c.here().enemies) {
		t.Error("the copies do not play the same")
	}
}

// benchWorld is a place in 1-1 with enemies that are awake.
func benchWorld(b *testing.B) *world {
	lv, err := loadLevel("1-1")
	if err != nil {
		b.Fatal(err)
	}
	w := newWorld(lv, 1, newPlayerState(), 1)
	v, err := loadWin("1-1", 1)
	if err != nil {
		b.Fatal(err)
	}
	for _, in := range v.actions[:400] {
		w.tick(in)
	}
	return w
}

func BenchmarkCopyInto(b *testing.B) {
	w, c := benchWorld(b), &world{}
	b.ReportAllocs()
	for b.Loop() {
		w.copyInto(c)
	}
}

// A copy and a step of the bot, which is 6 ticks.
func BenchmarkStep(b *testing.B) {
	w, c := benchWorld(b), &world{}
	var k botKeys
	b.ReportAllocs()
	for b.Loop() {
		w.copyInto(c)
		runStep(c, &k, botMoves[0], false, nil)
	}
}

// A fall that takes longer than a step of the bot is a lost life, not a trap.
func TestBotFallIsNoTrap(t *testing.T) {
	lv := hardLevel(t, "", []string{
		"  @                                                |",
		"##########                              ###################",
	})
	w := newWorld(lv, 1, newPlayerState(), 1)
	w.p.x, w.p.y, w.p.onGround = 25*tileSize, 6*tileSize, false
	if r := newBot(w, 1, false).run(botPlans); !r.dead {
		t.Errorf("not dead: won %v after %d plans", r.won, r.plans)
	}
}

// A living player in a sealed space must not count as an unavoidable fall.
func TestBotTraps(t *testing.T) {
	for _, tc := range []struct{ name, head, roof string }{
		{"pit", "", ""},
		{"room", "", "XXX"},
		{"pool", "water: 1 1 4\n", "XXX"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			wall := "X X"
			lv := hardLevel(t, tc.head, []string{
				tc.roof, wall, wall, wall, wall, wall, wall,
				"X@X                         |",
				"################################",
			})
			w := newWorld(lv, 1, newPlayerState(), 1)
			if forcedLoss(w, 5) {
				t.Fatal("incorrect forced loss")
			}
			if r := newBot(w, 1, false).run(botPlans / 2); r.won || r.dead {
				t.Fatalf("trap missed after %d plans, won %v, dead %v", r.plans, r.won, r.dead)
			}
		})
	}
}

func TestWorseLives(t *testing.T) {
	lv := hardLevel(t, "", []string{"  @                    |", "####                    ####"})
	a, won := worseGame(lv, 1, 1)
	b, again := worseGame(lv, 1, 1)
	if won || again || len(a) != newPlayerState().lives || !slices.Equal(a, b) {
		t.Fatalf("expected identical losses of all lives, got %v and %v", a, b)
	}
}

// In the upper corridor the player can no longer turn back to the middle
// door. Follow the wrong way to the reset and finish with the real rules.
func TestBotWrongCorridor(t *testing.T) {
	lv, err := loadLevel("6-4")
	if err != nil {
		t.Fatal(err)
	}
	w := newWorld(lv, 1, newPlayerState(), 1)
	w.p = newPlayer(point{50, 3}, formSmall)
	w.setScroll(43 * tileSize)
	w.wake()
	w.tick(action{})
	r := newBot(w.clone(), 1, false).run(botPlans / 2)
	reset := false
	for _, in := range r.actions {
		for _, e := range w.tick(in) {
			reset = reset || e.kind == evLoopBack
		}
	}
	if !reset || w.status != statusWon {
		t.Fatalf("reset %v, status %d", reset, w.status)
	}
}
