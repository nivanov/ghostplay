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

// world4 is synthwave in F# minor, with arpeggios in sixteenths.
func world4() track {
	const (
		a     = "F#m D A E F#m D A E"
		b     = "Bm D F#m E Bm D C# C#"
		a2    = "F#m D A E F#m D E F#m"
		up    = "R:1 T:1 F:1 O:1 U:1 O:1 F:1 T:1 R:1 T:1 F:1 O:1 U:1 O:1 F:1 T:1"
		cross = "R:1 F:1 O:1 F:1 T:1 F:1 U:1 F:1 R:1 F:1 O:1 F:1 T:1 F:1 G:1 F:1"
		pump  = "R:2 R:2 O:2 R:2 R:2 R:2 O:2 R:2"
		gallo = "R:2 R:1 R:1 O:2 R:2 R:2 R:1 R:1 O:2 F:2"
		floor = "k+h:2 o:2 k+s+h:2 o:2 k+h:2 o:2 k+s+h:2 o:2"
		tight = "k+h:1 h:1 h:1 h:1 k+s:1 h:1 h:1 h:1 k+h:1 h:1 k:1 h:1 k+s:1 h:1 h:1 h:1"
		fill  = "k+h:2 o:2 k+s:2 o:2 m:1 m:1 m:1 m:1 t:1 t:1 s:1 s:1"
	)
	return track{
		name: "world4", bpm: 140, isLoop: true,
		voices: [3]instrument{
			{duty: 0.25, volume: 0.27, attack: 0.02, decay: 0.2, sustain: 0.75, release: 0.15, gate: 0.95, vibrato: 0.2},
			{duty: 0.125, volume: 0.12, attack: 0.002, decay: 0.08, sustain: 0.3, release: 0.02, gate: 0.8},
			{volume: 0.45, attack: 0.003, decay: 0.08, sustain: 0.7, release: 0.02, gate: 0.7},
		},
		echo: 3, echoGain: 0.4,
		parts: map[string]part{
			"a": {
				"C#5:6 F#5:6 E5:4 | D5:6 F#5:6 A5:4 | E5:6 C#5:6 A4:4 | B4:8 G#5:4 F#5:2 E5:2 | " +
					"C#5:6 F#5:6 A5:4 | B5:6 A5:6 F#5:4 | A5:4 G#5:4 E5:4 C#5:4 | B4:12 -:4",
				follow(up, 54, a),
				follow(pump, 36, a),
				join(times(7, floor), fill),
			},
			"b": {
				"D5:4 F#5:4 B5:6 A5:2 | A5:8 F#5:8 | C#6:6 B5:2 A5:4 F#5:4 | G#5:8 E5:8 | " +
					"F#5:2 B5:2 D6:4 C#6:4 B5:4 | A5:6 D6:2 F#6:8 | F5:4 G#5:4 C#6:4 B5:4 | G#5:2 F5:2 G#5:2 B5:2 C#6:8",
				follow(cross, 54, b),
				follow(gallo, 36, b),
				join("c+"+tight, times(6, tight), fill),
			},
			"a2": {
				"F#5:2 C#5:2 F#5:2 A5:2 C#6:4 B5:4 | A5:2 F#5:2 D5:2 F#5:2 A5:4 D6:4 | " +
					"C#6:2 A5:2 E5:2 A5:2 C#6:4 E6:4 | B5:4 G#5:4 E5:4 G#5:4 | " +
					"C#6:6 A5:6 F#5:4 | D6:6 C#6:6 A5:4 | B5:4 G#5:4 E5:4 B5:4 | F#5:12 -:4",
				follow(up, 54, a2),
				follow(pump, 36, a2),
				join("c+"+floor, times(6, floor), fill),
			},
		},
		order: []string{"a", "b", "a2"},
	}
}
