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

// eventKind says what happened in a tick. Sounds and effects follow events.
type eventKind uint8

// The events of the whole game. The comment says what a and b hold, if they
// hold anything. x and y are a position in units, normally the middle of the
// thing at its lower edge, and for a tile its upper left corner.
const (
	evNone eventKind = iota

	// The player.
	evJumpSmall
	evJumpBig
	evSwim
	evSkid     // a: direction of the movement. Once at the start of a skid.
	evLand     // b: speed of the fall in units. For dust and bending ground.
	evStomp    // a: kind of the enemy, b: index in the series.
	evKick     // a: direction of the kick.
	evHit      // The player shrinks.
	evLostLife // a: cause (deathCause).
	evLife     // A life is gained.
	evPoints   // a: points, to float up.
	evDuck

	// Blocks.
	evBump       // The block at x, y moves.
	evThud       // A dull sound from stone or a plain block.
	evBrickBreak // a: direction of the player.
	evDrum       // A drum or a full brick gives what is in it.
	evChime      // a: number in a chain of chimes, from 0.
	evItemAppear // a: itemKind.

	// Things to collect.
	evLoaf // The player grows (or only gets the points).
	evTinder
	evComet
	evCometEnd
	evHeart // A heart bell is taken. evLife follows.

	// Sparks.
	evSpark
	evSparkBounce
	evSparkEnd

	// Enemies.
	evSquash    // a: kind.
	evCurl      // a: kind. A Roly or a beetle curls up.
	evUncurl    // a: kind.
	evShellWall // A shell hits a wall.
	evShellStop
	evFlip // a: kind. The enemy falls out of the picture.
	evSkipHop
	evEel
	evKettle  // a: direction. A mortar shoots.
	evSpanner // A Tinker or a Warden throws.
	evMagpie
	evBurrLand
	evEmber // An Ember jumps out of the bronze.
	evJelly

	// Castles.
	evRing      // a: direction, b: height 0 to 2. A ring of silence.
	evWardenHop // The Warden lands.
	evWardenHit // a: sparks that are left.
	evWardenFall
	evReveal     // The Hush is shown to be an empty bell.
	evLampsOut   // a: ticks.
	evLever      // The lever is pulled.
	evBridgeTile // A tile of the bridge at x, y falls.
	evSplash
	evBellFree  // a: world. The freed bell swings up and rings.
	evLoopRight // a: note. The soft bell of the right way.
	evLoopWrong // a: note. The muted one.
	evDoorNote  // a: note, 1 to 8.
	evLoopBack  // b: tiles by which the world was set back.

	// Flues, vines, springs, lifts, warps.
	evFlue   // a: 0 in, 1 out.
	evPuff   // A puff of soot at a flue.
	evVine   // A vine grows.
	evSpring // a: 1 for the high throw.
	evRopeBreak
	evLiftFall
	evWarp // a: world.

	// The end of a level and the timer.
	evHalfway
	evHurry     // 100 units of time are left.
	evRope      // a: points, b: height of the grip in units.
	evRopeBell  // a: grade of the grip, 0 to 4. The bell rings and the wave goes out.
	evTimePoint // a: units of time that were counted in this tick.
	evExtraBell // a: number of the extra ring, from 1.
	evWon

	// Screens. The world does not send these.
	evMenuMove
	evMenuChoose
	evPause

	eventCount
)

// event is something that happened in a tick.
type event struct {
	kind eventKind
	x, y int32 // Units.
	a, b int16
}
