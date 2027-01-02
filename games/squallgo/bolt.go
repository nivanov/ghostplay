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

// Sparks and the bolt.

// dropSparks drops n sparks at a point.
func (w *world) dropSparks(p vec, n int) {
	for i := range n {
		q := p
		q.x += toFix(3 * (2*i - n + 1) / 2)
		q.x = min(max(q.x, toFix(sparkSway+1)), toFix(fieldW-sparkSway-1))
		w.sparks = append(w.sparks, spark{pos: q})
	}
}

// catchBox returns the box in which the skiff catches sparks.
func (w *world) catchBox() rect { return boxAt(w.skiffPos(), catchW, skiffH) }

func (w *world) stepSparks() {
	catch := w.catchBox()
	n := 0
	for _, s := range w.sparks {
		sway := func(age int) fix {
			return scale(toFix(sparkSway), sine(int32(age%sparkSwayTicks*turnFull/sparkSwayTicks)))
		}
		s.pos.x += sway(s.age+1) - sway(s.age)
		s.pos.y += perTick(sparkFall)
		s.age++
		switch {
		case w.skiff.alive && boxAt(s.pos, 1, 1).hits(catch):
			w.catch(s)
		case s.pos.y >= toFix(seaY):
			w.emit(evSparkLost, s.pos, event{})
		default:
			w.sparks[n] = s
			n++
		}
	}
	w.sparks = w.sparks[:n]
}

func (w *world) catch(s spark) {
	w.skiff.sparks = min(w.skiff.sparks+1, maxSparks)
	p := sparkPoints
	if s.figure > 0 {
		p = calmSparkPoints * s.figure
	}
	w.emit(evSpark, s.pos, event{n: w.skiff.sparks, points: p})
	w.addScore(p)
	if s.figure > 0 {
		w.caughtInCalm(s)
	}
	if w.skiff.sparks >= overloadSparks && !w.overloaded {
		w.overloaded = true
		w.emit(evOverload, w.skiffPos(), event{n: w.skiff.sparks})
	}
}

func (w *world) endOverload() {
	if w.overloaded {
		w.overloaded = false
		w.emit(evOverloadEnd, w.skiffPos(), event{})
	}
}

// targetPos returns where a target of a bolt is now, and false if it is gone.
func (w *world) targetPos(t boltTarget) (vec, bool) {
	if t.part {
		if t.id < len(w.parts) && w.parts[t.id].alive {
			return w.parts[t.id].pos, true
		}
		return vec{}, false
	}
	if i := w.creatureIndex(t.id); i >= 0 {
		return w.creatures[i].pos, true
	}
	return vec{}, false
}

// boltPlan returns the targets of a bolt with at most n jumps.
func (w *world) boltPlan(n int) []boltTarget {
	all := make([]boltTarget, 0, len(w.creatures))
	for i := range w.creatures {
		if c := &w.creatures[i]; c.state != stWaiting && inField(c.pos) {
			all = append(all, boltTarget{id: c.id})
		}
	}
	all = append(all, w.bossTargets()...)
	var plan []boltTarget
	from := w.skiffPos()
	for len(plan) < n {
		best, bestDist := -1, int64(0)
		var bestPos vec
		for i, t := range all {
			p, ok := w.targetPos(t)
			if !ok {
				continue
			}
			dx, dy := int64(p.x-from.x), int64(p.y-from.y)
			d := dx*dx + dy*dy
			if len(plan) == 0 {
				if absFix(p.x-w.skiff.x) > toFix(firstTargetDX) {
					continue
				}
			} else if d > int64(toFix(jumpDist))*int64(toFix(jumpDist)) {
				continue
			}
			if best < 0 || d < bestDist {
				best, bestDist, bestPos = i, d, p
			}
		}
		if best < 0 {
			break
		}
		plan = append(plan, all[best])
		all = append(all[:best], all[best+1:]...)
		from = bestPos
	}
	return plan
}

func (w *world) stepBolt(in action) {
	if b := w.bolt; b != nil {
		if b.timer--; b.timer <= 0 {
			if b.done {
				w.bolt = nil
			} else {
				w.jump(b)
			}
		}
	}
	if !in.bolt || !w.skiff.alive || w.bolt != nil && !w.bolt.done {
		return
	}
	var plan []boltTarget
	if w.skiff.sparks >= boltSparks {
		plan = w.boltPlan(w.skiff.sparks / 2)
	}
	if len(plan) == 0 {
		w.emit(evNoBolt, w.skiffPos(), event{})
		return
	}
	from := vec{w.skiff.x, toFix(mastY)}
	w.bolt = &boltRun{from: from, targets: w.skiff.sparks / 2, total: len(plan), timer: jumpTicks, plan: plan}
	w.emit(evBolt, from, event{n: len(plan)})
	w.skiff.sparks = 0
	w.endOverload()
}

// jump lets the bolt hit its next target.
func (w *world) jump(b *boltRun) {
	for b.next < len(b.plan) {
		t := b.plan[b.next]
		b.next++
		p, ok := w.targetPos(t)
		if !ok {
			continue
		}
		from := b.from
		if len(b.hits) > 0 {
			from = b.hits[len(b.hits)-1]
		}
		b.hits = append(b.hits, p)
		place := len(b.hits)
		w.emit(evBoltJump, p, event{n: place})
		w.clearFog(from, p)
		w.removeShotsNear(p)
		if t.part {
			w.bossBolt(t.id, place)
		} else {
			i := w.creatureIndex(t.id)
			c := &w.creatures[i]
			if c.health -= boltDamage; c.health <= 0 {
				w.kill(i, place)
			} else {
				c.flash = flashTicks
			}
		}
		break
	}
	b.timer = jumpTicks
	if b.next >= len(b.plan) {
		b.done, b.timer = true, boltLinger
		w.emit(evBoltEnd, b.from, event{n: len(b.hits)})
	}
}

func (w *world) removeShotsNear(p vec) {
	n := 0
	for _, s := range w.enemyShots {
		if length(s.pos.x-p.x, s.pos.y-p.y) <= toFix(boltShotDist) {
			w.emit(evShotGone, s.pos, event{points: shotPoints})
			w.addScore(shotPoints)
			continue
		}
		w.enemyShots[n] = s
		n++
	}
	w.enemyShots = w.enemyShots[:n]
}

// clearFog removes the fog banks that a line crosses.
func (w *world) clearFog(a, b vec) {
	const steps = 32
	n := 0
	for _, f := range w.fogs {
		box := boxAt(f.pos, f.w, f.h)
		crossed := false
		for i := range fix(steps + 1) {
			p := vec{a.x + (b.x-a.x)*i/steps, a.y + (b.y-a.y)*i/steps}
			crossed = crossed || box.hits(boxAt(p, 1, 1))
		}
		if !crossed {
			w.fogs[n] = f
			n++
		}
	}
	w.fogs = w.fogs[:n]
}

// stepTimers counts down what lasts for some ticks.
func (w *world) stepTimers() {
	w.skiff.cooldown = max(w.skiff.cooldown-1, 0)
	w.skiff.safe = max(w.skiff.safe-1, 0)
	w.shotWait = max(w.shotWait-1, 0)
	for i := range w.creatures {
		c := &w.creatures[i]
		c.timer++
		c.flash = max(c.flash-1, 0)
	}
	n := 0
	for _, f := range w.fogs {
		if f.left--; f.left > 0 {
			w.fogs[n] = f
			n++
		}
	}
	w.fogs = w.fogs[:n]
}
