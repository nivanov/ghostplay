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

// key is the key of a track. Melodies and chords are written in degrees of its scale, so that
// they stay in the key: 1 is the tonic, 8 the tonic an octave up and 0 the note below the tonic.
type key struct {
	tonic int    // Semitones above C.
	scale [7]int // Semitones above the tonic.
}

var (
	dorian   = [7]int{0, 2, 3, 5, 7, 9, 10}
	phrygian = [7]int{0, 1, 3, 5, 7, 8, 10}
	minor    = [7]int{0, 2, 3, 5, 7, 8, 10}
	major    = [7]int{0, 2, 4, 5, 7, 9, 11}
)

// The main theme has 7 notes. In the ending its last note is the tonic: only there it comes home.
var (
	theme     = [7]int{1, 5, 4, 6, 5, 2, 3}
	themeHome = [7]int{1, 5, 4, 6, 5, 2, 1}
)

// note returns the MIDI note number of a degree. Degree 1 is in the given octave.
func (k key) note(degree, octave int) int {
	d := degree - 1
	up := d / 7
	if d%7 < 0 {
		up--
	}
	return 12*(octave+1+up) + k.tonic + k.scale[d-7*up]
}

// m writes a voice that is given in degrees with note names. "1+3+5:4" is a chord.
func (k key) m(octave int, text string) string {
	tokens := strings.Fields(text)
	for i, token := range tokens {
		what, count, ok := strings.Cut(token, ":")
		if !ok || what == "-" || what == "~" {
			continue
		}
		names := strings.Split(what, "+")
		for j, name := range names {
			if d, err := strconv.Atoi(name); err == nil {
				names[j] = noteName(k.note(d, octave))
			}
		}
		tokens[i] = strings.Join(names, "+") + ":" + count
	}
	return strings.Join(tokens, " ")
}

// follow writes one bar for each chord of the chart, which has the degrees of the chord roots,
// with the rhythm. In the rhythm, a letter stands for a note of the chord: R root, T third,
// F fifth, S seventh, O octave, U and G third and fifth an octave up, L and N a semitone below
// and above the root. Only L and N can leave the key.
func (k key) follow(rhythm string, octave int, chart string) string {
	steps := map[byte]int{'R': 0, 'T': 2, 'F': 4, 'S': 6, 'O': 7, 'U': 9, 'G': 11}
	var bars []string
	for _, chord := range strings.Fields(chart) {
		root, err := strconv.Atoi(chord)
		if err != nil {
			return "invalid chord " + chord // The parser reports it.
		}
		var bar strings.Builder
		for i := range len(rhythm) {
			switch c := rhythm[i]; c {
			case 'L':
				bar.WriteString(noteName(k.note(root, octave) - 1))
			case 'N':
				bar.WriteString(noteName(k.note(root, octave) + 1))
			default:
				if step, ok := steps[c]; ok {
					bar.WriteString(noteName(k.note(root+step, octave)))
				} else {
					bar.WriteByte(c)
				}
			}
		}
		bars = append(bars, bar.String())
	}
	return strings.Join(bars, " | ")
}
