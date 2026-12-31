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

// bonus is fast and happy, in C major.
func bonus() track {
	const (
		a    = "C F G C Am F G C"
		b    = "F G Em Am F D G G"
		skip = "R:2 F:2 O:2 F:2 R:2 F:2 O:2 F:2"
		beat = "k+h:2 h:2 s+h:2 h:2 k+h:2 h:2 s+h:2 h:2"
		gala = "k+h:2 o:2 s:2 k:2 k+h:2 o:2 s:2 s:1 s:1"
		fill = "k:2 s:2 k:2 s:2 s:1 s:1 m:1 m:1 t:2 c:2"
	)
	return track{
		name: "bonus", bpm: 168, isLoop: true,
		voices: [3]instrument{
			{duty: 0.25, volume: 0.28, attack: 0.003, decay: 0.08, sustain: 0.6, release: 0.04, gate: 0.75},
			{duty: 0.125, volume: 0.12, attack: 0.003, decay: 0.1, sustain: 0.3, release: 0.03, gate: 0.5},
			{volume: 0.45, attack: 0.003, decay: 0.08, sustain: 0.7, release: 0.02, gate: 0.65},
		},
		echo: 2, echoGain: 0.3,
		parts: map[string]part{
			"a": {
				"E5:2 G5:2 C6:2 G5:2 E5:2 G5:2 C6:4 | F5:2 A5:2 C6:2 A5:2 D6:2 C6:2 A5:4 | " +
					"G5:2 B5:2 D6:2 B5:2 G5:2 B5:2 D6:4 | E6:2 D6:2 C6:2 G5:2 C6:4 -:4 | " +
					"A5:2 C6:2 E6:2 C6:2 A5:2 B5:2 C6:4 | A5:2 F5:2 A5:2 C6:2 F6:4 E6:4 | " +
					"D6:2 B5:2 G5:2 B5:2 D6:2 E6:2 F6:4 | E6:4 C6:4 -:2 G5:2 C6:4",
				follow("-:2 T+F:2 -:2 T+F:2 -:2 T+F:2 -:2 T+F:2", 55, a),
				follow(skip, 36, a),
				join(times(7, beat), fill),
			},
			"b": {
				"A5:4 C6:4 A5:2 G5:2 F5:4 | B5:4 D6:4 B5:2 A5:2 G5:4 | G5:2 E5:2 G5:2 B5:2 E6:8 | " +
					"C6:2 B5:2 A5:2 E5:2 A5:8 | F5:2 A5:2 C6:2 F6:2 E6:2 D6:2 C6:4 | " +
					"F#5:2 A5:2 C6:2 D6:2 F#6:4 D6:4 | G6:2 F6:2 D6:2 B5:2 G5:2 B5:2 D6:4 | " +
					"G5:1 A5:1 B5:1 C6:1 D6:1 E6:1 F6:1 F#6:1 G6:4 -:4",
				follow("R:1 T:1 F:1 O:1 F:1 T:1 R:2 R:1 T:1 F:1 O:1 F:1 T:1 R:2", 55, b),
				follow("R:2 R:2 O:2 R:2 F:2 F:2 O:2 F:2", 36, b),
				join(times(7, gala), fill),
			},
		},
		order: []string{"a", "b"},
	}
}
