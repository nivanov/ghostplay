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

// moveFly moves a firefly or butterfly. first is the one that flies to the left. turn is the side to which it
// turns whenever it can: -1 is left, and 1 is right.
func (w *world) moveFly(i int, first element, turn int) {
	dirs := [...]direction{dirLeft, dirUp, dirRight, dirDown}
	for _, dir := range dirs {
		if w.at(i + dir.step()).has(propKillsFlies) {
			w.explode(i)
			return
		}
	}
	dir := int(w.cells[i] - first)
	for _, d := range [...]int{(dir + turn) & 3, dir} {
		if w.at(i+dirs[d].step()) == elSpace {
			w.move(i, dirs[d], first+element(d))
			return
		}
	}
	w.put(i, first+element((dir-turn)&3))
}
