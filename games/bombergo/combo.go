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

// chain is a chain reaction: all bombs that explode because of the same first one.
type chain struct {
	id    uint16 // 0 if the place is free.
	bombs int
	kills int
	cell  int // Of the first bomb.
}

const maxChains = 16

// startChain returns the number of a new chain, or 0 in the Classic mode.
func (w *world) startChain(cell int) uint16 {
	x := &w.extras
	if !x.isOn {
		return 0
	}
	for i := range x.chains {
		if x.chains[i].id == 0 {
			x.lastChain = max(x.lastChain+1, 1)
			x.chains[i] = chain{id: x.lastChain, cell: cell}
			return x.lastChain
		}
	}
	return 0
}

func (w *world) findChain(id uint16) *chain {
	if id == 0 {
		return nil
	}
	for i := range w.extras.chains {
		if c := &w.extras.chains[i]; c.id == id {
			return c
		}
	}
	return nil
}

func (w *world) countChainBomb(id uint16) {
	if c := w.findChain(id); c != nil {
		c.bombs++
		if c.bombs >= 2 {
			w.emit(event{kind: evChain, cell: c.cell, n: c.bombs, typ: enemyType(chainLevel(c.bombs))})
		}
	}
}

func (w *world) countChainKill(id uint16) {
	if c := w.findChain(id); c != nil {
		c.kills++
	}
}

// chainLevel returns the level of the effects for a number of bombs, from 0 to 4.
func chainLevel(bombs int) int {
	level := 0
	for _, n := range chainLevels {
		if bombs >= n {
			level++
		}
	}
	return level
}

func (c *chain) points() int {
	if c.bombs < 2 {
		return 0
	}
	return comboBombPoints*c.bombs*c.bombs + comboKillPoints*c.bombs*c.kills
}

// endChains ends all chains without a flame or a bomb that will still explode, and counts their points.
func (w *world) endChains() {
	for i := range w.extras.chains {
		c := &w.extras.chains[i]
		if c.id == 0 || w.isChainAlive(c.id) {
			continue
		}
		if points := c.points(); points > 0 {
			w.points += points
			w.emit(event{kind: evChainEnd, cell: c.cell, n: points, typ: enemyType(chainLevel(c.bombs))})
		}
		*c = chain{}
	}
}

func (w *world) isChainAlive(id uint16) bool {
	for i := range w.bombs {
		if b := &w.bombs[i]; b.state == bombLit && b.chain == id {
			return true
		}
	}
	for i := range w.w * w.h {
		if w.flameChain[i] == id && (w.flames[i] > 0 || w.isOnFire(i)) {
			return true
		}
	}
	return false
}
