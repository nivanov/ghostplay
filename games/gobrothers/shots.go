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

// shotKind is a thing in the air that is not an enemy.
type shotKind uint8

const (
	shotGone shotKind = iota
	shotSpark
	shotSpanner
	shotRing
)

// shot is a spark of the player, a spanner or a ring of silence.
type shot struct {
	body
	kind  shotKind
	timer int
}

// sparks returns the number of sparks in the air.
func (w *world) sparks() int {
	n := 0
	for _, s := range w.here().shots {
		if s.kind == shotSpark {
			n++
		}
	}
	return n
}

// throwSpark throws a spark in the direction the player looks.
func (w *world) throwSpark() {
	if w.sparks() >= maxSparks {
		return
	}
	p, a := &w.p, w.here()
	s := shot{kind: shotSpark}
	s.w, s.h = sparkSize, sparkSize
	s.x = p.x + p.w
	if p.dir < 0 {
		s.x = p.x - s.w
	}
	s.y = p.y - p.h/2 + s.h/2
	s.vx, s.vy = p.dir*sparkSpeed, sparkFall/2
	if a.inWater(&s.body) {
		s.vy = 0
	}
	w.emit(evSpark, s.midX(), s.y, p.dir, 0)
	if a.solidIn(s.x, s.y, s.w, s.h) {
		w.emit(evSparkEnd, s.midX(), s.y, 0, 0)
		return
	}
	a.shots = append(a.shots, s)
}

// updateShots moves all things in the air.
func (w *world) updateShots() {
	a := w.here()
	for i := range a.shots {
		s := &a.shots[i]
		switch s.kind {
		case shotSpark:
			w.updateSpark(s)
		case shotSpanner:
			w.updateSpanner(s)
		case shotRing:
			w.updateRing(s)
		}
		if s.x+s.w < w.scroll || s.x-w.scroll > shellDrop || s.y-s.h > rows*tileSize {
			s.kind = shotGone
		}
	}
}

// updateSpark lets a spark bounce on the ground. It ends at a wall. In water it
// flies straight.
func (w *world) updateSpark(s *shot) {
	a := w.here()
	if _, hit := a.moveX(&s.body); hit {
		s.kind = shotGone
		w.emit(evSparkEnd, s.midX(), s.y, 0, 0)
		return
	}
	if a.inWater(&s.body) {
		s.vy = 0
		return
	}
	landed, bumped := a.moveY(&s.body)
	if bumped {
		s.vy = 0
	}
	if landed {
		s.vy = -sparkBounce
		w.emit(evSparkBounce, s.midX(), s.y, 0, 0)
		return
	}
	s.fall(sparkGravity, sparkFall)
}

// endSpark is a spark that hits something.
func (w *world) endSpark(s *shot) {
	s.kind = shotGone
	w.emit(evSparkEnd, s.midX(), s.y, 0, 0)
}

// throwSpanner throws a spanner in an arc. x is its middle and y its lower
// edge.
func (w *world) throwSpanner(x, y, dir int) {
	s := shot{kind: shotSpanner}
	s.w, s.h = shotSize, shotSize
	s.x, s.y = x-s.w/2, y
	s.vx, s.vy = dir*spannerSpeedX, -spannerJump
	w.emit(evSpanner, x, y, dir, 0)
	a := w.here()
	a.shots = append(a.shots, s)
}

// updateSpanner lets a spanner fly in an arc, also through walls. s.timer is
// its age, for the spin.
func (w *world) updateSpanner(s *shot) {
	s.timer++
	s.x += s.vx
	s.y += s.vy
	s.fall(spannerGravity, enemyMaxFall)
}
