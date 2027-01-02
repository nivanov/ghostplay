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

import "testing"

func TestCalmAllSparksCanBeCaught(t *testing.T) {
	st, err := loadStage(3)
	if err != nil {
		t.Fatal(err)
	}
	w := newWorld(st, 1, skiffState{lives: 2, sparks: 5})
	var figures, perfect, ticks int
	for ; w.phase != phWon && ticks < 40*tickRate; ticks++ {
		// Go under the lowest spark.
		var in action
		low := fix(-1)
		for _, s := range w.sparks {
			if s.pos.y > low {
				low = s.pos.y
				d := s.pos.x - w.skiff.x
				in.dir = 0
				if absFix(d) > toFix(2) {
					in.dir = sideOf(d < 0)
				}
			}
		}
		for _, e := range w.tick(in) {
			switch e.kind {
			case evFigure:
				figures++
			case evPerfect:
				perfect++
			}
		}
	}
	// 40 sparks with 50 points times the figure, 5 figures and all of them.
	if w.caught != 40 || figures != 5 || w.figures != 5 || perfect != 1 || w.score != 8*50*15+5*figurePoints+perfectPoints {
		t.Errorf("caught %d, figures %d, score %d", w.caught, figures, w.score)
	}
	if w.phase != phWon || w.lives < 2 || w.carry().sparks != calmCarry {
		t.Errorf("phase %d after %d ticks, carry %+v", w.phase, ticks, w.carry())
	}
}
