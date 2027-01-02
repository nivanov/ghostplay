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
	"container/heap"
	"flag"
	"os"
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

// playWin plays a recorded win with the real rules.
func playWin(t *testing.T, v win) *world {
	t.Helper()
	lv, err := loadLevel(v.level)
	if err != nil {
		t.Fatal(err)
	}
	w := newWorld(lv, v.seed, newPlayerState(), v.quest)
	for i, in := range v.actions {
		w.tick(in)
		if w.status == statusDying || w.status == statusDead {
			t.Fatalf("%s: a life is lost in tick %d", v.level, i)
		}
	}
	return w
}

func TestRecordedWins(t *testing.T) {
	entries, err := winFiles.ReadDir("testdata/wins")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		data, err := winFiles.ReadFile("testdata/wins/" + e.Name())
		if err != nil {
			t.Fatal(err)
		}
		v, err := parseWin(string(data))
		if err != nil {
			t.Fatalf("%s: %v", e.Name(), err)
		}
		if w := playWin(t, v); w.status != statusWon {
			t.Errorf("%s: not won, status %d at column %d", e.Name(), w.status, w.p.x/tileSize)
		}
		if v.String() != strings.ReplaceAll(string(data), "\r\n", "\n") {
			t.Errorf("%s: writing it again gives another text", e.Name())
		}
	}
	if _, err := loadWin("1-1", 1); err != nil {
		t.Error(err)
	}
}

// A small search for a win, to record one until there is the bot:
//
//	go test ./games/gobrothers -run Search -search 1-1
var searchFlag = flag.String("search", "", "find a win of this `level` and write it to testdata/wins")

type node struct {
	w     *world
	from  *node
	in    action
	score int
}

type queue []*node

func (q queue) Len() int           { return len(q) }
func (q queue) Less(i, j int) bool { return q[i].score < q[j].score }
func (q queue) Swap(i, j int)      { q[i], q[j] = q[j], q[i] }
func (q *queue) Push(x any)        { *q = append(*q, x.(*node)) }
func (q *queue) Pop() any {
	old := *q
	n := old[len(old)-1]
	*q = old[:len(old)-1]
	return n
}

const searchStep = 6

func TestSearch(t *testing.T) {
	if *searchFlag == "" {
		t.Skip("runs only with -search")
	}
	lv, err := loadLevel(*searchFlag)
	if err != nil {
		t.Fatal(err)
	}
	keys := []action{
		{dir: 1, run: true}, {dir: 1, run: true, jump: true}, {dir: 1}, {dir: 1, jump: true},
		{}, {jump: true}, {dir: -1}, {dir: -1, jump: true},
	}
	type state struct {
		x, y, vx, vy, enemies int
		jump                  bool
	}
	seen := map[state]bool{}
	open := &queue{{w: newWorld(lv, 1, newPlayerState(), 1)}}
	for tries := 0; open.Len() > 0 && tries < 400000; tries++ {
		n := heap.Pop(open).(*node)
		for _, in := range keys {
			w := n.w.clone()
			for range searchStep {
				w.tick(in)
				if w.status != statusPlay {
					break
				}
			}
			next := &node{w: w, from: n, in: in}
			if w.status == statusRope {
				writeWin(t, next)
				return
			}
			if w.status != statusPlay {
				continue
			}
			s := state{w.p.x / (4 * unit), w.p.y / (4 * unit), w.p.vx / 512, w.p.vy / 2048, len(w.here().enemies), in.jump}
			if seen[s] {
				continue
			}
			seen[s] = true
			next.score = w.ticks + (lv.areas[0].width*tileSize-w.p.x)/runSpeed*3/2
			heap.Push(open, next)
		}
	}
	t.Fatal("no win found")
}

// writeWin plays on to the end of the level and writes the actions.
func writeWin(t *testing.T, n *node) {
	t.Helper()
	var path []action
	for ; n.from != nil; n = n.from {
		path = append(path, n.in)
	}
	v := win{level: *searchFlag, seed: 1, quest: 1}
	lv, err := loadLevel(v.level)
	if err != nil {
		t.Fatal(err)
	}
	w := newWorld(lv, v.seed, newPlayerState(), v.quest)
	play := func(in action) {
		if w.status != statusWon {
			w.tick(in)
			v.actions = append(v.actions, in)
		}
	}
	for i := len(path) - 1; i >= 0; i-- {
		for range searchStep {
			if w.status == statusPlay {
				play(path[i])
			}
		}
	}
	for range 2000 {
		play(action{})
	}
	if w.status != statusWon {
		t.Fatalf("the path does not win: status %d", w.status)
	}
	if err := os.WriteFile(winName(v.level, v.quest), []byte(v.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Logf("won after %d ticks with %d points", len(v.actions), w.ps.points)
}
