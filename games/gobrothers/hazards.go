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

// Flue eels, mortars, kettles, Embers and Sparkwheels.

// The phases of an eel.
const (
	eelDown = iota
	eelRising
	eelUp
	eelSinking
)

// updateEel rises out of its flue and goes down again. e.n is how far it is
// out, from 0 to its height, or to its width in a lying flue.
func (w *world) updateEel(e *enemy) {
	full := e.h
	if e.lying {
		full = e.w
	}
	e.clock++
	switch e.phase {
	case eelDown:
		if e.clock >= eelDownTicks && !w.guardsFlue(e) {
			e.phase, e.clock = eelRising, 0
			w.emit(evEel, e.midX(), e.y, 0, 0)
		}
	case eelRising:
		e.n = full * e.clock / eelRiseTicks
		if e.clock >= eelRiseTicks {
			e.phase, e.clock = eelUp, 0
		}
	case eelUp:
		if e.clock >= eelUpTicks {
			e.phase, e.clock = eelSinking, 0
		}
	case eelSinking:
		e.n = full * (eelRiseTicks - e.clock) / eelRiseTicks
		if e.clock >= eelRiseTicks {
			e.phase, e.clock = eelDown, 0
		}
	}
	if e.lying {
		e.x = e.homeX - e.n
	} else {
		e.y = e.homeY + full - e.n
	}
}

// guardsFlue reports whether the player keeps an eel down: they stand on its
// flue, or are within 24 units of the center of it.
func (w *world) guardsFlue(e *enemy) bool {
	p := &w.p
	if !e.lying {
		return abs(p.midX()-(e.homeX+e.w/2)) <= eelBlockReach
	}
	top := e.homeY - e.h/2 - tileSize
	if p.y == top {
		under := w.here().tileAt(p.midX()>>16, top>>16)
		if under == tileLyingMouthTop || under == tileLyingBodyTop {
			return true
		}
	}
	return abs(p.midX()-e.homeX) <= eelBlockReach && abs(p.y-e.homeY) < 2*tileSize
}

// updateMortar shoots a kettle toward the player, while it is in the view.
// e.clock counts down to the next shot.
func (w *world) updateMortar(e *enemy) {
	if e.clock--; e.clock > 0 {
		return
	}
	e.clock = w.rng.between(mortarMin, mortarMax)
	d := w.p.midX() - e.midX()
	if abs(d) <= mortarSafe || e.x+e.w <= w.scroll || e.x >= w.scroll+viewTiles*tileSize {
		return
	}
	info := &enemyInfos[enemyKettle]
	dir, x := 1, e.x+e.w
	if d < 0 {
		dir, x = -1, e.x-info.w*unit
	}
	w.emit(evKettle, e.midX(), e.y, dir, 0)
	w.addEnemy(enemyKettle, x, e.y-(tileSize-info.h*unit)/2, dir)
}

// updateKettle flies straight, also through walls.
func (w *world) updateKettle(e *enemy) {
	e.vx = e.dir * kettleSpeed
	e.x += e.vx
}

// updateEmber jumps out of the bronze, 5 to 9 tiles high. e.n is the surface,
// e.phase is 1 in the air and e.clock counts from jump to jump.
func (w *world) updateEmber(e *enemy) {
	e.clock++
	if e.phase == 0 {
		if e.clock >= emberPeriod {
			e.phase, e.clock = 1, 0
			height := w.rng.between(emberLow, emberHigh) * tileSize
			e.vy = -jumpTo(height+e.y-e.n, leapGravity)
			w.emit(evEmber, e.midX(), e.n, 0, 0)
		}
		return
	}
	e.y += e.vy
	e.vy += leapGravity
	if e.vy > 0 && e.y >= e.homeY {
		e.phase, e.y, e.vy = 0, e.homeY, 0
	}
}

// updateWheel turns the chain. e.phase is its angle in degrees, clockwise from
// the right.
func (w *world) updateWheel(e *enemy) {
	turn := wheelTurn
	if e.fast {
		turn = wheelFastTurn
	}
	step := 360 / turn
	if e.reverse {
		step = -step
	}
	e.phase = (e.phase + step + 360) % 360
}

// sparkCount returns the number of sparks on the chain of a wheel.
func (e *enemy) sparkCount() int {
	if e.kind == enemyWheelLong {
		return longWheelSparks
	}
	return wheelSparks
}

// reach returns the length of the chain of a wheel.
func (e *enemy) reach() int { return (e.sparkCount()-1)*wheelSparkGap + wheelSparkSize/2 }

// wheelSpark returns the box of the spark i of a wheel, from 0 at the hub.
func (e *enemy) wheelSpark(i int) body {
	d := i * wheelSparkGap
	return body{
		x: e.midX() + d*cosine(e.phase)/sineOne - wheelSparkSize/2,
		y: e.y - e.h/2 + d*sine(e.phase)/sineOne + wheelSparkSize/2,
		w: wheelSparkSize, h: wheelSparkSize,
	}
}

// wheelHits hurts the player if they touch a spark of the chain.
func (w *world) wheelHits(e *enemy) {
	for i := range e.sparkCount() {
		if s := e.wheelSpark(i); w.p.overlaps(&s) {
			w.hurt()
			return
		}
	}
}

// sineOne is 1 in sineTable.
const sineOne = 4096

// sineTable is the sine of 0 to 90 degrees.
var sineTable = [91]int{
	0, 71, 143, 214, 286, 357, 428, 499, 570, 641, 711, 782, 852,
	921, 991, 1060, 1129, 1198, 1266, 1334, 1401, 1468, 1534, 1600, 1666, 1731,
	1796, 1860, 1923, 1986, 2048, 2110, 2171, 2231, 2290, 2349, 2408, 2465, 2522,
	2578, 2633, 2687, 2741, 2793, 2845, 2896, 2946, 2996, 3044, 3091, 3138, 3183,
	3228, 3271, 3314, 3355, 3396, 3435, 3474, 3511, 3547, 3582, 3617, 3650, 3681,
	3712, 3742, 3770, 3798, 3824, 3849, 3873, 3896, 3917, 3937, 3956, 3974, 3991,
	4006, 4021, 4034, 4046, 4056, 4065, 4074, 4080, 4086, 4090, 4094, 4095, 4096,
}

// sine returns the sine of an angle in degrees, times sineOne.
func sine(deg int) int {
	deg = (deg%360 + 360) % 360
	switch {
	case deg <= 90:
		return sineTable[deg]
	case deg <= 180:
		return sineTable[180-deg]
	}
	return -sine(deg - 180)
}

// cosine returns the cosine of an angle in degrees, times sineOne.
func cosine(deg int) int { return sine(deg + 90) }

// root returns the square root of n, rounded down.
func root(n int) int {
	if n < 2 {
		return max(n, 0)
	}
	r, next := n, (n+1)/2
	for next < r {
		r, next = next, (next+n/next)/2
	}
	return r
}

// jumpTo returns the speed of a jump that rises at most by height.
func jumpTo(height, gravity int) int {
	return root(2*gravity*height+gravity*gravity/4) - gravity/2
}
