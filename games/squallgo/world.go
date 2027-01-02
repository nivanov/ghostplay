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

// brain is what a creature needs for its path and its dive. Only the rules use it.
type brain struct {
	path    int   // Index into paths.
	dist    fix   // Flown on the path.
	delay   int   // Ticks of phArrive until it is sent.
	heading int32 // Of a diver, 0 is straight down.
	theta   int32 // Phase of a slalom or a loop.
	start   vec   // Where the dive began.
	lineX   fix   // Middle of a slalom, or the far side of a loop.
	side    int   // -1 or 1.
	shots   int   // Shots that are left in this dive.
	fired   int   // Shots of this dive.
	gusting bool
}

// squadState is what is left of a squad.
type squadState struct {
	left    int
	arrived bool // One of them has reached its slot.
}

// world is one try of a stage.
type world struct {
	st    *stage
	time  int // Ticks since the start.
	phase phase
	timer int // Ticks in the phase.

	skiff      skiff
	lives      int
	score      int
	overloaded bool

	shots      []shot // Of the skiff.
	enemyShots []shot
	hail       []hailstone
	sparks     []spark
	creatures  []creature
	fogs       []fogBank
	bolt       *boltRun // Nil without a bolt.

	eye     vec    // Center of the storm.
	rings   [3]fix // Radius x. 0 for a ring without slots.
	ringsY  [3]fix
	turned  [3]int32 // Angle of the first slot of each ring, in 1/65536 of a turn.
	still   int      // Ticks that the rings still stand still, after a Stormcrown.
	crownUp int      // Points of the Stormcrown that are lit, 0 to 5.

	boss      bossKind // bossNone if it is not a boss stage.
	health    [2]int   // The second one is for Coda.
	healthAll [2]int
	bossPhase int // 1 or 2.
	parts     []bossPart
	threats   []threat

	caught, figures int // For calms.

	beamX fix // Center of the beam of light.
	beamW int // Its width, 0 without a beam.

	rng        uint64
	nextLife   int
	nextID     int
	slots      [3]int
	spin       [3]int64 // How far each ring has turned, in 1/(65536*256) of a turn.
	driftTime  int
	squads     []squadState
	diveWait   int
	shotWait   int // Ticks until the next enemy shot may start.
	crownTimer int
	crownDead  bool
	lost       bool // The skiff was hit in this tick.
	figureGot  [calmFigures]int
	bossData   bossBrain
	events     []event
}

// newWorld returns the start of a stage. The same stage, seed and actions always have the same result.
func newWorld(st *stage, seed uint64, carry skiffState) *world {
	if carry.lives <= 0 {
		carry = skiffState{lives: startLives}
	}
	if carry.nextLife <= 0 {
		carry.nextLife = firstLife
	}
	w := &world{
		st: st, rng: seed, lives: carry.lives, score: carry.score, nextLife: carry.nextLife,
		skiff:    skiff{x: toFix(fieldW / 2), alive: true, sparks: carry.sparks},
		boss:     st.boss,
		diveWait: diveInterval(st.difficulty) / 2,
	}
	w.overloaded = w.skiff.sparks >= overloadSparks
	if st.beam {
		w.beamW = beamWidth
	}
	w.startStorm()
	w.startBoss()
	return w
}

// tick moves the world forward. The events are valid until the next tick.
func (w *world) tick(in action) []event {
	w.events = w.events[:0]
	if w.phase == phWon || w.phase == phOver {
		return w.events
	}
	w.time++
	w.timer++
	w.lost = false
	if w.phase == phCard {
		in.fire, in.bolt = false, false
		if w.timer > cardTicks {
			w.setPhase(phArrive)
		}
	}
	w.stepSkiff(in)
	w.stepShots(in)
	w.stepStorm()
	w.stepCreatures()
	w.stepCalm()
	w.stepBoss()
	w.stepEnemy()
	w.stepBolt(in)
	w.stepSparks()
	w.hits()
	w.stepTimers()
	w.checkLost()
	w.checkEnd()
	return w.events
}

func (w *world) setPhase(p phase) { w.phase, w.timer = p, 0 }

// emit adds an event at a point.
func (w *world) emit(k eventKind, p vec, e event) {
	e.kind, e.x, e.y = k, p.x.dots(), p.y.dots()
	w.events = append(w.events, e)
}

// random returns a number from 0 to n-1.
func (w *world) random(n int) int { return int(nextRandom(&w.rng) % uint64(n)) }

// addScore adds points, and the lives that they are worth.
func (w *world) addScore(points int) {
	w.score += points
	for w.score >= w.nextLife {
		w.nextLife += nextLifeEvery
		if w.lives < maxLives {
			w.lives++
			w.emit(evLife, w.skiffPos(), event{n: w.lives})
		}
	}
}

func (w *world) checkEnd() {
	switch w.phase {
	case phArrive, phAttack:
		if w.stageCleared() {
			w.setPhase(phClear)
			w.emit(evClear, w.eye, event{})
		}
	case phClear:
		if w.lives > 0 && (w.timer >= clearTicks || len(w.sparks) == 0 && w.skiff.alive) {
			w.setPhase(phWon)
			w.emit(evWon, w.skiffPos(), event{})
		}
	}
}

func (w *world) stageCleared() bool {
	switch w.st.kind {
	case stageCalm:
		return w.calmDone()
	case stageBoss:
		return w.bossDone()
	}
	return len(w.creatures) == 0
}

// clone returns an independent copy, for the bot. Its random numbers start from seed.
func (w *world) clone(seed uint64) *world {
	c := *w
	c.rng = seed
	c.shots = append([]shot(nil), w.shots...)
	c.enemyShots = append([]shot(nil), w.enemyShots...)
	c.hail = append([]hailstone(nil), w.hail...)
	c.sparks = append([]spark(nil), w.sparks...)
	c.creatures = append([]creature(nil), w.creatures...)
	c.fogs = append([]fogBank(nil), w.fogs...)
	c.parts = append([]bossPart(nil), w.parts...)
	c.threats = append([]threat(nil), w.threats...)
	c.squads = append([]squadState(nil), w.squads...)
	c.events = nil
	if w.bolt != nil {
		b := *w.bolt
		b.hits = append([]vec(nil), b.hits...)
		b.plan = append([]boltTarget(nil), b.plan...)
		c.bolt = &b
	}
	c.bossData = w.bossData.clone()
	return &c
}

// carry returns what the skiff takes to the next stage.
func (w *world) carry() skiffState {
	s := skiffState{lives: w.lives, score: w.score, sparks: w.skiff.sparks, nextLife: w.nextLife}
	if w.st.kind == stageCalm {
		s.sparks = min(s.sparks, calmCarry)
	}
	return s
}
