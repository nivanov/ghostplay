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

// reviewGame is a running game with sound that nobody hears.
func reviewGame(t *testing.T) (*sceneRun, *playScene) {
	g := newSceneGame(t)
	g.snd = soundTestAudio(t)
	r := newSceneRun(t, g, 96, 40)
	r.press(gp.KeyEnter)
	return r, r.play()
}

func reviewOverload(r *sceneRun, p *playScene) {
	r.t.Helper()
	p.w.skiff.sparks, p.w.overloaded = maxSparks, true
	r.wait(2)
	if !r.game.snd.sounds["overload"].IsPlaying() {
		r.t.Fatal("no hum")
	}
}

func TestReviewHumEndsOnTitle(t *testing.T) {
	r, p := reviewGame(t)
	reviewOverload(r, p)
	r.press(gp.KeyEsc)
	if r.game.snd.sounds["overload"].IsPlaying() {
		t.Error("the hum goes on on the title")
	}
	r.press(gp.KeyEnter)
	r.press(gp.KeyLoP)
	r.wait(2)
	if !r.game.snd.sounds["overload"].IsPlaying() {
		t.Error("no hum back in the game")
	}
}

func TestReviewHumEndsOnWinScreen(t *testing.T) {
	r, p := reviewGame(t)
	reviewOverload(r, p)
	p.end(r, newWinScene(r.game, p))
	r.wait(3)
	if r.game.snd.sounds["overload"].IsPlaying() {
		t.Error("the hum goes on after the last stage")
	}
}

func TestReviewLettersFollowTheHeight(t *testing.T) {
	g := newSceneGame(t)
	r := newSceneRun(t, g, 96, 40)
	r.wait(2)
	title := r.scenes[r.id].(*titleScene)
	y := title.look.script.y
	r.dim = gp.MustDim(96, 80)
	r.wait(2)
	if got := title.look.script.y; got != y+20 {
		t.Errorf("letters in row %v, want %v", got, y+20)
	}
}

func TestReviewNoBoltOverAWonStage(t *testing.T) {
	g := newSceneGame(t)
	r := newSceneRun(t, g, 96, 40)
	r.press(gp.KeyEnter)
	p := r.play()
	r.wait(2)
	p.w.bolt = &boltRun{from: p.w.skiffPos(), hits: []vec{p.w.eye}, timer: 3}
	p.w.phase = phWon
	r.wait(2)
	if p.look.bolt.live {
		t.Error("a bolt that can't jump anymore still strikes")
	}
}

// The stem of the I is in the middle of its bars, also for narrow letters. With an
// even width it can be half a column off.
func TestReviewLetterI(t *testing.T) {
	for cw := 3; cw <= 8; cw++ {
		s := newBoltScript("I", 48, 0, cw, 6, 1)
		top, stem := s.strokes[0], s.strokes[1]
		left, right := int(top.x0)-int(stem.x0), int(top.x1)-int(stem.x0)
		if stem.x0 != stem.x1 || left >= 0 || right <= 0 || artAbs(left+right) > 1-cw%2 {
			t.Errorf("width %d: bar from %d to %d around the stem", cw, left, right)
		}
	}
}

// A lone Stormcrown sits in the eye for good. The average player has to walk
// over from the edge, also while it still presses against it.
func TestReviewBotLeavesTheEdge(t *testing.T) {
	st, err := loadStage(10)
	if err != nil {
		t.Fatal(err)
	}
	for seed := range uint64(6) {
		w := newWorld(st, seed, skiffState{})
		w.creatures = w.creatures[:0]
		w.addCreature(stormcrown, -1, 0, -1)
		w.setPhase(phAttack)
		w.skiff.x = toFix(fieldW - skiffW/2)
		p := newBotAverage(seed + 1)
		p.now.dir = 1
		for range 30 * tickRate {
			w.tick(p.act(w))
		}
		if len(w.creatures) > 0 {
			t.Errorf("seed %d: the crown is left, the skiff is at %d", seed, w.skiff.x.dots())
		}
	}
}

// reviewMarked draws the field with and without the threats of a world, and
// reports for each column of the field whether a row from y0 to y1 differs.
func reviewMarked(w *world, y0, y1 int) (marked [fieldW]bool) {
	draw := func(threats []threat) *gp.Canvas {
		v := *w
		v.threats = threats
		c := gp.NewCanvas(gp.MustDim(fieldW, fieldRows+statusRows), gp.NewPixelBg(' ', gp.ColorBlack, gp.ColorBlack))
		drawField(c, &v, 0, 0)
		return c
	}
	bare, warned := draw(nil), draw(w.threats)
	for x := range marked {
		for row := y0 / 2; row <= y1/2; row++ {
			marked[x] = marked[x] || bare.ZPixel(x, row).Px != warned.ZPixel(x, row).Px
		}
	}
	return marked
}

func reviewBoss(t *testing.T, n int) *world {
	st, err := loadStage(n)
	if err != nil {
		t.Fatal(err)
	}
	return newWorld(st, 1, skiffState{})
}

// The warning of a charge covers all of the sea outside of its gap, also next to
// the place where the two halves start.
func TestReviewChargeWarning(t *testing.T) {
	for _, x := range []int{18, 48, 78} {
		w := reviewBoss(t, 24)
		w.charge(x)
		g := w.threats[0]
		marked := reviewMarked(w, seaY-chargeH, seaY-1)
		for col := range fieldW {
			if (col < g.gapLo || col >= g.gapHi) && !marked[col] {
				t.Errorf("charge from %d, gap %d to %d: column %d isn't marked", x, g.gapLo, g.gapHi, col)
			}
		}
	}
}

// The warning of a swoop marks the place where it reaches the skiff.
func TestReviewSwoopWarning(t *testing.T) {
	for _, x := range []int{12, 48, 84} {
		w := reviewBoss(t, 18)
		w.skiff.x = toFix(x)
		w.swoop()
		w.skiff.alive = false // It would hide the cells behind it.
		marked := reviewMarked(w, skiffY-2, skiffY+1)
		for col := x - 2; col <= x+2; col++ {
			if !marked[col] {
				t.Errorf("swoop at %d: column %d isn't marked", x, col)
			}
		}
	}
}
