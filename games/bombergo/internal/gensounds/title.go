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

// theme is the main theme, 7 notes: E A B C G F E. The other tracks and the jingles quote it.
const theme = "E5:3 A4:3 B4:2 C5:4 G5:2 F5:2 | E5:12 -:4"

// themeMajor is the main theme in C major: G C D E B A G.
const themeMajor = "G5:3 C5:3 D5:2 E5:4 B5:2 A5:2 | G5:12 -:4"

// title starts with a burning fuse, plays the theme in A minor, then in C major, and leads back.
func title() track {
	const (
		a      = "Am F G E Am F Dm Am"
		b      = "C G Am F C G G C"
		c      = "F G E E"
		drive  = "R:2 R:2 O:2 R:2 F:2 R:2 O:2 F:2"
		bounce = "R:3 R:3 O:2 R:3 F:3 O:2"
		beat   = "k+h:2 h:2 s+h:2 h:2 k+h:2 k+h:2 s+h:2 h:2"
		fill   = "k+h:2 h:2 s+h:2 s:2 m:2 m:2 t:1 t:1 s:1 s:1"
		open   = "k+h:2 o:2 s+h:2 o:2 k+h:2 k+o:2 s+h:2 o:2"
	)
	return track{
		name: "title", bpm: 132, isLoop: true,
		voices: [3]instrument{
			{duty: 0.25, volume: 0.3, attack: 0.005, decay: 0.12, sustain: 0.7, release: 0.08, gate: 0.9, vibrato: 0.18},
			{duty: 0.125, volume: 0.13, attack: 0.005, decay: 0.2, sustain: 0.5, release: 0.05, gate: 0.85},
			{volume: 0.45, attack: 0.003, decay: 0.1, sustain: 0.8, release: 0.03, gate: 0.85},
		},
		echo: 3, echoGain: 0.35,
		parts: map[string]part{
			"fuse": {
				times(3, "-:16") + " | -:8 B4:4 D5:2 G#4:2",
				"-:16 | -:16 | A3+C4+E4:16 | G#3+B3+E4:16",
				times(2, "A2:4 -:12") + " | A2:4 -:4 A2:4 -:4 | E2:4 -:4 E2:2 E2:2 E2>E3:4",
				"f+h:8 f+h:4 f+h:4 | f+k:8 f+k:8 | f+k:4 f+k:4 f+k+h:4 f+k+h:4 | f+k:4 f+s:4 s:2 s:2 m:1 m:1 t:1 t:1",
			},
			"a": {
				join(theme, "D5:3 G4:3 A4:2 B4:4 F5:2 E5:2 | D5:4 E5:4 G#4:8",
					theme, "D5:3 F5:3 A5:2 F5:4 E5:4 | A5:12 -:4"),
				follow("R+T+F:6 R+T+F:6 R+T+F:4", 55, a),
				follow(drive, 36, a),
				join("c+k:2 h:2 s+h:2 h:2 k+h:2 k+h:2 s+h:2 h:2", times(6, beat), fill),
			},
			"b": {
				join(themeMajor, "C6:3 B5:3 A5:2 E5:8 | F5:3 A5:3 C6:2 A5:4 F5:4",
					themeMajor, "A5:3 F5:3 A5:2 B5:3 G5:3 D6:2 | C6:12 -:4"),
				follow("-:2 T+F:2 -:2 T+F:2 -:2 T+F:2 -:2 T+F:2", 55, b),
				follow(bounce, 36, b),
				join("c+k:2 o:2 s+h:2 o:2 k+h:2 k+o:2 s+h:2 o:2", times(6, open), fill),
			},
			"c": {
				"A5:4 F5:4 C5:8 | B5:4 G5:4 D5:8 | G#5:4 E5:4 B4:8 | E5:2 F5:2 E5:2 D5:2 E5:4 -:4",
				follow("R:2 T:2 F:2 O:2 F:2 T:2 F:2 O:2", 55, c),
				follow("R:4 R:4 F:4 O:4", 36, c),
				join(beat, beat, "f+k:4 f+s:4 f+k:4 f+s:4", "f+k:4 f:4 s:1 s:1 s:1 s:1 m:2 t:2"),
			},
		},
		order: []string{"fuse", "a", "b", "c"},
	}
}
