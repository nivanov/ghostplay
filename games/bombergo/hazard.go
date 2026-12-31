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

// ground is what a floor tile is made of. A brick can hide it.
type ground uint8

const (
	groundPlain ground = iota
	groundGrass
	groundFire // Grass that burns.
	groundBeltLeft
	groundBeltRight
	groundIce
	groundPortal
	groundCrack
	groundHole // A cracked tile that is broken.
	groundGap  // The same for a tile that a boss broke. It is plain floor after that.
)

// extras is the state of everything that only the Normal mode has.
type extras struct {
	isOn bool
	dice dice

	hidden [maxCells]power // Behind a normal brick.
	items  [maxCells]power // On the tiles of the kind tileItem.
	ground [maxCells]ground
	timer  [maxCells]int // Ticks that are left of a fire, a hole, or until a tile breaks.

	portals   [2 * numPortalPairs]int // The first two belong together, and so on.
	glide     direction               // Where the player moved in the last tick.
	isGliding bool                    // Whether the ice moves the player where they don't want to go.
	hasPorted bool                    // Whether the player came out of a portal and is still there.

	chains    [maxChains]chain
	lastChain uint16

	aim    [maxCells]uint8 // The tiles of the attack of a boss: ticks until it gets there plus 1, or 0.
	strike [maxCells]uint8 // Ticks for which the attack is still there.
	slag   [maxCells]uint8 // Ticks until a lump of slag that has landed is a bomb.
	broken [maxCells]bool  // Whether the floor breaks after the attack.
	boss   boss
	escape *escapeMap
}

func (w *world) isHole(cell int) bool {
	g := w.extras.ground[cell]
	return g == groundHole || g == groundGap
}

func (w *world) isOnFire(cell int) bool { return w.extras.ground[cell] == groundFire }

func (w *world) isStruck(cell int) bool { return w.extras.strike[cell] > 0 }

// beltDir returns where a belt goes, or dirNone if there is none.
func (w *world) beltDir(cell int) direction {
	switch w.extras.ground[cell] {
	case groundBeltLeft:
		return dirLeft
	case groundBeltRight:
		return dirRight
	default:
		return dirNone
	}
}

// buildExtras hides the power-ups of the Normal mode, and adds the hazard of the world.
func (w *world) buildExtras() {
	if !w.extras.isOn {
		return
	}
	if w.stage >= kickStage && !w.powers.Kick {
		w.hide(powerKick)
	}
	if w.stage >= throwStage && !w.powers.Throw {
		w.hide(powerThrow)
	}
	world, inWorld := worldOf(w.stage), (w.stage-1)%10+1
	if inWorld < firstHazardStage || world == 1 && inWorld < firstHazardStage1 {
		return
	}
	d := &w.extras.dice
	switch world {
	case 1:
		for range minGrassPatches + d.intN(maxGrassPatches-minGrassPatches+1) {
			w.growPatch(groundGrass, minGrassTiles, maxGrassTiles)
		}
	case 2:
		w.addBelts(minBelts + d.intN(maxBelts-minBelts+1))
	case 3:
		numFloor := (w.w-2)*(w.h-2) - (w.w/2-1+w.w%2-1)*(w.h/2-1+w.h%2-1)
		for n := numFloor * icePercent / 100; n > 0; {
			n -= w.growPatch(groundIce, min(minIceTiles, n), min(maxIceTiles, n))
		}
	case 4:
		w.addPortals()
	case 5:
		for range numCracks {
			w.extras.ground[w.hazardCell()] = groundCrack
		}
	}
}

// hide puts a power-up behind a random normal brick.
func (w *world) hide(p power) {
	x := &w.extras
	for {
		if i := x.dice.intN(w.w * w.h); w.tiles[i] == tileBrick && x.hidden[i] == powerNone {
			x.hidden[i] = p
			return
		}
	}
}

// showHidden puts a hidden power-up on the tile of a brick that has burned down.
func (w *world) showHidden(cell int) {
	x := &w.extras
	if p := x.hidden[cell]; p != powerNone {
		x.hidden[cell], x.items[cell] = powerNone, p
		w.tiles[cell] = tileItem
		w.emit(event{kind: evPowerFound, cell: cell, n: int(p)})
	}
}

// canBeHazard reports whether a hazard can be on a tile.
func (w *world) canBeHazard(cell int) bool {
	x, y := w.xy(cell)
	if x < safeCorner && y < safeCorner || w.extras.ground[cell] != groundPlain || w.extras.hidden[cell] != powerNone {
		return false
	}
	return w.tiles[cell] == tileFloor || w.tiles[cell] == tileBrick
}

func (w *world) hazardCell() int {
	for {
		if i := w.extras.dice.intN(w.w * w.h); w.canBeHazard(i) {
			return i
		}
	}
}

// growPatch adds connected tiles, and returns their number. There can be fewer than the minimum if there is
// no place.
func (w *world) growPatch(g ground, minTiles, maxTiles int) int {
	x := &w.extras
	want := minTiles + x.dice.intN(maxTiles-minTiles+1)
	for range 100 {
		cells := []int{w.hazardCell()}
		x.ground[cells[0]] = g
		for tries := 0; len(cells) < want && tries < 40*want; tries++ {
			next := w.next(cells[x.dice.intN(len(cells))], x.dice.direction())
			if w.canBeHazard(next) {
				x.ground[next] = g
				cells = append(cells, next)
			}
		}
		if len(cells) == want {
			return want
		}
		for _, c := range cells {
			x.ground[c] = groundPlain
		}
	}
	return want
}

// addBelts adds pieces of belts in rows without pillars.
func (w *world) addBelts(n int) {
	d := &w.extras.dice
	for tries := 0; n > 0 && tries < 1000; tries++ {
		length := minBeltLen + d.intN(maxBeltLen-minBeltLen+1)
		y, x0 := 1+2*d.intN((w.h-1)/2), 1+d.intN(w.w-1-length)
		isFree := true
		for x := x0; x < x0+length; x++ {
			isFree = isFree && w.canBeHazard(w.cell(x, y))
		}
		if !isFree {
			continue
		}
		g := groundBeltLeft + ground(d.intN(2))
		for x := x0; x < x0+length; x++ {
			w.extras.ground[w.cell(x, y)] = g
		}
		n--
	}
}

// turnBelts lets all belts go in the other direction.
func (w *world) turnBelts() {
	for i, g := range w.extras.ground {
		switch g {
		case groundBeltLeft:
			w.extras.ground[i] = groundBeltRight
		case groundBeltRight:
			w.extras.ground[i] = groundBeltLeft
		}
	}
	w.emit(event{kind: evBeltsTurn})
}

func (w *world) addPortals() {
	x := &w.extras
	for i := 0; i < len(x.portals); i += 2 {
		a := w.hazardCell()
		x.ground[a] = groundPortal
		b := w.hazardCell()
		for tries := 0; w.distance(a, b) < minPortalDist-tries/100; tries++ { // The arena on the title is small.
			b = w.hazardCell()
		}
		x.ground[b] = groundPortal
		x.portals[i], x.portals[i+1] = a, b
	}
}

// distance returns the number of steps from one tile to another one without walls.
func (w *world) distance(a, b int) int {
	ax, ay := w.xy(a)
	bx, by := w.xy(b)
	return abs(ax-bx) + abs(ay-by)
}

// portalExit returns where a portal leads, or the same tile if it is none or the way is blocked.
func (w *world) portalExit(cell int) int {
	if w.extras.ground[cell] != groundPortal {
		return cell
	}
	for i, c := range w.extras.portals {
		if out := w.extras.portals[i^1]; c == cell && w.isPlain(out) {
			return out
		}
	}
	return cell
}

// enterPortal moves the player to the other portal when they get to the center of one.
func (w *world) enterPortal(d direction) {
	p, x := &w.player, &w.extras
	if x.hasPorted || d.isHorizontal() && p.u != halfUnit || !d.isHorizontal() && p.v != halfUnit {
		return
	}
	cell := w.cellOf(p.place)
	if out := w.portalExit(cell); out != cell {
		p.place = placeAt(w.xy(out))
		x.hasPorted = true
		w.emit(event{kind: evPortal, cell: cell, n: out, dir: d})
	}
}

// leaveTile is called with the tile where the player was before a step.
func (w *world) leaveTile(old int) {
	x, cell := &w.extras, w.cellOf(w.player.place)
	if !x.isOn || cell == old {
		return
	}
	x.hasPorted = false
	w.crack(old)
	if w.beltDir(cell) != dirNone && w.beltDir(old) == dirNone {
		w.emit(event{kind: evBelt, cell: cell})
	}
}

// crack lets a cracked tile break soon.
func (w *world) crack(cell int) {
	if x := &w.extras; x.ground[cell] == groundCrack && x.timer[cell] == 0 {
		x.timer[cell] = crackTicks
		w.emit(event{kind: evCrack, cell: cell})
	}
}

// heatGround is called for each tile that a flame gets to.
func (w *world) heatGround(cell int, chain uint16) {
	switch w.extras.ground[cell] {
	case groundGrass:
		w.ignite(cell, chain)
	case groundCrack:
		w.crack(cell)
	}
}

func (w *world) ignite(cell int, chain uint16) {
	x := &w.extras
	x.ground[cell], x.timer[cell], w.flameChain[cell] = groundFire, fireTicks, chain
	w.emit(event{kind: evFire, cell: cell})
}

// slideOnIce returns the direction in which the player moves. On ice they can only stop or turn at the center
// of a tile.
func (w *world) slideOnIce(d direction) direction {
	x, p := &w.extras, &w.player
	if !w.isSliding() || d == x.glide {
		x.isGliding = false
		return d
	}
	if !x.isGliding {
		x.isGliding = true
		w.emit(event{kind: evIce, cell: w.cellOf(p.place)})
	}
	return x.glide
}

// isSliding reports whether the player is on ice between two centers, and nothing is in the way.
func (w *world) isSliding() bool {
	x, p := &w.extras, &w.player
	g := x.glide
	if !x.isOn || g == dirNone || x.ground[w.cellOf(p.place)] != groundIce {
		return false
	}
	if g.isHorizontal() && p.u == halfUnit || !g.isHorizontal() && p.v == halfUnit {
		return false
	}
	return w.canMove(g)
}

// canTurn reports whether a turn that the player wants works now.
func (w *world) canTurn(d direction) bool {
	return w.isOpen(d) && !(w.isSliding() && !w.player.before(w.extras.glide))
}

// tickExtras moves the hazards and the boss.
func (w *world) tickExtras() {
	x := &w.extras
	if !x.isOn {
		return
	}
	p := &w.player
	if d := w.beltDir(w.cellOf(p.place)); d != dirNone && w.n%beltPlayerTicks == 0 && !w.isDying() {
		old := w.cellOf(p.place)
		w.stepPlayer(&p.place, d)
		w.leaveTile(old)
	}
	for i := range w.w * w.h {
		if x.timer[i] > 0 {
			w.tickGround(i)
		}
	}
	w.tickBoss()
}

func (w *world) tickGround(cell int) {
	x := &w.extras
	x.timer[cell]--
	left := x.timer[cell]
	switch x.ground[cell] {
	case groundFire:
		if left == fireTicks-fireSpreadTicks {
			for d := dirRight; d <= dirDown; d++ {
				if next := w.next(cell, d); x.ground[next] == groundGrass && w.tiles[next] == tileFloor {
					w.ignite(next, w.flameChain[cell])
					if next > cell { // It is still counted down in this tick.
						x.timer[next]++
					}
				}
			}
		}
		if left == 0 {
			x.ground[cell] = groundPlain
		}
	case groundCrack:
		if left == 0 {
			if w.isTaken(cell) {
				x.timer[cell] = 1
				return
			}
			x.ground[cell], x.timer[cell] = groundHole, holeTicks
			w.emit(event{kind: evHole, cell: cell})
		}
	case groundHole, groundGap:
		if left == 0 {
			if x.ground[cell] == groundHole {
				x.ground[cell] = groundCrack
			} else {
				x.ground[cell] = groundPlain
			}
			w.emit(event{kind: evHoleClosed, cell: cell})
		}
	}
}

// isTaken reports whether somebody or a bomb is on a tile.
func (w *world) isTaken(cell int) bool {
	if w.bombGrid[cell] != 0 || w.cellOf(w.player.place) == cell {
		return true
	}
	for i := range w.enemies {
		if e := &w.enemies[i]; e.isLiving() && w.cellOf(e.place) == cell {
			return true
		}
	}
	return false
}

// stepExtraFlames lets fires and the attacks of a boss hit what is on their tiles.
func (w *world) stepExtraFlames() {
	if !w.extras.isOn {
		return
	}
	for i := range w.w * w.h {
		if w.isOnFire(i) && w.bombGrid[i] != 0 {
			w.hitTile(i, dirNone, w.flameChain[i])
		}
		if w.isStruck(i) && (w.bombGrid[i] != 0 || w.tiles[i] == tileBrick) {
			w.hitTile(i, dirNone, 0)
		}
	}
}
