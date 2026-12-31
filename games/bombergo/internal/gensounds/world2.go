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

// world2 is heavy, in D minor, with hammer blows on 2 and 4.
func world2() track {
	const (
		a      = "Dm Dm Bb A Dm Gm A A"
		b      = "Gm Dm Bb F Gm Dm E A"
		a2     = "Dm C Bb A Gm Dm A Dm"
		stomp  = "R:3 R:1 R:4 R:3 R:1 F:2 L:2"
		march  = "R:4 F:4 O:4 F:2 N:2"
		forge  = "k:2 k:2 x:4 k:2 k:2 x:4"
		dense  = "k:2 h:1 h:1 x:2 h:2 k:2 k:1 k:1 x:2 h:2"
		crush  = "k:2 k:2 x:4 t:2 t:2 x:2 t:1 t:1"
		chords = "R+T+F:4 -:4 R+T+F:4 -:4"
	)
	return track{
		name: "world2", bpm: 116, isLoop: true,
		voices: [3]instrument{
			{duty: 0.5, volume: 0.24, attack: 0.008, decay: 0.15, sustain: 0.75, release: 0.08, gate: 0.9, vibrato: 0.12},
			{duty: 0.25, volume: 0.11, attack: 0.005, decay: 0.25, sustain: 0.4, release: 0.05, gate: 0.8},
			{volume: 0.5, attack: 0.003, decay: 0.12, sustain: 0.8, release: 0.03, gate: 0.85},
		},
		echo: 4, echoGain: 0.25,
		parts: map[string]part{
			"a": {
				"D4:4 -:2 D4:2 F4:4 E4:4 | D4:6 C4:2 D4:8 | F4:4 -:2 F4:2 Bb4:4 A4:4 | C#4:4 E4:4 A4:8 | " +
					"D5:4 -:2 C5:2 A4:4 F4:4 | G4:6 A4:2 Bb4:4 D5:4 | C#5:4 A4:4 E4:4 G4:4 | F4:2 E4:2 C#4:4 A3:8",
				follow("-:8 R+T+F:4 -:4", 50, a),
				follow(stomp, 36, a),
				join(times(7, forge), crush),
			},
			"b": {
				"G4:2 A4:2 Bb4:4 D5:8 | A4:2 G4:2 F4:4 D4:8 | F4:2 G4:2 Bb4:4 F5:6 D5:2 | C5:4 A4:4 F4:8 | " +
					"Bb4:4 D5:4 G5:6 F5:2 | F5:4 D5:4 A4:8 | G#4:4 B4:4 D5:4 F5:4 | E5:8 C#5:4 A4:4",
				follow(chords, 50, b),
				follow(march, 36, b),
				join(times(3, dense), crush, times(3, dense), crush),
			},
			"a2": {
				"D5:4 -:2 D5:2 F5:4 E5:4 | E5:4 -:2 C5:2 G4:8 | D5:4 -:2 Bb4:2 F4:4 Bb4:4 | C#5:6 E5:2 A4:8 | " +
					"Bb4:2 D5:2 G5:4 F5:4 D5:4 | A4:2 D5:2 F5:4 E5:4 D5:4 | C#5:4 E5:4 A5:4 G5:4 | D5:12 -:4",
				follow("R:2 F:2 O:2 F:2 R:2 F:2 O:2 F:2", 50, a2),
				follow(stomp, 36, a2),
				join("c+k:2 k:2 x:4 k:2 k:2 x:4", times(6, forge), "k:2 k:2 x:4 t:1 t:1 t:1 t:1 x+c:4"),
			},
		},
		order: []string{"a", "b", "a2"},
	}
}
