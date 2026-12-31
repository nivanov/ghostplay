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

import ()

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

// This file has the tunes. All are written for DeepGo.

const (
	gDorian   = "G A Bb C D E F"
	aMinor    = "A B C D E F G"
	eLydian   = "E F# G# A# B C# D#"
	dPhrygian = "D Eb F G A Bb C"
)

// join puts bars together.
func join(bars ...string) string {
	s := bars[0]
	for _, b := range bars[1:] {
		s += " | " + b
	}
	return s
}

func twice(s string) string { return join(s, s) }

func songs() []song {
	return []song{title(), rootcellar(), mine(), lake(), furnace(), win(), lost()}
}

// title is a curious question of the bass clarinet that gets an answer, over plucked chords.
func title() song {
	// The motif climbs from the low D and waits on the third.
	question := "-:.5 D3:.5 G3:.5 A3:.5 Bb3:1.5 G3:.5"
	answer := "C4:.75 Bb3:.25 A3:1 G3:.5 E3:.5 -:1"
	higher := "-:.5 D3:.5 G3:.5 A3:.5 Bb3:.5 C4:.5 D4:1"
	// Plucked chords go around the top notes, with small steps from one to the next.
	gm, c, f, dm := "F4+Bb4+D5", "E4+Bb4+D5", "F4+A4+C5", "F4+A4+D5"
	comp := func(chord string) string {
		return "-:1 " + chord + ":1 -:.5 " + chord + ":.5 " + chord + ":1"
	}
	return song{
		name: "title", bpm: 96, form: "ABa", scale: gDorian, reverb: 0.72, level: -20,
		parts: []part{
			{name: "clarinet", inst: clarinet, gain: 0.55, send: 0.2, legato: 0.92, isMelody: true,
				sections: map[byte]string{
					'A': join(question, answer, higher, "C4:.75 A3:.25 F3:1 A3:.5 G3:1 -:.5"),
					// The motif comes again, a third higher, and falls back.
					'B': join("-:.5 F3:.5 Bb3:.5 C4:.5 D4:1.5 Bb3:.5", "E4:.75 D4:.25 C4:1 G3:.5 E3:.5 C4:1",
						"-:.5 E3:.5 A3:.5 C4:.5 E4:1.5 C4:.5", "D4:1 C4:.5 A3:.5 F3:1 D3:.5 -:.5"),
					'a': join(question, answer, higher, "C4:.75 A3:.25 F3:.5 D3:.5 G3:2"),
				}},
			{name: "chords", inst: pluck, gain: 0.3, send: 0.35, sections: map[byte]string{
				'A': join(comp(gm), comp(c), comp(gm), comp(f)),
				'B': join(comp("F4+A4+D5"), comp("E4+G4+C5"), comp("E4+G4+C5"), comp(dm)),
				'a': join(comp(gm), comp(c), comp(gm), "-:1 "+f+":1 F4+Bb4+D5:2"),
			}},
			{name: "bass", inst: walkingBass, gain: 0.3, legato: 0.97, sections: map[byte]string{
				'A': join("G2:2 D2:2", "C2:2 G2:2", "G2:2 D2:2", "F2:2 D2:1 F2:1"),
				'B': join("Bb2:2 F2:2", "C2:2 G2:2", "A2:2 E2:2", "D2:2 A2:1 D2:1"),
				'a': join("G2:2 D2:2", "C2:2 G2:2", "G2:2 D2:2", "F2:1 D2:1 G2:2"),
			}},
		},
	}
}

// rootcellar is cozy: a marimba over a walking bass, short chords off the beat and shakers.
func rootcellar() song {
	off := func(chord string) string {
		s := "-:.5 " + chord + ":.5"
		return s + " " + s + " " + s + " " + s
	}
	gm, c, dm := "Bb3+D4+F4", "Bb3+C4+E4", "A3+C4+F4"
	return song{
		name: "region1", bpm: 120, form: "AaBA", scale: gDorian, reverb: 0.66, level: -20,
		parts: []part{
			{name: "marimba", inst: marimba, gain: 0.6, send: 0.25, isMelody: true, sections: map[byte]string{
				'A': join("G4:.5 Bb4:.5 D5:1 -:.5 C5:.5 Bb4:1", "C5:.5 E5:.5 G5:1 E5:.5 D5:.5 C5:1",
					"Bb4:.5 C5:.5 D5:1 -:.5 F5:.5 D5:1", "C5:.5 A4:.5 F4:.5 A4:.5 D5:1.5 -:.5"),
				'a': join("G4:.5 Bb4:.5 D5:1 -:.5 C5:.5 Bb4:1", "C5:.5 E5:.5 G5:1 E5:.5 D5:.5 C5:1",
					"Bb4:.5 C5:.5 D5:1 -:.5 F5:.5 G5:1", "F5:.5 D5:.5 C5:.5 A4:.5 D5:.5 -:.5 D5:.5 E5:.5"),
				'B': join("F5:1.5 D5:.5 A4:1 Bb4:1", "E5:1.5 C5:.5 G4:1 A4:.5 Bb4:.5",
					"C5:.5 E5:.5 G5:1.5 E5:.5 C5:1", "D5:1 F5:.5 E5:.5 D5:1 -:1"),
			}},
			{name: "bass", inst: walkingBass, gain: 0.45, legato: 0.85, sections: map[byte]string{
				'A': join("G2:1 A2:1 Bb2:1 D3:1", "C3:1 Bb2:1 G2:1 E2:1", "G2:1 A2:1 Bb2:1 D3:1", "D3:1 C3:1 A2:1 F2:1"),
				'B': join("Bb2:1 D3:1 F2:1 A2:1", "C3:1 G2:1 E2:1 G2:1", "A2:1 C3:1 E2:1 G2:1", "D2:1 F2:1 A2:1 F2:1"),
			}},
			{name: "chords", inst: stab, gain: 0.2, send: 0.2, legato: 0.6, sections: map[byte]string{
				'A': join(off(gm), off(c), off(gm), off(dm)),
				'B': join(off("A3+D4+F4"), off("G3+C4+E4"), off("G3+C4+E4"), off(dm)),
			}},
			{name: "shaker", drum: rustle(highPass, 4500, 0.8, 0.012, 0.025), gain: 0.1, send: 0.1,
				sections: map[byte]string{'A': "o.x.o.x.o.x.o.xo", 'B': "o.x.o.x.o.x.ooxo"}},
			{name: "kick", drum: thump(120, 50, 0.16, 0.1), gain: 0.3,
				sections: map[byte]string{'A': "X.......x.......", 'B': "X.......x.....o."}},
		},
	}
}

// mine is a clockwork: ticks in sixteenths, a riff in fifths and a small steam whistle.
func mine() song {
	// The riff has 3, 3 and 2 eighths, like a wheel that is out of round.
	riff := func(low, high, step string) string {
		c := low + "+" + high
		return c + ":.75 " + c + ":.75 " + low + ":.5 " + c + ":.75 " + c + ":.75 " + step + ":.5"
	}
	am, f, g, dm, em := riff("A2", "E3", "G3"), riff("F2", "C3", "E3"), riff("G2", "D3", "F3"),
		riff("D2", "A2", "C3"), riff("E2", "B2", "D3")
	low := func(a, b string) string { return a + ":1.5 " + a + ":.5 " + b + ":1 " + a + ":1" }
	return song{
		name: "region2", bpm: 128, form: "AaBA", scale: aMinor, reverb: 0.6, level: -20,
		parts: []part{
			{name: "whistle", inst: whistle, gain: 0.45, send: 0.2, echo: 0.2, legato: 0.85, isMelody: true,
				sections: map[byte]string{
					'A': join("E5:.75 D5:.75 C5:.5 A4:1 -:1", "C5:.75 D5:.75 E5:.5 G5:1 E5:1",
						"F5:.75 E5:.75 C5:.5 A4:1.5 -:.5", "B4:.75 C5:.75 D5:.5 G4:1 B4:1"),
					'a': join("E5:.75 D5:.75 C5:.5 A4:1 -:1", "C5:.75 D5:.75 E5:.5 G5:1 A5:1",
						"F5:.75 E5:.75 C5:.5 F5:1.5 -:.5", "D5:.75 C5:.75 B4:.5 E5:2"),
					'B': join("D5:.5 -:.25 D5:.25 F5:1 A5:1 F5:1", "E5:.5 -:.25 E5:.25 G5:1 B4:2",
						"C5:.5 -:.25 C5:.25 F5:1 A5:1.5 G5:.5", "D5:1 G5:1 B4:.5 C5:.5 D5:1"),
				}},
			{name: "riff", inst: gear, gain: 0.33, send: 0.1, legato: 0.6, sections: map[byte]string{
				'A': join(am, am, f, g), 'B': join(dm, em, f, g),
			}},
			{name: "bass", inst: deep, gain: 0.28, legato: 0.8, sections: map[byte]string{
				'A': join(low("A1", "E2"), low("A1", "E2"), low("F2", "C2"), low("G2", "D2")),
				'B': join(low("D2", "A2"), low("E2", "B1"), low("F2", "C2"), low("G2", "D2")),
			}},
			{name: "tick", drum: rustle(bandPass, 3800, 5, 0.001, 0.008), gain: 0.35, send: 0.15,
				sections: map[byte]string{'A': "X.o.x.o.X.o.x.oo"}},
			{name: "tock", drum: rustle(bandPass, 2100, 6, 0.001, 0.012), gain: 0.35, send: 0.15,
				sections: map[byte]string{'A': ".o.x.o.x.o.x.o.x"}},
			{name: "anvil", drum: clank(1250), gain: 0.09, send: 0.4,
				sections: map[byte]string{'A': "....x.......x...", 'B': "....x.......x.x."}},
			{name: "kick", drum: thump(130, 48, 0.17, 0.1), gain: 0.32,
				sections: map[byte]string{'A': "X.......x.x....."}},
		},
	}
}

// lake is still and wide: glass arpeggios, a soft bass and a flute that takes its time.
func lake() song {
	// Up and down through four notes of a chord.
	arp := func(a, b, c, d string) string {
		return a + ":.5 " + b + ":.5 " + c + ":.5 " + d + ":.5 " + c + ":.5 " + b + ":.5 " + c + ":.5 " + b + ":.5"
	}
	e := arp("E4", "G#4", "B4", "D#5")
	fe := arp("F#4", "A#4", "C#5", "E5")
	cm, dm := arp("C#4", "E4", "G#4", "B4"), arp("D#4", "F#4", "A#4", "C#5")
	gm, f := arp("D#4", "G#4", "B4", "D#5"), arp("C#4", "F#4", "A#4", "C#5")
	return song{
		name: "region3", bpm: 112, form: "AaBA", scale: eLydian, reverb: 0.8, level: -21,
		parts: []part{
			{name: "flute", inst: flute, gain: 0.45, send: 0.35, echo: 0.25, legato: 0.95, isMelody: true,
				sections: map[byte]string{
					'A': join("B5:2 A#5:1 G#5:1", "F#5:3 C#5:1", "G#5:1.5 F#5:.5 D#5:2", "F#5:2 -:.5 A#4:.5 C#5:1"),
					'a': join("B5:2 A#5:1 G#5:1", "F#5:3 A#5:1", "G#5:1.5 F#5:.5 D#5:2", "F#5:1 D#5:1 E5:2"),
					'B': join("E5:1 G#5:1 B5:2", "A#5:1.5 F#5:.5 D#5:2", "D#5:1 G#5:1 B5:1.5 A#5:.5",
						"A#5:2 F#5:1 -:1"),
				}},
			{name: "arpeggio", inst: glass, gain: 0.17, send: 0.4, sections: map[byte]string{
				'A': join(e, fe, e, fe), 'B': join(cm, dm, gm, f),
			}},
			{name: "bass", inst: deep, gain: 0.3, legato: 0.95, sections: map[byte]string{
				'A': join("E2:3 B2:1", "E2:3 C#3:1", "E2:3 B2:1", "F#2:3 C#3:1"),
				'B': join("C#2:3 G#2:1", "D#2:3 A#2:1", "G#2:3 D#3:1", "F#2:2 C#3:1 B2:1"),
			}},
			{name: "drop", drum: clank(2350), gain: 0.035, send: 0.7, echo: 0.5,
				sections: map[byte]string{'A': "......o.........|..........o.....", 'B': "...o............|............o..."}},
			{name: "shimmer", drum: rustle(highPass, 6000, 0.7, 0.05, 0.07), gain: 0.04, send: 0.5,
				sections: map[byte]string{'A': "....x.......x..."}},
		},
	}
}

// furnace is hot and hurried: toms in groups of 3, 3 and 2, a hammering bass and low brass.
func furnace() song {
	drive := func(root, up string) string {
		r := root + ":.5 "
		return r + r + up + ":.5 " + r + r + r + up + ":.5 " + root + ":.5"
	}
	d, eb, c := drive("D2", "D3"), drive("Eb2", "Eb3"), drive("C2", "C3")
	g, f := drive("G2", "G3"), drive("F2", "F3")
	hold := func(chord string) string { return chord + ":1.5 " + chord + ":1.5 -:1" }
	dm, ebm, cm := hold("D3+A3"), hold("Eb3+Bb3"), hold("C3+G3")
	return song{
		name: "region4", bpm: 140, form: "AaBA", scale: dPhrygian, reverb: 0.68, level: -19,
		parts: []part{
			{name: "brass", inst: brass, gain: 0.62, send: 0.25, legato: 0.92, isMelody: true,
				sections: map[byte]string{
					'A': join("D4:1.5 Eb4:.5 D4:1 A3:1", "Bb3:1.5 C4:.5 Bb3:1 G3:1", "A3:.5 D4:.5 F4:1.5 Eb4:.5 D4:1",
						"C4:1.5 Eb4:.5 D4:2"),
					'a': join("D4:1.5 Eb4:.5 D4:1 A3:1", "Bb3:1.5 C4:.5 Eb4:1 G4:1", "F4:.5 Eb4:.5 D4:1.5 Eb4:.5 F4:1",
						"Eb4:1 C4:1 D4:2"),
					'B': join("G4:2 F4:1 D4:1", "F4:2 Eb4:1 C4:1", "Eb4:.5 F4:.5 G4:1 Bb4:2", "A4:1.5 G4:.5 F4:1 Eb4:1"),
				}},
			{name: "horns", inst: brass, gain: 0.16, send: 0.3, legato: 0.7, sections: map[byte]string{
				'A': join(dm, ebm, dm, cm), 'B': join(hold("G2+D3"), hold("F2+C3"), hold("Eb3+Bb3"), hold("F3+C4")),
			}},
			{name: "bass", inst: gear, gain: 0.3, legato: 0.55, sections: map[byte]string{
				'A': join(d, eb, d, c), 'B': join(g, f, eb, f),
			}},
			{name: "low tom", drum: thump(150, 72, 0.22, 0.2), gain: 0.34, send: 0.15, sections: map[byte]string{
				'A': "X.....x.....X...", 'B': "X.....x.....X.x.",
			}},
			{name: "high tom", drum: thump(260, 128, 0.15, 0.25), gain: 0.22, send: 0.2, sections: map[byte]string{
				'A': "...o.....x.o..o.|...o.....x.o.xxX", 'B': "...x.....x.o..x.|...x..x..x.xxxXX",
			}},
			{name: "embers", drum: rustle(highPass, 3500, 0.7, 0.003, 0.02), gain: 0.09,
				sections: map[byte]string{'A': "x.o.x.o.x.o.x.oo"}},
		},
	}
}

// win is the motif of the title, which goes all the way up.
func win() song {
	return song{
		name: "win", bpm: 96, form: "A", seconds: 5, scale: gDorian, reverb: 0.75, level: -20,
		parts: []part{
			{name: "clarinet", inst: clarinet, gain: 0.55, send: 0.25, isMelody: true, sections: map[byte]string{
				'A': "D3:.5 G3:.5 A3:.5 Bb3:.5 C4:.5 D4:.5 F4:1 | G4:3 -:1",
			}},
			{name: "chords", inst: pluck, gain: 0.35, send: 0.4, sections: map[byte]string{
				'A': "-:1 F4+Bb4+D5:1 E4+A4+C5:1 D4:.25 G4:.25 A4:.25 D5:.25 | G4+A4+D5:2 -:2",
			}},
			{name: "bass", inst: walkingBass, gain: 0.32, sections: map[byte]string{
				'A': "G2:1.5 -:.5 C2:1 D2:1 | G2:3 -:1",
			}},
		},
	}
}

// lost is the motif upside down, slow and low.
func lost() song {
	return song{
		name: "lost", bpm: 96, form: "A", seconds: 3, scale: gDorian, reverb: 0.75, level: -21,
		parts: []part{
			{name: "clarinet", inst: clarinet, gain: 0.55, send: 0.3, isMelody: true, sections: map[byte]string{
				'A': "Bb3:.5 A3:.5 F3:.5 D3:.75 G2:1.75",
			}},
			{name: "chords", inst: pluck, gain: 0.25, send: 0.4, sections: map[byte]string{
				'A': "D4+F4+Bb4:1.5 C4+F4+A4:1.5 Bb3+D4+G4:1",
			}},
			{name: "bass", inst: walkingBass, gain: 0.3, sections: map[byte]string{
				'A': "Bb1:1.5 D2:1.5 G1:1",
			}},
		},
	}
}
