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

// boss drives in C minor with a chromatic bass. The main theme is in the middle.
func boss() track {
	const (
		riff   = "Cm Cm Ab G Cm Cm Db G"
		middle = "Cm Ab Bb G Cm Ab G Cm"
		climb  = "Fm Fm Eb Eb Db Db G G"
		chrom  = "R:2 R:2 O:2 R:2 N:2 R:2 L:2 R:2"
		run    = "R:2 O:2 L:2 O:2 R:2 O:2 N:2 O:2"
		beat   = "k+h:2 h:2 s+h:2 k:2 k+h:2 k:2 s+h:2 h:2"
		double = "k+h:2 s:2 k+h:2 s:2 k+h:2 s:2 k+h:2 s:1 s:1"
		fill   = "k+h:2 h:2 s+h:2 k:2 s:1 s:1 m:1 m:1 t:1 t:1 t+k:2"
	)
	return track{
		name: "boss", bpm: 160, isLoop: true,
		voices: [3]instrument{
			{duty: 0.25, volume: 0.29, attack: 0.003, decay: 0.1, sustain: 0.7, release: 0.05, gate: 0.85, vibrato: 0.2},
			{duty: 0.5, volume: 0.11, attack: 0.003, decay: 0.1, sustain: 0.4, release: 0.03, gate: 0.7},
			{volume: 0.48, attack: 0.003, decay: 0.08, sustain: 0.8, release: 0.02, gate: 0.8},
		},
		echo: 3, echoGain: 0.3,
		parts: map[string]part{
			"riff": {
				"C5:1 C5:1 Eb5:2 C5:2 F#5:2 G5:2 F#5:2 Eb5:2 C5:2 | -:2 G4:2 Bb4:2 B4:2 C5:8 | " +
					"Ab5:2 G5:2 Eb5:2 C5:2 Ab4:4 C5:4 | B4:2 D5:2 F5:2 Ab5:2 G5:8 | " +
					"C5:1 C5:1 Eb5:2 C5:2 F#5:2 G5:2 F#5:2 G5:2 C6:2 | -:2 Bb5:2 A5:2 Ab5:2 G5:8 | " +
					"Db5:2 F5:2 Ab5:2 Db6:2 C6:4 Ab5:4 | G5:2 F5:2 D5:2 B4:2 G4:4 G4>G5:4",
				follow("R+T+F:2 -:2 R+T+F:2 -:2 -:2 R+T+F:2 -:4", 55, riff),
				follow(chrom, 36, riff),
				join("c+k+h:2 h:2 s+h:2 k:2 k+h:2 k:2 s+h:2 h:2", times(6, beat), fill),
			},
			"theme": {
				"G5:3 C5:3 D5:2 Eb5:4 Bb5:2 Ab5:2 | G5:12 -:4 | F5:3 Bb4:3 C5:2 D5:4 Ab5:2 G5:2 | F5:4 G5:4 B4:8 | " +
					"G5:3 C5:3 D5:2 Eb5:4 Bb5:2 Ab5:2 | G5:8 C6:8 | B5:3 G5:3 D5:2 F5:4 D5:4 | C5:12 -:4",
				follow("R:1 T:1 F:1 O:1 R:1 T:1 F:1 O:1 R:1 T:1 F:1 O:1 R:1 T:1 F:1 O:1", 55, middle),
				follow(run, 36, middle),
				join("c+k+h:2 h:2 s+h:2 k:2 k+h:2 k:2 s+h:2 h:2", times(6, beat), fill),
			},
			"climb": {
				"F5:2 G5:2 Ab5:4 F5:2 G5:2 Ab5:2 C6:2 | B5:2 C6:2 Ab5:4 F5:8 | " +
					"Eb5:2 F5:2 G5:4 Eb5:2 F5:2 G5:2 Bb5:2 | A5:2 Bb5:2 G5:4 Eb5:8 | " +
					"Db5:2 Eb5:2 F5:4 Ab5:2 F5:2 Db6:4 | C6:2 Db6:2 Ab5:4 F5:4 Ab5:4 | " +
					"G5:1 Ab5:1 G5:2 B5:2 D6:2 G5:1 Ab5:1 G5:2 F5:4 | D5:2 Eb5:2 F5:2 F#5:2 G5:2 Ab5:2 A5:2 B5:2",
				follow("-:2 T+F:2 -:2 T+F:2 -:2 T+F:2 -:2 T+F:2", 55, climb),
				follow(chrom, 36, climb),
				join(times(3, double), fill, times(3, double), "s:1 s:1 s:1 s:1 m:1 m:1 m:1 m:1 t:1 t:1 t:1 t:1 s:1 s:1 s:1 s:1"),
			},
		},
		order: []string{"riff", "theme", "climb"},
	}
}
