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

// Flues, warps and vines. Stubs until their rules are written. enterArea in
// world.go switches between the areas.

// updateFlue is called at the start of the movement of the player. If the
// player enters a flue, it sets statusFlue and returns true.
func (w *world) updateFlue(in action) bool { return false }

// updateFlueTravel is a tick of statusFlue.
func (w *world) updateFlueTravel(in action) { w.status = statusPlay }

// updateVine is called like updateFlue. It returns true while the player climbs
// (statusVine), and then moves them.
func (w *world) updateVine(in action) bool { return false }

// growVine grows a vine out of the brick at a cell.
func (w *world) growVine(col, row int) { w.emit(evVine, col*tileSize, row*tileSize, 0, 0) }

// fellOut is called when the player is below the area. A room with a back line
// takes them there and returns true.
func (w *world) fellOut() bool { return false }
