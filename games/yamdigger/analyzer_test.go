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
	"math/rand/v2"
	"testing"
	"time"

	"github.com/nivanov/ghostplay/games/yamdigger/analyzer"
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

// analyzedGame lets the analyzer play a world.
type analyzedGame struct{ w world }

var analyzerKeys = [...]action{
	analyzer.KeyNone:       actNone,
	analyzer.KeyLeft:       actLeft,
	analyzer.KeyRight:      actRight,
	analyzer.KeyUp:         actUp,
	analyzer.KeyDown:       actDown,
	analyzer.KeyStop:       actStop,
	analyzer.KeyShootLeft:  actShootLeft,
	analyzer.KeyShootRight: actShootRight,
}

var analyzerCells = [numCells]analyzer.Cell{
	cellEmpty:   analyzer.Empty,
	cellSolid:   analyzer.Solid,
	cellBrick:   analyzer.Brick,
	cellHole:    analyzer.Empty,
	cellFloor:   analyzer.Floor,
	cellLadderL: analyzer.LadderLeft,
	cellLadderR: analyzer.LadderRight,
	cellYam:     analyzer.Yam,
	cellLava1:   analyzer.Lava,
	cellLava2:   analyzer.Lava,
	cellLava3:   analyzer.Lava,
	cellLava4:   analyzer.Lava,
	cellDoorL:   analyzer.Empty,
	cellDoorR:   analyzer.Empty,
}

var analyzerWants = [...]analyzer.Key{
	dirNone:  analyzer.KeyNone,
	dirLeft:  analyzer.KeyLeft,
	dirRight: analyzer.KeyRight,
	dirUp:    analyzer.KeyUp,
	dirDown:  analyzer.KeyDown,
}

func (g *analyzedGame) Press(k analyzer.Key) { g.w.tick(analyzerKeys[k]) }

func (g *analyzedGame) Status() analyzer.Status {
	w, p := &g.w, &g.w.player
	return analyzer.Status{
		Ticks: w.ticks,
		Won:   w.state == stateWon,
		Lost:  w.state == stateDied,
		CanMove: p.isAligned() && (p.shot == 0 || p.shot == shotTicks) &&
			!(p.falling && w.canFall(p.x(), p.y(), true)),
	}
}

func (g *analyzedGame) Look(v *analyzer.View) {
	w := &g.w
	for x := range w.cells {
		for y, c := range w.cells[x] {
			v.Grid[x][y] = analyzerCells[c]
		}
	}
	p := &w.player
	v.Status = g.Status()
	v.YamsLeft = max(w.yamsForDoor()-w.yamsGone(), 0)
	v.Player = analyzer.Point{X: p.x(), Y: p.y()}
	v.CanShootLeft, v.CanShootRight = w.canShoot(dirLeft), w.canShoot(dirRight)
	v.WantsMove = analyzerWants[p.want]
	v.Holes = v.Holes[:0]
	for _, h := range w.openHoles() {
		v.Holes = append(v.Holes, analyzer.Hole{Point: analyzer.Point{X: int(h.x), Y: int(h.y)}, Left: int(h.left)})
	}
	for i := range w.guards {
		v.Guards[i] = analyzer.Point{X: w.guards[i].x(), Y: w.guards[i].y()}
	}
}

func (g *analyzedGame) Clone() analyzer.Game {
	c := &analyzedGame{}
	c.Set(g)
	return c
}

func (g *analyzedGame) Set(from analyzer.Game) {
	g.w = from.(*analyzedGame).w
	g.w.events = nil // They are in the buffer of the other world.
}

func analyzerLevel(l *level) *analyzer.Level {
	return &analyzer.Level{
		Name:   l.name,
		Door:   analyzer.Point{X: l.doorX},
		Guards: [2]analyzer.Point{{X: guardStartX[0]}, {X: guardStartX[1]}},
		Start: func(seed uint64) analyzer.Game {
			return &analyzedGame{w: *newWorld(l, rand.New(rand.NewPCG(seed, 0)))}
		},
	}
}

var analyze = flag.Bool("analyze", false, "search for wins in all levels, on all CPU cores and for many minutes")

// This is only a check for a proof, and doesn't search for wins.
func TestLevelsAreNotImpossible(t *testing.T) {
	levels, err := embeddedLevels()
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range levels {
		if reason := analyzer.Proof(analyzerLevel(l)); reason != "" {
			t.Errorf("%s: %s", l.name, reason)
		}
	}
}

// numWarmups is the number of maps before those of LAND.
const numWarmups = 5

// TestWarmupsCanBeWon finds a win for each warm-up map, with the real rules and guards.
func TestWarmupsCanBeWon(t *testing.T) {
	levels, err := embeddedLevels()
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range levels[:numWarmups] {
		r, err := analyzer.Analyze(analyzerLevel(l))
		if err != nil {
			t.Error(err)
		}
		if r.Verdict != analyzer.Winnable {
			t.Errorf("%s: %s", l.name, r.Reason)
		}
		t.Logf("%s: %d of %d yams, won after %d ticks with %d keys", l.name, r.Yams, l.yams, r.Ticks, len(r.Keys))
	}
}

// TestWarmupGuards checks how many guards leave their start in the warm-up maps.
func TestWarmupGuards(t *testing.T) {
	levels, err := embeddedLevels()
	if err != nil {
		t.Fatal(err)
	}
	for i, l := range levels[:numWarmups] {
		w := newWorld(l, rand.New(rand.NewPCG(1, 2)))
		free := map[int]bool{}
		for range 100 {
			w.tick(actNone)
			for j := range w.guards {
				if w.guards[j].actor != newActor(guardStartX[j], 0) {
					free[j] = true
				}
			}
		}
		if want := min(i, len(w.guards)); len(free) != want {
			t.Errorf("%s: %d guards are free, want %d", l.name, len(free), want)
		}
	}
}

func TestAnalyzeLevels(t *testing.T) {
	if !*analyze {
		t.Skip("needs -analyze")
	}
	levels, err := embeddedLevels()
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range levels {
		start := time.Now()
		r, err := analyzer.Analyze(analyzerLevel(l))
		if err != nil {
			t.Error(err)
		}
		fmt.Printf("%s verdict %d yams %d seed %d ticks %d keys %d %s  (%.1fs)\n", l.name, r.Verdict, r.Yams, r.Seed, r.Ticks, len(r.Keys), r.Reason, time.Since(start).Seconds())
	}
}
