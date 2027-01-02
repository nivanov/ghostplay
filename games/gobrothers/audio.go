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

// audio plays the sounds of the game. The events say what happened, and the
// music follows the screens and levels. The sounds are connected later, so far
// there is only the silent version.
type audio interface {
	playEvents(events []event)
	startMusic(name string)
	setOn(on bool)
}

// silence is audio that plays nothing.
type silence struct{}

func (silence) playEvents([]event) {}
func (silence) startMusic(string)  {}
func (silence) setOn(bool)         {}

// musicFor returns the track of an area of a world.
func musicFor(world int, kind levelKind) string {
	switch kind {
	case kindCastle:
		return "castle"
	case kindWater:
		return "water"
	case kindUnderground:
		return "under"
	}
	switch world {
	case 3, 6, 7:
		return "night"
	case 8:
		return "silent"
	}
	return "surface"
}
