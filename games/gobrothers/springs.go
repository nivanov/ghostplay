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

// Springs. A player who stands on one is held for springTicks and then thrown
// up. p.spring counts those ticks from 1, for the view, and p.springAt is the
// cell of the spring.

// springUnder returns the spring under the feet of the player.
func (w *world) springUnder() (point, bool) {
	p, a := &w.p, w.here()
	if p.y&(tileSize-1) != 0 {
		return point{}, false
	}
	row := p.y >> 16
	for _, col := range [3]int{p.midX() >> 16, p.x >> 16, (p.x + p.w - 1) >> 16} {
		if a.tileAt(col, row) == tileSpring {
			return point{col, row}, true
		}
	}
	return point{}, false
}

// checkSpring is called after the movement of the player.
func (w *world) checkSpring() {
	p := &w.p
	if p.spring > 0 || !p.onGround || w.status != statusPlay || w.swimming() {
		return
	}
	if at, ok := w.springUnder(); ok {
		p.spring, p.springAt, p.springHigh, p.early, p.skidding = 1, at, false, 0, false
	}
}

// updateSpring is called instead of the movement. It returns true while the
// spring holds the player. In the tick of the throw it returns false, so that
// the player moves at once.
func (w *world) updateSpring(pressed bool) bool {
	p := &w.p
	if p.spring == 0 {
		return false
	}
	if _, ok := w.springUnder(); !ok || !p.onGround {
		p.spring = 0
		return false
	}
	p.spring++
	if first := (springTicks-springWindow)/2 + 1; pressed && p.spring >= first && p.spring < first+springWindow {
		p.springHigh = true
	}
	if p.spring <= springTicks {
		return true
	}
	speed, high := springLowSpeed, 0
	if p.springHigh {
		speed, high = springHighSpeed, 1
	}
	w.takeOff()
	p.jump, p.vy, p.spring, p.early = springJump, -speed, 0, 0
	w.emit(evSpring, p.midX(), p.y, high, 0)
	return false
}

// springDepth is how far the spring is pressed down, in subs, for the view.
func (w *world) springDepth() int { return max(min(w.p.spring, springTicks-w.p.spring), 0) * unit }
