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

// direction is where something moves. The numbers follow those of the flies.
type direction uint8

const (
	dirNone direction = iota
	dirLeft
	dirUp
	dirRight
	dirDown
)

func (d direction) isHorizontal() bool { return d == dirLeft || d == dirRight }

// step is how much the index of a cell changes in a direction.
func (d direction) step() int { return [...]int{0, -1, -mapW, 1, mapW}[d] }

// delta returns the distance to the next cell in a direction.
func (d direction) delta() (dx, dy int) {
	return [...]int{0, -1, 0, 1, 0}[d], [...]int{0, 0, -1, 0, 1}[d]
}

// action is what the player does in a tick. With a snap, the player takes the cell without moving there.
type action struct {
	dir    direction
	isSnap bool
}
