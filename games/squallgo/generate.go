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

import (
	"fmt"
	"slices"
)

// The endless mode.

const (
	endlessMin, endlessMax = 14, 34 // Creatures of a storm.
	endlessCalmEvery       = 5
	endlessBossEvery       = 10
	endlessSquadGap        = 70 // Ticks between two squads, above squadApart.
)

// stormSquads returns the squads of all storms of the stage files.
func stormSquads() ([]squad, error) {
	var all []squad
	for n := 1; n <= 30; n++ {
		if n%3 == 0 {
			continue // A calm or a boss.
		}
		st, err := loadStage(n)
		if err != nil {
			return nil, err
		}
		all = append(all, st.squads...)
	}
	return all, nil
}

// endlessStage returns stage d, from 1, of the endless mode. It depends only on
// the seed and d.
func endlessStage(seed uint64, d int) (*stage, error) {
	if d < 1 {
		return nil, fmt.Errorf("no endless stage %d", d)
	}
	rng := seed ^ uint64(d)*0x9E3779B97F4A7C15
	random := func(n int) int { return int(nextRandom(&rng) % uint64(n)) }
	st := &stage{
		number: d, endless: true, difficulty: min(12+d, 40), region: 1 + (d-1)/6%5,
		turn: defaultTurn, radiusX: ringRadiusX, radiusY: ringRadiusY,
	}
	switch {
	case d%endlessBossEvery == 0:
		st.kind, st.boss = stageBoss, bossKind(1+random(int(bossEye)))
		st.name, st.region = bossNames[st.boss], int(st.boss)
		return st, nil
	case d%endlessCalmEvery == 0:
		st.kind, st.name = stageCalm, "Calm"
		return st, nil
	}
	pool, err := stormSquads()
	if err != nil {
		return nil, err
	}
	st.name, st.drift, st.crown = "Open Sea", eyeDrift, random(4) > 0
	want := endlessMin + random(endlessMax-endlessMin+1)
	var used [3]int
	total := 0
	for try := 0; total < want && try < 100; try++ {
		q := pool[random(len(pool))]
		if slices.Contains(q.kinds, murk) {
			q.ring = 2 // The only ring with room for a Murk.
		}
		n := min(len(q.kinds), ringSlots[q.ring]-used[q.ring], max(want-total, squadMin), endlessMax-total)
		if n < squadMin {
			continue
		}
		q.kinds = slices.Clone(q.kinds[:n])
		q.start, q.gap = len(st.squads)*endlessSquadGap, max(q.gap, 6)
		if _, err := st.addSquad(q); err != nil {
			return nil, fmt.Errorf("endless stage %d: %w", d, err)
		}
		used[q.ring] += n
		total += n
	}
	return st, nil
}
