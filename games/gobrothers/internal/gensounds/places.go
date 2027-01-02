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

// under is a bass riff in 7/8 in C minor, with drops of water. The riff is the motif: notes 1
// to 4 and 1 again, then notes 5, 6, 7, 8 and 2.
func under() track {
	const (
		r1 = "C2:2 G2:2 F2:2 Ab2:2 C2:2 -:2 G2:2"
		r2 = "D2:2 Eb2:2 Bb2:2 C3:2 G2:4 -:2"
		r3 = "Ab1:2 Eb2:2 D2:2 F2:2 Ab1:2 -:2 Eb2:2"
		r4 = "F2:2 C3:2 Bb2:2 D3:2 F2:2 -:2 C3:2"
		r5 = "G1:2 Ab1:2 Eb2:2 F2:2 G2:4 Bb1:2" // Leads back.

		step = "k:2 -:2 h:2 -:2 s:2 h:2 h:2"
		drip = "k:2 d:2 h:2 -:2 s:2 h+d:2 h:2"
		drop = "k:2 -:2 h:2 d:1 -:1 s:2 h:2 h+d:2"
	)
	riff := join(r1, r2, r1, r2, r1, r2, r1, r2)
	rest := "-:14"
	return track{
		name: "under", bpm: 112, beat: 4, bar: 14, key: cMinor, isLoop: true,
		voices: [percussion]instrument{
			lead:    {duty: 0.125, volume: 0.17, attack: 0.01, decay: 0.2, sustain: 0.4, release: 0.15, gate: 0.8},
			harmony: {duty: 0.5, volume: 0.1, attack: 0.02, decay: 0.3, sustain: 0.5, release: 0.2, gate: 0.9},
			bass:    {volume: 0.55, attack: 0.004, decay: 0.08, sustain: 0.75, release: 0.03, gate: 0.75},
			bell:    {volume: 0.22, ring: 2},
		},
		echo: 3, echoGain: 0.5,
		parts: map[string]part{
			"a": {bass: riff, percussion: join(step, drip, step, drop, step, drip, step, drop)},
			// A high voice asks, and the drops answer.
			"b": {
				lead:       join(rest, "G4:4 C5:4 Bb4:6", rest, "Eb5:4 D5:4 C5:6", rest, "G4:4 F4:4 Ab4:6", rest, "D5:4 Eb5:4 G4:6"),
				bass:       riff,
				percussion: join(drip, step, drop, step, drip, step, drop, step),
			},
			"c": {
				harmony:    join("Eb4:14", "F4:14", "Eb4:14", "D4:14", "Ab4:14", "Bb4:14", "G4:14", "D4:14"),
				bass:       join(r3, r4, r3, r4, r3, r4, r3, r5),
				bell:       join("C5:8 -:6", rest, "Ab4:8 -:6", "F4:4 Bb4:10", "C5:8 -:6", rest, "Eb5:8 -:6", "D5:4 G4:10"),
				percussion: join(drip, drop, step, drop, drip, drop, step, "k:2 d:2 s:2 d:2 t:2 t:2 m:2"),
			},
		},
		order: []string{"a", "b", "c"},
	}
}

// water is a slow rowing song in 6/8 in D major: AABA, 8 bars each. Each bar has 2 strokes.
func water() track {
	const (
		chordsA = "D G Em A D Bm A D"
		chordsB = "G D Em A G F#m Em A"
		a       = "D5:6 A5:4 G5:2 | B5:6 G5:6 | E5:4 F#5:2 G5:4 E5:2 | C#5:8 -:4 | " +
			"F#5:6 A5:4 F#5:2 | D5:4 F#5:2 B5:6 | A5:4 E5:2 C#5:4 E5:2 | D5:10 -:2"
		b = "G5:4 B5:2 D6:6 | A5:6 F#5:6 | G5:4 F#5:2 E5:4 B4:2 | A4:6 C#5:6 | " +
			"B4:4 D5:2 G5:6 | A5:4 F#5:2 C#5:6 | E5:4 G5:2 B5:4 G5:2 | A5:6 E5:4 C#5:2"

		row    = "k:4 -:2 o:4 h:2"
		oars   = "k:2 -:2 h:2 o:4 h:2"
		ripple = "R:2 T:2 F:2 O:2 F:2 T:2"
		pull   = "R:4 F:2 O:4 F:2"
	)
	verse := func(melody, chords, answer, beat string) part {
		return part{
			lead:       melody,
			harmony:    follow(ripple, 50, chords),
			bass:       follow(pull, 36, chords),
			bell:       answer,
			percussion: join(times(7, beat), "k:4 -:2 o:4 d:2"),
		}
	}
	quiet := join(times(8, "-:12"))
	calls := join("-:12", "-:12", "-:12", "-:6 E5:2 A5:4", "-:12", "-:12", "-:12", "-:6 F#5:2 D6:4")
	return track{
		name: "water", bpm: 96, beat: 6, bar: 12, key: dMajor, isLoop: true,
		voices: [percussion]instrument{
			lead:    {duty: 0.5, volume: 0.17, attack: 0.03, decay: 0.2, sustain: 0.7, release: 0.15, gate: 0.94, vibrato: 0.2},
			harmony: {duty: 0.125, volume: 0.08, attack: 0.01, decay: 0.2, sustain: 0.4, release: 0.1, gate: 0.8},
			bass:    {volume: 0.4, attack: 0.02, decay: 0.15, sustain: 0.7, release: 0.1, gate: 0.9},
			bell:    {volume: 0.18, ring: 1.8},
		},
		echo: 4, echoGain: 0.35,
		parts: map[string]part{
			"a":  verse(a, chordsA, quiet, row),
			"a2": verse(a, chordsA, calls, row),
			"b":  verse(b, chordsB, quiet, oars),
			"a3": verse(a, chordsA, calls, oars),
		},
		order: []string{"a", "a2", "b", "a3"},
	}
}

// The voices of the castle: two low bells against each other.
func castleVoices() [percussion]instrument {
	return [percussion]instrument{
		lead:    {volume: 0.36, ring: 2.4},
		harmony: {volume: 0.26, ring: 1.8},
		bass:    {volume: 0.4, attack: 0.02, decay: 0.3, sustain: 0.7, release: 0.1, gate: 0.92},
		bell:    {volume: 0.16, ring: 1.2},
		extra1:  {duty: 0.25, volume: 0.17, attack: 0.004, decay: 0.1, sustain: 0.55, release: 0.04, gate: 0.7},
	}
}

// The motif in half notes on the low bell, and the other bell that answers a beat later.
const (
	tollA = "F#3:8 C#4:8 | B3:8 D4:8 | G3:8 A3:8 | E4:8 F#4:8 | F#3:8 -:8 | G3:8 -:8 | B3:4 A3:4 G3:8 | F#3:16"
	echoA = "-:4 C#4:8 G3:4 | -:4 F#4:8 A3:4 | -:4 D4:8 E4:4 | -:4 B3:8 C#4:4 | " +
		"-:4 C#4:4 D4:4 C#4:4 | -:4 D4:4 E4:4 D4:4 | -:4 E4:8 B3:4 | -:4 C#4:4 G3:8"
	droneA = "F#2:16 | F#2:16 | G2:16 | E2:16 | F#2:16 | G2:16 | E2:16 | F#2:16"
)

// castle is in F# Phrygian, ABA with 8 bars each.
func castle() track {
	const (
		toll = "b:4 -:12"
		two  = "b:4 -:8 b:4"
	)
	return track{
		name: "castle", bpm: 144, beat: 4, bar: 16, key: fSharpPhrygian, isLoop: true,
		voices: castleVoices(),
		parts: map[string]part{
			"a": {lead: tollA, harmony: echoA, bass: droneA, percussion: join(times(7, toll), two)},
			"b": {
				lead: "B3:6 D4:2 C#4:8 | G3:6 B3:2 A3:8 | E3:6 G3:2 F#3:8 | D4:4 C#4:4 B3:8 | " +
					"B3:6 D4:2 E4:8 | D4:6 B3:2 G3:8 | A3:4 B3:4 C#4:4 E4:4 | G3:8 F#3:8",
				harmony: "-:8 F#4:4 E4:4 | -:8 D4:4 C#4:4 | -:8 B3:4 A3:4 | -:8 F#4:4 D4:4 | " +
					"-:8 B4:4 G4:4 | -:8 E4:4 D4:4 | -:2 E4:4 F#4:4 G4:4 A4:2 | -:4 D4:4 C#4:8",
				bass:       "B1:16 | G2:16 | E2:16 | B1:16 | B1:16 | G2:16 | A1:16 | G2:8 F#2:8",
				percussion: join(times(7, two), "b:4 b:4 t:2 t:2 b:4"),
			},
		},
		order: []string{"a", "b", "a"},
	}
}

// boss is castle with drums, and the motif backwards: F#4 E4 A3 G3 D4 B3 C#4 F#3.
func boss() track {
	const (
		// The motif backwards, as eighths and an octave up.
		back = "F#5:2 E5:2 A4:2 G4:2 D5:2 B4:2 C#5:2 F#4:2"
		rise = "-:8 G4:2 A4:2 B4:2 C#5:2"

		drive = "k+h:2 h:2 s+h:2 h:2 k+h:2 k:2 s+h:2 h:2"
		crash = "c+k:2 h:2 s+h:2 h:2 k+h:2 k:2 s+h:2 h:2"
		fill  = "k:2 s:2 k:2 s:2 t:1 t:1 m:1 m:1 s:2 s:2"

		gallop = "F#2:2 F#2:2 F#3:2 F#2:2 F#2:2 G2:2 F#2:2 G2:2"
		pound  = "G2:2 G2:2 G3:2 G2:2 E2:2 E3:2 G2:2 E2:2"
	)
	return track{
		name: "boss", bpm: 168, beat: 4, bar: 16, key: fSharpPhrygian, isLoop: true,
		voices: castleVoices(),
		parts: map[string]part{
			"a": {
				lead:       "F#3:8 C#4:8 | B3:8 D4:8 | G3:8 A3:8 | E4:8 F#4:8",
				harmony:    "-:4 C#4:8 G3:4 | -:4 F#4:8 A3:4 | -:4 D4:8 E4:4 | -:4 B3:8 C#4:4",
				bass:       join(gallop, gallop, pound, gallop),
				extra1:     join(back, rise, back, "G4:4 A4:4 B4:4 E5:4"),
				percussion: join(crash, drive, drive, fill),
			},
			"b": {
				lead:       "F#3:4 -:4 G3:4 -:4 | F#3:4 -:4 A3:4 -:4 | B3:4 -:4 D4:4 -:4 | E4:4 D4:4 C#4:4 G3:4",
				harmony:    "-:4 C#4:4 -:4 D4:4 | -:4 C#4:4 -:4 E4:4 | -:4 F#4:4 -:4 A4:4 | -:4 B3:4 -:4 D4:4",
				bell:       join("F#5:4 -:12", "-:16", "D5:4 -:12", "-:8 E5:4 G5:4"),
				bass:       join(gallop, gallop, "B1:2 B1:2 B2:2 B1:2 D2:2 D2:2 D3:2 D2:2", pound),
				extra1:     join("C#5:2 -:2 C#5:2 -:2 D5:2 -:2 D5:2 -:2", "C#5:2 -:2 C#5:2 -:2 E5:2 D5:2 C#5:2 B4:2", "D5:2 B4:2 D5:2 F#5:2 A5:4 F#5:4", "G5:2 E5:2 D5:2 B4:2 C#5:2 B4:2 A4:2 G4:2"),
				percussion: join(drive, drive, drive, fill),
			},
		},
		order: []string{"a", "b", "a", "b"},
	}
}

// comet is in A major, with fast runs on all voices.
func comet() track {
	const chords = "A D A E F#m D E E"
	return track{
		name: "comet", bpm: 184, beat: 4, bar: 16, key: aMajor, isLoop: true,
		voices: [percussion]instrument{
			lead:    {duty: 0.25, volume: 0.24, attack: 0.003, decay: 0.05, sustain: 0.6, release: 0.02, gate: 0.85},
			harmony: {duty: 0.125, volume: 0.1, attack: 0.003, decay: 0.05, sustain: 0.5, release: 0.02, gate: 0.7},
			bass:    {volume: 0.4, attack: 0.003, decay: 0.05, sustain: 0.75, release: 0.02, gate: 0.75},
			bell:    {volume: 0.18, ring: 0.9},
		},
		parts: map[string]part{"a": {
			lead: "A4:1 E5:1 D5:1 F#5:1 B4:1 C#5:1 G#5:1 A5:1 E5:1 C#5:1 E5:1 A5:1 C#6:1 A5:1 E5:1 C#5:1 | " +
				"D5:1 E5:1 F#5:1 G#5:1 A5:1 F#5:1 D5:1 F#5:1 A5:1 B5:1 C#6:1 D6:1 C#6:1 A5:1 F#5:1 D5:1 | " +
				"A4:1 B4:1 C#5:1 D5:1 E5:1 F#5:1 G#5:1 A5:1 G#5:1 E5:1 C#5:1 E5:1 A5:1 E5:1 C#5:1 A4:1 | " +
				"B4:1 C#5:1 D5:1 E5:1 F#5:1 G#5:1 A5:1 B5:1 G#5:1 E5:1 B4:1 E5:1 G#5:2 B5:2 | " +
				"F#5:1 C#5:1 A4:1 C#5:1 F#5:1 G#5:1 A5:1 C#6:1 B5:1 A5:1 G#5:1 F#5:1 E5:1 F#5:1 A5:2 | " +
				"D6:1 C#6:1 B5:1 A5:1 B5:1 A5:1 F#5:1 D5:1 F#5:1 A5:1 D6:1 A5:1 F#5:2 A5:2 | " +
				"E5:1 G#5:1 B5:1 G#5:1 F#5:1 A5:1 C#6:1 A5:1 G#5:1 B5:1 D6:1 B5:1 E6:2 D6:2 | " +
				"C#6:1 B5:1 A5:1 G#5:1 F#5:1 E5:1 D5:1 C#5:1 B4:1 D5:1 C#5:1 B4:1 E5:2 G#5:2",
			harmony:    follow("R:1 T:1 F:1 O:1 F:1 T:1 R:1 T:1 F:1 O:1 U:1 O:1 F:1 T:1 F:1 T:1", 57, chords),
			bass:       follow("R:2 F:1 R:1 O:2 F:2 R:2 F:1 R:1 O:1 F:1 T:1 F:1", 40, chords),
			bell:       join("A5:8 E6:8", "-:16", "A5:8 C#6:8", "-:16", "C#6:8 A5:8", "-:16", "B5:8 G#5:8", "-:16"),
			percussion: join(times(7, "k+h:2 h:1 h:1 s:2 h:1 h:1 k+h:2 h:1 h:1 s:2 h:1 h:1"), "k:1 h:1 s:1 h:1 k:1 h:1 s:1 h:1 t:1 t:1 m:1 m:1 s:1 s:1 s:2"),
		}},
		order: []string{"a"},
	}
}
