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
	"path/filepath"
	"testing"

	gp "github.com/nivanov/ghostplay"
)

var bossKinds = []bossKind{bossKettle, bossChandelier, bossMurk, bossCoil, bossEye}

// bossWorld returns a boss stage that has started to attack, with a skiff that stays.
func bossWorld(t testing.TB, b bossKind, seed uint64) *world {
	st, err := loadStage(6 * int(b))
	if err != nil {
		t.Fatal(err)
	}
	w := newWorld(st, seed, skiffState{})
	for w.phase != phAttack {
		w.tick(action{})
	}
	return w
}

// bossRun ticks the world and brings a lost skiff back at once.
func bossRun(w *world, in action) []event {
	ev := w.tick(in)
	if !w.skiff.alive {
		w.skiff.alive, w.skiff.safe, w.lives = true, 0, startLives
	}
	return ev
}

// bossHalf takes the boss to its second phase.
func bossHalf(w *world) {
	if w.boss == bossCoil {
		w.damage(0, w.health[0], false)
		return
	}
	w.damage(0, w.health[0]-w.healthAll[0]/2, false)
}

func TestBossHealthAndEnd(t *testing.T) {
	health := []int{50, 70, 80, 45, 160}
	for i, b := range bossKinds {
		w := bossWorld(t, b, 1)
		if w.health[0] != health[i] || w.healthAll[0] != health[i] || w.bossPhase != 1 {
			t.Errorf("%s: health %v, phase %d", bossNames[b], w.health, w.bossPhase)
		}
		bossHalf(w)
		if w.bossPhase != 2 || w.bossDone() {
			t.Errorf("%s: no second phase", bossNames[b])
		}
		score := w.score
		w.addEnemyShot(w.skiffPos(), vec{})
		w.damage(w.survivorPart(), 1000, false)
		if !w.bossDone() || w.score != score+bossPoints*int(b) || len(w.threats)+len(w.enemyShots) != 0 {
			t.Errorf("%s: not killed: health %v, score %d", bossNames[b], w.health, w.score-score)
		}
		for range clearTicks + 60 {
			w.tick(action{})
		}
		if w.phase != phWon {
			t.Errorf("%s: phase %d after the kill", bossNames[b], w.phase)
		}
	}
	st, err := endlessStage(1, 10)
	if err != nil {
		t.Fatal(err)
	}
	if w := newWorld(st, 1, skiffState{}); w.healthAll[0] != bossHealth[st.boss]*110/100 {
		t.Errorf("endless boss has %d health", w.healthAll[0])
	}
}

// survivorPart is a part that still leads to the health of the boss.
func (w *world) survivorPart() int {
	if w.boss == bossCoil {
		return w.survivor()
	}
	return 0
}

// TestBossAttacks checks the attacks of both phases, and that each is warned of in time.
func TestBossAttacks(t *testing.T) {
	want := map[bossKind][2][]threatKind{
		bossKettle:     {{threatColumn}, {threatColumn}},
		bossChandelier: {{threatIcicle}, {threatIcicle}},
		bossMurk:       {{threatSwoop}, {threatSwoop}},
		bossCoil:       {{threatFan}, {threatCharge}},
		bossEye:        {{}, {threatColumn, threatIcicle, threatSwoop, threatFan, threatCharge}},
	}
	for _, b := range bossKinds {
		for ph := range 2 {
			w := bossWorld(t, b, 3)
			if ph == 1 {
				bossHalf(w)
			}
			warned, hit := map[threatKind]int{}, map[threatKind]bool{}
			most := 0
			for range 60 * tickRate {
				for _, e := range bossRun(w, action{}) {
					switch e.kind {
					case evBossWarning:
						warned[e.threat] = w.time
					case evBossAttack:
						if w.time-warned[e.threat] < 40 {
							t.Errorf("%s: threat %d warned %d ticks before", bossNames[b], e.threat, w.time-warned[e.threat])
						}
						hit[e.threat] = true
					}
				}
				most = max(most, len(w.threats))
			}
			for _, k := range want[b][ph] {
				if !hit[k] {
					t.Errorf("%s, phase %d: no attack %d", bossNames[b], ph+1, k)
				}
			}
			if b == bossKettle && most != ph+1 {
				t.Errorf("Old Kettle, phase %d: %d columns", ph+1, most)
			}
			if b == bossChandelier && most != 1+2*ph {
				t.Errorf("The Chandelier, phase %d: %d icicles at once", ph+1, most)
			}
		}
	}
}

func TestBossColumnsLeaveAGap(t *testing.T) {
	w := bossWorld(t, bossKettle, 5)
	bossHalf(w)
	for len(w.threats) != 2 {
		bossRun(w, action{})
	}
	for len(w.threats) == 2 && (w.threats[0].warn > 0 || w.threats[0].left > 1) {
		bossRun(w, action{})
	}
	l, r := boxAt(w.threats[0].pos, columnW, 1), boxAt(w.threats[1].pos, columnW, 1)
	if gap := r.x - (l.x + l.w); gap < columnGap || gap > columnGap+2 {
		t.Errorf("gap of %d", gap)
	}
}

// bossShoot puts a shot under a point and runs until it is gone.
func bossShoot(w *world, x, y int) {
	w.shots = append(w.shots[:0], shot{pos: vec{toFix(x), toFix(y)}, vel: vec{0, -perTick(shotSpeed)}})
	for len(w.shots) > 0 {
		bossRun(w, action{})
	}
}

func TestBossShots(t *testing.T) {
	// A closed boss absorbs shots, an open one loses health and drops a spark for 4.
	w := bossWorld(t, bossKettle, 1)
	p := &w.parts[0]
	bossShoot(w, p.pos.x.dots(), 40)
	if w.health[0] != 50 {
		t.Error("closed kettle was hurt")
	}
	w.sparks, w.bossData.step = nil, 2
	p.open = true
	for range 8 {
		bossShoot(w, w.parts[0].pos.x.dots(), 40)
		p.open, w.bossData.timer = true, 0
	}
	if w.health[0] != 42 || w.bossData.shotHurt != 0 {
		t.Errorf("health %d after 8 shots", w.health[0])
	}

	// Icicles stop shots. A gap lets them through to the crown, and grows back.
	w = bossWorld(t, bossChandelier, 1)
	w.skiff.safe = 1 << 30
	x := w.parts[3].pos.x.dots()
	bossShoot(w, x, 50)
	if w.health[0] != 70 {
		t.Error("shot went through an icicle")
	}
	w.breakIcicle(w.parts[3].pos)
	bossShoot(w, w.parts[3].pos.x.dots(), 50)
	if w.health[0] != 69 {
		t.Errorf("health %d through the gap", w.health[0])
	}
	for range icicleRegrow {
		bossRun(w, action{})
	}
	if !w.fullIcicle(2) || w.parts[3].h != 10 {
		t.Error("icicle didn't grow back")
	}

	// Shut eyes and decoys aren't hurt.
	w = bossWorld(t, bossMurk, 1)
	if len(w.bossTargets()) != 0 || w.bossShot(boxAt(w.parts[0].pos, 1, 3)) {
		t.Error("shut eyes can be hit")
	}
	bossHalf(w)
	for w.bossData.step != 1 {
		bossRun(w, action{})
	}
	blinked := [3]bool{}
	for range murkHunt - 2 {
		bossRun(w, action{})
		for i := range w.parts {
			blinked[i] = blinked[i] || w.parts[i].blink
		}
	}
	for i, q := range w.parts {
		if blinked[i] != q.real {
			t.Errorf("pair %d: real %v, blinks %v", i, q.real, blinked[i])
		}
		if !q.real && w.bossShot(boxAt(q.pos, 1, 3)) {
			t.Error("a decoy stops shots")
		}
	}
	if n := len(w.bossTargets()); n > 1 {
		t.Errorf("%d targets", n)
	}

	// The wire takes shots, the sleeping thunderhead too.
	w = bossWorld(t, bossCoil, 1)
	for range coilWake + 1 {
		bossRun(w, action{})
	}
	wire := w.parts[2]
	if !w.bossShot(boxAt(vec{wire.pos.x, wire.pos.y + toFix(wire.h/2-1)}, 1, 3)) || w.health != [2]int{45, 45} {
		t.Error("the wire let a shot pass")
	}
	if n := len(w.bossTargets()); n != 1 {
		t.Errorf("%d targets", n)
	}
	sleeper := &w.parts[1-w.bossData.turn%2]
	if !w.bossShot(boxAt(sleeper.pos, 1, 3)) || w.health != [2]int{45, 45} {
		t.Error("the sleeping one was hurt")
	}
}

func TestBossBoltDoesThreeForEachPart(t *testing.T) {
	w := bossWorld(t, bossCoil, 1)
	w.parts[0].open, w.parts[1].open = true, true
	w.parts[0].pos, w.parts[1].pos = vec{toFix(44), toFix(50)}, vec{toFix(56), toFix(50)}
	w.skiff.sparks = 12
	plan := w.boltPlan(6)
	if len(plan) != 2 {
		t.Fatalf("%d targets", len(plan))
	}
	for i, target := range plan {
		w.bossBolt(target.id, i+1)
	}
	if w.health != [2]int{42, 42} {
		t.Errorf("health %v", w.health)
	}
}

func TestBossEyeRings(t *testing.T) {
	w := bossWorld(t, bossEye, 1)
	w.skiff.safe = 1 << 30
	if len(w.creatures) != 34 || w.parts[0].open {
		t.Fatalf("%d creatures", len(w.creatures))
	}
	gone := func(ring int) {
		for i := len(w.creatures) - 1; i >= 0; i-- {
			if w.creatures[i].ring == ring {
				w.remove(i)
			}
		}
		bossRun(w, action{})
	}
	for ring := range 3 {
		gone(ring)
		if !w.parts[0].open {
			t.Fatalf("closed after ring %d", ring)
		}
		for range eyeOpen - 2 {
			bossRun(w, action{})
		}
		if !w.parts[0].open {
			t.Fatal("closed too early")
		}
		bossRun(w, action{})
		bossRun(w, action{})
		if w.parts[0].open {
			t.Fatal("open for more than 3 s")
		}
	}
	bossRun(w, action{})
	if len(w.creatures) != 34 {
		t.Errorf("%d creatures in the new rings", len(w.creatures))
	}
	bossHalf(w)
	if !w.parts[0].open || len(w.creatures) != 0 {
		t.Error("phase 2 has a closed lid or rings")
	}
}

func TestBossLosingALife(t *testing.T) {
	w := bossWorld(t, bossKettle, 1)
	w.damage(0, 7, false)
	for len(w.threats) == 0 {
		w.tick(action{})
	}
	w.lost = true
	w.checkLost()
	for range lostTicks {
		w.tick(action{})
	}
	if !w.skiff.alive || len(w.threats) != 0 || w.health[0] != 43 {
		t.Fatalf("%d threats, health %d", len(w.threats), w.health[0])
	}
	for w.skiff.safe > 0 {
		for _, e := range w.tick(action{}) {
			if e.kind == evBossWarning {
				t.Fatal("an attack on a skiff that can't be hit")
			}
		}
	}
	for range 10 * tickRate {
		for _, e := range w.tick(action{}) {
			if e.kind == evBossWarning {
				return
			}
		}
	}
	t.Error("the boss stopped attacking")
}

// bossReachable follows the threats of a world and reports the tick at which no
// place is left that the skiff can be in, or -1. It moves at half a dot per
// tick, less than its speed, which covers the time that it takes to speed up.
func bossReachable(w *world) int {
	const half = fixOne / 2
	lo, hi := int(toFix(skiffW/2)/half), int((toFix(fieldW-skiffW/2)-1)/half)
	var reach, next [fieldW*2 + 2]bool
	reach[w.skiff.x/half] = true
	c := w.clone(9)
	c.skiff.safe = 1 << 30 // Nothing new starts.
	boxes := []rect{}
	for tick := range 400 {
		c.tick(action{})
		boxes = boxes[:0]
		for _, s := range c.enemyShots {
			boxes = append(boxes, boxAt(s.pos, enemyW, enemyH))
		}
		for _, h := range c.hail {
			boxes = append(boxes, boxAt(h.pos, hailW, hailH))
		}
		danger := len(c.threats) > 0 || len(boxes) > 0
		for i := range c.creatures {
			if cr := &c.creatures[i]; cr.state == stWarning || cr.state == stDiving {
				danger = true
				boxes = append(boxes, creatureBox(cr))
			}
		}
		if !danger {
			return -1
		}
		any := false
		for i := lo; i <= hi; i++ {
			next[i] = false
			if !reach[i-1] && !reach[i] && !reach[i+1] {
				continue
			}
			box := boxAt(vec{fix(i) * half, toFix(skiffY)}, skiffHitW, skiffHitH)
			hit := c.bossHits(box)
			for _, b := range boxes {
				hit = hit || b.hits(box)
			}
			next[i] = !hit
			any = any || !hit
		}
		if !any {
			return tick
		}
		reach = next
	}
	return -1
}

func TestBossAlwaysLeavesASafePlace(t *testing.T) {
	states := 1000
	if testing.Short() {
		states = 100
	}
	for _, b := range bossKinds {
		t.Run(fmt.Sprint(b), func(t *testing.T) {
			t.Parallel()
			n, second := 0, 0
			for seed := uint64(1); n < states; seed++ {
				w := bossWorld(t, b, seed)
				keys := seed
				if seed%2 == 0 {
					bossHalf(w)
				}
				var in action
				// Some states of each run, so that many runs are seen.
				for tick, here := 0, 0; tick < 60*tickRate && here < 20 && n < states; tick++ {
					if tick%20 == 0 {
						in.dir = int(nextRandom(&keys)%3) - 1
					}
					sample := false
					for _, e := range bossRun(w, in) {
						sample = sample || e.kind == evBossWarning || e.kind == evWarning || e.kind == evEnemyShot
					}
					if !sample {
						continue
					}
					n, here = n+1, here+1
					if w.bossPhase == 2 {
						second++
					}
					if at := bossReachable(w); at >= 0 {
						t.Fatalf("seed %d, tick %d, phase %d: no safe place %d ticks later, threats %+v, shots %v, skiff %d, creatures %v", seed, tick, w.bossPhase, at, w.threats, bossShotsAt(w), w.skiff.x.dots(), bossDiversAt(w))
					}
				}
			}
			if second < states/4 {
				t.Errorf("only %d states of phase 2", second)
			}
		})
	}
}

// bossAverage plays like an average player: it looks 5 times a second, aims at
// what can be hurt, steps out of the way of what it sees, and uses the bolt with
// 8 sparks.
type bossAverage struct{ goal int }

func (p *bossAverage) act(w *world) action {
	if w.time%12 == 0 {
		aim := w.bossData.pos.x.dots()
		near := 1000
		for i := range w.parts {
			if q := &w.parts[i]; hurts(q) {
				if d := int(absFix(q.pos.x - w.skiff.x).dots()); d < near {
					near, aim = d, q.pos.x.dots()
				}
			}
		}
		if w.boss == bossChandelier {
			for i := range icicleAt {
				q := &w.parts[1+i]
				if d := int(absFix(q.pos.x - w.skiff.x).dots()); !q.alive && d < near {
					near, aim = d, q.pos.x.dots()
				}
			}
		}
		// It doesn't walk into a danger to get to its aim. Out of one, it takes the shortest way.
		x := w.skiff.x.dots()
		active := false
		for _, t := range w.threats {
			active = active || t.warn == 0
		}
		if !active {
			for d := range fieldW {
				if p.safe(w, aim-d) {
					x = aim - d
					break
				}
				if p.safe(w, aim+d) {
					x = aim + d
					break
				}
			}
		} else if p.safe(w, x) {
			for x != aim && p.safe(w, x+sideOf(aim < x)) {
				x += sideOf(aim < x)
			}
		} else {
			for d := range fieldW {
				if p.safe(w, x-d) {
					x -= d
					break
				}
				if p.safe(w, x+d) {
					x += d
					break
				}
			}
		}
		p.goal = x
	}
	in := action{fire: true, bolt: w.skiff.sparks >= 8}
	if d := p.goal - w.skiff.x.dots(); d > 1 {
		in.dir = 1
	} else if d < -1 {
		in.dir = -1
	}
	return in
}

// safe reports that no threat or shot that can be seen comes down at x.
func (p *bossAverage) safe(w *world, x int) bool {
	if x < skiffW/2 || x >= fieldW-skiffW/2 {
		return false
	}
	near := func(at fix, d int) bool { return absFix(at-toFix(x)) <= toFix(d) }
	for _, t := range w.threats {
		switch t.kind {
		case threatColumn:
			end := t.pos.x + t.vel.x*fix(t.left)
			if x >= min(t.pos.x, end).dots()-9 && x <= max(t.pos.x, end).dots()+9 {
				return false
			}
		case threatIcicle:
			if near(t.pos.x, 6) {
				return false
			}
		case threatSwoop:
			if near(t.pos.x+t.vel.x*((toFix(skiffY)-t.pos.y)/t.vel.y), 15) {
				return false
			}
		case threatFan:
			for i := -2; i <= 2; i++ {
				if near(t.pos.x+t.vel.x+toFix(i*t.w), 4) {
					return false
				}
			}
		case threatCharge:
			if x < t.gapLo+3 || x > t.gapHi-3 {
				return false
			}
		}
	}
	for _, s := range w.enemyShots {
		if s.vel.y > 0 && s.pos.y > toFix(40) && near(s.pos.x+s.vel.x*((toFix(skiffY)-s.pos.y)/s.vel.y), 4) {
			return false
		}
	}
	return true
}

// A fight takes an average player 60 to 120 s. The bounds are wider, because the
// player of the test is a simple one. go test -run BossFightLength -v lists them.
func TestBossFightLength(t *testing.T) {
	for _, b := range bossKinds {
		t.Run(fmt.Sprint(b), func(t *testing.T) {
			t.Parallel()
			total, lost := 0, 0
			const runs = 8
			for seed := range uint64(runs) {
				w := bossWorld(t, b, seed+1)
				p := &bossAverage{}
				ticks := 0
				for ; !w.bossDone() && ticks < 600*tickRate; ticks++ {
					events := w.tick(p.act(w))
					w.lives = startLives
					for _, e := range events {
						if e.kind == evSkiffLost {
							lost++
						}
					}
				}
				total += ticks
			}
			sec := total / runs / tickRate
			t.Logf("%s: %d s, %d lives in %d fights", bossNames[b], sec, lost, runs)
			if sec < 55 || sec > 130 {
				t.Errorf("%s: a fight takes %d s", bossNames[b], sec)
			}
		})
	}
}

func bossShotsAt(w *world) (all []rect) {
	for _, s := range w.enemyShots {
		all = append(all, boxAt(s.pos, enemyW, enemyH))
	}
	return all
}

func bossDiversAt(w *world) (all []rect) {
	for i := range w.creatures {
		if c := &w.creatures[i]; c.state == stDiving {
			all = append(all, creatureBox(c))
		}
	}
	return all
}

// go test -run BossSnap -snap <folder> writes a sheet for each boss from real
// fights: phase 1 on top, phase 2 below, a warning left and an attack right.
func TestBossSnap(t *testing.T) {
	if *snapDir == "" {
		t.Skip("no -snap folder")
	}
	const rows = fieldH / 2
	for _, b := range bossKinds {
		c := gp.NewCanvas(gp.MustDim(2*fieldW+1, 2*rows+1), gp.NewPixelBg(' ', colWhite, colBlack))
		for ph := range 2 {
			for n, attack := range []bool{false, true} {
				w := bossWorld(t, b, 3)
				if ph == 1 {
					bossHalf(w)
				}
				p := &bossAverage{}
				shows := func() bool {
					for _, th := range w.threats {
						if attack && th.warn == 0 && th.left < 40 && th.left > 5 || !attack && th.warn == 20 {
							return true
						}
					}
					if attack && len(w.enemyShots) == 5 && w.enemyShots[0].pos.y > toFix(40) {
						return true
					}
					// The Eye in phase 1 has no threats: show it closed, then open.
					return b == bossEye && ph == 0 && w.time > 500 && w.parts[0].open == attack && len(w.shots) > 0
				}
				for i := 0; i < 400*tickRate && !(i > 200 && shows()); i++ {
					in := p.act(w)
					if b == bossEye && ph == 0 && attack && i%300 == 0 && i > 0 {
						for j := len(w.creatures) - 1; j >= 0; j-- {
							if w.creatures[j].ring == 0 {
								w.remove(j)
							}
						}
					}
					bossRun(w, in)
				}
				x, y := n*(fieldW+1), ph*(rows+1)
				reg := regionPalette(int(b))
				for cy := range rows {
					for cx := range fieldW {
						bg := blend(reg.skyTop, reg.skyHorizon, float32(cy)/rows)
						if cy >= rows-2 {
							bg = reg.sea
						}
						c.DrawPixel(gp.NewPixelBg(' ', bg, bg), x+cx, y+cy, zSky)
					}
				}
				drawField(c, w, x, y)
			}
		}
		snapCanvas(t, c, filepath.Join(*snapDir, fmt.Sprintf("boss%d", b)))
	}
}

func TestBossEyeSlotsDoNotOverlap(t *testing.T) {
	w := bossWorld(t, bossEye, 1)
	w.skiff.safe = 1 << 30
	eyeW, eyeH := bossPartSize(partBody)
	apart := func(a, b vec, wide, high int) bool {
		dx, dy := a.x.dots()-b.x.dots(), a.y.dots()-b.y.dots()
		return max(dx, -dx) >= wide || max(dy, -dy) >= high
	}
	for tick := range 2 * turnTicks {
		bossRun(w, action{})
		for i := range w.creatures {
			a := w.slotPos(&w.creatures[i])
			if !apart(a, w.parts[0].pos, (eyeW+creatureW[drizzlet])/2, (eyeH+creatureH[drizzlet])/2) {
				t.Fatalf("tick %d: slot %d of ring %d covers the eye", tick, w.creatures[i].slot, w.creatures[i].ring)
			}
			for j := range i {
				b := w.slotPos(&w.creatures[j])
				if !apart(a, b, creatureW[drizzlet], creatureH[drizzlet]) {
					t.Fatalf("tick %d: slots at %d,%d and %d,%d overlap", tick, a.x.dots(), a.y.dots(), b.x.dots(), b.y.dots())
				}
			}
		}
	}
}
