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

// tile is what fills a cell of an area.
type tile uint8

const (
	tileAir              tile = iota
	tileGround                // '#'
	tileStone                 // 'X'
	tileBrick                 // 'B'
	tilePlatform              // '=' platform, awning or bridge.
	tileIce                   // 'I'
	tileDrumChime             // '?'
	tileDrumPower             // 'P'
	tileBrickPower            // 'p'
	tileBrickMany             // 'm'
	tileBrickComet            // 's'
	tileBrickLife             // 'l'
	tileBrickVine             // 'v'
	tileHiddenLife            // 'h'
	tileHiddenChime           // 'i'
	tilePlain                 // A block that has given what was in it.
	tileRimLeft               // '['
	tileRimRight              // ']'
	tileFlueLeft              // '('
	tileFlueRight             // ')'
	tileLyingMouthTop         // From a "lying" line.
	tileLyingMouthBottom      // From a "lying" line.
	tileLyingBodyTop          // From a "lying" line.
	tileLyingBodyBottom       // From a "lying" line.
	tileBronze                // '^' molten bronze.
	tileRope                  // '|' bell rope.
	tileLever                 // '!'
	tileChime                 // 'o'
	tileVine                  // A grown vine. It is not solid.
	tileSpring                // 'y'
	tileMortar                // 'u' top of a mortar.
	tileMortarBase            // Below 'u', set by the parser.
	tileCount
)

// solid reports whether the tile stops bodies from all sides. Hidden blocks
// are not solid: only a head that comes from below hits them.
func (t tile) solid() bool {
	switch t {
	case tileAir, tileHiddenLife, tileHiddenChime, tileBronze, tileRope, tileLever, tileChime, tileVine:
		return false
	}
	return true
}

// hidden reports whether the tile is a hidden block.
func (t tile) hidden() bool { return t == tileHiddenLife || t == tileHiddenChime }

// bumps reports whether the tile moves when it is hit from below.
func (t tile) bumps() bool { return t == tileBrick || t.full() }

// full reports whether the tile holds something.
func (t tile) full() bool {
	switch t {
	case tileDrumChime, tileDrumPower, tileBrickPower, tileBrickMany, tileBrickComet,
		tileBrickLife, tileBrickVine, tileHiddenLife, tileHiddenChime:
		return true
	}
	return false
}
