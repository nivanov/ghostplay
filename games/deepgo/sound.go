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

// The music that is not of a region. Regions are 1 to 4.
const (
	musicNone  = 0
	musicTitle = 5
	musicWin   = 6
	musicLost  = 7
)

// sounds is what the scenes need to make sound.
type sounds interface {
	// play starts the sounds of the events of one tick. balance returns where a cell is, from -0.7 on the
	// left of the screen to 0.7 on the right.
	play(events []event, balance func(pos) float32)
	music(track int) // Starts a track, or goes on if it plays. musicNone stops.
	angry(on bool)   // The music of a region is faster during the anger.
	pause(on bool)   // Holds the sounds that go on for a while, and the music.
	toggle()         // Turns all sound on or off.
	isOn() bool
}

// silence is sound without a sound.
type silence struct{ isOff bool }

func (s *silence) play([]event, func(pos) float32) {}
func (s *silence) music(int)                       {}
func (s *silence) angry(bool)                      {}
func (s *silence) pause(bool)                      {}
func (s *silence) toggle()                         { s.isOff = !s.isOff }
func (s *silence) isOn() bool                      { return !s.isOff }
