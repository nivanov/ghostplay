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

// Numbers of the rules. Lengths are in dots, times in ticks, speeds in dots per second.
const (
	fieldW, fieldH = 96, 76
	tickRate       = 60
	ticksPerFrame  = 2

	skiffW, skiffH       = 9, 6
	skiffHitW, skiffHitH = 5, 4
	skiffY               = 70
	mastY                = 66 // Ring of the mast, where a bolt starts.
	maxSparks            = 12
	boltSparks           = 4 // Sparks that a bolt needs.
	overloadSparks       = 9
	maxLives             = 5
)

// creatureW and creatureH are the sizes of the pictures, by kind.
var (
	creatureW = [creatureKinds]int{drizzlet: 7, gustling: 7, murk: 9, hailback: 7, stormcrown: 9}
	creatureH = [creatureKinds]int{drizzlet: 6, gustling: 6, murk: 6, hailback: 6, stormcrown: 6}
)
