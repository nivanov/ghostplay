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

func TestRoundScore(t *testing.T) {
	r := newRound(testSets(t)[0], 0, 0)
	for _, tt := range []struct{ points, score, lives int }{
		{499, 499, 3},
		{1, 500, 4},
		{0, 500, 4},
		{1100, 1600, 6}, // 2 lives at once.
		{5000, 6600, 9}, // Not more than 9.
	} {
		r.add(tt.points)
		if r.score != tt.score || r.lives != tt.lives {
			t.Errorf("score = %d and lives = %d after %d points, want %d and %d", r.score, r.lives, tt.points, tt.score, tt.lives)
		}
	}
}

func TestRoundOrder(t *testing.T) {
	for _, set := range testSets(t) {
		r := newRound(set, 0, 0)
		for range set.caves {
			r.lives = 3
			r.next()
			if want := 3; set.caves[r.cave].isIntermission && r.lives != want+1 || !set.caves[r.cave].isIntermission && r.lives != want {
				t.Errorf("%s: %d lives in cave %s", set.name, r.lives, set.label(r.cave))
			}
		}
		if got, want := strings.Join(labels(set), ""), "ABCDi1EFGHi2IJKLi3MNOPi4"; got != want {
			t.Errorf("%s: the order is %s, want %s", set.name, got, want)
		}
		if r.cave != 0 || r.level != 1 {
			t.Errorf("%s: cave %d at level %d follows after the last one", set.name, r.cave, r.level)
		}
	}
}

func TestRoundFail(t *testing.T) {
	set := testSets(t)[0]
	r := newRound(set, 0, 0)
	r.add(100)
	r.fail()
	if r.cave != 0 || r.lives != 2 || r.score != 100 {
		t.Errorf("cave %d, %d lives and %d points after a death in cave A", r.cave, r.lives, r.score)
	}
	r = newRound(set, 4, 0)
	r.fail()
	if r.cave != 5 || r.lives != 3 {
		t.Errorf("cave %d and %d lives after a death in an intermission", r.cave, r.lives)
	}
	r.lives = 1
	r.fail()
	if !r.isLost() || !r.isOver() || r.isWon() {
		t.Error("the game isn't lost without a life")
	}
	// The game is won after the last intermission at level 5, even if the player dies there.
	for _, end := range []func(*round){(*round).fail, (*round).next} {
		r = newRound(set, len(set.caves)-1, numLevels-1)
		if end(&r); !r.isWon() || !r.isOver() || r.isLost() {
			t.Error("the game isn't won after the last cave")
		}
	}
}

func TestRoundSkip(t *testing.T) {
	set := testSets(t)[0]
	for _, tt := range []struct{ lives, deaths, want int }{
		{3, 0, 3},
		{3, 1, 2}, // The points of all tries are lost, and the life of the death too.
		{1, 1, 1}, // The last life stays.
		{9, 0, 9}, // There was no new life for the points.
	} {
		r := newRound(set, 0, 0)
		r.add(400)
		r.next()
		r.lives = tt.lives
		r.add(200)
		for range tt.deaths {
			r.fail()
		}
		r.add(50)
		r.skip()
		if r.cave != 2 || r.score != 400 || r.lives != tt.want {
			t.Errorf("%+v: cave %d, %d points and %d lives after a skip", tt, r.cave, r.score, r.lives)
		}
	}
}

func TestBonusStep(t *testing.T) {
	for _, tt := range []struct{ seconds, steps int }{{0, 0}, {1, 1}, {60, 60}, {61, 53}, {150, 70}} {
		n := 0
		for left := tt.seconds; left > 0; n++ {
			left -= bonusStep(left)
			if left < 0 {
				t.Fatalf("%d seconds: more are counted than there are", tt.seconds)
			}
		}
		if n != tt.steps {
			t.Errorf("%d seconds: %d steps, want %d", tt.seconds, n, tt.steps)
		}
	}
}

func TestStarts(t *testing.T) {
	set := testSets(t)[0]
	if n := len(set.starts()); n != 16 {
		t.Errorf("a game can start in %d caves, want 16", n)
	}
	if i, err := set.find("E"); err != nil || i != 5 {
		t.Errorf("cave E is %d, %v", i, err)
	}
	for _, label := range []string{"Q", "i1"} {
		if _, err := set.find(label); err == nil || !strings.Contains(err.Error(), "the last is P") {
			t.Errorf("find(%q): error = %v", label, err)
		}
	}

	many := &caveSet{}
	for range 30 {
		many.caves = append(many.caves, &cave{})
	}
	if many.label(25) != "Z" || many.label(26) != "27" {
		t.Errorf("the labels after Y are %s and %s", many.label(25), many.label(26))
	}
	only := &caveSet{caves: []*cave{{isIntermission: true}}}
	if s := only.starts(); len(s) != 1 || s[0] != 0 {
		t.Errorf("starts = %v in a file with only an intermission", s)
	}
}

// labels returns the labels of all caves, in order.
func labels(set *caveSet) []string {
	var names []string
	for i := range set.caves {
		names = append(names, set.label(i))
	}
	return names
}
