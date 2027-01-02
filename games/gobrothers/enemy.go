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

import "slices"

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

// enemyKind is a kind of enemy.
type enemyKind uint8

const (
	enemyClod enemyKind = iota
	enemyRolySlate
	enemyRolyAmber
	enemySkipSlate
	enemySkipAmber
	enemyBeetle
	enemyEel
	enemyTinker
	enemyMagpie
	enemyBurr
	enemyMortar // The shooter on top of a mortar tile. It is not touched.
	enemyKettle
	enemyJelly
	enemyDartSlate
	enemyDartAmber
	enemyEmber
	enemyWheel
	enemyWheelLong
	enemyWarden
	enemyKindCount
)

// enemyState is what an enemy is doing.
type enemyState uint8

const (
	stateAsleep   enemyState = iota // Not yet near the view.
	stateWalking                    // Its normal life, also for those that fly or swim.
	stateSquashed                   // Flat, then gone.
	stateShell                      // Curled up and still (shell.go).
	stateKicked                     // A shell that slides (shell.go).
	stateFlipped                    // Falls out of the picture and hurts nobody.
	stateGone                       // Removed at the end of the tick.
	stateAway                       // A Magpie that was killed, until the next one comes.
)

// enemy is an enemy. Each kind uses the fields as it needs them.
type enemy struct {
	body
	kind         enemyKind
	state        enemyState
	dir          int  // -1 or 1.
	timer        int  // Ticks of the state. Tinkers: until the next spanner.
	phase        int  // Free for the kind: a counter or a step.
	n            int  // Shells: step of the series. Wardens: sparks taken. Else free for the kind.
	clock        int  // A second counter for the kind.
	age          int  // Tinkers: ticks since they woke.
	pace         int  // Tinkers: direction of the walk, -1 or 1.
	leaps        bool // A dart that jumps out of the water.
	grace        int  // Ticks in which it does not touch the player.
	homeX, homeY int  // Where it started.
	fast         bool
	reverse      bool
	lying        bool // An eel in a lying flue.
}

// stompRule is what a stomp does.
type stompRule uint8

const (
	stompHurts  stompRule = iota // The enemy can't be stomped.
	stompSquash                  // Flat and gone.
	stompCurl                    // Curls up into a shell.
	stompUnwing                  // A Skip becomes a Roly.
	stompDrop                    // Falls out of the picture.
)

// sparkRule is what a spark does.
type sparkRule uint8

const (
	sparkPasses sparkRule = iota // Flies on.
	sparkEnds                    // The spark ends, the enemy stays.
	sparkFlips                   // The enemy dies.
	sparkCounts                  // A Warden takes 5 of them (warden.go).
)

// enemyInfo is the rules of a kind.
type enemyInfo struct {
	name      string
	w, h      int // Units.
	points    int
	stomp     stompRule
	spark     sparkRule
	flips     bool // A comet, a shell or a bumped block flips it.
	touches   bool // It hurts on contact.
	walks     bool // Turns at walls and at other walkers.
	stopsEdge bool // Turns at edges.
}

var enemyInfos = [enemyKindCount]enemyInfo{
	enemyClod:      {name: "Clod", w: 12, h: 12, points: 100, stomp: stompSquash, spark: sparkFlips, flips: true, touches: true, walks: true},
	enemyRolySlate: {name: "slate Roly", w: 12, h: 12, points: 100, stomp: stompCurl, spark: sparkFlips, flips: true, touches: true, walks: true},
	enemyRolyAmber: {name: "amber Roly", w: 12, h: 12, points: 100, stomp: stompCurl, spark: sparkFlips, flips: true, touches: true, walks: true, stopsEdge: true},
	enemySkipSlate: {name: "slate Skip", w: 12, h: 14, points: 400, stomp: stompUnwing, spark: sparkFlips, flips: true, touches: true, walks: true},
	enemySkipAmber: {name: "amber Skip", w: 12, h: 14, points: 400, stomp: stompUnwing, spark: sparkFlips, flips: true, touches: true},
	enemyBeetle:    {name: "Anvil beetle", w: 12, h: 12, points: 100, stomp: stompCurl, spark: sparkEnds, flips: true, touches: true, walks: true},
	enemyEel:       {name: "flue eel", w: 12, h: 22, points: 200, spark: sparkFlips, flips: true, touches: true},
	enemyTinker:    {name: "Tinker", w: 12, h: 22, points: 1000, stomp: stompDrop, spark: sparkFlips, flips: true, touches: true},
	enemyMagpie:    {name: "Magpie", w: 16, h: 12, points: 800, stomp: stompDrop, spark: sparkFlips, flips: true, touches: true},
	enemyBurr:      {name: "burr", w: 12, h: 12, points: 200, spark: sparkFlips, flips: true, touches: true, walks: true},
	enemyMortar:    {name: "mortar", w: 16, h: 16},
	enemyKettle:    {name: "kettle", w: 14, h: 12, points: 200, stomp: stompDrop, spark: sparkEnds, flips: true, touches: true},
	enemyJelly:     {name: "lamp jelly", w: 12, h: 14, points: 200, spark: sparkFlips, flips: true, touches: true},
	enemyDartSlate: {name: "slate dart", w: 14, h: 8, points: 200, stomp: stompDrop, spark: sparkFlips, flips: true, touches: true},
	enemyDartAmber: {name: "amber dart", w: 14, h: 8, points: 200, stomp: stompDrop, spark: sparkFlips, flips: true, touches: true},
	enemyEmber:     {name: "Ember", w: 10, h: 12, touches: true},
	// The box of a wheel is its hub. The sparks of the chain are checked in hazards.go.
	enemyWheel:     {name: "Sparkwheel", w: 6, h: 6},
	enemyWheelLong: {name: "long Sparkwheel", w: 6, h: 6},
	enemyWarden:    {name: "Warden", w: 32, h: 32, points: wardenPoints, spark: sparkCounts, touches: true},
}

func (e *enemy) info() *enemyInfo { return &enemyInfos[e.kind] }

// alive reports whether the enemy is awake and in the game.
func (e *enemy) alive() bool {
	return (e.state == stateWalking || e.state == stateShell || e.state == stateKicked) && !e.hidden()
}

// hidden reports whether the enemy is in its flue, in the bronze or in the
// water below the level, where nothing reaches it and it reaches nothing.
func (e *enemy) hidden() bool {
	switch {
	case e.kind == enemyEel:
		return e.n == 0 && e.state != stateFlipped
	case e.kind == enemyEmber || e.leaps:
		return e.phase == 0
	}
	return false
}

// newEnemy returns an enemy of a map, asleep.
func (w *world) newEnemy(s spawn) enemy {
	kind := s.kind
	if w.quest == 2 && kind == enemyClod {
		kind = enemyBeetle
	}
	info := &enemyInfos[kind]
	e := enemy{kind: kind, dir: -1, fast: s.fast, reverse: s.reverse, lying: s.lying}
	e.w, e.h = info.w*unit, info.h*unit
	e.x, e.y = s.at.col*tileSize+(tileSize-e.w)/2, (s.at.row+1)*tileSize
	switch kind {
	case enemyWheel, enemyWheelLong:
		e.y = s.at.row*tileSize + tileSize/2 + e.h/2
	case enemyWarden:
		e.x = s.at.col * tileSize
	case enemyEel:
		e.x = s.at.col*tileSize + tileSize - e.w/2 // The middle of the flue.
		if s.lying {
			// Its home is the mouth of the flue, and it comes out to the left.
			e.w, e.h = e.h, eelLyingHeight
			e.x, e.y = (s.at.col+1)*tileSize, (s.at.row+1)*tileSize+e.h/2
		}
	case enemyTinker:
		e.pace = -1
	}
	e.homeX, e.homeY = e.x, e.y
	if kind == enemyEel && !s.lying {
		e.y += e.h // In the flue.
	}
	return e
}

// settle sets what depends on the area that an enemy of a map is in.
func (w *world) settle(def *areaDef, e *enemy) {
	switch e.kind {
	case enemyDartSlate, enemyDartAmber:
		if !def.waterAt(e.x>>16, (e.y-1)>>16) {
			e.leaps = true
			e.y = rows*tileSize + e.h
			e.clock = leapPeriod - w.rng.between(30, leapPeriod)
		}
	case enemyEmber:
		// The surface of the bronze in its column, or the lower edge of the area.
		e.n = rows * tileSize
		for row := (e.y - 1) >> 16; row < rows; row++ {
			if def.tiles[row*def.width+e.x>>16] == tileBronze {
				e.n = row * tileSize
				break
			}
		}
		e.y = e.n + e.h
		e.homeY = e.y
		e.clock = emberPeriod - w.rng.between(30, emberPeriod)
	case enemyMagpie:
		e.n = def.width * tileSize // The end of the level.
		for i, t := range def.tiles {
			if t == tileRope || t == tileLever {
				e.n = min(e.n, i%def.width*tileSize)
			}
		}
	case enemyMortar:
		e.clock = w.rng.between(mortarMin, mortarMax)
	case enemyTinker:
		e.timer = w.rng.between(tinkerThrowMin, tinkerThrowMax)
		e.clock = w.rng.between(tinkerHopMin, tinkerHopMax)
	}
}

// waterAt reports whether a cell of the area is under water.
func (d *areaDef) waterAt(col, row int) bool {
	return d.kind == kindWater || slices.ContainsFunc(d.waters, func(w waterDef) bool {
		return col >= w.from && col <= w.to && row >= w.row
	})
}

// speed returns a walking speed, faster in the second quest.
func (w *world) speed(v int) int {
	if w.quest == 2 {
		return v * quest2SpeedNum / quest2SpeedDen
	}
	return v
}

// still reports whether the view of the area does not scroll.
func (a *area) still() bool { return a.def.width == viewTiles }

// wake wakes the enemies that are near enough.
func (w *world) wake() {
	a := w.here()
	for i := range a.enemies {
		e := &a.enemies[i]
		if e.state == stateAsleep && (e.x-w.scroll < wakeDistance || a.still()) {
			e.state = stateWalking
		}
	}
}

// updateEnemies wakes, moves and removes the enemies.
func (w *world) updateEnemies() {
	w.wake()
	a := w.here()
	// The slice can grow: a mortar or the Magpie adds enemies. So a kind works on
	// a copy of its enemy, which is written back.
	for i := 0; i < len(a.enemies); i++ {
		e := a.enemies[i]
		if e.state == stateAsleep || e.state == stateGone {
			continue
		}
		if e.grace > 0 {
			e.grace--
		}
		switch e.state {
		case stateSquashed:
			if e.timer--; e.timer <= 0 {
				e.state = stateGone
			}
		case stateFlipped:
			e.x += e.vx
			e.y += e.vy
			e.fall(enemyGravity, enemyMaxFall)
			if e.kind == enemyMagpie {
				e.timer--
			}
		case stateAway:
			w.awaitMagpie(&e) // flyers.go
		case stateShell, stateKicked:
			w.updateShell(&e)
		default:
			w.updateKind(&e)
		}
		if e.state != stateGone && e.state != stateAway && w.removable(&e) {
			if e.kind == enemyMagpie && e.state == stateFlipped {
				e.state = stateAway // Another one comes.
			} else {
				e.state = stateGone
			}
		}
		a.enemies[i] = e
	}
	w.turnAtEachOther()
}

// addEnemy adds an awake enemy during play, such as a kettle or a burr.
func (w *world) addEnemy(kind enemyKind, x, y, dir int) *enemy {
	info := &enemyInfos[kind]
	e := enemy{kind: kind, state: stateWalking, dir: dir}
	e.w, e.h = info.w*unit, info.h*unit
	e.x, e.y, e.homeX, e.homeY = x, y, x, y
	a := w.here()
	a.enemies = append(a.enemies, e)
	return &a.enemies[len(a.enemies)-1]
}

// removable reports whether an enemy is far enough to the left or below the
// level, and for a kicked shell far enough to the right.
func (w *world) removable(e *enemy) bool {
	if e.kind == enemyMagpie && e.state == stateWalking && e.phase == 0 {
		return false // It follows the player.
	}
	behind := dropDistance
	if e.kind == enemyWheel || e.kind == enemyWheelLong {
		behind += e.reach() // The chain is longer than that.
	}
	return w.scroll-e.x > behind ||
		e.y-e.h > rows*tileSize && (e.state == stateFlipped || e.kind != enemyEmber && !e.leaps) ||
		(e.state == stateKicked || e.kind == enemyKettle) && e.x-w.scroll > shellDrop
}

// updateKind is the life of an enemy that is awake and not curled up, flat or
// flipped. Each kind has its function in the file that is named here.
func (w *world) updateKind(e *enemy) {
	switch e.kind {
	case enemyClod, enemyRolySlate, enemyRolyAmber, enemyBeetle:
		w.walk(e, w.speed(enemySpeed))
	case enemySkipSlate, enemySkipAmber:
		w.updateSkip(e) // flyers.go
	case enemyTinker:
		w.updateTinker(e) // flyers.go
	case enemyMagpie:
		w.updateMagpie(e) // flyers.go
	case enemyBurr:
		w.updateBurr(e) // flyers.go
	case enemyJelly:
		w.updateJelly(e) // swimmers.go
	case enemyDartSlate, enemyDartAmber:
		w.updateDart(e) // swimmers.go
	case enemyEel:
		w.updateEel(e) // hazards.go
	case enemyMortar:
		w.updateMortar(e) // hazards.go
	case enemyKettle:
		w.updateKettle(e) // hazards.go
	case enemyEmber:
		w.updateEmber(e) // hazards.go
	case enemyWheel, enemyWheelLong:
		w.updateWheel(e) // hazards.go
	case enemyWarden:
		w.updateWarden(e) // warden.go
	}
}

// walk moves a walking enemy: it turns at walls, some at edges, and falls.
func (w *world) walk(e *enemy, speed int) {
	a := w.here()
	grounded := a.supported(&e.body)
	if grounded && e.info().stopsEdge {
		front := e.x + e.w - 1 + speed
		if e.dir < 0 {
			front = e.x - speed
		}
		if !a.tileAt(front>>16, e.y>>16).solid() {
			e.dir = -e.dir
		}
	}
	e.vx = e.dir * speed
	if _, hit := a.moveX(&e.body); hit {
		e.dir = -e.dir
	}
	if !grounded {
		if landed, _ := a.moveY(&e.body); !landed {
			e.fall(enemyGravity, enemyMaxFall)
		}
	}
}

// turnAtEachOther turns walkers that meet.
func (w *world) turnAtEachOther() {
	es := w.here().enemies
	for i := range es {
		e := &es[i]
		if e.state != stateWalking || !e.info().walks {
			continue
		}
		for j := i + 1; j < len(es); j++ {
			o := &es[j]
			if o.state != stateWalking || !o.info().walks || !e.overlaps(&o.body) {
				continue
			}
			if e.x <= o.x {
				e.dir, o.dir = -1, 1
			} else {
				e.dir, o.dir = 1, -1
			}
		}
	}
}

// flip kills an enemy: it falls out of the picture and hurts nobody.
func (w *world) flip(e *enemy, dir int) {
	e.state = stateFlipped
	e.vx, e.vy = dir*flipSide, -flipJump
	if e.kind == enemyMagpie {
		e.timer = magpieReturn
	}
	w.emit(evFlip, e.midX(), e.y, int(e.kind), 0)
}

// hits checks shells, sparks and enemies against each other and against the
// player.
func (w *world) hits() {
	a := w.here()
	for i := range a.enemies {
		if a.enemies[i].state == stateKicked {
			w.shellHits(i)
		}
	}
	for i := range a.shots {
		if a.shots[i].kind == shotSpark {
			w.sparkHits(&a.shots[i])
		}
	}
	// All touches of a tick are judged by the fall before the first one, so that
	// two enemies can be stomped at once.
	falling := !w.p.onGround && w.p.vy > 0 && !w.swimming()
	feet := w.p.y - w.p.vy // About where the feet were before this tick.
	for i := 0; i < len(a.enemies) && w.status != statusDying; i++ {
		e := &a.enemies[i]
		switch {
		case !e.alive():
		case e.kind == enemyWheel || e.kind == enemyWheelLong:
			w.wheelHits(e) // hazards.go
		case w.p.overlaps(&e.body):
			w.touch(e, falling && feet < e.y-e.h/2)
		}
	}
	for i := range a.shots {
		s := &a.shots[i]
		if s.kind != shotGone && s.kind != shotSpark && w.p.overlaps(&s.body) {
			w.hurt()
		}
	}
}

// sparkHits checks a spark against all enemies.
func (w *world) sparkHits(s *shot) {
	a := w.here()
	for i := range a.enemies {
		e := &a.enemies[i]
		if !e.alive() || !s.overlaps(&e.body) {
			continue
		}
		switch e.info().spark {
		case sparkPasses:
			continue
		case sparkFlips:
			w.flip(e, sign(s.vx))
			w.addPoints(e.info().points, e.midX(), e.y)
		case sparkCounts:
			w.sparkHitsWarden(e)
		}
		w.endSpark(s)
		return
	}
}

// touch is the contact of the player with an enemy. stomp is true if the player
// falls onto it: their feet were above the middle of the enemy.
func (w *world) touch(e *enemy, stomp bool) {
	p, info := &w.p, e.info()
	if p.comet > 0 && info.flips {
		w.flip(e, sign(e.midX()-p.midX()))
		w.addPoints(info.points, e.midX(), e.y)
		return
	}
	switch {
	case e.state == stateShell:
		if e.grace == 0 {
			w.kick(e)
			if stomp {
				w.bounce()
			}
		}
	case stomp && e.state == stateKicked:
		w.stopShell(e)
		w.stompPoints(e)
	case stomp && info.stomp != stompHurts:
		w.stomp(e)
	case info.touches && e.grace == 0:
		w.hurt()
	}
}

// bounce throws the player up after a stomp. The gravity of the last jump
// stays, and the held key makes it higher.
func (w *world) bounce() {
	w.p.vy = -stompBounce
	w.p.onGround = false
}

// stompPoints bounces and gives the points of the next step of the series. The
// series starts at the points of the kind.
func (w *world) stompPoints(e *enemy) {
	i := w.p.series
	for i < len(seriesPoints) && seriesPoints[i] < e.info().points {
		i++
	}
	w.p.series = i + 1
	w.emit(evStomp, e.midX(), e.y, int(e.kind), i)
	w.addSeries(i, e.midX(), e.y-e.h)
	w.bounce()
}

// stomp is a stomp on an enemy.
func (w *world) stomp(e *enemy) {
	rule := e.info().stomp
	w.stompPoints(e)
	switch rule {
	case stompSquash:
		e.state, e.timer = stateSquashed, squashTicks
		w.emit(evSquash, e.midX(), e.y, int(e.kind), 0)
	case stompCurl:
		w.curl(e)
	case stompUnwing:
		if e.kind == enemySkipAmber {
			e.kind = enemyRolyAmber
		} else {
			e.kind = enemyRolySlate
		}
		e.h = enemyInfos[e.kind].h * unit
		// An amber one may have flown into a block.
		for a := w.here(); e.y > e.h && a.solidIn(e.x, e.y, e.w, e.h); {
			e.y = (e.y - 1) >> 16 << 16
		}
		e.vx, e.vy, e.phase, e.grace = 0, 0, 0, shellGraceTicks
	case stompDrop:
		w.flip(e, 0)
		e.vy = 0
	}
}
