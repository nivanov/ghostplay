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

type bossPhase uint8

const (
	bossMoves bossPhase = iota
	bossWarns
	bossAttacks
	bossRests
)

// attack is one of the 4 kinds of attacks. The boss of a world has the one with its number, and the last boss
// has all of them.
type attack uint8

const (
	attackRoots attack = iota + 1
	attackSlag
	attackRay
	attackRing
)

// boss is the enemy of a boss fight. It is 3x3 tiles, and its place is that of the tile in its center.
type boss struct {
	place
	world  int // From 1, or 0 if there is none.
	health int
	hurt   int // Ticks for which nothing can hurt it.
	dying  int // Ticks that are left of its death.
	phase  bossPhase
	left   int // Ticks of the phase.
	attack attack
	dir    direction // Of the ray, or where it looks.
	numAtt int       // Attacks so far.
	jumpTo int       // Where it jumps soon, or 0.
	jump   int       // Ticks until then.
	border int       // The corner to which Slagjaw goes.
}

// newBossWorld returns the start of the fight that comes after a stage. The boss has the given health, or
// all of it if that is 0.
func newBossWorld(r *rules, stage int, p powers, seed uint64, health int) *world {
	w := emptyWorld(r, kindBoss, stage, p, seed)
	w.w, w.h, w.timeLeft = bossW, bossH, stageTime
	w.buildWalls()
	x := &w.extras
	x.escape = &escapeMap{}
	b := &x.boss
	b.place, b.world, b.dir = placeAt(bossW/2, bossH/2), worldOf(stage), dirLeft
	if b.health = health; health == 0 {
		b.health = bosses[b.world].health
	}
	b.startPhase(w, bossMoves)
	for range bossBricks {
		w.tiles[w.freeCell(&w.dice, 1)] = tileBrick
	}
	for range bossMinBombs - p.Bombs {
		w.hide(powerBomb)
	}
	for range bossMinFlame - p.Flame {
		w.hide(powerFlame)
	}
	if b.world == 2 {
		w.addBelts(numBossBelts)
	}
	return w
}

func (b *boss) rules() *bossRules { return &bosses[b.world] }

// isFast reports whether the boss is in the second phase of the fight.
func (w *world) isBossFast() bool {
	b := &w.extras.boss
	return b.health*2 <= b.rules().health || w.timeLeft == 0
}

func (w *world) isBossDying() bool { return w.extras.boss.dying > 0 }

func (w *world) isBossGone() bool { return w.extras.boss.world > 0 && w.extras.boss.dying == 1 }

func (b *boss) startPhase(w *world, p bossPhase) {
	b.phase = p
	isFast := w.isBossFast()
	pick := func(slow, fast int) int {
		if isFast {
			return fast
		}
		return slow
	}
	switch p {
	case bossMoves:
		b.left = pick(bossMoveTicks, bossFastMoveTicks)
	case bossWarns:
		b.left = pick(bossWarnTicks, bossFastWarnTicks)
	case bossRests:
		b.left = pick(bossRestTicks, bossFastRestTicks)
	case bossAttacks:
		b.left = bossStrikeTicks
		switch b.attack {
		case attackRay:
			b.left = rayTicks
		case attackRing:
			b.left = 1
			for i := range w.w * w.h {
				b.left = max(b.left, int(w.extras.aim[i])+ringTicks)
			}
		}
	}
}

// isBossBody reports whether the boss kills the player on a tile: its center, and the 4 tiles next to it.
func (w *world) isBossBody(cell int) bool {
	return w.extras.boss.world > 0 && w.distance(cell, w.cellOf(w.extras.boss.place)) <= 1
}

// tickBoss moves the boss, and goes from one phase to the next.
func (w *world) tickBoss() {
	x := &w.extras
	b := &x.boss
	if b.world == 0 {
		return
	}
	for i := range w.w * w.h {
		x.strike[i] -= min(x.strike[i], 1)
	}
	if b.dying > 0 {
		b.dying = max(b.dying-1, 1)
		return
	}
	b.hurt = max(b.hurt-1, 0)
	switch b.phase {
	case bossMoves:
		w.moveBoss()
	case bossAttacks:
		w.strikeTiles()
	}
	w.jumpBoss()
	if w.isBossBody(w.cellOf(w.player.place)) {
		w.killPlayer()
	}
	if b.left--; b.left > 0 {
		return
	}
	switch b.phase {
	case bossMoves:
		if b.jump > 0 { // It attacks from its new place.
			b.left = 1
			return
		}
		if w.isDying() || !w.aimBoss() {
			b.startPhase(w, bossMoves)
			return
		}
		b.startPhase(w, bossWarns)
		w.emit(event{kind: evBossWarns, cell: w.cellOf(b.place), n: int(b.attack), dir: b.dir})
	case bossWarns:
		b.startPhase(w, bossAttacks)
		b.numAtt++
		w.emit(event{kind: evBossAttacks, cell: w.cellOf(b.place), n: int(b.attack), dir: b.dir})
		if b.world == 2 {
			w.turnBelts()
		}
	case bossAttacks:
		w.endAttack()
		b.startPhase(w, bossRests)
	case bossRests:
		b.startPhase(w, bossMoves)
	}
}

// The tiles in which the center of a boss can be.
func (w *world) bossArea() (x0, y0, x1, y1 int) { return 2, 2, w.w - 3, w.h - 3 }

// moveBoss moves the boss by 1 unit if it is time for that.
func (w *world) moveBoss() {
	b, p := &w.extras.boss, &w.player
	if w.n%bossStepTicks != 0 {
		return
	}
	x0, y0, x1, y1 := w.bossArea()
	switch b.world {
	case 1, 5:
		w.floatTo(p.x, p.y, abs(16*p.x+p.u-16*b.x-b.u) >= abs(16*p.y+p.v-16*b.y-b.v))
	case 2:
		corners := [4][2]int{{x0, y0}, {x1, y0}, {x1, y1}, {x0, y1}}
		to := corners[b.border]
		if !w.floatTo(to[0], to[1], b.border%2 == 1) {
			b.border = (b.border + 1) % len(corners)
		}
	case 3:
		w.floatTo(p.x, p.y, true)
	case 4:
		if b.jump == 0 && b.left <= w.bossMoveTime()-bossStepTicks && b.left%bossJumpTicks < bossStepTicks {
			w.planJump()
		}
	}
}

func (w *world) bossMoveTime() int {
	if w.isBossFast() {
		return bossFastMoveTicks
	}
	return bossMoveTicks
}

// floatTo moves the boss by 1 unit to a tile, first along one axis and then along the other one. It reports
// whether the boss isn't there yet.
func (w *world) floatTo(x, y int, isXFirst bool) bool {
	b := &w.extras.boss
	x0, y0, x1, y1 := w.bossArea()
	x, y = min(max(x, x0), x1), min(max(y, y0), y1)
	dx, dy := sign(tileUnit*(x-b.x)+halfUnit-b.u), sign(tileUnit*(y-b.y)+halfUnit-b.v)
	var d direction
	switch {
	case dx != 0 && (isXFirst || dy == 0):
		d = dirLeft
		if dx > 0 {
			d = dirRight
		}
	case dy != 0:
		d = dirUp
		if dy > 0 {
			d = dirDown
		}
	default:
		return false
	}
	b.dir = d
	b.go1(d)
	return true
}

// planJump chooses the next place of the boss. It is never close to the player.
func (w *world) planJump() {
	x := &w.extras
	x0, y0, x1, y1 := w.bossArea()
	places := [4]int{w.cell(x0+2, y0+1), w.cell(x1-2, y0+1), w.cell(x0+2, y1-1), w.cell(x1-2, y1-1)}
	first := x.dice.intN(len(places))
	for i := range places {
		to := places[(first+i)%len(places)]
		if to != w.cellOf(x.boss.place) && w.distance(to, w.cellOf(w.player.place)) >= bossMinJumpDist {
			x.boss.jumpTo, x.boss.jump = to, bossFlashTicks
			w.emit(event{kind: evBossFlash, cell: to})
			return
		}
	}
}

// jumpBoss moves the boss to the place that was shown before.
func (w *world) jumpBoss() {
	b := &w.extras.boss
	if b.jump == 0 || b.phase == bossWarns || b.phase == bossAttacks { // It never moves during an attack.
		return
	}
	if b.jump--; b.jump == 0 {
		b.place = placeAt(w.xy(b.jumpTo))
		b.jumpTo = 0
		w.emit(event{kind: evBossJumps, cell: w.cellOf(b.place)})
	}
}

// aimBoss chooses the tiles of the next attack. The first try is at the player. It reports whether there is an
// attack that the player can escape from.
func (w *world) aimBoss() bool {
	b := &w.extras.boss
	b.attack = attack(b.world)
	if b.world == 5 {
		b.attack = attack(b.numAtt%numBossAttackKinds) + 1
	}
	warn := bossWarnTicks
	if w.isBossFast() {
		warn = bossFastWarnTicks
	}
	for try := range bossTries {
		w.extras.aim = [maxCells]uint8{}
		switch b.attack {
		case attackRoots:
			w.aimRoots(try)
		case attackSlag:
			w.aimSlag(try)
		case attackRay:
			w.aimRay(try)
		case attackRing:
			w.aimRing(try)
		}
		if w.canEscape(warn - bossReactTicks) {
			return true
		}
	}
	w.extras.aim = [maxCells]uint8{}
	return false
}

// aimAt adds a tile to the attack, which gets there after a time.
func (w *world) aimAt(x, y, delay int) {
	if x < 0 || y < 0 || x >= w.w || y >= w.h || w.isSolid(w.cell(x, y)) {
		return
	}
	w.extras.aim[w.cell(x, y)] = uint8(delay + 1)
}

// aimCell returns the tile of the player for the first try, and a random one after that.
func (w *world) aimCell(try int) (x, y int) {
	if try == 0 {
		return w.player.x, w.player.y
	}
	d := &w.extras.dice
	for {
		if x, y = 1+d.intN(w.w-2), 1+d.intN(w.h-2); !w.isSolid(w.cell(x, y)) {
			return x, y
		}
	}
}

func (w *world) aimRoots(try int) {
	x, y := w.aimCell(try)
	for i := range w.w {
		w.aimAt(i, y, 0)
	}
	for i := range w.h {
		w.aimAt(x, i, 0)
	}
}

func (w *world) aimSlag(try int) {
	for i := range numSlag {
		x, y := w.aimCell(try + i)
		for w.extras.aim[w.cell(x, y)] != 0 {
			x, y = w.aimCell(1)
		}
		w.aimAt(x, y, 0)
	}
}

func (w *world) aimRay(try int) {
	b, p := &w.extras.boss, &w.player
	dx, dy := p.x-b.x, p.y-b.y
	d := dirRight + direction(w.extras.dice.intN(4))
	if try == 0 {
		switch {
		case abs(dx) >= abs(dy) && dx < 0:
			d = dirLeft
		case abs(dx) >= abs(dy):
			d = dirRight
		case dy < 0:
			d = dirUp
		default:
			d = dirDown
		}
	}
	b.dir = d
	dx, dy = d.delta()
	for i := 1; i < w.w; i++ {
		for side := -1; side <= 1; side++ {
			w.aimAt(b.x+dx*i+dy*side, b.y+dy*i+dx*side, 0)
		}
	}
}

func (w *world) aimRing(try int) {
	b := &w.extras.boss
	isHor := w.extras.dice.intN(2) == 0 // Which two quarters are dangerous.
	if try == 1 {
		isHor = !isHor
	}
	for y := range w.h {
		for x := range w.w {
			dx, dy := abs(x-b.x), abs(y-b.y)
			if dist := max(dx, dy); dist > 0 && (dx > dy || dx == dy && isHor) == isHor {
				w.aimAt(x, y, (dist-1)*ringTicks)
			}
		}
	}
}

// strikeTiles lets the attack get to its tiles.
func (w *world) strikeTiles() {
	x := &w.extras
	b := &x.boss
	total := bossStrikeTicks
	switch b.attack {
	case attackSlag:
		total = slagLandTicks - 1 // It would explode the new bomb.
	case attackRay:
		total = rayTicks
	case attackRing:
		total = ringTicks
	}
	for i := range w.w * w.h {
		switch x.aim[i] {
		case 0:
		case 1:
			x.aim[i] = 0
			x.strike[i] = uint8(total)
			if b.attack == attackSlag {
				x.slag[i] = slagLandTicks
				w.emit(event{kind: evSlag, cell: i})
			}
			if b.world == 5 {
				x.broken[i] = true
			}
			if b.attack == attackRay && x.ground[i] == groundPlain && b.world == 3 {
				x.ground[i] = groundIce
			}
		default:
			x.aim[i]--
		}
		if x.slag[i] > 0 {
			if x.slag[i]--; x.slag[i] == 0 && w.isPlain(i) && w.addBomb(i, slagTicks, true) {
				x.broken[i] = false
			}
		}
	}
}

// endAttack breaks the floor where the last boss has attacked.
func (w *world) endAttack() {
	x := &w.extras
	x.aim = [maxCells]uint8{}
	for i := range w.w * w.h {
		if x.broken[i] && w.isPlain(i) && !w.isTaken(i) {
			x.ground[i], x.timer[i] = groundGap, bossGapTicks
			w.emit(event{kind: evHole, cell: i})
		}
		x.broken[i] = false
	}
}

// hitBoss takes health from the boss if a flame is on one of its tiles.
func (w *world) hitBoss() {
	b := &w.extras.boss
	if b.world == 0 || b.hurt > 0 || b.dying > 0 {
		return
	}
	isHit := false
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			isHit = isHit || w.isHot(w.cell(b.x+dx, b.y+dy))
		}
	}
	if !isHit {
		return
	}
	b.health--
	b.hurt = bossHurtTicks
	w.emit(event{kind: evBossHit, cell: w.cellOf(b.place), n: b.health})
	if b.health == 0 {
		w.killBoss()
	} else if b.world == 5 && b.health%(b.rules().health/4) == 0 {
		w.planJump()
	}
}

func (w *world) killBoss() {
	x := &w.extras
	b := &x.boss
	b.dying, b.jump = bossDeathTicks, 0
	x.aim, x.strike, x.slag = [maxCells]uint8{}, [maxCells]uint8{}, [maxCells]uint8{}
	points := bossPoints * b.world
	w.points += points
	w.emit(event{kind: evBossDead, cell: w.cellOf(b.place), n: points})
	for i := range w.w * w.h {
		if w.tiles[i] == tileBrick && w.burning[i] == 0 {
			w.burning[i] = brickSteps
			w.emit(event{kind: evBrick, cell: i})
		}
	}
}

// escapeMap is the memory for canEscape: how far each place is from the player, in units.
type escapeMap struct {
	dist  [bossW * tileUnit * bossH * tileUnit]uint8
	queue []place
}

// canEscape reports whether the player can get to a tile that isn't attacked in a number of ticks. Tiles that
// burn and the boss are in the way.
func (w *world) canEscape(ticks int) bool {
	units := 0
	for i := range ticks {
		if w.powers.Speed || (w.n+1+i)%4 != 0 {
			units++
		}
	}
	m := w.extras.escape
	m.dist = [len(m.dist)]uint8{}
	at := func(p place) *uint8 {
		return &m.dist[(p.y*tileUnit+p.v)*bossW*tileUnit+p.x*tileUnit+p.u]
	}
	m.queue = append(m.queue[:0], w.player.place)
	*at(w.player.place) = 1
	for i := 0; i < len(m.queue); i++ {
		p := m.queue[i]
		cell, dist := w.cellOf(p), *at(p)
		if w.extras.aim[cell] == 0 && !w.isStruck(cell) && !w.isHot(cell) && !w.isBossBody(cell) {
			return true
		}
		if int(dist) > units {
			continue
		}
		for d := dirRight; d <= dirDown; d++ {
			next := p
			if !w.stepPlayer(&next, d) || *at(next) != 0 {
				continue
			}
			if c := w.cellOf(next); c != cell && (w.isHot(c) || w.isBossBody(c)) {
				continue
			}
			*at(next) = dist + 1
			m.queue = append(m.queue, next)
		}
	}
	return false
}
