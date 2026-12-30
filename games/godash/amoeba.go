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

// amoebaState is the state of all amoeba in a cave.
type amoebaState uint8

const (
	amoebaAsleep amoebaState = iota // It has never had a cell where it could grow.
	amoebaAwake
	amoebaBig      // It turns into boulders.
	amoebaEnclosed // It turns into diamonds.
)

// The chances that a cell of amoeba grows in a tick, in a million.
const (
	amoebaSlow = 31_250
	amoebaFast = 250_000
)

// growAmoeba handles one cell of amoeba.
func (w *world) growAmoeba(i int) {
	w.amoebaCount++
	switch w.amoeba {
	case amoebaBig:
		w.put(i, elBoulder)
		return
	case amoebaEnclosed:
		w.put(i, elDiamond)
		return
	}
	dirs := [...]direction{dirUp, dirDown, dirLeft, dirRight}
	if !w.amoebaIsFree {
		for _, dir := range dirs {
			if w.at(i + dir.step()).has(propAmoebaFood) {
				w.amoebaIsFree = true
				w.amoeba = amoebaAwake
				break
			}
		}
	}
	if w.amoeba != amoebaAwake {
		return
	}
	chance := uint32(amoebaSlow)
	if w.amoebaIsFast {
		chance = amoebaFast
	}
	if !w.rand.chance(chance) {
		return
	}
	dir := dirs[w.rand.intn(4)]
	if to := i + dir.step(); w.at(to).has(propAmoebaFood) {
		w.put(to, elAmoeba)
		w.moved[wrap(to)] = dir
		w.emit(evAmoebaGrow, to, 0)
	}
}

// finishAmoeba decides after a scan what the amoeba does in the next tick.
func (w *world) finishAmoeba() {
	old := w.amoeba
	if w.amoeba == amoebaAwake {
		if w.amoebaCount >= w.cave.amoebaThreshold[w.level] {
			w.amoeba = amoebaBig
		}
		if !w.amoebaIsFree {
			w.amoeba = amoebaEnclosed
		}
	}
	if w.cave.magicStopsAmoeba && w.magic == magicActive {
		w.amoeba = amoebaEnclosed
	}
	if w.amoeba == old || w.amoebaCount == 0 {
		return
	}
	for i, e := range w.cells {
		if e == elAmoeba {
			switch w.amoeba {
			case amoebaBig:
				w.emit(evAmoebaBig, i, w.amoebaCount)
			case amoebaEnclosed:
				w.emit(evAmoebaEnclosed, i, w.amoebaCount)
			}
			return
		}
	}
}
