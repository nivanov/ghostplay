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
	"fmt"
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

// The notation of a voice is a list of tokens "pitch:length", with the length in sixteenths:
//
//	C5:2 F#5:1 Bb4:1   notes
//	C#5!:1             a passing note that is outside of the key on purpose
//	-:4                a rest
//	~:8                the note before goes on
//	A3+C4+E4:16        a fast arpeggio in place of a chord
//	C4>G4:4            a slide
//	k+h:2              drums that hit at the same time
//	|                  the end of a bar: each bar before and after it is full
//
// A bar has 16 sixteenths in 4/4, 14 in 7/8 and 12 in 6/8.

// event is a note or a drum hit.
type event struct {
	start, length int       // In sixteenths.
	pitches       []float64 // MIDI note numbers. More than one is an arpeggio.
	slideTo       float64   // 0 is no slide.
	drums         string
	isPassing     bool // The note may be outside of the key.
}

var semitones = map[byte]int{'C': 0, 'D': 2, 'E': 4, 'F': 5, 'G': 7, 'A': 9, 'B': 11}

// parsePitch returns the MIDI note number of a name such as C#4.
func parsePitch(name string) (float64, error) {
	if len(name) < 2 {
		return 0, fmt.Errorf("invalid note %q", name)
	}
	n, ok := semitones[name[0]]
	rest := name[1:]
	switch rest[0] {
	case '#':
		n, rest = n+1, rest[1:]
	case 'b':
		n, rest = n-1, rest[1:]
	}
	octave, err := strconv.Atoi(rest)
	if !ok || err != nil || octave < 0 || octave > 8 {
		return 0, fmt.Errorf("invalid note %q", name)
	}
	return float64(12*(octave+1) + n), nil
}

// parse reads a voice. It returns the events and the length of the voice in sixteenths.
func parse(text string, barLength int, isDrums bool) ([]event, int, error) {
	var events []event
	pos, barStart, bars := 0, 0, 0
	isNote := false // The token before was a note, so that it can go on.
	for _, token := range strings.Fields(text) {
		if token == "|" {
			bars++
			if pos-barStart != barLength {
				return nil, 0, fmt.Errorf("bar %d has %d sixteenths", bars, pos-barStart)
			}
			barStart = pos
			continue
		}
		what, count, _ := strings.Cut(token, ":")
		n, err := strconv.Atoi(count)
		if err != nil || n <= 0 {
			return nil, 0, fmt.Errorf("invalid length in %q", token)
		}
		e := event{start: pos, length: n}
		pos += n
		switch {
		case what == "-":
			isNote = false
			continue
		case what == "~":
			if !isNote {
				return nil, 0, fmt.Errorf("%q has no note before it", token)
			}
			events[len(events)-1].length += n
			continue
		case isDrums:
			for _, name := range strings.Split(what, "+") {
				if len(name) != 1 {
					return nil, 0, fmt.Errorf("unknown drum %q", token)
				}
				if _, ok := drums[name[0]]; !ok {
					return nil, 0, fmt.Errorf("unknown drum %q", token)
				}
				e.drums += name
			}
		default:
			what, e.isPassing = strings.CutSuffix(what, "!")
			from, to, isSlide := strings.Cut(what, ">")
			for _, name := range strings.Split(from, "+") {
				p, err := parsePitch(name)
				if err != nil {
					return nil, 0, err
				}
				e.pitches = append(e.pitches, p)
			}
			if isSlide {
				if e.slideTo, err = parsePitch(to); err != nil {
					return nil, 0, err
				}
			}
			isNote = true
		}
		events = append(events, e)
	}
	if bars > 0 && pos != barStart && pos-barStart != barLength {
		return nil, 0, fmt.Errorf("the last bar has %d sixteenths", pos-barStart)
	}
	return events, pos, nil
}

var noteNames = [12]string{"C", "C#", "D", "D#", "E", "F", "F#", "G", "G#", "A", "A#", "B"}

func noteName(n int) string { return noteNames[n%12] + strconv.Itoa(n/12-1) }

// key is a tonic and a mode: the semitones of its 7 notes above the tonic.
type key struct {
	tonic int // Pitch class, 0 is C.
	mode  [7]int
}

var (
	major      = [7]int{0, 2, 4, 5, 7, 9, 11}
	dorian     = [7]int{0, 2, 3, 5, 7, 9, 10}
	phrygian   = [7]int{0, 1, 3, 5, 7, 8, 10}
	mixolydian = [7]int{0, 2, 4, 5, 7, 9, 10}
	minor      = [7]int{0, 2, 3, 5, 7, 8, 10}

	fMajor         = key{5, major}
	gMixolydian    = key{7, mixolydian}
	eDorian        = key{4, dorian}
	bMinor         = key{11, minor}
	cMinor         = key{0, minor}
	dMajor         = key{2, major}
	fSharpPhrygian = key{6, phrygian}
	aMajor         = key{9, major}
)

// degree returns the place of a note in the key: 0 is the tonic of octave -1, 7 the next tonic.
// ok is false for a note that is outside of the key.
func (k key) degree(note int) (int, bool) {
	d := note - k.tonic
	octave, step := (d+120)/12-10, (d+120)%12
	for i, s := range k.mode {
		if s == step {
			return 7*octave + i, true
		}
	}
	return 0, false
}

// note is the inverse of degree.
func (k key) note(degree int) int {
	octave, i := (degree+700)/7-100, (degree+700)%7
	return k.tonic + 12*octave + k.mode[i]
}

// recast writes a voice of the key from in the key to: each note keeps its distance to the
// tonic in steps of the scale, shifted by octaves. Notes outside of the key from are errors
// that the tests find, because they are left as they are.
func recast(text string, from, to key, octaves int) string {
	tokens := strings.Fields(text)
	for i, token := range tokens {
		what, count, ok := strings.Cut(token, ":")
		if !ok || what == "-" || what == "~" {
			continue
		}
		names := strings.Split(what, "+")
		for j, name := range names {
			p, err := parsePitch(name)
			if err != nil {
				continue
			}
			if d, ok := from.degree(int(p)); ok {
				names[j] = noteName(to.note(d + 7*octaves))
			}
		}
		tokens[i] = strings.Join(names, "+") + ":" + count
	}
	return strings.Join(tokens, " ")
}

// follow writes one bar for each chord of the chart, such as "Am F G E", with the rhythm. In
// the rhythm, a letter stands for a note of the chord: R root, T third, F fifth, O octave,
// U and G third and fifth an octave up. The root is in the octave from low to the note below
// low+12.
func follow(rhythm string, low int, chart string) string {
	var bars []string
	for _, chord := range strings.Fields(chart) {
		root := semitones[chord[0]]
		quality := chord[1:]
		if strings.HasPrefix(quality, "#") {
			root, quality = root+1, quality[1:]
		} else if strings.HasPrefix(quality, "b") {
			root, quality = root-1, quality[1:]
		}
		third, fifth := 4, 7
		switch quality {
		case "m":
			third = 3
		case "dim":
			third, fifth = 3, 6
		}
		base := low + ((root-low)%12+12)%12
		steps := map[byte]int{'R': 0, 'T': third, 'F': fifth, 'O': 12, 'U': 12 + third, 'G': 12 + fifth}
		var bar strings.Builder
		for i := range len(rhythm) {
			if step, ok := steps[rhythm[i]]; ok {
				bar.WriteString(noteName(base + step))
			} else {
				bar.WriteByte(rhythm[i])
			}
		}
		bars = append(bars, bar.String())
	}
	return strings.Join(bars, " | ")
}

// times repeats a bar.
func times(n int, bar string) string {
	return strings.Repeat(bar+" | ", n-1) + bar
}

// join puts bars one after the other.
func join(bars ...string) string { return strings.Join(bars, " | ") }
