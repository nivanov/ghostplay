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

// world1 is light and playful, in G major with a bouncing bass.
func world1() track {
	const (
		a    = "G C D G Em C A D"
		b    = "C D Bm Em C G Am D"
		a2   = "G C D G Em C D G"
		hop  = "R:2 -:2 O:2 -:2 F:2 -:2 O:2 F:2"
		walk = "R:2 T:2 F:2 O:2 G:2 O:2 F:2 T:2"
		beat = "k+h:2 h:2 s:2 h:2 k+h:2 k:2 s:2 h:2"
		fill = "k+h:2 h:2 s:2 h:2 m:2 m:1 m:1 t:2 s:2"
		ride = "k+h:2 o:2 s+h:2 h:2 k+h:2 o:2 s+h:2 h:1 h:1"
	)
	return track{
		name: "world1", bpm: 124, isLoop: true,
		voices: [3]instrument{
			{duty: 0.25, volume: 0.3, attack: 0.004, decay: 0.1, sustain: 0.6, release: 0.05, gate: 0.75, vibrato: 0.15},
			{duty: 0.5, volume: 0.11, attack: 0.004, decay: 0.12, sustain: 0.3, release: 0.04, gate: 0.6},
			{volume: 0.45, attack: 0.003, decay: 0.08, sustain: 0.7, release: 0.03, gate: 0.7},
		},
		echo: 3, echoGain: 0.3,
		parts: map[string]part{
			"a": {
				"B4:2 D5:2 G5:2 -:2 F#5:1 E5:1 D5:2 B4:4 | C5:2 E5:2 G5:4 E5:2 C5:2 -:4 | " +
					"D5:2 F#5:2 A5:2 -:2 G5:1 F#5:1 E5:2 D5:4 | G5:4 D5:2 B4:2 G4:4 -:4 | " +
					"E5:2 G5:2 B5:2 -:2 A5:2 G5:2 E5:4 | C5:2 E5:2 G5:2 A5:2 G5:4 E5:4 | " +
					"C#5:2 E5:2 G5:2 -:2 A5:2 G5:2 E5:4 | F#5:4 D5:4 A4:2 B4:2 C5:2 D5:2",
				follow("-:2 T+F:2 -:2 T+F:2 -:2 T+F:2 -:2 T+F:2", 55, a),
				follow(hop, 36, a),
				join(times(7, beat), fill),
			},
			"b": {
				"E5:4 G5:2 E5:2 C6:6 B5:2 | A5:4 F#5:2 D5:2 A5:8 | B5:2 A5:2 F#5:4 D5:4 F#5:4 | G5:6 F#5:2 E5:8 | " +
					"E5:2 F#5:2 G5:2 E5:2 C5:4 E5:4 | D5:2 E5:2 G5:2 D5:2 B4:4 D5:4 | " +
					"C5:2 E5:2 A5:2 C6:2 B5:4 A5:4 | D6:4 C6:2 A5:2 F#5:2 E5:2 D5:4",
				follow("R+T+F:6 -:2 R+T+F:6 -:2", 55, b),
				follow(walk, 36, b),
				join(times(7, ride), fill),
			},
			"a2": {
				"B4:1 C5:1 D5:2 G5:2 B5:2 A5:1 G5:1 F#5:2 D5:4 | C5:1 D5:1 E5:2 G5:2 C6:2 B5:2 G5:2 E5:4 | " +
					"D5:1 E5:1 F#5:2 A5:2 D6:2 C6:1 B5:1 A5:2 F#5:4 | G5:2 B5:2 G5:2 D5:2 G5:4 -:4 | " +
					"E5:2 G5:2 B5:2 E6:2 D6:2 B5:2 G5:4 | C6:2 B5:2 A5:2 G5:2 E5:4 G5:4 | " +
					"A5:2 B5:2 C6:2 A5:2 F#5:2 A5:2 D6:4 | B5:2 -:2 G5:2 -:2 G4:2 B4:2 D5:2 -:2",
				follow("R:2 F:2 T:2 F:2 R:2 F:2 T:2 F:2", 55, a2),
				follow(hop, 36, a2),
				join("c+k:2 h:2 s:2 h:2 k+h:2 k:2 s:2 h:2", times(6, beat), "k+h:2 h:2 s:2 h:2 k:2 s:1 s:1 s:2 o:2"),
			},
		},
		order: []string{"a", "b", "a2"},
	}
}
