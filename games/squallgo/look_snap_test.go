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
	"fmt"
	"path/filepath"
	"testing"

	gp "github.com/nivanov/ghostplay"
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

// lookStage starts a stage in a running scene, without its card.
func lookStage(t *testing.T, r *sceneRun, p *playScene, n, w, h int) {
	st, err := loadStage(n)
	if err != nil {
		t.Fatal(err)
	}
	p.number = n
	p.start(st, skiffState{lives: 3})
	p.writeCard(newFieldView(w, h))
	p.card = false
}

// go test -run LookSnap -snap <folder> shows what the other snapshots leave out.
func TestLookSnap(t *testing.T) {
	if *snapDir == "" {
		t.Skip("no -snap folder")
	}
	snap := func(r *sceneRun, name string) {
		snapCanvas(t, r.canvas, filepath.Join(*snapDir, name))
	}

	g := newSceneGame(t)
	g.first = 30
	r := newSceneRun(t, g, 96, 40)
	r.press(gp.KeyEnter)
	p := r.play()
	sceneBoss(r, p)
	p.w.skiff.safe = 1 << 30
	for i := range 6 {
		r.wait(gp.FPS)
		snap(r, fmt.Sprintf("eye_arrive_%d", i+1))
	}

	// Fog, calm, overload, the bolt of 6, a lost skiff, and 8-bit colors.
	for _, size := range [][2]int{{96, 40}, {120, 45}, {200, 60}} {
		w, h := size[0], size[1]
		for _, plain := range []bool{false, true} {
			tag := fmt.Sprintf("_%d", w)
			if plain {
				tag += "_8"
			}
			run := func(n int) (*sceneRun, *playScene) {
				r, p := lookRun(t, n, w, h)
				p.look.setPlain(plain)
				p.w.skiff.safe = 1 << 30
				return r, p
			}
			r, p = run(5)
			r.wait(14 * gp.FPS)
			// Two banks of fog, with shots of both sides behind them.
			p.w.fogs = []fogBank{{pos: vec{toFix(28), toFix(26)}, w: fogW, h: fogH, left: fogTicks}, {pos: vec{toFix(66), toFix(40)}, w: fogW, h: fogH, left: fogTicks}}
			p.w.shots = []shot{{pos: vec{toFix(30), toFix(34)}}}
			p.w.enemyShots = []shot{{pos: vec{toFix(62), toFix(38)}}}
			p.w.hail = []hailstone{{pos: vec{toFix(70), toFix(40)}}}
			r.wait(2)
			snap(r, "fog"+tag)
			p.w.fogs = nil
			p.w.skiff.sparks, p.w.overloaded = overloadSparks, true
			r.wait(gp.FPS)
			snap(r, "overload"+tag)
			p.w.skiff.sparks = 12
			bolt := true
			g := p.game
			g.input = func(*world) action {
				a := action{bolt: bolt}
				bolt = false
				return a
			}
			for range 90 {
				r.wait(1)
				if b := p.w.bolt; b != nil && len(b.hits) >= 4 {
					break
				}
			}
			if b := p.w.bolt; b == nil || len(b.hits) < 4 {
				t.Errorf("%s: no long bolt: %+v", tag, b)
			}
			snap(r, "bolt6"+tag)

			r, p = run(3)
			r.wait(6 * gp.FPS)
			snap(r, "calm"+tag)

			r, p = run(20)
			r.wait(13 * gp.FPS)
			p.w.skiff.safe = 0
			p.w.enemyShots = []shot{{pos: vec{p.w.skiff.x, toFix(skiffY)}}}
			r.wait(gp.FPS / 3)
			snap(r, "lost"+tag)
		}
	}

	// Each warning and attack of each boss, in both phases.
	for _, n := range []int{6, 12, 18, 24, 30} {
		seen := map[string]bool{}
		for phase := 1; phase <= 2; phase++ {
			r, p := lookRun(t, n, 96, 40)
			p.w.skiff.safe = 1 << 30
			sceneBoss(r, p)
			r.wait(introFrames)
			if phase == 2 {
				bossHalf(p.w)
			}
			for range 50 * gp.FPS {
				p.w.skiff.safe, p.w.lives = 0, 3
				r.wait(1)
				p.hold = 0
				for _, th := range p.w.threats {
					key := fmt.Sprintf("atk%d_%d_%d_%v", n, phase, th.kind, th.warn > 0)
					if !seen[key] && (th.warn == 0 || th.warn < 20) {
						seen[key] = true
						snap(r, key)
					}
				}
				if len(p.w.enemyShots) > 2 && !seen["shots"] {
					seen["shots"] = true
					snap(r, fmt.Sprintf("atk%d_%d_shots", n, phase))
				}
			}
			delete(seen, "shots")
		}
	}
}

// lookRun starts a game at a stage in a scene of the size.
func lookRun(t *testing.T, n, w, h int) (*sceneRun, *playScene) {
	g := newSceneGame(t)
	r := newSceneRun(t, g, w, h)
	r.press(gp.KeyEnter)
	p := r.play()
	st, err := loadStage(n)
	if err != nil {
		t.Fatal(err)
	}
	p.number = n
	p.start(st, skiffState{lives: 3})
	p.writeCard(newFieldView(w, h))
	p.card = false
	return r, p
}
