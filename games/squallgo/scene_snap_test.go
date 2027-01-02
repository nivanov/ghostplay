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

func TestSceneSnap(t *testing.T) {
	if *snapDir == "" {
		t.Skip("no -snap folder")
	}
	for _, size := range [][2]int{{96, 40}, {200, 60}} {
		snapAt := func(r *sceneRun, name string) {
			snapCanvas(t, r.canvas, filepath.Join(*snapDir, fmt.Sprintf("%s_%d", name, size[0])))
		}
		g := newSceneGame(t)
		g.save.BestRegion, g.save.HighScore = 3, 48210
		r := newSceneRun(t, g, size[0], size[1])
		r.wait(3 * gp.FPS)
		snapAt(r, "title")

		g.first = 17
		r.press(gp.KeyEnter)
		p := r.play()
		r.wait(gp.FPS * 3 / 2)
		snapAt(r, "card")
		r.wait(12 * gp.FPS)
		p.w.skiff.safe, p.w.skiff.sparks = 1<<30, 12
		p.w.overloaded = true
		g.input = func(w *world) action { return action{fire: w.time/30%2 == 0, dir: 1} }
		r.wait(gp.FPS)
		snapAt(r, "storm")
		bolt := true
		p.w.skiff.sparks, p.w.skiff.safe, p.w.skiff.x = 12, 1<<30, toFix(48)
		g.input = func(*world) action {
			a := action{bolt: bolt}
			bolt = false
			return a
		}
		for range 60 {
			if b := p.w.bolt; b != nil && len(b.hits) >= 4 {
				break
			}
			r.wait(1)
		}
		if b := p.w.bolt; b == nil || len(b.hits) < 3 {
			t.Errorf("no bolt: %+v, %d sparks", b, p.w.skiff.sparks)
		}
		snapAt(r, "bolt")
		r.press(gp.KeyLoP)
		snapAt(r, "pause")
		r.press(gp.KeyLoP)
		p.w.skiff.safe, p.w.lives = 0, 1
		p.w.enemyShots = []shot{{pos: vec{p.w.skiff.x, toFix(skiffY)}}}
		r.wait(gp.FPS / 2)
		snapAt(r, "wreck")
		r.until(10*gp.FPS, "end", func() bool { _, ok := r.scenes[r.id].(*endScene); return ok })
		r.wait(4 * gp.FPS)
		snapAt(r, "over")

		for i, n := range []int{6, 12, 18, 24, 30} {
			st, err := loadStage(n)
			if err != nil {
				t.Fatal(err)
			}
			if i == 0 {
				r.press(gp.KeyEnter)
				p = r.play()
			}
			p.number = n
			p.start(st, skiffState{lives: 3})
			p.writeCard(newFieldView(size[0], size[1]))
			p.card = false
			sceneBoss(r, p)
			r.wait(introEyes - 6)
			snapAt(r, fmt.Sprintf("boss%d_eyes", n))
			p.w.skiff.safe = 1 << 30
			r.wait(20)
			snapAt(r, fmt.Sprintf("boss%d_name", n))
			r.wait(introFrames)
			// A boss doesn't open for a skiff that is safe, so the picture opens it.
			p.show = func(*world) []event { return nil }
			for j := range p.w.parts {
				p.w.parts[j].open = p.w.parts[j].kind != partIcicle
			}
			p.w.skiff.safe = 0
			r.wait(8)
			snapAt(r, fmt.Sprintf("boss%d_open", n))
			p.show = nil
		}
		p.showEvent(newFieldView(size[0], size[1]), event{kind: evBossKilled, x: 48, y: 22, points: 5000})
		r.wait(20)
		snapAt(r, "boss_killed")

		p.number = lastStage
		p.w.phase = phWon
		r.until(bossWait+5, "win", func() bool { _, ok := r.scenes[r.id].(*endScene); return ok })
		r.wait(sunRise - 2*gp.FPS)
		snapAt(r, "win")
	}
}
