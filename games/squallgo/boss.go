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

// The five bosses. A boss is a few parts with their own boxes, and threats that
// first show where they will hit. All of its state is in bossBrain, the parts and
// the threats, so a copy of the world has its own.

var bossHealth = [...]int{bossKettle: 50, bossChandelier: 70, bossMurk: 80, bossCoil: 45, bossEye: 160}

const (
	bossArriveTicks = 60
	bossSparkDamage = 4   // Damage by shots for each spark.
	bossWarn        = 48  // Ticks of most warnings.
	kettleWarn      = 110 // Of its columns.
	swoopWarn       = 96
	eyeWarn         = 40 // The Eye warns as short as a warning may be.

	columnW     = 12
	columnSpeed = 9
	columnPour  = 100 // Ticks of the single column.
	columnClose = 90  // Ticks in which two columns move toward each other.
	columnGap   = 16
	kettleRest  = 210
	kettleOpen  = 55
	kettleY     = 18
	columnTop   = 28
	gapReach    = 24 // A gap of an attack is at most this far from the skiff.

	icicleSpeed     = 75
	icicleRegrow    = 6 * tickRate
	icicleEvery     = 160
	icicleGap       = 140 // Ticks after a fall before a stub is back and stops shots.
	swingTicks      = 5 * tickRate
	chandelierSpeed = 14

	murkMove     = 140
	murkAwake    = 90
	murkHunt     = 220 // Ticks between two moves of the three pairs.
	murkBlink    = 70  // Ticks between two blinks of the real pair.
	murkShut     = 10
	swoopW       = 18
	swoopH       = 12
	swoopSpeed   = 28
	swoopTop     = 38
	swoopAimDots = 12

	coilTurn    = 240
	coilWake    = 40  // Tick of a turn at which one of them wakes up.
	coilOpen    = 130 // Ticks that it is awake.
	coilRest    = 120
	coilAwake   = 200
	fanSpacing  = 14
	fanWarn     = bossWarn
	chargeW     = 8
	chargeH     = 8
	chargeSpeed = 48
	chargeWarn  = 72

	eyeBossY     = 32
	eyeOpen      = 5 * tickRate
	eyeDiveEvery = 200
	eyeRest      = 1
	eyeRush      = 240 // Percent of the speed of a swoop and a charge.
	eyeDivers    = 3
)

var (
	eyeRingSlots = [3]int{6, 12, 16}
	eyeRadiusX   = [3]fix{29 * fixOne, 37 * fixOne, 44 * fixOne}
	eyeRadiusY   = [3]fix{15 * fixOne, 21 * fixOne, 27 * fixOne}

	icicleAt = [6]int{-18, -11, -4, 3, 10, 17} // From the middle of the crown.
	// The sets of three icicles that drop at once, with gaps between them.
	icicleSets = [4][3]int{{0, 2, 4}, {1, 3, 5}, {0, 2, 5}, {0, 3, 5}}
)

// bossBrain is the private state of a boss.
type bossBrain struct {
	pos, to  vec // Of the boss, and where it moves to.
	step     int // Step of its attack.
	timer    int // Ticks in the step.
	turn     int // Counts the attacks, or turns.
	clock    int // Of its swing or bob.
	shotHurt int // Damage by shots that has no spark yet.
	regrow   [len(icicleAt)]int
	open     int // Ticks that the lid of the Eye is still open.
	ringGone [3]bool
}

// clone returns an independent copy.
func (b bossBrain) clone() bossBrain { return b }

// startBoss sets health and parts of the boss of the stage, in newWorld.
func (w *world) startBoss() {
	if w.boss == bossNone {
		return
	}
	h := bossHealth[w.boss]
	if w.st.endless {
		h = h * (100 + w.st.number) / 100
	}
	w.health[0], w.healthAll[0] = h, h
	w.bossPhase = 1
	b := &w.bossData
	b.pos = vec{toFix(fieldW / 2), toFix(kettleY)}
	switch w.boss {
	case bossKettle:
		w.addPart(partBody)
		w.addPart(partLid)
		w.addPart(partSpout)
	case bossChandelier:
		w.addPart(partBody).open = true
		for range icicleAt {
			w.addPart(partIcicle)
		}
	case bossMurk:
		p := w.addPart(partEyes)
		p.real, p.solid = true, false // Shots pass shut eyes and decoys.
		b.pos.y = toFix(22)
		b.to = b.pos
	case bossCoil:
		w.health[1], w.healthAll[1] = h, h
		w.addPart(partCoil)
		w.addPart(partCoda)
		w.addPart(partWire)
	case bossEye:
		b.pos.y = toFix(eyeBossY)
		w.addPart(partBody)
		w.eye.y = b.pos.y
		w.slots = eyeRingSlots
		w.rings, w.ringsY = eyeRadiusX, eyeRadiusY
		w.eyeRings()
	}
	w.placeBoss()
}

// addPart adds a part that is there and stops shots. The pointer is valid until
// the next part is added.
func (w *world) addPart(k partKind) *bossPart {
	p := bossPart{kind: k, alive: true, solid: true}
	p.w, p.h = bossPartSizeOf(w.boss, k)
	w.parts = append(w.parts, p)
	return &w.parts[len(w.parts)-1]
}

// placeBoss moves the parts to where the boss is.
func (w *world) placeBoss() {
	b := &w.bossData
	at := func(i, dx, dy int) { w.parts[i].pos = vec{b.pos.x + toFix(dx), b.pos.y + toFix(dy)} }
	switch w.boss {
	case bossKettle:
		up := 0
		if w.parts[0].open {
			up = 3 // The lid is up while the kettle can be hurt.
		}
		side := 23
		if b.to.x < 0 {
			side = -23
		}
		at(0, 0, 0)
		at(1, 0, -12-up)
		at(2, side, -4)
	case bossChandelier:
		at(0, 0, 0)
		for i, dx := range icicleAt {
			at(1+i, dx, 11+w.parts[1+i].h/2) // A stub hangs from the top.
		}
	case bossMurk:
		if w.bossPhase == 1 {
			at(0, 0, 0)
		}
	case bossCoil:
		wave := sine(int32(b.clock % coilTurn * turnFull / coilTurn))
		if w.bossPhase == 1 {
			bob := scale(toFix(3), wave)
			w.parts[0].pos = vec{toFix(18) + bob, toFix(17) + bob}
			w.parts[1].pos = vec{toFix(78) - bob, toFix(17) - bob}
		} else {
			i := w.survivor()
			w.parts[i].pos = vec{b.pos.x, toFix(17) + scale(toFix(2), wave)}
		}
		wire := &w.parts[2]
		wire.pos = vec{(w.parts[0].pos.x + w.parts[1].pos.x) / 2, toFix(25)}
		wire.w = (w.parts[1].pos.x - w.parts[0].pos.x).dots() - 24
	case bossEye:
		at(0, 0, 0)
	}
}

// survivor returns the part of Coil or Coda that is left.
func (w *world) survivor() int {
	if w.parts[0].alive {
		return 0
	}
	return 1
}

// stepBoss moves the boss and its threats, after the creatures.
func (w *world) stepBoss() {
	if w.boss == bossNone {
		return
	}
	for i := range w.parts {
		w.parts[i].flash = max(w.parts[i].flash-1, 0)
		w.parts[i].timer++
	}
	w.stepThreats()
	if w.bossDone() {
		return
	}
	switch w.phase {
	case phArrive:
		if w.timer == 0 {
			w.emit(evBossAppears, w.bossData.pos, event{})
		}
		if w.timer >= bossArriveTicks && w.allArrived() {
			w.setPhase(phAttack)
		}
		return
	case phAttack:
	default:
		return
	}
	// Attacks wait until a new skiff can be hit again.
	calm := !w.skiff.alive || w.skiff.safe > 0
	switch w.boss {
	case bossKettle:
		w.stepKettle(calm)
	case bossChandelier:
		w.stepChandelier(calm)
	case bossMurk:
		w.stepMurk(calm)
	case bossCoil:
		w.stepCoil(calm)
	case bossEye:
		w.stepEye(calm)
	}
	w.placeBoss()
}

// next goes to a step of the attack.
func (b *bossBrain) next(step int) { b.step, b.timer = step, 0 }

// glide moves the boss toward a point.
func (b *bossBrain) glide(to vec, speed int) { b.pos, _ = toward(b.pos, to, perTick(speed)) }

func clampDots(x fix, lo, hi int) fix { return min(max(x, toFix(lo)), toFix(hi)) }

// between returns a random number of dots from lo to hi.
func (w *world) between(lo, hi int) int { return lo + w.random(hi-lo+1) }

// gapNear returns the middle of a gap that the skiff can reach.
func (w *world) gapNear() int {
	x := w.skiff.x.dots()
	return w.between(max(columnGap/2+2, x-gapReach), min(fieldW-columnGap/2-2, x+gapReach))
}

// warnTicks is the warning of an attack that has the usual length n.
func (w *world) warnTicks(n int) int {
	if w.boss == bossEye {
		return eyeWarn
	}
	return n
}

// rush is the speed of a swoop or a charge. Those of the Eye are faster.
func (w *world) rush(speed int) fix {
	if w.boss == bossEye {
		speed = speed * eyeRush / 100
	}
	return perTick(speed)
}

// addThreat starts the warning of an attack.
func (w *world) addThreat(t threat) {
	t.warnAll = t.warn
	w.threats = append(w.threats, t)
	w.emit(evBossWarning, t.pos, event{threat: t.kind})
}

func (w *world) stepThreats() {
	n := 0
	for _, t := range w.threats {
		if t.warn > 0 {
			if t.warn--; t.warn == 0 {
				w.emit(evBossAttack, t.pos, event{threat: t.kind})
				switch t.kind {
				case threatFan:
					w.fireFan(t)
					continue
				case threatIcicle:
					w.breakIcicle(t.pos)
				}
			}
		} else {
			t.pos.x += t.vel.x
			t.pos.y += t.vel.y
			if t.left--; t.left <= 0 {
				continue
			}
		}
		w.threats[n] = t
		n++
	}
	w.threats = w.threats[:n]
	// The shots of a fan can leave the field to a side.
	n = 0
	for _, s := range w.enemyShots {
		if s.pos.x >= 0 && s.pos.x < toFix(fieldW) {
			w.enemyShots[n] = s
			n++
		}
	}
	w.enemyShots = w.enemyShots[:n]
}

// column warns of hot rain from top down to the sea.
func (w *world) column(x, top, dir, ticks int) {
	h := fieldH - top
	w.addThreat(threat{kind: threatColumn, pos: vec{toFix(x), toFix(top + h/2)},
		vel: vec{fix(dir) * perTick(columnSpeed), 0}, w: columnW, h: h, warn: w.warnTicks(kettleWarn), left: ticks})
}

// icicle warns of an icicle that falls from a point.
func (w *world) icicle(p vec) {
	iw, ih := bossPartSizeOf(bossChandelier, partIcicle)
	left := (toFix(fieldH) - p.y) / perTick(icicleSpeed)
	w.addThreat(threat{kind: threatIcicle, pos: p, vel: vec{0, perTick(icicleSpeed)},
		w: iw, h: ih, warn: w.warnTicks(bossWarn), left: int(left)})
}

// breakIcicle takes the icicle that starts to fall from its chandelier.
func (w *world) breakIcicle(p vec) {
	if w.boss != bossChandelier {
		return
	}
	for i := range icicleAt {
		if q := &w.parts[1+i]; q.alive && q.pos == p {
			q.alive = false
			w.bossData.regrow[i] = icicleRegrow
			w.emit(evBossPart, p, event{part: partIcicle})
		}
	}
}

// swoop warns of a shadow that comes down where the skiff is now.
func (w *world) swoop() {
	target := w.skiff.x
	x := clampDots(target+toFix(w.between(-swoopAimDots, swoopAimDots)), swoopW/2, fieldW-swoopW/2)
	vy := w.rush(swoopSpeed)
	there := toFix(skiffY-swoopTop) / vy
	w.addThreat(threat{kind: threatSwoop, pos: vec{x, toFix(swoopTop)}, vel: vec{(target - x) / there, vy},
		w: swoopW, h: swoopH, warn: w.warnTicks(swoopWarn), left: int(toFix(fieldH+swoopH/2-swoopTop) / vy)})
}

// fan warns of 5 shots from a point, the middle one aimed at the skiff.
func (w *world) fan(p vec) {
	w.addThreat(threat{kind: threatFan, pos: p, vel: vec{w.skiff.x - p.x, 0}, w: fanSpacing, h: 1, warn: w.warnTicks(fanWarn)})
}

// fireFan starts the shots of a fan together.
func (w *world) fireFan(t threat) {
	vy := enemyShotSpeed(w.st.difficulty)
	ticks := max((toFix(skiffY)-t.pos.y)/vy, 1)
	for i := -2; i <= 2; i++ {
		w.addEnemyShot(t.pos, vec{(t.vel.x + toFix(i*t.w)) / ticks, vy})
	}
}

// charge warns of a charge that runs on the sea from x to both sides.
func (w *world) charge(x int) {
	g := w.gapNear()
	speed := w.rush(chargeSpeed)
	for _, dir := range [2]int{-1, 1} {
		start := toFix(x + dir*chargeW/2)
		run := toFix(fieldW+chargeW) - start
		if dir < 0 {
			run = start + toFix(chargeW)
		}
		w.addThreat(threat{kind: threatCharge, pos: vec{start, toFix(seaY - chargeH/2)}, vel: vec{fix(dir) * speed, 0},
			w: chargeW, h: chargeH, warn: w.warnTicks(chargeWarn), left: int(run / speed), gapLo: g - columnGap/2, gapHi: g + columnGap/2})
	}
}

// Old Kettle: it rests, pours, and then lifts its lid.
func (w *world) stepKettle(calm bool) {
	b := &w.bossData
	body := &w.parts[0]
	b.timer++
	if b.to.x == 0 {
		b.to = b.pos
	}
	dir := 1
	if b.to.x < 0 {
		dir = -1
	}
	switch b.step {
	case 0: // Rests, and drifts toward the skiff.
		b.glide(vec{clampDots(w.skiff.x, 30, 66), b.pos.y}, 10)
		if calm {
			b.timer = 0
		}
		if b.timer < kettleRest {
			return
		}
		x := int(clampDots(w.skiff.x, columnW/2, fieldW-columnW/2).dots())
		if w.bossPhase == 1 {
			// It moves toward the farther wall, so there is room on the other side.
			dir = sideOf(x >= fieldW/2)
			w.column(x, columnTop, dir, columnPour)
		} else {
			g := w.gapNear()
			out := columnGap/2 + columnW/2 + int((perTick(columnSpeed) * columnClose).dots()) + 1
			w.column(g-out, columnTop, 1, columnClose)
			w.column(g+out, columnTop, -1, columnClose)
			x = g
		}
		// The sign of to.x is the side of the spout.
		b.to = vec{fix(dir) * clampDots(toFix(x-dir*18), 30, 66), b.pos.y}
		b.next(1)
	case 1: // Whistles and pours.
		b.glide(vec{absFix(b.to.x), b.pos.y}, 24)
		if len(w.threats) == 0 {
			if !calm {
				body.open = true
				w.emit(evBossOpens, body.pos, event{})
				b.next(2)
			} else {
				b.next(0)
			}
		}
	case 2:
		if b.timer >= kettleOpen {
			body.open = false
			w.emit(evBossCloses, body.pos, event{})
			b.next(0)
		}
	}
}

// The Chandelier: it drops icicles, and can only be hurt through the gaps.
func (w *world) stepChandelier(calm bool) {
	b := &w.bossData
	_, full := bossPartSizeOf(w.boss, partIcicle)
	for i := range b.regrow {
		if b.regrow[i] == 0 {
			continue
		}
		b.regrow[i]--
		if grown := icicleRegrow - icicleGap - b.regrow[i]; grown >= 0 {
			q := &w.parts[1+i]
			q.alive = true
			q.h = 2 + (full-2)*grown/(icicleRegrow-icicleGap)
		}
	}
	warning := false
	for _, t := range w.threats {
		warning = warning || t.warn > 0
	}
	if warning {
		return // It holds still, so the icicles fall where the warning shows.
	}
	if w.bossPhase == 1 {
		b.glide(vec{clampDots(w.skiff.x, 22, 74), b.pos.y}, chandelierSpeed)
	} else {
		b.clock++
		x := toFix(fieldW/2) + scale(toFix(22), sine(int32(b.clock%swingTicks*turnFull/swingTicks)))
		b.glide(vec{x, b.pos.y}, 3*chandelierSpeed)
	}
	if calm {
		b.timer = 0
		return
	}
	b.timer++
	if b.timer < icicleEvery {
		return
	}
	b.timer = 0
	w.placeBoss() // The warnings start where the icicles are now.
	if w.bossPhase == 1 {
		best := -1
		for i := range icicleAt {
			p := &w.parts[1+i]
			if w.fullIcicle(i) && (best < 0 || absFix(p.pos.x-w.skiff.x) < absFix(w.parts[1+best].pos.x-w.skiff.x)) {
				best = i
			}
		}
		if best >= 0 {
			w.icicle(w.parts[1+best].pos)
		}
		return
	}
	for _, i := range icicleSets[w.random(len(icicleSets))] {
		if p := &w.parts[1+i]; w.fullIcicle(i) {
			w.icicle(p.pos)
		}
	}
}

// fullIcicle reports that icicle i has grown back and can drop.
func (w *world) fullIcicle(i int) bool { return w.parts[1+i].alive && w.bossData.regrow[i] == 0 }

// Mother Murk. Phase 1: one pair of eyes that is shut while it moves. Phase 2:
// three pairs, of which only the real one blinks and can be hurt.
func (w *world) stepMurk(calm bool) {
	b := &w.bossData
	b.timer++
	setOpen := func(open bool) {
		for i := range w.parts {
			w.parts[i].open, w.parts[i].blink, w.parts[i].timer = open, false, 0
		}
		e := evBossCloses
		if open {
			e = evBossOpens
		}
		w.emit(e, w.parts[0].pos, event{})
	}
	awake := murkAwake
	if w.bossPhase == 2 {
		awake = murkHunt
	}
	switch b.step {
	case 0: // Moves, with shut eyes.
		if w.bossPhase == 1 {
			b.glide(b.to, 48)
		}
		if b.timer >= murkMove {
			setOpen(true)
			b.next(1)
		}
	case 1:
		if w.bossPhase == 2 {
			for i := range w.parts {
				p := &w.parts[i]
				p.blink = p.real && b.timer%murkBlink >= murkBlink-murkShut
			}
		}
		attack := b.timer == 10 || w.bossPhase == 2 && b.timer%120 == 10
		if attack && !calm && len(w.threats) == 0 {
			w.swoop()
		}
		if b.timer >= awake {
			setOpen(false)
			b.next(0)
			if w.bossPhase == 1 {
				b.to = vec{toFix(w.between(18, 78)), toFix(w.between(14, 32))}
			} else {
				w.shuffleEyes()
			}
		}
	}
}

// shuffleEyes puts the three pairs in new places and picks the real one.
func (w *world) shuffleEyes() {
	real := w.random(len(w.parts))
	for i := range w.parts {
		p := &w.parts[i]
		p.pos = vec{toFix(18 + 30*i + w.between(-4, 4)), toFix(w.between(14, 32))}
		p.real, p.solid = i == real, false
	}
}

// Coil and Coda take turns. The one that sleeps can't be hurt.
func (w *world) stepCoil(calm bool) {
	b := &w.bossData
	b.timer++
	b.clock++
	setOpen := func(i int, open bool) {
		if w.parts[i].open == open {
			return
		}
		w.parts[i].open = open
		e := evBossCloses
		if open {
			e = evBossOpens
		}
		w.emit(e, w.parts[i].pos, event{})
	}
	if w.bossPhase == 1 {
		i := b.turn % 2
		setOpen(1-i, false)
		setOpen(i, b.timer >= coilWake && b.timer < coilWake+coilOpen)
		if calm {
			b.timer = 0
			return
		}
		if b.timer == coilWake+10 {
			p := w.parts[i].pos
			w.fan(vec{p.x, p.y + toFix(6)})
		}
		if b.timer >= coilTurn {
			b.turn++
			b.timer = 0
		}
		return
	}
	i := w.survivor()
	switch b.step {
	case 0: // Runs to a new place.
		setOpen(i, false)
		b.glide(b.to, 60)
		if b.timer >= coilRest && !calm {
			setOpen(i, true)
			w.charge(b.pos.x.dots())
			b.next(1)
		}
	case 1:
		if b.timer >= chargeWarn {
			setOpen(i, false) // The charge is out.
		}
		if b.timer >= coilAwake && len(w.threats) == 0 {
			b.to = vec{toFix(w.between(18, 78)), b.pos.y}
			b.next(0)
		}
	}
}

// eyeRings sends three new rings of Drizzlets to the Eye.
func (w *world) eyeRings() {
	// They come in two waves across the sky, one from each side, with a gap
	// between two in a line.
	left, _ := pathIndex("wave-left")
	right, _ := pathIndex("wave-right")
	k := 0
	for ring, n := range eyeRingSlots {
		for slot := range n {
			c := w.addCreature(drizzlet, ring, slot, -1)
			c.state = stWaiting
			c.brain.path = left
			if k%2 == 1 {
				c.brain.path = right
			}
			c.brain.delay = k * 6
			c.pos = paths[c.brain.path].at(0)
			k++
		}
	}
	w.bossData.ringGone = [3]bool{}
}

// The Eye. Phase 1: the lid opens when a ring is gone. Phase 2: it stays open and
// uses the attacks of the others in turn.
func (w *world) stepEye(calm bool) {
	b := &w.bossData
	body := &w.parts[0]
	b.timer++
	if w.bossPhase == 1 {
		var in [3]int
		for i := range w.creatures {
			if r := w.creatures[i].ring; r >= 0 {
				in[r]++
			}
		}
		for r, n := range in {
			if n == 0 && !b.ringGone[r] {
				b.ringGone[r] = true
				b.open = eyeOpen
				if !body.open {
					body.open = true
					w.emit(evBossOpens, body.pos, event{})
				}
			}
		}
		if b.open > 0 {
			if b.open--; b.open == 0 {
				body.open = false
				w.emit(evBossCloses, body.pos, event{})
			}
		} else if b.ringGone == [3]bool{true, true, true} {
			w.eyeRings() // All are gone, and the Eye is above half: new ones fly in.
		}
		if calm {
			b.timer = 0
		} else if b.timer >= eyeDiveEvery {
			b.timer = 0
			if w.divers() < eyeDivers {
				// Low ones stay: a dive from there leaves no time to step aside.
				if i := w.pick(func(c *creature) bool { return c.pos.y < w.eye.y-8*fixOne }); i >= 0 {
					w.warn(&w.creatures[i])
				}
			}
		}
		return
	}
	b.clock++
	b.pos.x = toFix(fieldW/2) + scale(toFix(16), sine(int32(b.clock%(8*tickRate)*turnFull/(8*tickRate))))
	// One attack at a time.
	if calm || len(w.threats) > 0 || len(w.enemyShots) > 0 {
		b.timer = 0
		return
	}
	if b.timer < eyeRest {
		return
	}
	b.timer = 0
	below := eyeBossY + body.h/2
	switch b.turn % 5 {
	case 0:
		// Two columns that close in on the gap, as the kettle does when it is hurt.
		g := w.gapNear()
		out := columnGap/2 + columnW/2 + int((perTick(columnSpeed) * columnClose).dots()) + 1
		w.column(g-out, below, 1, columnClose)
		w.column(g+out, below, -1, columnClose)
	case 1:
		for dx := -26; dx <= 26; dx += 13 {
			w.icicle(vec{w.skiff.x + toFix(dx), toFix(below + 5)})
		}
	case 2:
		w.swoop()
	case 3:
		w.fan(vec{b.pos.x, toFix(below)})
	case 4:
		w.charge(b.pos.x.dots())
	}
	b.turn++
}

// wireAt reports that a box touches the sagging line of the wire.
func wireAt(p *bossPart, box rect) bool {
	r := boxAt(p.pos, p.w, p.h)
	x := box.x - r.x
	if x < 0 || x >= p.w {
		return false
	}
	// The same curve as in the picture: 0 at the ends, h-1 in the middle.
	t := 2*x + 1 - p.w
	y := r.y + (p.w*p.w-t*t)*(p.h-1)/(p.w*p.w)
	return y >= box.y-1 && y < box.y+box.h+1
}

// hurts reports that a hit does damage to a part now.
func hurts(p *bossPart) bool {
	return p.alive && p.open && !p.blink && (p.kind != partEyes || p.real)
}

// bossShot lets a shot with this box hit a part, and reports that the shot is used up.
func (w *world) bossShot(box rect) bool {
	if w.bossDone() {
		return false
	}
	// The lowest part in the way is hit first.
	best, low := -1, 0
	for i := range w.parts {
		p := &w.parts[i]
		if !p.alive || !p.solid && !hurts(p) {
			continue
		}
		r := boxAt(p.pos, p.w, p.h)
		if p.kind == partWire && !wireAt(p, box) || !r.hits(box) {
			continue
		}
		if best < 0 || r.y+r.h > low {
			best, low = i, r.y+r.h
		}
	}
	if best < 0 {
		return false
	}
	if hurts(&w.parts[best]) {
		w.damage(best, 1, true)
	}
	return true
}

// bossTargets returns the parts that a bolt can hit now, as {part: true, id: index in parts}.
func (w *world) bossTargets() []boltTarget {
	var all []boltTarget
	if w.bossDone() {
		return nil
	}
	for i := range w.parts {
		if hurts(&w.parts[i]) && inField(w.parts[i].pos) {
			all = append(all, boltTarget{part: true, id: i})
		}
	}
	return all
}

// bossBolt does the damage of a bolt to part i, which is at the given place in it.
func (w *world) bossBolt(i, place int) {
	p := &w.parts[i]
	if p.alive && (p.kind != partEyes || p.real) && !w.bossDone() {
		w.damage(i, boltDamage, false)
	}
}

// damage takes health from the boss, through part i.
func (w *world) damage(i, n int, byShot bool) {
	p := &w.parts[i]
	h := 0
	if p.kind == partCoda {
		h = 1
	}
	n = min(n, w.health[h])
	if n <= 0 {
		return
	}
	w.health[h] -= n
	p.flash = flashTicks
	w.emit(evBossHit, p.pos, event{part: p.kind})
	if byShot {
		b := &w.bossData
		for b.shotHurt += n; b.shotHurt >= bossSparkDamage; b.shotHurt -= bossSparkDamage {
			w.dropSparks(vec{p.pos.x, p.pos.y + toFix(p.h/2)}, 1)
		}
	}
	switch {
	case w.health[0] <= 0 && w.health[1] <= 0:
		w.killBoss()
	case w.boss == bossCoil && w.health[h] <= 0:
		w.parts[h].alive, w.parts[2].alive = false, false
		w.emit(evBossPart, p.pos, event{part: p.kind})
		w.startPhase2()
	case w.boss != bossCoil && w.bossPhase == 1 && w.health[0] <= w.healthAll[0]/2:
		w.startPhase2()
	}
}

func (w *world) startPhase2() {
	b := &w.bossData
	w.bossPhase = 2
	w.emit(evBossPhase, b.pos, event{n: 2})
	b.next(0)
	switch w.boss {
	case bossKettle:
		w.parts[0].open = false
	case bossMurk:
		w.parts[0].open = false
		for range 2 {
			w.addPart(partEyes)
		}
		w.shuffleEyes()
	case bossCoil:
		b.pos.x = w.parts[w.survivor()].pos.x
		b.to = vec{toFix(fieldW / 2), b.pos.y}
	case bossEye:
		w.parts[0].open = true
		w.emit(evBossOpens, w.parts[0].pos, event{})
		// The rings break apart.
		w.creatures = w.creatures[:0]
		b.turn = 0
	}
}

// killBoss ends the fight. Nothing of the boss can hit the skiff after it.
func (w *world) killBoss() {
	for i := range w.parts {
		w.parts[i].alive = false
	}
	w.creatures, w.threats = w.creatures[:0], w.threats[:0]
	w.enemyShots, w.hail = w.enemyShots[:0], w.hail[:0]
	points := bossPoints * w.st.region
	w.emit(evBossKilled, w.bossData.pos, event{points: points})
	w.addScore(points)
}

// bossHits reports that an attack of the boss destroys a skiff with this box.
func (w *world) bossHits(box rect) bool {
	for _, t := range w.threats {
		if t.warn > 0 || t.kind == threatFan || !boxAt(t.pos, t.w, t.h).hits(box) {
			continue
		}
		if t.kind == threatCharge && box.x >= t.gapLo && box.x+box.w <= t.gapHi {
			continue
		}
		return true
	}
	return false
}

// bossDone reports that a boss stage is won.
func (w *world) bossDone() bool {
	return w.boss != bossNone && w.health[0] <= 0 && w.health[1] <= 0
}
