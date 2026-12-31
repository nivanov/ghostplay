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

// ending plays the main theme slowly with a soft accompaniment, builds up, and then plays it
// with the whole band.
func ending() track {
	const (
		a    = "C Em C G Am G G C"
		b    = "F G Em Am F G Am G"
		c    = "C G Am G C Em G C"
		beat = "k+h:2 h:2 s+h:2 h:2 k+h:2 k+h:2 s+h:2 h:2"
		fill = "k+h:2 h:2 s+h:2 s:2 m:2 m:2 t:1 t:1 s:1 s:1"
		soft = "k:4 h:4 h:4 h:4"
	)
	singing := [3]instrument{
		{duty: 0.5, volume: 0.24, attack: 0.03, decay: 0.4, sustain: 0.7, release: 0.3, gate: 0.97, vibrato: 0.2},
		{duty: 0.125, volume: 0.1, attack: 0.02, decay: 0.3, sustain: 0.4, release: 0.2, gate: 0.9},
		{volume: 0.36, attack: 0.02, decay: 0.3, sustain: 0.8, release: 0.1, gate: 0.95},
	}
	full := [3]instrument{
		{duty: 0.25, volume: 0.34, attack: 0.005, decay: 0.15, sustain: 0.75, release: 0.15, gate: 0.93, vibrato: 0.2},
		{duty: 0.5, volume: 0.15, attack: 0.005, decay: 0.2, sustain: 0.5, release: 0.08, gate: 0.85},
		{volume: 0.48, attack: 0.003, decay: 0.1, sustain: 0.8, release: 0.05, gate: 0.85},
	}
	return track{
		name: "ending", bpm: 96,
		voices: singing, other: map[string][3]instrument{"c": full},
		echo: 3, echoGain: 0.35,
		parts: map[string]part{
			"a": {
				"G5:6 C5:6 D5:4 | E5:8 B5:4 A5:4 | G5:16 | ~:8 -:8 | " +
					"C6:6 E5:6 F5:4 | G5:8 D6:4 C6:4 | B5:12 A5:4 | G5:16",
				follow("R:4 T:4 F:4 T:4", 55, a),
				follow("R:16", 36, a),
				times(8, "-:16"),
			},
			"b": {
				"A5:4 C6:4 F5:8 | B5:4 D6:4 G5:8 | G5:4 B5:4 E6:8 | C6:6 B5:2 A5:8 | " +
					"F5:2 G5:2 A5:4 C6:8 | G5:2 A5:2 B5:4 D6:8 | E6:4 D6:4 C6:4 A5:4 | B5:8 D6:4 G5:4",
				follow("R:2 T:2 F:2 O:2 F:2 T:2 F:2 O:2", 55, b),
				follow("R:8 F:4 O:4", 36, b),
				join(times(6, soft), "k:4 s:4 k:4 s:4", "s:2 s:2 s:2 s:2 s:1 s:1 s:1 s:1 m:1 m:1 t:1 t:1"),
			},
			"c": {
				join(themeMajor, "A5:3 C5:3 D5:2 E5:4 C6:2 B5:2 | A5:4 B5:4 D6:8", "G5:3 C5:3 D5:2 E5:4 B5:2 A5:2",
					"G5:8 E6:8 | D6:3 B5:3 G5:2 B5:4 D6:4 | C6:16"),
				follow("-:2 T+F:2 -:2 T+F:2 -:2 T+F:2 -:2 T+F:2", 55, "C G Am G C Em G") + " | E4+G4+C5:16",
				follow("R:2 R:2 O:2 R:2 F:2 R:2 O:2 F:2", 36, "C G Am G C Em G") + " | C2:16",
				join("c+k+h:2 h:2 s+h:2 h:2 k+h:2 k+h:2 s+h:2 h:2", times(5, beat), fill, "c+k:16"),
			},
		},
		order: []string{"a", "b", "c"},
	}
}
