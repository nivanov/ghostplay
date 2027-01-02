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

import "strconv"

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

// jingle is a short track that is played once.
func jingle(name string, bpm, tail float64, p part) track {
	return track{
		name: name, bpm: bpm, beat: 4, bar: 16, key: fMajor, tail: tail,
		voices: [percussion]instrument{
			lead:    {duty: 0.25, volume: 0.17, attack: 0.004, decay: 0.12, sustain: 0.7, release: 0.15, gate: 0.9, vibrato: 0.2},
			harmony: {volume: 0.3, ring: 1.5},
			bass:    {volume: 0.35, attack: 0.003, decay: 0.1, sustain: 0.8, release: 0.08, gate: 0.9},
			bell:    {volume: 0.4, ring: 1.8},
			extra1:  {volume: 0.16, ring: 1},
			extra2:  {duty: 0.125, volume: 0.09, attack: 0.004, decay: 0.2, sustain: 0.5, release: 0.12, gate: 0.85},
			extra3:  {volume: 0.24, ring: 2},
		},
		parts: map[string]part{"a": p},
		order: []string{"a"},
	}
}

// card is played before a level.
func card() track {
	return jingle("card", 150, 0.5, part{
		bell: "F4:2 C5:2 Bb4:2 D5:10",
		bass: "F2:2 -:4 Bb2:10",
	})
}

// rope is played as the bell at the end of a level rings.
func rope() track {
	return jingle("rope", 140, 0.6, part{
		bell:       "G4:2 A4:2 E5:2 F5:10",
		harmony:    "E4:2 F4:2 C5:2 A4+C5:10",
		bass:       "C3:4 C3:2 F2:10",
		percussion: "t:2 t:2 m:2 c+k:10",
	})
}

// lost is played when a life is lost. It steps to the side and comes to rest.
func lost() track {
	return jingle("lost", 100, 0.5, part{
		bell:    "D5:3 G4:3 -:2 Bb4:2 A4:6",
		harmony: "-:8 D4:2 C4:6",
		bass:    "G2:8 Bb2:2 F2:6",
	})
}

// over is played after the last life: the motif backwards.
func over() track {
	return jingle("over", 80, 0.6, part{
		bell: "F5:2 E5:2 A4:2 G4:2 D5:2 Bb4:2 C5:2 F4:2",
		bass: "F2:4 C2:4 Bb1:4 F2:4",
	})
}

// hurry is played when the time is below 100.
func hurry() track {
	const twice = "F5:1 C6:1 Bb5:1 D6:1 G5:1 A5:1 E6:1 F6:1 F5:1 C6:1 Bb5:1 D6:1 G5:1 A5:1 E6:1 F6:1"
	return jingle("hurry", 192, 0.25, part{
		bell:       twice,
		percussion: "k+h:2 h:2 k+h:2 h:2 k+h:2 h:2 k+h:2 h:2",
	})
}

// bellVoices are the voices that the victory jingle gets, one for each freed bell.
var bellVoices = [8]struct {
	voice int
	text  string
}{
	{bell, "F4:2 C5:2 Bb4:2 D5:2 G4:2 A4:2 E5:2 F5:2"},
	{harmony, "D4:2 A4:2 G4:2 Bb4:2 E4:2 F4:2 C5:2 A4:2"},
	{bass, "F2:4 Bb2:4 C3:4 F2:4"},
	{percussion, "k:2 h:2 s:2 h:2 k:2 h:2 s:2 c:2"},
	{lead, "A4:4 Bb4:4 C5:4 A4:4"},
	{extra1, "-:1 F5:2 C6:2 Bb5:2 D6:2 G5:2 A5:2 E6:2 F6:1"},
	{extra2, "F4:1 A4:1 C5:1 F5:1 D4:1 F4:1 Bb4:1 D5:1 E4:1 G4:1 C5:1 E5:1 F4:1 A4:1 C5:1 F5:1"},
	{extra3, "F3:8 C4:4 F3:4"},
}

// bellJingle is the victory jingle after the Warden of world n, with n voices.
func bellJingle(n int) track {
	var p part
	for _, v := range bellVoices[:n] {
		p[v.voice] = v.text
	}
	return jingle("bell"+strconv.Itoa(n), 160, 0.45, p)
}
