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
	"fmt"
	"reflect"
	"testing"
)

// randomRun plays a stage with random actions and checks the limits after each tick.
func randomRun(t *testing.T, st *stage, seed uint64) *world {
	w := newWorld(st, seed, skiffState{lives: 3, sparks: int(seed % 13)})
	keys := seed * 7919
	var in action
	for tick := range 40 * tickRate {
		if tick%12 == 0 {
			r := nextRandom(&keys)
			in = action{dir: int(r%3) - 1, fire: r&8 != 0}
		}
		in.bolt = nextRandom(&keys)%90 == 0
		w.tick(in)
		if msg := randomLimits(w); msg != "" {
			t.Fatalf("stage %d, seed %d, tick %d: %s", st.number, seed, tick, msg)
		}
		if w.phase == phWon || w.phase == phOver {
			break
		}
	}
	return w
}

func randomLimits(w *world) string {
	if r := boxAt(w.skiffPos(), skiffW, skiffH); r.x < 0 || r.x+r.w > fieldW {
		return fmt.Sprintf("skiff at %d", w.skiff.x.dots())
	}
	if w.skiff.sparks < 0 || w.skiff.sparks > maxSparks || w.lives < 0 || w.lives > maxLives {
		return fmt.Sprintf("%d sparks, %d lives", w.skiff.sparks, w.lives)
	}
	s := w.st.difficulty
	if len(w.shots) > maxShots || len(w.enemyShots) > maxEnemyShots(s) && w.st.kind != stageBoss {
		return fmt.Sprintf("%d shots, %d enemy shots", len(w.shots), len(w.enemyShots))
	}
	if n := w.divers(); n > maxDivers(s) && n > fewLeft {
		return fmt.Sprintf("%d divers", n)
	}
	for i, h := range w.health {
		if h < 0 || h > w.healthAll[i] {
			return fmt.Sprintf("boss health %v", w.health)
		}
	}
	for _, p := range w.parts {
		if p.alive && !inField(p.pos) {
			return fmt.Sprintf("part %d at %d, %d", p.kind, p.pos.x.dots(), p.pos.y.dots())
		}
	}
	for i := range w.creatures {
		c := &w.creatures[i]
		if c.state == stWaiting || c.state == stArriving {
			continue
		}
		// A diver comes back from just above the field.
		r := creatureBox(c)
		if r.x < 0 || r.x+r.w > fieldW || r.y < -creatureH[c.kind] || r.y > fieldH+1 {
			return fmt.Sprintf("creature %d in state %d at %v", c.id, c.state, r)
		}
	}
	return ""
}

func TestAlwaysTrue(t *testing.T) {
	seeds := uint64(50)
	if testing.Short() {
		seeds = 5
	}
	for n := 1; n <= 30; n++ {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			t.Parallel()
			st, err := loadStage(n)
			if err != nil {
				t.Fatal(err)
			}
			for seed := range seeds {
				a := randomRun(t, st, seed)
				if seed%10 != 0 {
					continue
				}
				b := randomRun(t, st, seed)
				a.events, b.events = nil, nil
				if !reflect.DeepEqual(a, b) {
					t.Fatalf("seed %d: two runs differ", seed)
				}
			}
		})
	}
}

func TestAlwaysTrueEndless(t *testing.T) {
	seeds := uint64(20)
	if testing.Short() {
		seeds = 5
	}
	for seed := range seeds {
		t.Run(fmt.Sprint(seed), func(t *testing.T) {
			t.Parallel()
			for d := 1; d <= 40; d++ {
				st, err := endlessStage(seed, d)
				if err != nil {
					t.Fatal(err)
				}
				a := randomRun(t, st, seed+uint64(d))
				if d%10 != int(seed%10) && d%10 != 0 {
					continue
				}
				b := randomRun(t, st, seed+uint64(d))
				a.events, b.events = nil, nil
				if !reflect.DeepEqual(a, b) {
					t.Fatalf("stage %d: two runs differ", d)
				}
			}
		})
	}
}

func TestAlwaysTrueCloneIsIndependent(t *testing.T) {
	st, err := loadStage(29)
	if err != nil {
		t.Fatal(err)
	}
	w := newWorld(st, 1, skiffState{})
	for i := range 900 {
		w.tick(action{fire: true, dir: sideOf(i/100%2 == 0)})
	}
	c, ref := w.clone(w.rng), w.clone(w.rng)
	for range 900 {
		c.tick(action{fire: true})
	}
	w.events = nil
	if !reflect.DeepEqual(w.clone(w.rng), ref) {
		t.Error("the clone changed the world")
	}
}

func BenchmarkCloneAndLookAhead(b *testing.B) {
	st, err := loadStage(29)
	if err != nil {
		b.Fatal(err)
	}
	w := newWorld(st, 1, skiffState{})
	for range 1200 {
		w.tick(action{})
	}
	b.ReportAllocs()
	for b.Loop() {
		c := w.clone(2)
		for range 60 {
			c.tick(action{fire: true})
		}
	}
}
