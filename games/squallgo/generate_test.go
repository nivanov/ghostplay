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
	"reflect"
	"testing"
)

func TestEndlessStagesPassTheChecks(t *testing.T) {
	bosses := map[bossKind]bool{}
	for seed := range uint64(20) {
		for d := 1; d <= 40; d++ {
			st, err := endlessStage(seed, d)
			if err != nil {
				t.Fatal(err)
			}
			again, _ := endlessStage(seed, d)
			if !reflect.DeepEqual(st, again) {
				t.Fatalf("seed %d, stage %d: not the same twice", seed, d)
			}
			kind := stageStorm
			if d%10 == 0 {
				kind = stageBoss
				bosses[st.boss] = true
			} else if d%5 == 0 {
				kind = stageCalm
			}
			if st.kind != kind || st.number != d || !st.endless || st.difficulty != min(12+d, 40) || st.region < 1 || st.region > 5 {
				t.Fatalf("seed %d, stage %d: %+v", seed, d, st)
			}
			if kind != stageStorm {
				continue
			}
			check, total := &stage{radiusY: st.radiusY}, 0
			for _, q := range st.squads {
				if _, err := check.addSquad(q); err != nil {
					t.Fatalf("seed %d, stage %d: %v", seed, d, err)
				}
				total += len(q.kinds)
			}
			if total < endlessMin || total > endlessMax {
				t.Fatalf("seed %d, stage %d: %d creatures", seed, d, total)
			}
		}
	}
	if len(bosses) != 5 {
		t.Errorf("only the bosses %v", bosses)
	}
}
