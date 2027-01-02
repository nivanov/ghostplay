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

import "strings"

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

// The folk dance of surface, in G Mixolydian: AABA, 8 bars each. All notes sit on the beats or
// move in straight eighths, so nothing is syncopated.
const (
	danceChordsA = "G C G F G C F G"
	danceChordsB = "Dm Dm C C Dm Em F F"

	danceMotif = "G4:2 D5:2 C5:2 E5:2 A4:2 B4:2 F5:2 G5:2"
	danceStart = danceMotif + " | E5:4 C5:2 E5:2 G5:4 E5:4 | D5:2 B4:2 D5:2 G5:2 D5:4 B4:4 | " +
		"C5:2 A4:2 C5:2 F5:2 C5:4 A4:4 | " + danceMotif + " | A5:2 G5:2 E5:2 C5:2 E5:4 G5:4 | " +
		"F5:2 E5:2 D5:2 C5:2 A4:2 C5:2 F5:4 | "
	danceA = danceStart + "D5:2 B4:2 A4:2 B4:2 G4:4 -:4"
	// The last A leads back to the start.
	danceA3 = danceStart + "D5:2 B4:2 A4:2 B4:2 G4:4 D5:2 F5:2"
	danceB  = "A5:4 F5:4 D5:2 E5:2 F5:4 | D5:2 F5:2 A5:2 F5:2 D5:4 A4:4 | " +
		"G5:4 E5:4 C5:2 D5:2 E5:4 | C5:2 E5:2 G5:2 E5:2 C5:4 G4:4 | " +
		"D5:2 E5:2 F5:2 D5:2 A5:4 F5:4 | E5:2 F5:2 G5:2 E5:2 B5:4 G5:4 | " +
		"F5:2 G5:2 A5:2 F5:2 C6:4 A5:4 | F5:4 E5:4 D5:2 C5:2 B4:2 A4:2"

	// The bass hops up on each off-beat.
	hop   = "R:2 O:2 F:2 O:2 R:2 O:2 F:2 O:2"
	stabs = "-:2 T+F:2 -:2 T+F:2 -:2 T+F:2 -:2 T+F:2"
	jig   = "k:2 h:2 s:2 h:2 k:2 h:2 s:2 h:2"
	turn  = "k:2 h:2 s:2 h:2 t:2 t:2 m:2 s:2"
)

func dance(melody, second, chords string) part {
	return part{
		lead:       melody,
		harmony:    second,
		bass:       follow(hop, 36, chords),
		percussion: join(times(7, jig), turn),
	}
}

func surface() track {
	// In the second A, a bell answers at the ends of the phrases.
	answer := dance(danceA, follow(stabs, 55, danceChordsA), danceChordsA)
	answer[bell] = join("-:16", "-:16", "-:16", "-:8 F5:2 C5:2 A4:4", "-:16", "-:16", "-:16", "-:8 G5:2 D5:2 G4:4")
	return track{
		name: "surface", bpm: 168, beat: 4, bar: 16, key: gMixolydian, isLoop: true,
		voices: [percussion]instrument{
			lead:    {duty: 0.25, volume: 0.27, attack: 0.004, decay: 0.1, sustain: 0.6, release: 0.04, gate: 0.78, vibrato: 0.12},
			harmony: {duty: 0.5, volume: 0.09, attack: 0.004, decay: 0.1, sustain: 0.35, release: 0.03, gate: 0.6},
			bass:    {volume: 0.42, attack: 0.003, decay: 0.07, sustain: 0.7, release: 0.02, gate: 0.65},
			bell:    {volume: 0.22, ring: 1.4},
		},
		echo: 2, echoGain: 0.25,
		parts: map[string]part{
			"a":  dance(danceA, follow(stabs, 55, danceChordsA), danceChordsA),
			"a2": answer,
			"b":  dance(danceB, follow("T:8 F:8", 55, danceChordsB), danceChordsB),
			"a3": dance(danceA3, follow(stabs, 55, danceChordsA), danceChordsA),
		},
		order: []string{"a", "a2", "b", "a3"},
	}
}

// The dance in the dark, in E Dorian: ABAC. A is the A of surface a third lower.
const (
	nightChordsA = "Em A Em D Em A D Em"
	nightChordsB = "Bm Bm A A G G D Bm"
	nightChordsC = "Em D A Em G A Bm D"

	nightB = "B4:4 D5:4 F#5:6 E5:2 | D5:2 C#5:2 B4:4 F#4:8 | A4:4 C#5:4 E5:6 D5:2 | C#5:2 B4:2 A4:4 E4:8 | " +
		"G4:2 B4:2 D5:4 G5:4 D5:4 | E5:2 D5:2 B4:4 G4:4 B4:4 | A4:2 D5:2 F#5:4 E5:4 D5:4 | B4:4 C#5:4 D5:4 F#5:4"
	nightC = "E5:2 B4:2 E5:2 G5:2 F#5:4 E5:4 | D5:2 A4:2 D5:2 F#5:2 A5:4 F#5:4 | " +
		"E5:2 C#5:2 A4:2 C#5:2 E5:4 A5:4 | G5:4 E5:4 B4:8 | " +
		"G5:2 F#5:2 D5:2 B4:2 G4:4 D5:4 | A5:2 G5:2 E5:2 C#5:2 A4:4 E5:4 | " +
		"E4:2 B4:2 A4:2 C#5:2 F#4:2 G4:2 D5:2 E5:2 | F#5:4 D5:4 A4:4 B4:2 D5:2"

	creep = "k:2 -:2 h:2 h:2 s:2 -:2 h:2 k:2"
)

func night() track {
	dark := func(melody, second, chords, answer string) part {
		return part{
			lead:       melody,
			harmony:    second,
			bass:       follow(hop, 36, chords),
			bell:       answer,
			percussion: join(times(7, creep), turn),
		}
	}
	quiet := join(times(8, "-:16"))
	a := recast(danceA, gMixolydian, eDorian, 0)
	return track{
		name: "night", bpm: 152, beat: 4, bar: 16, key: eDorian, isLoop: true,
		voices: [percussion]instrument{
			lead:    {duty: 0.125, volume: 0.28, attack: 0.006, decay: 0.15, sustain: 0.55, release: 0.07, gate: 0.82, vibrato: 0.2},
			harmony: {duty: 0.5, volume: 0.07, attack: 0.01, decay: 0.2, sustain: 0.4, release: 0.08, gate: 0.8},
			bass:    {volume: 0.44, attack: 0.003, decay: 0.07, sustain: 0.7, release: 0.02, gate: 0.6},
			bell:    {volume: 0.2, ring: 2},
		},
		echo: 3, echoGain: 0.4,
		parts: map[string]part{
			"a": dark(a, follow("-:4 T+F:4 -:4 T+F:4", 52, nightChordsA), nightChordsA, quiet),
			"b": dark(nightB, follow("R:4 T:4 F:4 T:4", 52, nightChordsB), nightChordsB,
				join("-:16", "-:8 F#5:8", "-:16", "-:8 E5:8", "-:16", "-:16", "-:16", "-:16")),
			"c": dark(nightC, follow("-:4 T+F:4 -:4 T+F:4", 52, nightChordsC), nightChordsC,
				join("-:16", "-:16", "-:16", "-:8 E5:2 B5:2 A5:4", "-:16", "-:16", "-:16", "-:16")),
		},
		order: []string{"a", "b", "a", "c"},
	}
}

// silent is what is left of the dance in world 8: single notes of surface in B minor, on a bell,
// with long rests. Odd bars keep their first note, even bars also the note on the third beat.
func silent() track {
	all := strings.Split(strings.Join([]string{danceA, danceA, danceB, danceA3}, " | "), "|")
	bars := make([]string, len(all))
	for i, bar := range all {
		events, _, err := parse(recast(bar, gMixolydian, bMinor, -1), 16, false)
		if err != nil || len(events) == 0 {
			panic("silent: bad bar in the dance") // The notes are constants.
		}
		name := func(e event) string { return noteName(int(e.pitches[0])) }
		bars[i] = name(events[0]) + ":4 -:12"
		for _, e := range events {
			if i%2 == 1 && e.start == 8 {
				bars[i] = name(events[0]) + ":4 -:4 " + name(e) + ":4 -:4"
			}
		}
	}
	drone := func(notes string) string {
		var out []string
		for _, n := range strings.Fields(notes) {
			out = append(out, n+":16 | ~:16")
		}
		return join(out...)
	}
	return track{
		name: "silent", bpm: 120, beat: 4, bar: 16, key: bMinor, isLoop: true,
		voices: [percussion]instrument{
			bass: {volume: 0.14, attack: 0.5, decay: 0.5, sustain: 0.8, release: 0.6, gate: 0.95},
			bell: {volume: 0.4, ring: 3.2},
		},
		parts: map[string]part{"a": {
			bass: drone("B1 B1 G1 A1 B1 B1 G1 A1 F#1 F#1 E1 D2 B1 G1 A1 F#1"),
			bell: join(bars...),
		}},
		order: []string{"a"},
	}
}
