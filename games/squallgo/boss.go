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

// Places where the bosses plug into the rules. All of them do nothing yet.

// bossBrain is the private state of a boss.
type bossBrain struct{}

// clone returns an independent copy.
func (b bossBrain) clone() bossBrain { return b }

// startBoss sets health and parts of the boss of the stage, in newWorld.
func (w *world) startBoss() {}

// stepBoss moves the boss and its threats, after the creatures.
func (w *world) stepBoss() {}

// bossShot lets a shot with this box hit a part, and reports that the shot is used up.
func (w *world) bossShot(box rect) bool { return false }

// bossTargets returns the parts that a bolt can hit now, as {part: true, id: index in parts}.
func (w *world) bossTargets() []boltTarget { return nil }

// bossBolt does the damage of a bolt to part i, which is at the given place in it.
func (w *world) bossBolt(i, place int) {}

// bossHits reports that an attack or a part of the boss destroys a skiff with this box.
func (w *world) bossHits(box rect) bool { return false }

// bossDone reports that a boss stage is won.
func (w *world) bossDone() bool { return false }
