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

// This file has kicked creatures on their way.

// isWalking reports whether the creature is alive and not part of a slide.
func isWalking(c *creature) bool { return c.mood == moodAwake || c.mood == moodDazzled }

// creatureAt returns the index of the walking creature that is in the cell, or -1.
func (w *world) creatureAt(p pos) int {
	for i := range w.creatures {
		if c := &w.creatures[i]; isWalking(c) && c.at == p {
			return i
		}
	}
	return -1
}

// ride makes a creature a part of a slide.
func (w *world) ride(c *creature, at pos) {
	if w.isThief(c) {
		w.release()
	}
	c.mood, c.dazzle, c.gnaws = moodSliding, 0, false
	c.mover = mover{at: at, to: at}
}

func (w *world) kick(c *creature, d dir) {
	id := w.newChain()
	at := c.at
	w.ride(c, at)
	w.slides = append(w.slides, slide{at: at, prev: at, dir: d, riders: []int{c.id}, kick: id})
	w.emit(event{kind: evKick, at: at, dir: d, id: c.id})
}

// take adds a creature to a slide.
func (w *world) take(s *slide, c *creature) {
	w.ride(c, s.at)
	s.riders = append(s.riders, c.id)
	w.emit(event{kind: evTake, at: s.at, dir: s.dir, id: c.id, n: len(s.riders)})
}

// burst kills all creatures of a slide.
func (w *world) burst(s *slide) {
	for _, id := range s.riders {
		w.creatures[id].mood = moodDead
		w.creatures[id].mover = mover{at: s.at, to: s.at}
	}
	if c := w.chain(s.kick); c != nil {
		c.killed += len(s.riders)
		c.at = s.at
	}
	w.emit(event{kind: evBurst, at: s.at, dir: s.dir, n: len(s.riders)})
}

func (w *world) tickSlides() {
	n := 0
	for i := range w.slides {
		s := w.slides[i]
		s.prev = s.at
		next := s.at.step(s.dir)
		if !w.at(next).isOpen() {
			if w.at(next) == cellProp {
				w.breakProp(next, s.kick)
			}
			w.burst(&s)
			continue
		}
		s.at = next
		switch w.at(next) {
		case cellWeb:
			w.set(next, cellAir)
			w.emit(event{kind: evBurnWeb, at: next})
		case cellGas:
			w.light(next, s.kick)
		}
		for _, id := range s.riders {
			w.creatures[id].mover = mover{at: next, to: next}
		}
		for j := range w.creatures {
			if c := &w.creatures[j]; isWalking(c) && c.at == next {
				w.take(&s, c)
			}
		}
		w.slides[n] = s
		n++
	}
	clear(w.slides[n:])
	w.slides = w.slides[:n]
}
