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

// moveLava moves all lava by one step. As in LAND, it goes through the columns from left to right and
// through each column from top to bottom, and changes the cells at once. So lava falls to the bottom
// in one step, but moves only 1 cell to the left.
func (w *world) moveLava() {
	for x := range mapW {
		col := &w.cells[x]
		for y := range mapH {
			c := col[y]
			if !c.is(isLava) {
				continue
			}
			c = nextLava(c)
			switch {
			case lavaCanFlow(col[y+1]):
				col[y] = cellEmpty
				w.setLava(x, y+1, c)
			case lavaCanFlow(w.cells[x-1][y]) && !w.cells[x-1][y].is(isLava):
				col[y] = cellEmpty
				w.setLava(x-1, y, c)
			default:
				col[y] = c
			}
		}
	}
}

func nextLava(c cell) cell {
	if c == cellLava4 {
		return cellLava1
	}
	return c + 1
}

// lavaCanFlow reports whether lava can flow down into c.
func lavaCanFlow(c cell) bool { return !c.is(holdsActor) && c != cellYam }

// setLava puts lava into a cell. If it is a hole, the brick doesn't come back.
func (w *world) setLava(x, y int, c cell) {
	if w.cells[x][y] == cellHole {
		for i, h := range w.openHoles() {
			if int(h.x) == x && int(h.y) == y {
				w.removeHole(i)
				break
			}
		}
	}
	w.cells[x][y] = c
}

// isInLava reports whether both cells of the actor are lava.
func (w *world) isInLava(a *actor) bool {
	x, y := a.x(), a.y()
	return w.cells[x][y].is(isLava) && w.cells[x+1][y].is(isLava)
}
