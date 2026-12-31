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

// world3 is sparse, in E Dorian, with bells and a long echo.
func world3() track {
	const (
		a  = "Em A Em A Em A D Em"
		b  = "G A Bm F#m G D A A"
		a2 = "Em A Em A G D A Em"
	)
	bell := instrument{duty: 0.125, volume: 0.27, attack: 0.002, decay: 0.7, sustain: 0.12, release: 0.3, gate: 0.9}
	drip := instrument{duty: 0.5, volume: 0.09, attack: 0.002, decay: 0.25, sustain: 0.15, release: 0.15, gate: 0.6}
	deep := instrument{volume: 0.45, attack: 0.02, decay: 0.4, sustain: 0.6, release: 0.2, gate: 0.95}
	return track{
		name: "world3", bpm: 108, isLoop: true,
		voices: [3]instrument{bell, drip, deep},
		echo:   6, echoGain: 0.55,
		parts: map[string]part{
			"a": {
				"E5:4 -:4 B5:6 -:2 | A5:4 -:4 C#5:8 | -:4 G5:4 F#5:4 E5:4 | E5:12 -:4 | " +
					"B4:4 -:4 E5:4 G5:4 | C#6:6 B5:2 A5:8 | F#5:4 -:4 A5:4 D5:4 | E5:12 -:4",
				follow("-:4 F:2 -:6 O:2 -:2", 55, a),
				follow("R:8 -:4 F:4", 36, a),
				join(times(7, "k:8 h:4 -:4"), "k:8 h:4 m:2 t:2"),
			},
			"b": {
				"D5:4 G5:4 B5:8 | C#6:4 A5:4 E5:8 | D6:6 C#6:2 B5:8 | A5:4 F#5:4 C#5:8 | " +
					"B5:4 -:4 G5:4 D5:4 | F#5:4 -:4 A5:8 | E5:4 A5:4 C#6:8 | ~:8 -:8",
				follow("R:4 F:4 O:4 U:4", 55, b),
				follow("R:6 -:2 F:6 -:2", 36, b),
				join(times(7, "k:4 h:4 s:4 h:2 h:2"), "k:4 h:4 m:2 m:2 t:4"),
			},
			"a2": {
				"E5:2 -:2 B5:2 -:2 E6:8 | C#6:4 -:4 A5:8 | G5:2 -:2 B5:2 -:2 G5:4 F#5:4 | E5:4 C#5:4 A4:8 | " +
					"D5:4 G5:4 B5:4 D6:4 | A5:6 F#5:2 D5:8 | C#5:4 E5:4 A5:4 C#6:4 | B5:8 E5:4 -:4",
				follow("R:2 F:2 O:2 U:2 G:2 U:2 O:2 F:2", 55, a2),
				follow("R:8 -:4 F:2 O:2", 36, a2),
				join(times(7, "k:8 h:4 h:4"), "k:8 -:8"),
			},
		},
		order: []string{"a", "b", "a2"},
	}
}
