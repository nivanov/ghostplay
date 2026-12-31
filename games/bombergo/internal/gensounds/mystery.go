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

// mystery is short and sparkling, in E major.
func mystery() track {
	const (
		chart = "E A E B C#m A B E"
		beat  = "k+h:2 h:1 h:1 o:2 h:2 k+h:2 h:1 h:1 o:2 h:2"
		fill  = "k+h:2 h:1 h:1 o:2 h:2 m:2 m:2 s:1 s:1 o:2"
	)
	return track{
		name: "mystery", bpm: 176, isLoop: true,
		voices: [3]instrument{
			{duty: 0.125, volume: 0.27, attack: 0.002, decay: 0.15, sustain: 0.4, release: 0.1, gate: 0.85},
			{duty: 0.25, volume: 0.11, attack: 0.002, decay: 0.06, sustain: 0.3, release: 0.03, gate: 0.7},
			{volume: 0.42, attack: 0.003, decay: 0.08, sustain: 0.6, release: 0.03, gate: 0.6},
		},
		echo: 3, echoGain: 0.45,
		parts: map[string]part{
			"a": {
				"E5:1 G#5:1 B5:1 E6:1 B5:2 G#5:2 E6:4 D#6:4 | C#6:1 A5:1 E5:1 A5:1 C#6:2 E6:2 A6:4 -:4 | " +
					"B5:2 E6:2 G#6:2 E6:2 F#6:2 E6:2 B5:4 | D#6:2 B5:2 F#5:2 B5:2 D#6:4 F#6:4 | " +
					"E6:2 C#6:2 G#5:2 C#6:2 E6:4 G#6:4 | A6:2 E6:2 C#6:2 E6:2 A5:4 C#6:4 | " +
					"B5:1 D#6:1 F#6:1 B6:1 A6:2 F#6:2 D#6:2 B5:2 F#5:4 | E6:2 B5:2 G#5:2 B5:2 E6:4 -:4",
				follow("O:1 F:1 T:1 R:1 O:1 F:1 T:1 R:1 U:1 O:1 F:1 T:1 U:1 O:1 F:1 T:1", 59, chart),
				follow("R:2 O:2 R:2 O:2 F:2 O:2 F:2 O:2", 36, chart),
				join(times(3, beat), fill, times(3, beat), fill),
			},
		},
		order: []string{"a"},
	}
}
