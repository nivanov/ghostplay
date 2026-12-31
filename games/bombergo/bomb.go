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

type bombState uint8

const (
	bombNone  bombState = iota
	bombLies            // It lies on a tile, or slides.
	bombLit             // It was hit by a flame and explodes in the next tick.
	bombFlies           // It was thrown.
)

// bomb is a bomb of the player, or of a boss.
type bomb struct {
	place
	state bombState
	fuse  int
	order int       // The number of the bomb since the start.
	from  direction // Where the flame that hit it was going.
	chain uint16
	slag  bool // Whether a boss made it.

	slide     direction
	isSlow    bool // Whether a belt moves it.
	isBack    bool // Whether it goes back to the center of its tile, because the way was blocked.
	hasPorted bool // Whether it came out of a portal and is still there.
	flight    flight
}

// blast is a bomb that has exploded, and has no flames yet.
type blast struct {
	cell  int
	from  direction // It has no arm back to where the flame that hit the bomb came from.
	reach int
	chain uint16
}

func (w *world) bombAt(cell int) *bomb {
	if i := w.bombGrid[cell]; i != 0 {
		return &w.bombs[i-1]
	}
	return nil
}

// bombsLeft returns how many bombs the player can still place.
func (w *world) bombsLeft() int {
	n := w.powers.Bombs
	for i := range w.bombs {
		if b := &w.bombs[i]; b.state != bombNone && !b.slag {
			n--
		}
	}
	return max(n, 0)
}

// placeBomb puts a bomb on the tile of the player if that is possible.
func (w *world) placeBomb() {
	cell := w.cellOf(w.player.place)
	if !w.isPlain(cell) || w.bombsLeft() == 0 {
		return
	}
	if w.addBomb(cell, fuseTicks, false) {
		w.emit(event{kind: evBomb, cell: cell})
	}
}

// addBomb puts a bomb on a tile, and reports whether there was a place for it.
func (w *world) addBomb(cell, fuse int, isSlag bool) bool {
	for i := range w.bombs {
		if w.bombs[i].state != bombNone {
			continue
		}
		x, y := w.xy(cell)
		w.numPlaced++
		w.bombs[i] = bomb{place: placeAt(x, y), state: bombLies, fuse: fuse, order: w.numPlaced, slag: isSlag}
		w.bombGrid[cell] = uint8(i + 1)
		return true
	}
	return false
}

// detonate explodes the oldest bomb if the player has the Detonator.
func (w *world) detonate() {
	if !w.powers.Detonator {
		return
	}
	var oldest *bomb
	for i := range w.bombs {
		if b := &w.bombs[i]; b.state == bombLies && !b.slag && (oldest == nil || b.order < oldest.order) {
			oldest = b
		}
	}
	if oldest != nil {
		w.emit(event{kind: evDetonator, cell: w.cellOf(oldest.place)})
		w.explode(oldest)
	}
}

// tickBombs burns the fuses down, and explodes the bombs that were hit.
func (w *world) tickBombs() {
	for i := range w.bombs {
		b := &w.bombs[i]
		switch b.state {
		case bombLit:
			w.secret.countBomb()
			w.explode(b)
		case bombLies:
			if b.slag || !w.powers.Detonator {
				b.fuse--
			}
			if b.fuse == 0 {
				w.secret.countBomb()
				w.explode(b)
			} else {
				w.slideBomb(b, i)
			}
		case bombFlies:
			w.flyBomb(b, i)
		}
	}
}

// explode takes a bomb away. Its flames come with the next step.
func (w *world) explode(b *bomb) {
	cell, reach := w.cellOf(b.place), w.powers.Flame
	if b.slag {
		reach = slagRange
	}
	if b.state != bombLit {
		b.chain = w.startChain(cell)
	}
	w.blasts[w.numBlasts] = blast{cell, b.from, reach, b.chain}
	w.numBlasts++
	w.bombGrid[cell] = 0
	b.state = bombNone
	w.emit(event{kind: evExplosion, cell: cell, n: reach})
	w.countChainBomb(b.chain)
}

// stepFlames lets all flames go one step further.
func (w *world) stepFlames() {
	for i := range w.w * w.h {
		if w.flames[i] > 0 {
			w.flames[i]--
		}
		if w.burning[i] > 0 {
			if w.burning[i]--; w.burning[i] == 0 {
				w.tiles[i] = tileFloor
				w.emit(event{kind: evBrickGone, cell: i})
				w.showHidden(i)
			}
		}
	}
	for _, b := range w.blasts[:w.numBlasts] {
		w.spreadFlames(b)
	}
	w.numBlasts = 0
	w.stepExtraFlames()
	w.hitActors()
	w.endChains()
}

// spreadFlames fills the center and the arms of an explosion.
func (w *world) spreadFlames(b blast) {
	w.burn(b.cell, dirNone, b.chain)
	w.flameArms[b.cell] = 0
	for d := dirRight; d <= dirDown; d++ {
		if b.from != dirNone && d == b.from.opposite() {
			w.flameArms[b.cell] |= 1 << d
			continue
		}
		for cell, i := b.cell, 0; i < b.reach; i++ {
			next := w.next(cell, d)
			if w.tiles[next] != tileFloor || w.bombGrid[next] != 0 {
				w.hitTile(next, d, b.chain)
				break
			}
			w.flameArms[cell] |= 1 << d
			w.burn(next, d, b.chain)
			w.flameArms[next] |= 1 << d.opposite()
			if cell = w.portalExit(next); cell != next {
				w.burn(cell, d, b.chain)
			}
		}
	}
}

// burn puts a flame on a floor tile.
func (w *world) burn(cell int, d direction, chain uint16) {
	if w.flames[cell] == 0 {
		w.flameArms[cell] = 0
	}
	w.flames[cell], w.flameChain[cell] = flameSteps, chain
	w.heatGround(cell, chain)
}

// hitTile is called for a tile that stops a flame.
func (w *world) hitTile(cell int, d direction, chain uint16) {
	if b := w.bombAt(cell); b != nil {
		if b.state == bombLies {
			b.state, b.from, b.chain = bombLit, d, chain
		}
		return
	}
	switch w.tiles[cell] {
	case tileBrick:
		if w.burning[cell] == 0 {
			w.burning[cell], w.burnDir[cell], w.flameChain[cell] = brickSteps, d, chain
			w.secret.bricks++
			w.emit(event{kind: evBrick, cell: cell, dir: d})
		}
	case tileExitBrick:
		w.tiles[cell] = tileExit
		w.emit(event{kind: evExitFound, cell: cell, dir: d})
	case tilePowerBrick:
		w.tiles[cell] = tilePower
		w.emit(event{kind: evPowerFound, cell: cell, n: int(w.stageRules().power), dir: d})
	case tileExit:
		w.secret.exitHits++
		w.emit(event{kind: evExitHit, cell: cell})
		w.releaseEnemies(cell)
	case tilePower:
		w.tiles[cell] = tileFloor
		w.emit(event{kind: evPowerHit, cell: cell, n: int(w.stageRules().power)})
		w.releaseEnemies(cell)
	case tileItem:
		w.tiles[cell] = tileFloor
		w.emit(event{kind: evPowerHit, cell: cell, n: int(w.extras.items[cell])})
	}
}

// isHot reports whether a tile kills in this step.
func (w *world) isHot(cell int) bool {
	return w.flames[cell] > 0 || w.burning[cell] > 0 || w.isOnFire(cell)
}

// hitActors kills everybody who is on a tile that burns.
func (w *world) hitActors() {
	w.hitBoss() // First, so that the player survives if the boss dies in the same step.
	cell := w.cellOf(w.player.place)
	if w.isHot(cell) && !w.powers.FlamePass || w.isStruck(cell) {
		w.killPlayer()
	}
	for i := range w.enemies {
		e := &w.enemies[i]
		if cell := w.cellOf(e.place); e.isLiving() && w.isHot(cell) {
			w.killEnemy(e, w.flameChain[cell])
		}
	}
}
