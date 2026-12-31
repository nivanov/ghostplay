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

// jingle is a short track that is played once. All jingles quote the main theme.
func jingle(name string, bpm float64, p part) track {
	return track{
		name: name, bpm: bpm, tail: 0.35,
		voices: [3]instrument{
			{duty: 0.25, volume: 0.3, attack: 0.004, decay: 0.12, sustain: 0.7, release: 0.2, gate: 0.92, vibrato: 0.2},
			{duty: 0.125, volume: 0.13, attack: 0.004, decay: 0.2, sustain: 0.5, release: 0.15, gate: 0.9},
			{volume: 0.45, attack: 0.003, decay: 0.1, sustain: 0.8, release: 0.1, gate: 0.9},
		},
		echo: 2, echoGain: 0.3,
		parts: map[string]part{"a": p},
		order: []string{"a"},
	}
}
