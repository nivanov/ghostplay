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

// The bot plays with the same actions as a player. It knows nothing about single
// creatures or attacks: it tries plans on clones of the world, and reads the
// fields of the world only to find something to aim at.

const (
	botEvery     = 6  // Ticks between two decisions.
	botHorizon   = 60 // Ticks that a plan is tried.
	botBoltAt    = 8  // Sparks with which the bolt is used.
	botBoltFull  = 12
	botKeep      = 30  // Points that the last direction is worth, against jitter.
	botPerDot    = 2   // Points for a dot nearer to the aim.
	botPerSpark  = 150 // Points that a caught spark is worth to the bot.
	botPerHealth = 40
	botPerBoss   = 100
	botPerShot   = 3
)

// bot plays the game with the actions of a player. It is the demo of the title, and wins the stages in the tests.
type bot struct {
	rng     uint64
	horizon int
	boltAt  int
	slip    fix                // Error of the aim.
	lead    int                // Percent of the lead on a moving target that it gets right.
	blind   bool               // It does not foresee what a shot hits, only what hits the skiff.
	warned  func(c *world) int // Points against where a plan ends, or nil.
	now     action             // Held until the next decision.
	wait    int
}

// newBot returns a bot with its own random numbers.
func newBot(seed uint64) *bot {
	return &bot{rng: seed ^ 0x5b07, lead: 100, horizon: botHorizon, boltAt: botBoltAt}
}

// act returns what the bot does in the next tick.
func (b *bot) act(w *world) action {
	if !w.skiff.alive || w.phase == phWon || w.phase == phOver {
		b.now, b.wait = action{}, 0
		return b.now
	}
	if b.wait > 0 {
		b.wait--
		in := b.now
		in.bolt = false // One press.
		return in
	}
	b.wait = botEvery - 1
	b.now = b.decide(w)
	return b.now
}

// botPlan holds d1 for n ticks and then d2.
type botPlan struct {
	d1, n, d2 int
	fire      bool
}

// plans lists what the bot tries, the simple ones first.
func (b *bot) plans() []botPlan {
	h := b.horizon
	all := make([]botPlan, 0, 18)
	for _, d := range [3]int{0, -1, 1} {
		all = append(all, botPlan{d, h, d, true})
	}
	for _, d := range [2]int{-1, 1} {
		all = append(all,
			botPlan{d, botEvery, 0, true}, botPlan{d, 3 * botEvery, 0, true}, botPlan{d, 3 * botEvery, -d, true},
			botPlan{0, botEvery, d, true}, botPlan{0, 3 * botEvery, d, true})
	}
	for _, d := range [3]int{0, -1, 1} {
		all = append(all, botPlan{d, h, d, false})
	}
	for _, d := range [2]int{-1, 1} {
		all = append(all, botPlan{d, 3 * botEvery, 0, false})
	}
	return all
}

// decide picks the best plan from the world as it is, and returns its first action.
func (b *bot) decide(w *world) action {
	seed := nextRandom(&b.rng)
	aim := botAim(w, b.lead) + b.slip
	n := w.skiff.sparks
	bolt := n >= b.boltAt && (n >= botBoltFull || len(w.boltPlan(n/2)) >= 2)
	best, value, dies := b.search(w, seed, aim, bolt)
	// The bolt can remove what no step gets away from.
	if dies && !bolt && n >= boltSparks {
		if p, v, _ := b.search(w, seed, aim, true); v > value {
			best, bolt = p, true
		}
	}
	return action{dir: best.d1, fire: best.fire, bolt: bolt}
}

// search tries all plans. dies reports that even the best one loses the skiff.
func (b *bot) search(w *world, seed uint64, aim fix, bolt bool) (best botPlan, value int, dies bool) {
	for i, p := range b.plans() {
		v, lost := b.try(w, seed, aim, p, bolt)
		// Only a run is worth keeping, and a skiff that stands or presses against
		// the edge is on none. Else the points for the last direction outweigh what
		// a move gains, and a bot that sees nothing else waits forever.
		if b.now.dir != 0 && w.skiff.vx != 0 {
			if p.d1 == b.now.dir {
				v += botKeep
			} else if p.d1 == -b.now.dir {
				v -= botKeep
			}
		}
		if i == 0 || v > value {
			best, value, dies = p, v, lost
		}
	}
	return best, value, dies
}

// try plays a plan on a clone of the world and returns what it is worth.
func (b *bot) try(w *world, seed uint64, aim fix, p botPlan, bolt bool) (value int, lost bool) {
	c := w.clone(seed)
	shots := 0
	for t := range b.horizon {
		in := action{dir: p.d1, fire: p.fire, bolt: bolt && t == 0}
		if t >= p.n {
			in.dir = p.d2
		}
		for _, e := range c.tick(in) {
			if e.kind == evShot {
				shots++
			}
		}
		if c.lives < w.lives && !c.skiff.alive {
			return -1_000_000 + t*1000 + c.score - w.score, true
		}
		if t == b.horizon/2 {
			value += c.score - w.score // What comes early counts twice.
		}
	}
	value += c.score - w.score
	if b.blind {
		value = 0
	}
	if !b.blind {
		value -= botPerShot * shots // A shot that misses keeps the next one waiting.
	}
	value += botPerSpark * max(c.skiff.sparks-w.skiff.sparks, 0)
	if !b.blind {
		value += botPerHealth*(botHealth(w)-botHealth(c)) + botPerBoss*(w.health[0]+w.health[1]-c.health[0]-c.health[1])
	}
	if b.warned != nil {
		value -= b.warned(c)
	}
	return value - botPerDot*absFix(c.skiff.x-aim).dots(), false
}

// botHealth is the health of all creatures.
func botHealth(w *world) int {
	n := 0
	for i := range w.creatures {
		n += w.creatures[i].health
	}
	return n
}

// botAim returns where the bot would like to be: under a spark that it can still
// catch, else under a creature or an open part of a boss.
func botAim(w *world, lead int) fix {
	x := w.skiff.x
	aim, best := toFix(fieldW/2), -1<<30
	for _, s := range w.sparks {
		ticks := (toFix(skiffY) - s.pos.y) / perTick(sparkFall)
		if s.pos.y > toFix(35) && absFix(s.pos.x-x) < ticks*perTick(skiffSpeed)+toFix(catchW/2) {
			if v := 1000 + s.pos.y.dots(); v > best {
				aim, best = s.pos.x, v
			}
		}
	}
	// A near target is better than a far one, and a low one better than a high one.
	target := func(p, vel vec) {
		flight := max(toFix(mastY)-p.y, 0) / perTick(shotSpeed)
		px := min(max(p.x+vel.x*flight*fix(lead)/100, 0), toFix(fieldW-1))
		if v := p.y.dots()/2 - absFix(px-x).dots(); v > best {
			aim, best = px, v
		}
	}
	for i := range w.creatures {
		if c := &w.creatures[i]; c.state != stWaiting && inField(c.pos) && c.pos.y < toFix(mastY) {
			target(c.pos, c.vel)
		}
	}
	// With nothing to hurt, it waits below the boss for it to open.
	if best == -1<<30 {
		wide := 0
		for _, p := range w.parts {
			if p.alive && p.w*p.h > wide {
				aim, wide = p.pos.x, p.w*p.h
			}
		}
	}
	for i := range w.parts {
		if p := &w.parts[i]; hurts(p) {
			if x, ok := botClear(w, p); ok {
				target(vec{x, p.pos.y}, vec{})
			}
		}
	}
	return aim
}

// botClear returns the column nearest to the skiff from which a shot reaches a
// part, past all parts below it that only stop shots.
func botClear(w *world, p *bossPart) (x fix, ok bool) {
	r := boxAt(p.pos, p.w, p.h)
	for dx := r.x; dx < r.x+r.w; dx++ {
		free := true
		for i := range w.parts {
			q := &w.parts[i]
			if !q.alive || !q.solid || hurts(q) || q.pos.y <= p.pos.y {
				continue
			}
			o := boxAt(q.pos, q.w, q.h)
			free = free && (dx < o.x || dx >= o.x+o.w)
		}
		if free && (!ok || absFix(toFix(dx)-w.skiff.x) < absFix(x-w.skiff.x)) {
			x, ok = toFix(dx), true
		}
	}
	return x, ok
}
