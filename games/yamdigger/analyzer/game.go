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

// Package analyzer finds out whether a map of Yam Digger can be won. It plays the map with the same keys as
// a user, one key for each tick at most, and with the real rules, guards and lava. It needs no terminal and
// no engine.
//
// The rules are in the main package of the game, which nobody can import. So the analyzer knows the game
// only as a [Game], and the test in the folder above connects the two.
package analyzer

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

// The size of a map in cells.
const (
	Width  = 50
	Height = 16
)

// Key is a key that the player can press.
type Key uint8

const (
	KeyNone Key = iota
	KeyLeft
	KeyRight
	KeyUp
	KeyDown
	KeyStop
	KeyShootLeft
	KeyShootRight
)

func (k Key) String() string {
	return [...]string{"none", "left", "right", "up", "down", "stop", "shoot left", "shoot right"}[k]
}

// Cell is what the player sees in a cell of the map.
type Cell uint8

const (
	Empty Cell = iota // Also a hole and an open door.
	Solid
	Brick
	Floor
	LadderLeft
	LadderRight
	Yam
	Lava
)

// holds reports whether an actor can stand on c.
func (c Cell) holds() bool { return c >= Solid && c <= LadderRight }

// isLadder reports whether c is a half of a ladder.
func (c Cell) isLadder() bool { return c == LadderLeft || c == LadderRight }

// Grid has the cells of a map, as [x][y].
type Grid [Width][Height]Cell

// Point is the place of an actor: the left one of its two cells.
type Point struct{ X, Y int }

// Status is the short form of a [View].
type Status struct {
	Ticks   int // Since the start of the level.
	Won     bool
	Lost    bool
	CanMove bool // Whether a key starts a new move now. It is false between two cells and in a fall.
}

// View is what the player sees.
type View struct {
	Status
	Grid                        Grid
	YamsLeft                    int // Yams that still have to go until the door opens.
	Player                      Point
	CanShootLeft, CanShootRight bool // Whether a shot in the direction can start.
	WantsMove                   Key  // The direction key that is still active, or KeyNone.
	Guards                      [2]Point
	Holes                       []Hole // In any order.
}

// Hole is a brick that was shot.
type Hole struct {
	Point
	Left int // Ticks until it closes.
}

// Game is a level that is being played.
type Game interface {
	// Press runs one tick, in which the player presses the key.
	Press(k Key)
	// Status is faster than Look.
	Status() Status
	// Look sets all fields of v.
	Look(v *View)
	// Clone returns a copy that goes on in the same way for the same keys.
	Clone() Game
	// Set makes the game a copy of from, which has the same type.
	Set(from Game)
}

// Level is a map that can be played.
type Level struct {
	Name string
	Door Point
	// Guards are the places where the guards start, also after a rebirth.
	Guards [2]Point
	// Start returns the level at its start. The same seed always gives the same game.
	Start func(seed uint64) Game
}
