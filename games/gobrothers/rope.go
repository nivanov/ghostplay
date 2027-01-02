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

// ending is the state of the bell rope.
type ending struct {
	floor int // Lower edge of the rope in subs.
	grade int // 0 to 4, by the height of the grip.
	bells int // Extra rings that are left.
	rung  int // Extra rings that were given.
	wait  int
}

// ropeGrade returns the grade and the points of a grip, by its height in units.
func ropeGrade(height int) (grade, points int) {
	for i, g := range ropeGrades {
		if height < g.below {
			return i, g.points
		}
	}
	return len(ropeGrades), ropeTopPoints
}

// extraBells returns how often the bell rings again, by the time that is left.
func extraBells(time int) int {
	switch d := time % 10; d {
	case 1, 3, 6:
		return d
	}
	return 0
}

// grabRope is the jump onto the bell rope.
func (w *world) grabRope(col, row int) {
	p, a := &w.p, w.here()
	for a.tileAt(col, row) == tileRope {
		row++
	}
	w.end = ending{floor: row * tileSize, bells: extraBells(w.time)}
	height := max(w.end.floor-p.y, 0) / unit
	grade, points := ropeGrade(height)
	w.end.grade = grade
	p.x, p.vx, p.vy = col*tileSize+tileSize/2-p.w, 0, 0
	p.dir, p.onGround, p.comet = 1, false, 0
	w.status = statusRope
	w.emit(evRope, p.midX(), p.y, points, height)
	w.addPoints(points, p.midX(), p.y)
}

// updateEnding slides down the rope, counts the time into points, rings the
// extra bells and then ends the level.
func (w *world) updateEnding() {
	p, e := &w.p, &w.end
	if w.status == statusRope {
		p.y = min(p.y+ropeSlideSpeed, e.floor)
		if p.y >= e.floor {
			p.onGround = true
			w.status = statusCount
			w.emit(evRopeBell, p.midX(), p.y, e.grade, 0)
		}
		return
	}
	switch {
	case w.time > 0:
		n := min(w.time, countPerTick)
		w.time -= n
		w.ps.points = min(w.ps.points+n*timePoints, maxPoints)
		w.emit(evTimePoint, p.midX(), p.y, n, 0)
		if w.time == 0 {
			e.wait = extraBellTicks
		}
	case e.wait > 0:
		e.wait--
	case e.bells > 0:
		e.bells--
		e.rung++
		e.wait = extraBellTicks
		w.emit(evExtraBell, p.midX(), p.y, e.rung, 0)
		w.addPoints(extraBellPoint, p.midX(), p.y)
		if e.bells == 0 {
			e.wait = wonTicks
		}
	default:
		w.status = statusWon
		w.emit(evWon, p.midX(), p.y, 0, 0)
	}
}
