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
//	-:4                a rest
//	~:8                the note before goes on
//	A3+C4+E4:16        a fast arpeggio in place of a chord
//	C4>G4:4            a slide
//	k+h:2              drums that hit at the same time
//	|                  the end of a bar: each bar before and after it has 16 sixteenths
const barLength = 16

// event is a note or a drum hit.
type event struct {
	start, length int       // In sixteenths.
	pitches       []float64 // MIDI note numbers. More than one is an arpeggio.
	slideTo       float64   // 0 is no slide.
	drums         string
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
func parse(text string, isDrums bool) ([]event, int, error) {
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
				if _, ok := drums[name[0]]; len(name) != 1 || !ok {
					return nil, 0, fmt.Errorf("unknown drum %q", token)
				}
				e.drums += name
			}
		default:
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

// follow writes one bar for each chord of the chart, such as "Am F G E7", with the rhythm. In
// the rhythm, a letter stands for a note of the chord: R root, T third, F fifth, O octave,
// U and G third and fifth an octave up, L and N a semitone below and above the root. The root is
// in the octave from low to the note below low+12.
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
		steps := map[byte]int{'R': 0, 'T': third, 'F': fifth, 'O': 12, 'U': 12 + third, 'G': 12 + fifth, 'L': -1, 'N': 1}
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
