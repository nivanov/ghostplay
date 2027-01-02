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

import "testing"

// rulesStage is a storm without squads and drift, for small worlds.
func rulesStage() *stage {
	return &stage{number: 1, region: 1, difficulty: 1, turn: defaultTurn, radiusX: ringRadiusX, radiusY: ringRadiusY}
}

// rulesWorld is an attacking storm in which nothing dives, with a far creature
// that keeps the stage from being won.
func rulesWorld() *world {
	w := newWorld(rulesStage(), 1, skiffState{})
	w.phase, w.diveWait = phAttack, -1<<30
	rulesAdd(w, drizzlet, 5, 5)
	w.creatures[0].state, w.creatures[0].brain.delay = stWaiting, 1<<30
	return w
}

// rulesAdd puts a creature at a point. It stays there until it is moved by placeSlots.
func rulesAdd(w *world, k creatureKind, x, y int) int {
	c := w.addCreature(k, -1, 0, -1)
	c.pos = vec{toFix(x), toFix(y)}
	return c.id
}

func rulesRun(w *world, ticks int, in action) []event {
	var all []event
	for range ticks {
		all = append(all, w.tick(in)...)
	}
	return all
}

func rulesCount(events []event, k eventKind) (n int) {
	for _, e := range events {
		if e.kind == k {
			n++
		}
	}
	return n
}

func TestRulesSkiffSpeedAndEdges(t *testing.T) {
	w := rulesWorld()
	rulesRun(w, 3, action{dir: 1})
	if w.skiff.vx >= perTick(skiffSpeed) {
		t.Error("full speed before 4 ticks")
	}
	rulesRun(w, 1, action{dir: 1})
	if w.skiff.vx != perTick(skiffSpeed) {
		t.Errorf("vx = %d after 4 ticks", w.skiff.vx)
	}
	rulesRun(w, 600, action{dir: 1})
	if r := boxAt(w.skiffPos(), skiffW, skiffH); r.x+r.w != fieldW {
		t.Errorf("right edge at %d", r.x+r.w)
	}
	rulesRun(w, 600, action{dir: -1})
	if r := boxAt(w.skiffPos(), skiffW, skiffH); r.x != 0 {
		t.Errorf("left edge at %d", r.x)
	}
}

// A storm allows a shot every shotGap ticks. In a boss fight the shots follow
// faster, and no more than maxShots are in the air.
func TestRulesShotLimits(t *testing.T) {
	for _, kind := range []stageKind{stageStorm, stageBoss} {
		w := rulesWorld()
		st := *w.st
		st.kind = kind
		w.st = &st
		gap := w.shotPause()
		var at []int
		for i := range 4 * shotGap {
			if rulesCount(w.tick(action{fire: true}), evShot) > 0 {
				at = append(at, i)
			}
			if len(w.shots) > maxShots {
				t.Fatalf("%d shots", len(w.shots))
			}
		}
		if len(at) < 4 || at[1]-at[0] != gap || at[2]-at[1] != gap {
			t.Errorf("kind %d: shots at ticks %v", kind, at)
		}
		if kind == stageBoss && at[3]-at[2] <= gap {
			t.Errorf("a shot above %d: at ticks %v", maxShots, at)
		}
	}
}

func TestRulesHealthAndSparks(t *testing.T) {
	for k := range creatureKinds {
		w := rulesWorld()
		w.skiff.x = toFix(48)
		id := rulesAdd(w, k, 48, 26)
		hits := 0
		for hits < 10 && w.creatureIndex(id) >= 0 {
			w.shots = append(w.shots[:0], shot{pos: vec{toFix(48), toFix(27)}})
			w.events = w.events[:0]
			w.hits()
			hits++
		}
		want := 1
		if k == stormcrown {
			want = crownSparks
		}
		if hits != creatureHealth[k] || len(w.sparks) != want || w.score != ringPoints[k] {
			t.Errorf("kind %d: %d hits, %d sparks, %d points", k, hits, len(w.sparks), w.score)
		}
	}
}

func TestRulesSparkCaughtMissedAndFull(t *testing.T) {
	w := rulesWorld()
	w.dropSparks(vec{toFix(48), toFix(60)}, 1)
	ev := rulesRun(w, 60, action{})
	if w.skiff.sparks != 1 || rulesCount(ev, evSpark) != 1 || w.score != sparkPoints {
		t.Fatalf("sparks %d, score %d", w.skiff.sparks, w.score)
	}
	w.dropSparks(vec{toFix(10), toFix(60)}, 1)
	ev = rulesRun(w, 60, action{})
	if rulesCount(ev, evSparkLost) != 1 || len(w.sparks) != 0 {
		t.Fatal("spark at the side is not lost")
	}
	w.skiff.sparks = maxSparks
	w.dropSparks(vec{toFix(48), toFix(60)}, 1)
	before := w.score
	rulesRun(w, 60, action{})
	if w.skiff.sparks != maxSparks || w.score != before+sparkPoints {
		t.Errorf("13th spark: sparks %d, points %d", w.skiff.sparks, w.score-before)
	}
}

// rulesChain puts n creatures in a column above the skiff, 8 dots apart.
func rulesChain(w *world, n int) {
	for i := range n {
		rulesAdd(w, drizzlet, 48, 60-8*i)
	}
}

func rulesBolt(w *world) []event {
	w.events = w.events[:0]
	var all []event
	w.stepBolt(action{bolt: true})
	for i := 0; i < 100 && w.bolt != nil && !w.bolt.done; i++ {
		w.stepBolt(action{})
	}
	return append(all, w.events...)
}

func TestRulesBoltSizes(t *testing.T) {
	for sparks, want := range map[int]int{0: 0, 3: 0, 4: 2, 11: 5, 12: 6} {
		w := rulesWorld()
		rulesChain(w, 7)
		w.skiff.sparks = sparks
		ev := rulesBolt(w)
		if got := rulesCount(ev, evKill); got != want {
			t.Errorf("%d sparks: %d kills, want %d", sparks, got, want)
		}
		if want == 0 && (rulesCount(ev, evNoBolt) != 1 || w.skiff.sparks != sparks) {
			t.Errorf("%d sparks: sparks gone", sparks)
		}
		if want > 0 && (w.skiff.sparks != 0 || w.score != divePointsOfChain(want)) {
			t.Errorf("%d sparks: %d left, score %d", sparks, w.skiff.sparks, w.score)
		}
	}
}

// divePointsOfChain is the sum of ring points times the place in the bolt.
func divePointsOfChain(n int) int { return ringPoints[drizzlet] * n * (n + 1) / 2 }

func TestRulesBoltEndsAndTies(t *testing.T) {
	w := rulesWorld()
	w.skiff.sparks = 12
	rulesAdd(w, drizzlet, 48, 55)
	rulesAdd(w, drizzlet, 48, 38) // 17 dots from the first one.
	if got := rulesCount(rulesBolt(w), evKill); got != 1 {
		t.Errorf("chain with a gap: %d kills", got)
	}

	w = rulesWorld()
	w.skiff.sparks = 4
	rulesAdd(w, drizzlet, 70, 55) // 22 dots to the side: no first target.
	if ev := rulesBolt(w); rulesCount(ev, evNoBolt) != 1 || w.skiff.sparks != 4 {
		t.Error("bolt without a first target")
	}

	w = rulesWorld()
	a := rulesAdd(w, drizzlet, 40, 55)
	rulesAdd(w, drizzlet, 56, 55)
	if plan := w.boltPlan(1); len(plan) != 1 || plan[0].id != a {
		t.Errorf("tie: %v, want creature %d", plan, a)
	}
}

func TestRulesBoltClearsFogAndShots(t *testing.T) {
	w := rulesWorld()
	w.skiff.sparks = 4
	rulesAdd(w, drizzlet, 48, 30)
	w.fogs = []fogBank{{pos: vec{toFix(48), toFix(48)}, w: fogW, h: fogH, left: 100}, {pos: vec{toFix(12), toFix(48)}, w: fogW, h: fogH, left: 100}}
	w.enemyShots = []shot{{pos: vec{toFix(51), toFix(31)}}, {pos: vec{toFix(60), toFix(31)}}}
	rulesBolt(w)
	if len(w.fogs) != 1 || len(w.enemyShots) != 1 || w.score != ringPoints[drizzlet]+shotPoints {
		t.Errorf("fogs %d, shots %d, score %d", len(w.fogs), len(w.enemyShots), w.score)
	}
}

func TestRulesLosingLivesAndGameOver(t *testing.T) {
	w := rulesWorld()
	w.skiff.sparks = 10
	for life := startLives; life > 0; life-- {
		w.skiff.safe = 0
		w.enemyShots = []shot{{pos: w.skiffPos()}}
		ev := rulesRun(w, 1, action{})
		if rulesCount(ev, evSkiffLost) != 1 || w.lives != life-1 || w.skiff.sparks != 0 {
			t.Fatalf("life %d: lives %d", life, w.lives)
		}
		ev = rulesRun(w, lostTicks, action{})
		if life > 1 && (rulesCount(ev, evSkiffNew) != 1 || w.skiff.safe == 0) {
			t.Fatal("no new skiff")
		}
	}
	if w.phase != phOver {
		t.Errorf("phase %d", w.phase)
	}
}

func TestRulesExtraLives(t *testing.T) {
	w := rulesWorld()
	w.addScore(firstLife)
	w.addScore(nextLifeEvery)
	if w.lives != 5 {
		t.Errorf("lives %d at %d", w.lives, w.score)
	}
	w.addScore(2 * nextLifeEvery)
	if w.lives != maxLives {
		t.Errorf("lives %d", w.lives)
	}
}

func TestRulesLostAndWonInOneTick(t *testing.T) {
	w := rulesWorld()
	w.creatures = w.creatures[:0]
	w.enemyShots = []shot{{pos: w.skiffPos()}}
	ev := rulesRun(w, 1, action{})
	if rulesCount(ev, evSkiffLost) != 1 || rulesCount(ev, evClear) != 1 {
		t.Fatal("the skiff is not lost, or the stage not won")
	}
	rulesRun(w, clearTicks, action{})
	if w.phase != phWon || w.lives != 2 {
		t.Errorf("phase %d, lives %d", w.phase, w.lives)
	}
}

func TestRulesCard(t *testing.T) {
	st, err := loadStage(1)
	if err != nil {
		t.Fatal(err)
	}
	w := newWorld(st, 1, skiffState{})
	ev := rulesRun(w, cardTicks, action{dir: 1, fire: true, bolt: true})
	if len(ev) != 0 || w.skiff.x <= toFix(48) || w.phase != phCard {
		t.Errorf("events %d, phase %d", len(ev), w.phase)
	}
}

func TestRulesSquadBonus(t *testing.T) {
	st, err := loadStage(1)
	if err != nil {
		t.Fatal(err)
	}
	w := newWorld(st, 1, skiffState{})
	var bonus int
	for range 6 {
		w.events = w.events[:0]
		w.kill(0, 0)
		bonus += rulesCount(w.events, evSquadBonus)
	}
	if bonus != 1 || w.score != 6*ringPoints[drizzlet]+squadPoints {
		t.Errorf("bonus %d, score %d", bonus, w.score)
	}
}
