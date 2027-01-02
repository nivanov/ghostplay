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

// Bridge, lever and loops of the castles. Stubs until their rules are written.

// updateCastle is called in each tick of play, after the things in the air and
// before the hits: loops, rings from outside of the view.
func (w *world) updateCastle() {}

// pullLever is the touch of the lever. The rules will set statusLever, drop the
// bridge in updateLever and then win the level.
func (w *world) pullLever(col, row int) {
	w.status = statusLever
	w.emit(evLever, col*tileSize, row*tileSize, 0, 0)
}

// updateLever is a tick of statusLever.
func (w *world) updateLever() {
	w.status = statusWon
	w.emit(evWon, w.p.midX(), w.p.y, 0, 0)
}
