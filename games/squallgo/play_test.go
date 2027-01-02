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

// playSimple goes under the nearest creature or spark, keeps firing, steps away
// from what falls on it and lets the bolt go with 6 sparks.
func playSimple(w *world) action {
	in := action{fire: true, bolt: w.skiff.sparks >= 6 && w.time%10 == 0}
	x := w.skiff.x
	target, low := x, fix(-1)
	for _, c := range w.creatures {
		if c.state != stWaiting && inField(c.pos) && c.pos.y > low && c.pos.y < toFix(60) {
			target, low = c.pos.x, c.pos.y
		}
	}
	for _, s := range w.sparks {
		if s.pos.y > toFix(45) {
			target = s.pos.x
		}
	}
	danger := func(p vec) {
		if p.y > toFix(45) && absFix(p.x-x) < toFix(8) {
			target = x + toFix(20)
			if p.x > x && x > toFix(16) || x > toFix(80) {
				target = x - toFix(20)
			}
		}
	}
	for _, s := range w.enemyShots {
		danger(s.pos)
	}
	for _, c := range w.creatures {
		if c.state == stDiving {
			danger(c.pos)
		}
	}
	if absFix(target-x) > toFix(1) {
		in.dir = sideOf(target < x)
	}
	return in
}

func TestPlayStageOneToAWin(t *testing.T) {
	st, err := loadStage(1)
	if err != nil {
		t.Fatal(err)
	}
	for seed := range uint64(3) {
		w := newWorld(st, seed, skiffState{})
		for i := 0; i < 180*tickRate && w.phase != phWon && w.phase != phOver; i++ {
			w.tick(playSimple(w))
		}
		if w.phase != phWon {
			t.Errorf("seed %d: phase %d, %d creatures, %d lives", seed, w.phase, len(w.creatures), w.lives)
		}
	}
}

// A popup is drawn in the row of its place. putChar takes dots, so this is easy
// to get wrong.
func TestPlayPopupRow(t *testing.T) {
	r, p := lookRun(t, 1, 96, 40)
	p.pop(40, 20, "+5000", colSpark)
	r.wait(1)
	line := []rune(strings.Split(r.text(), "\n")[20])
	if !strings.Contains(string(line), " +5000 ") {
		t.Errorf("row 20 is %q", string(line))
	}
}
