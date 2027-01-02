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

// brain is what a creature needs for its path and its dive. Only the rules use it.
type brain struct{}

// stage is a stage that was read from its file, or made for the endless mode.
type stage struct {
	number     int // 1 to 30, or the number of the endless stage.
	endless    bool
	kind       stageKind
	boss       bossKind
	region     int // 1 to 5, for colors and music.
	difficulty int // s in the formulas of the rules.
	name, hint string
}

// world is one try of a stage.
type world struct {
	st    *stage
	time  int // Ticks since the start.
	phase phase
	timer int // Ticks in the phase.

	skiff      skiff
	lives      int
	score      int
	overloaded bool

	shots      []shot // Of the skiff.
	enemyShots []shot
	hail       []hailstone
	sparks     []spark
	creatures  []creature
	fogs       []fogBank
	bolt       *boltRun // Nil without a bolt.

	eye     vec    // Center of the storm.
	rings   [3]fix // Radius x. 0 for a ring without slots.
	ringsY  [3]fix
	turned  [3]int32 // Angle of the first slot of each ring, in 1/65536 of a turn.
	still   int      // Ticks that the rings still stand still, after a Stormcrown.
	crownUp int      // Points of the Stormcrown that are lit, 0 to 5.

	boss      bossKind // bossNone if it is not a boss stage.
	health    [2]int   // The second one is for Coda.
	healthAll [2]int
	bossPhase int // 1 or 2.
	parts     []bossPart
	threats   []threat

	caught, figures int // For calms.
}

// newWorld returns the start of a stage. The same stage, seed and actions always have the same result.
func newWorld(st *stage, seed uint64, carry skiffState) *world { return &world{st: st} }

// tick moves the world forward. The events are valid until the next tick.
func (w *world) tick(in action) []event { return nil }

// clone returns an independent copy, for the bot. Its random numbers start from seed.
func (w *world) clone(seed uint64) *world { c := *w; return &c }

// carry returns what the skiff takes to the next stage.
func (w *world) carry() skiffState { return skiffState{} }

// loadStage returns stage 1 to 30. An error is a mistake in an embedded file.
func loadStage(n int) (*stage, error) { return &stage{number: n, region: (n-1)/6 + 1}, nil }

// endlessStage returns stage d, from 1, of the endless mode.
func endlessStage(seed uint64, d int) (*stage, error) { return &stage{number: d, endless: true}, nil }
