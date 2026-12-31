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

// world5 is uneasy, in C Phrygian, with a slow pulse. The main theme is heard in pieces:
// G C Db | Eb | Bb Ab G.
func world5() track {
	const (
		a     = "Cm Db Cm Db Cm Db Bbm Cm"
		b     = "Fm Db Bbm Db Fm Ab Db Cm"
		c     = "Cm Db Cm Db Ab Bbm Db Cm"
		heart = "k:3 k:5 k:3 k:5"
		creep = "k:3 k:5 k:3 k:1 h:4"
		roll  = "k:3 k:5 t:2 t:2 t:1 t:1 t:2"
	)
	return track{
		name: "world5", bpm: 100, isLoop: true,
		voices: [3]instrument{
			{duty: 0.125, volume: 0.27, attack: 0.03, decay: 0.3, sustain: 0.6, release: 0.3, gate: 0.95, vibrato: 0.3},
			{duty: 0.5, volume: 0.08, attack: 0.15, decay: 0.4, sustain: 0.6, release: 0.2, gate: 0.95},
			{volume: 0.48, attack: 0.01, decay: 0.3, sustain: 0.6, release: 0.1, gate: 0.85},
		},
		echo: 5, echoGain: 0.45,
		parts: map[string]part{
			"a": {
				"-:16 | -:8 Db5:4 -:4 | G5:3 C5:3 Db5:2 -:8 | -:16 | " +
					"-:4 Eb5:4 -:8 | Bb5:2 Ab5:2 G5:8 -:4 | F5:6 Db5:6 -:4 | C5:12 -:4",
				follow("R+F:8 R+T:8", 48, a),
				follow("R:3 R:5 R:3 R:3 N:2", 36, a),
				times(8, heart),
			},
			"b": {
				"Ab5:8 F5:8 | Db5:4 Ab4:4 Db5:8 | -:4 Bb5:2 Ab5:2 F5:8 | G5:3 -:1 Ab5:3 -:9 | " +
					"C5:3 F5:3 G5:2 Ab5:8 | Eb6:2 Db6:2 C6:8 -:4 | Ab5:4 F5:4 Db5:4 F5:4 | G5:16",
				follow("-:2 F:2 -:2 F:2 -:2 T:2 -:2 T:2", 48, b),
				follow("R:6 R:2 F:4 N:4", 36, b),
				join(times(7, creep), roll),
			},
			"c": {
				"G5:3 C5:3 Db5:2 Eb5:4 -:4 | -:8 Ab5:4 -:4 | -:4 Bb5:2 Ab5:2 G5:8 | -:16 | " +
					"Eb5:3 Ab4:3 Bb4:2 C5:8 | -:8 F5:4 -:4 | Ab5:2 G5:2 F5:4 Db5:8 | C5:12 -:4",
				follow("R+T+F:16", 48, c),
				follow("R:3 R:5 R:3 R:3 L:2", 36, c),
				join(times(6, heart), roll, heart),
			},
		},
		order: []string{"a", "b", "c"},
	}
}
