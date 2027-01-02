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
	"strconv"
	"strings"
	"sync"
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

// The wins of the bot, and two measurements of how hard the stages are.
// Record stage NN, all storms and bosses, or measure both players with
//
//	go test ./games/squallgo -run TestRecordWins -record=NN
//	go test ./games/squallgo -run TestMeasure -measure=all -v
//
// A file testdata/wins/NN.txt has a line with the seed of the world, and then the
// actions of the ticks: l, r or . for the direction, f for fire, b for the bolt,
// each with a count if it repeats.

var (
	botRecord  = flag.String("record", "", "stage to record a win for, or all")
	botMeasure = flag.String("measure", "", "stages to measure, as 1,2,5 or all")
)

const (
	botWinSeeds = 20
	botMaxTicks = 4 * 60 * tickRate
	botSeeds    = 48 // Games of each player in a measurement.
	botDelay    = 15 // Ticks that the average player is late.
)

type botWin struct {
	seed    uint64
	actions []action
}

func botToken(a action) string {
	s := "l.r"[a.dir+1 : a.dir+2]
	if a.fire {
		s += "f"
	}
	if a.bolt {
		s += "b"
	}
	return s
}

func (v botWin) encode() string {
	var out, line strings.Builder
	fmt.Fprintf(&out, "seed %d\n", v.seed)
	for i := 0; i < len(v.actions); {
		n := 1
		for i+n < len(v.actions) && v.actions[i+n] == v.actions[i] {
			n++
		}
		s := botToken(v.actions[i])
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

func botDecode(text string) (botWin, error) {
	var v botWin
	first, rest, _ := strings.Cut(text, "\n")
	if _, err := fmt.Sscanf(first, "seed %d", &v.seed); err != nil {
		return v, fmt.Errorf("first line: %w", err)
	}
	for _, f := range strings.Fields(rest) {
		a := action{dir: strings.IndexByte("l.r", f[0]) - 1}
		if a.dir < -1 {
			return v, fmt.Errorf("bad action %q", f)
		}
		s := f[1:]
		s, a.fire = strings.CutPrefix(s, "f")
		s, a.bolt = strings.CutPrefix(s, "b")
		n := 1
		if s != "" {
			var err error
			if n, err = strconv.Atoi(s); err != nil {
				return v, fmt.Errorf("bad action %q", f)
			}
		}
		for range n {
			v.actions = append(v.actions, a)
		}
	}
	return v, nil
}

// botAverage is a player who is late, looks half as far, aims and judges
// distances a few dots wrong, and does not see new shots before it reacts.
type botAverage struct {
	*bot
	seen []*world // The last botDelay ticks.
	done []action // What was pressed in them.
	off  fix
	tick int
}

func newBotAverage(seed uint64) *botAverage {
	b := newBot(seed)
	b.horizon, b.boltAt, b.blind = 30, 6, true
	b.warned = botUnderWarning
	return &botAverage{bot: b}
}

// botUnderWarning is how a player who does not look far ahead takes the
// warnings of a boss: it leaves the marked place early.
func botUnderWarning(c *world) int {
	x, n := c.skiff.x, 0
	for _, t := range c.threats {
		under := false
		switch t.kind {
		case threatFan:
			for i := -2; i <= 2; i++ {
				under = under || absFix(t.pos.x+t.vel.x+toFix(i*t.w)-x) < toFix(6)
			}
		case threatCharge:
			coming := t.warn > 0 || (t.vel.x > 0) == (t.pos.x < x)
			under = coming && (x.dots()-skiffHitW/2 < t.gapLo || x.dots()+skiffHitW/2 >= t.gapHi)
		default:
			// Where it starts, and where it is after a second.
			to := t.pos.x + t.vel.x*fix(min(t.left, tickRate))
			if t.kind == threatSwoop {
				to = t.pos.x + t.vel.x*fix((toFix(skiffY)-t.pos.y)/max(t.vel.y, 1))
			}
			half := toFix((t.w+skiffHitW)/2 + 3)
			under = x > min(t.pos.x, to)-half && x < max(t.pos.x, to)+half
		}
		if under {
			n += 300
		}
	}
	return n
}

func (p *botAverage) act(w *world) action {
	p.seen = append(p.seen, w.clone(1))
	if len(p.seen) > botDelay+1 {
		p.seen = p.seen[1:]
		p.done = p.done[1:]
	}
	if p.tick%45 == 0 {
		p.off = toFix(int(nextRandom(&p.rng)%3) - 1)
		p.slip = toFix(int(nextRandom(&p.rng)%25) - 12)
		p.lead = int(nextRandom(&p.rng) % 201)
	}
	in := p.now
	in.bolt = false
	if p.tick%botEvery == 0 && w.skiff.alive {
		c := p.seen[0].clone(nextRandom(&p.rng))
		c.shotWait = 1 << 30
		for _, a := range p.done {
			c.tick(a)
		}
		c.skiff, c.lives = w.skiff, w.lives
		c.skiff.x += p.off
		p.now = p.decide(c)
		in = p.now
	}
	p.tick++
	p.done = append(p.done, in)
	return in
}

// botPlayer is what both players can do.
type botPlayer interface{ act(w *world) action }

// botPlay lets a player play a stage until it is over.
func botPlay(st *stage, seed uint64, p botPlayer, lives int) (botWin, *world, int) {
	w := newWorld(st, seed, skiffState{lives: lives})
	v, lost := botWin{seed: seed}, 0
	for range botMaxTicks {
		if w.phase == phWon || w.phase == phOver {
			break
		}
		a := p.act(w)
		v.actions = append(v.actions, a)
		for _, e := range w.tick(a) {
			if e.kind == evSkiffLost {
				lost++
			}
		}
	}
	return v, w, lost
}

// botShape is what a game of a storm looked like.
type botShape struct {
	won        bool
	ticks      int
	lost       int
	inSlots    int  // Most creatures in slots at once, in percent of the squads.
	crown      bool // The Stormcrown was alive then, or there is none.
	late       int  // Kills after the attack began.
	kills      int
	dives      int
	squadBonus int
}

func botWatch(st *stage, seed uint64, p botPlayer) botShape {
	w := newWorld(st, seed, skiffState{lives: 9})
	all := 0
	for _, q := range st.squads {
		all += len(q.kinds)
	}
	r := botShape{crown: !st.crown}
	most := 0
	attacked := false
	for w.time < botMaxTicks && w.phase != phWon && w.phase != phOver {
		for _, e := range w.tick(p.act(w)) {
			switch e.kind {
			case evAttackBegins:
				attacked = true
			case evKill:
				r.kills++
				if attacked {
					r.late++
				}
			case evDive:
				r.dives++
			case evSquadBonus:
				r.squadBonus++
			case evSkiffLost:
				r.lost++
			}
		}
		in, crown := 0, false
		for _, c := range w.creatures {
			if c.kind == stormcrown {
				crown = true
			} else if c.state == stSlot || c.state == stWarning {
				in++
			}
		}
		if in > most {
			most = in
			r.crown = crown || !st.crown
		}
	}
	r.won, r.ticks = w.phase == phWon, w.time
	if all > 0 {
		r.inSlots = 100 * most / all
	}
	return r
}

func botStages(list string) []int {
	var all []int
	if list == "all" {
		for n := 1; n <= 30; n++ {
			if n%6 != 3 {
				all = append(all, n)
			}
		}
		return all
	}
	for _, s := range strings.Split(list, ",") {
		n, _ := strconv.Atoi(s)
		all = append(all, n)
	}
	return all
}

func botWinFile(n int) string {
	return filepath.Join("testdata", "wins", fmt.Sprintf("%02d.txt", n))
}

// botEach runs f for each index, on all cores.
func botEach(n int, f func(i int)) {
	var wg sync.WaitGroup
	slots := make(chan struct{}, 16)
	for i := range n {
		wg.Add(1)
		slots <- struct{}{}
		go func() {
			defer func() { <-slots; wg.Done() }()
			f(i)
		}()
	}
	wg.Wait()
}

func TestRecordWins(t *testing.T) {
	if *botRecord == "" {
		t.Skip("only with -record")
	}
	stages := botStages(*botRecord)
	botEach(len(stages), func(i int) {
		n := stages[i]
		st, err := loadStage(n)
		if err != nil {
			t.Error(err)
			return
		}
		// The win that loses the fewest lives, of the first seeds that have one.
		var best botWin
		bestLost := 99
		for seed := uint64(1); seed <= botWinSeeds && bestLost > 0; seed++ {
			v, w, lost := botPlay(st, seed, newBot(seed), startLives)
			if w.phase == phWon && lost < bestLost {
				best, bestLost = v, lost
			}
			if seed >= 4 && bestLost < 99 {
				break
			}
		}
		if bestLost == 99 {
			t.Errorf("stage %d: no win in %d seeds", n, botWinSeeds)
			return
		}
		if err := os.WriteFile(botWinFile(n), []byte(best.encode()), 0o644); err != nil {
			t.Error(err)
		}
	})
}

// botSum is the mean of the games of one player in one stage.
type botSum struct {
	lost, secs, inSlots, crown, late, dives, bonus float64
	wins                                           int
}

// botMeasureStages lets both players play each stage botSeeds times, on all cores.
func botMeasureStages(t *testing.T, stages []int, seeds int, kinds []int) [][2]botSum {
	shapes := make([][]botShape, len(stages)*2)
	for i := range shapes {
		shapes[i] = make([]botShape, seeds)
	}
	botEach(len(stages)*len(kinds)*seeds, func(i int) {
		s, k, seed := i/(len(kinds)*seeds), kinds[i/seeds%len(kinds)], i%seeds
		st, err := loadStage(stages[s])
		if err != nil {
			t.Error(err)
			return
		}
		var p botPlayer = newBot(uint64(seed + 1))
		if k == 1 {
			p = newBotAverage(uint64(seed + 1))
		}
		shapes[2*s+k][seed] = botWatch(st, uint64(seed+1), p)
	})
	res := make([][2]botSum, len(stages))
	for s := range stages {
		for _, k := range kinds {
			r := &res[s][k]
			late, kills := 0, 0
			for _, g := range shapes[2*s+k] {
				r.lost += float64(g.lost)
				r.secs += float64(g.ticks) / tickRate
				r.inSlots += float64(g.inSlots)
				r.dives += float64(g.dives)
				r.bonus += float64(g.squadBonus)
				late, kills = late+g.late, kills+g.kills
				if g.crown {
					r.crown++
				}
				if g.won {
					r.wins++
				}
			}
			n := float64(seeds)
			r.lost, r.secs, r.inSlots, r.dives, r.bonus, r.crown = r.lost/n, r.secs/n, r.inSlots/n, r.dives/n, r.bonus/n, 100*r.crown/n
			r.late = 100 * float64(late) / float64(max(kills, 1))
		}
	}
	return res
}

func TestMeasure(t *testing.T) {
	if *botMeasure == "" {
		t.Skip("only with -measure")
	}
	stages := botStages(*botMeasure)
	for s, r := range botMeasureStages(t, stages, botSeeds, []int{0, 1}) {
		f, a := r[0], r[1]
		t.Logf("stage %2d: full %.2f %3.0fs w%d | avg %.2f %3.0fs w%d slots %3.0f%% crown %3.0f%% late %3.0f%% dives %4.1f bonus %.2f",
			stages[s], f.lost, f.secs, f.wins, a.lost, a.secs, a.wins, a.inSlots, a.crown, a.late, a.dives, a.bonus)
	}
}

// The storm has to form, attack and dive before it is shot down. A player who
// kills creatures as fast as they arrive would see none of the game.
func TestStormsFormAndDive(t *testing.T) {
	var stages []int
	for _, n := range botStages("all") {
		if n%6 != 0 {
			stages = append(stages, n)
		}
	}
	seeds := 8
	for s, r := range botMeasureStages(t, stages, seeds, []int{1}) {
		n, a := stages[s], r[1]
		// With fast fire, a player who aims like this one shoots most squads on
		// their way in. The limits only find a storm that does not fight at all.
		slots, dives := 10.0, 0.5
		if n > 20 {
			dives = 3
		}
		if a.inSlots < slots || a.late < 30 || a.dives < dives || a.bonus > 2.5 {
			t.Errorf("stage %d: %.0f%% in slots, crown %.0f%%, %.0f%% late kills, %.1f dives, %.2f squad bonuses",
				n, a.inSlots, a.crown, a.late, a.dives, a.bonus)
		}
	}
}

func TestReplayWins(t *testing.T) {
	for n := 1; n <= 30; n++ {
		if n%6 == 3 {
			continue
		}
		data, err := os.ReadFile(botWinFile(n))
		if err != nil {
			t.Errorf("stage %d: %v", n, err)
			continue
		}
		v, err := botDecode(string(data))
		if err != nil {
			t.Fatalf("stage %d: %v", n, err)
		}
		st, err := loadStage(n)
		if err != nil {
			t.Fatal(err)
		}
		w := newWorld(st, v.seed, skiffState{})
		for _, a := range v.actions {
			w.tick(a)
		}
		if w.phase != phWon {
			t.Errorf("stage %d: phase %d, %d creatures, %d lives", n, w.phase, len(w.creatures), w.lives)
		}
	}
}
