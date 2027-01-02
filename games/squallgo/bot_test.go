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

func TestBotStepsAwayFromAShot(t *testing.T) {
	st, err := loadStage(1)
	if err != nil {
		t.Fatal(err)
	}
	w := newWorld(st, 1, skiffState{})
	w.enemyShots = append(w.enemyShots, shot{pos: vec{w.skiff.x, toFix(50)}, vel: vec{0, enemyShotSpeed(1)}})
	b := newBot(1)
	for range 90 {
		w.tick(b.act(w))
	}
	if w.lives != startLives {
		t.Errorf("lives %d", w.lives)
	}
}

// The demo of the title runs the bot in each tick, and its skiff must not jitter.
func TestBotIsFastAndCalm(t *testing.T) {
	st, err := loadStage(29)
	if err != nil {
		t.Fatal(err)
	}
	w := newWorld(st, 3, skiffState{})
	b := newBot(3)
	const ticks = 20 * tickRate
	var spent time.Duration
	last, lastAt, flips := 0, 0, 0
	for i := range ticks {
		start := time.Now()
		a := b.act(w)
		spent += time.Since(start)
		if a.dir != 0 {
			if a.dir == -last && i-lastAt <= botEvery {
				flips++
			}
			last, lastAt = a.dir, i
		}
		w.tick(a)
	}
	if mean := spent / ticks; mean > 2*time.Millisecond {
		t.Errorf("act takes %v on average", mean)
	}
	if flips > ticks/tickRate {
		t.Errorf("%d direct turns in %d s", flips, ticks/tickRate)
	}
}

func TestBotWinEncoding(t *testing.T) {
	v := botWin{seed: 7, actions: []action{{}, {dir: -1, fire: true}, {dir: -1, fire: true}, {dir: 1, bolt: true}}}
	got, err := botDecode(v.encode())
	if err != nil {
		t.Fatal(err)
	}
	if got.encode() != v.encode() || len(got.actions) != len(v.actions) {
		t.Errorf("got %q", got.encode())
	}
}
