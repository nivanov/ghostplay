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

import (
	"strconv"
	"strings"
)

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

// The motif of the game has 8 notes, one for each of the eight bells. As steps of a scale it is
//
//	bell    1  2  3  4  5  6  7  8
//	step    1  5  4  6  2  3  7  8
//
// that is a leap up, a step back, a third up, a drop to the second step, and then a climb over
// the seventh to the octave. In F major: F4 C5 Bb4 D5 G4 A4 E5 F5.
//
// How the tracks use it:
//
//	title     all 8 notes on bells in long values, then as the first 2 bars of the band theme
//	surface   all 8 as eighths in the first and fifth bar of each A part, in G Mixolydian
//	night     the A part of surface, moved to E Dorian, and the motif before its turn back
//	silent    single notes of surface in B minor
//	under     the bass riff: notes 1 to 4 and 1 again, then notes 5, 6, 7, 8 and 2
//	water     notes 1 to 3 in bar 1, and 4 in bar 2
//	castle    all 8 in half notes on a low bell
//	boss      all 8 backwards
//	comet     all 8 as sixteenths
//	ending    the bells come in one after the other, each adds its note
//	jingles   card has notes 1 to 4, rope notes 5 to 8, lost notes 4 and 5, over the motif
//	          backwards, hurry twice the whole motif, bell1 to bell8 the whole motif
var motif = [8]string{"F4", "C5", "Bb4", "D5", "G4", "A4", "E5", "F5"}

// The band theme of title and ending: 2 parts of 8 bars.
const (
	chordsA  = "F C Gm C F Bb C F"
	chordsA2 = "F C Dm Bb Gm C F C"

	themeStart = "F4:4 C5:4 Bb4:4 D5:4 | G4:4 A4:4 E5:4 F5:4 | "
	themeA     = themeStart +
		"D5:6 Bb4:2 G4:4 Bb4:4 | C5:6 E5:2 G5:8 | " +
		"A5:4 F5:4 C5:2 D5:2 F5:4 | Bb5:4 F5:4 D5:2 E5:2 F5:4 | " +
		"G5:2 F5:2 E5:2 D5:2 C5:4 E5:4 | F5:12 -:4"
	themeA2 = themeStart +
		"A5:6 F5:2 D5:4 A4:4 | Bb4:6 D5:2 F5:8 | " +
		"G5:4 D5:4 Bb4:2 C5:2 D5:4 | E5:4 G5:4 Bb5:4 G5:4 | " +
		"F5:4 C5:4 A4:4 F4:4 | C5:8 E5:4 G5:4"

	march = "k+h:2 h:2 h:2 h:2 s+h:2 h:2 h:2 h:2"
	roll  = "k+h:2 h:2 s:2 h:2 t:2 t:2 m:2 s:2"
)

// bandVoices are the instruments of the band theme.
func bandVoices() [percussion]instrument {
	return [percussion]instrument{
		lead:    {duty: 0.25, volume: 0.26, attack: 0.006, decay: 0.15, sustain: 0.65, release: 0.08, gate: 0.88, vibrato: 0.15},
		harmony: {duty: 0.5, volume: 0.09, attack: 0.006, decay: 0.2, sustain: 0.45, release: 0.06, gate: 0.85},
		bass:    {volume: 0.4, attack: 0.004, decay: 0.1, sustain: 0.75, release: 0.05, gate: 0.85},
		bell:    {volume: 0.3, ring: 2.6},
		extra1:  {volume: 0.18, ring: 3.5},
	}
}

// band returns a part of the theme. answer is the line of the bell.
func band(melody, chords, answer, beat string) part {
	return part{
		lead:       melody,
		harmony:    follow("R:4 T:4 F:4 T:4", 53, chords),
		bass:       follow("R:4 -:2 R:2 F:4 -:2 F:2", 36, chords),
		bell:       answer,
		percussion: join(times(7, beat), roll),
	}
}

// answerA rings in the long notes of themeA.
var answerA = join(times(3, "-:16"), "-:8 G4:2 A4:2 E5:4", "-:16", "-:16", "-:16", "-:8 C5:2 E5:2 F5:4")

func title() track {
	return track{
		name: "title", bpm: 100, beat: 4, bar: 16, key: fMajor, isLoop: true,
		voices: bandVoices(), echo: 3, echoGain: 0.3,
		parts: map[string]part{
			"bells": {
				bell: "F4:8 C5:8 | Bb4:8 D5:8 | G4:8 A4:8 | E5:8 F5:8 | " +
					"F4:4 C5:4 Bb4:4 D5:4 | G4:4 A4:4 E5:4 F5:4 | A4:8 F5:8 | G4:8 C5:4 E5:4",
				extra1: "F3:16 | Bb3:16 | C4:16 | F3:16 | Bb3:16 | C4:16 | F3:16 | C4:16",
				bass:   follow("R:16", 36, "F Bb C F Bb C F C"),
			},
			"a":  band(themeA, chordsA, answerA, march),
			"a2": band(themeA2, chordsA2, join(times(7, "-:16"), "-:16"), march),
		},
		order: []string{"bells", "a", "a2"},
	}
}

// ending lets the bells come in one after the other, each for 2 bars, and then plays the theme.
func ending() track {
	var single, chain []string
	for i, note := range motif {
		single = append(single, note+":16", "-:16")
		// All bells up to this one, in eighths.
		steps := []string{"-:16"}
		for _, n := range motif[:i+1] {
			steps = append(steps, n+":2")
		}
		if rest := 16 - 2*(i+1); rest > 0 {
			steps = append(steps, "-:"+strconv.Itoa(rest))
		}
		chain = append(chain, strings.Join(steps[:1], " "), strings.Join(steps[1:], " "))
	}
	again := join(times(3, "-:16"), "-:8 G4:2 A4:2 E5:4", "F4:8 C5:8", "Bb4:8 D5:8", "G4:8 A4:8", "E5:8 F5:8")
	last := band(themeA2, "F C Dm Bb Gm C F F", join(times(6, "-:16"), "F4:2 C5:2 Bb4:2 D5:2 G4:2 A4:2 E5:2 F5:2", "F4+A4+C5+F5:16"), march)
	// The last bar comes to rest on the tonic.
	last[lead] = strings.TrimSuffix(themeA2, "C5:8 E5:4 G5:4") + "F5:16"
	last[percussion] = join(times(7, march), "c+k:16")
	return track{
		name: "ending", bpm: 100, beat: 4, bar: 16, key: fMajor, tail: 0.1,
		voices: bandVoices(), echo: 3, echoGain: 0.3,
		parts: map[string]part{
			"bells": {
				bell:   join(single...),
				extra1: join(chain...),
				bass:   join(times(4, "F2:16"), times(4, "Bb2:16"), times(4, "G2:16"), times(2, "C2:16"), times(2, "C3:16")),
			},
			"a":  band(themeA, chordsA, answerA, march),
			"a2": band(themeA2, chordsA2, join(times(8, "-:16")), march),
			"a3": band(themeA, chordsA, again, "k+h:2 h:2 s:2 h:2 k+h:2 k:2 s:2 h:2"),
			"a4": last,
		},
		order: []string{"bells", "a", "a2", "a3", "a4"},
	}
}
