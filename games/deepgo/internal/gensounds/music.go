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
	"math"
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

// This file has the music and how it is put together. Each song is made of sections of 4 bars with 4 beats.
//
// Notes are written as "pitch:beats", for example "G3:1". Several pitches with a "+" sound together, and "-"
// is a rest. A "|" ends a bar. Patterns of drums have 16 steps in a bar: X is loud, x normal, o soft and . is
// nothing.

// part is one instrument of a song.
type part struct {
	name     string
	inst     instrument
	drum     drum
	gain     float64
	send     float64         // How much goes into the reverb.
	echo     float64         // How much goes into the delay.
	legato   float64         // Part of the length of a note that it is held, 1 if 0.
	sections map[byte]string // Notes or patterns by the letter of the section.
	isMelody bool            // Whether it is the tune that has to be heard.
}

type song struct {
	name    string
	bpm     float64
	form    string  // Letters of the sections. A 'a' is the A part with another end.
	seconds float64 // The length of a jingle. A loop has 0, and its length is that of the form.
	scale   string  // The pitch classes that the notes may have.
	reverb  float64 // Feedback of the reverb.
	level   float64 // RMS of the mix in dBFS.
	parts   []part
}

func (s song) isLoop() bool { return s.seconds == 0 }

// stems has the mix and the parts that went into it, before the effects and the limiter.
type stems struct {
	mix    []float64
	melody []float64
	rest   []float64
}

var pitchClasses = map[byte]int{'C': 0, 'D': 2, 'E': 4, 'F': 5, 'G': 7, 'A': 9, 'B': 11}

// parsePitch returns the MIDI number of a note like "Bb3" or "C#5".
func parsePitch(s string) (int, error) {
	pc, ok := pitchClasses[s[0]]
	rest := s[1:]
	switch {
	case strings.HasPrefix(rest, "#"):
		pc, rest = pc+1, rest[1:]
	case strings.HasPrefix(rest, "b"):
		pc, rest = pc-1, rest[1:]
	}
	octave, err := strconv.Atoi(rest)
	if !ok || err != nil {
		return 0, fmt.Errorf("bad pitch %q", s)
	}
	return 12*(octave+1) + pc, nil
}

type note struct {
	at, beats float64 // In beats from the start of the section.
	pitches   []int
}

// parseNotes returns the notes of a section and checks that each bar has 4 beats.
func parseNotes(text string) ([]note, error) {
	var notes []note
	at := 0.0
	for i, bar := range strings.Split(text, "|") {
		start := at
		for _, field := range strings.Fields(bar) {
			pitches, length, ok := strings.Cut(field, ":")
			beats, err := strconv.ParseFloat(length, 64)
			if !ok || err != nil {
				return nil, fmt.Errorf("bad note %q", field)
			}
			if pitches != "-" {
				n := note{at: at, beats: beats}
				for _, p := range strings.Split(pitches, "+") {
					pitch, err := parsePitch(p)
					if err != nil {
						return nil, err
					}
					n.pitches = append(n.pitches, pitch)
				}
				notes = append(notes, n)
			}
			at += beats
		}
		if math.Abs(at-start-4) > 1e-9 {
			return nil, fmt.Errorf("bar %d has %g beats: %q", i+1, at-start, bar)
		}
	}
	return notes, nil
}

// section returns the text of a section. A small letter without an own text is the same as the capital one.
func (p part) section(letter byte) string {
	if s, ok := p.sections[letter]; ok {
		return s
	}
	return p.sections[letter&^0x20]
}

// add puts the samples into buf from the position at. In a loop, what is past the end goes to the start.
func add(buf, s []float64, at int, gain float64, isLoop bool) {
	for i, v := range s {
		j := at + i
		if isLoop {
			j = ((j % len(buf)) + len(buf)) % len(buf)
		} else if j < 0 || j >= len(buf) {
			continue
		}
		buf[j] += gain * v
	}
}

// render makes the samples of the song.
func (s song) render() stems {
	beat := 60 / s.bpm
	length := s.seconds
	if s.isLoop() {
		length = float64(4*4*len(s.form)) * beat
	}
	n := int(math.Round(length * musicRate))
	dry, send, echo := make([]float64, n), make([]float64, n), make([]float64, n)
	res := stems{melody: make([]float64, n), rest: make([]float64, n)}
	for i, p := range s.parts {
		r := newRand(uint64(i) + uint64(len(s.name))*100 + uint64(s.bpm)*1000)
		track := make([]float64, n)
		put := func(samples []float64, beats, gain, jitter float64) {
			at := beats*beat + jitter*(r.Float64()-0.5)
			add(track, samples, int(math.Round(at*musicRate)), gain, s.isLoop())
		}
		for k := range len(s.form) {
			bar := float64(16 * k)
			text := p.section(s.form[k])
			if p.drum != nil {
				steps := strings.ReplaceAll(strings.ReplaceAll(text, " ", ""), "|", "")
				for j := range 64 {
					if len(steps) == 0 {
						break
					}
					velocity := map[byte]float64{'X': 1, 'x': 0.65, 'o': 0.35}[steps[j%len(steps)]]
					if velocity > 0 {
						put(p.drum(r), bar+float64(j)/4, velocity*(0.9+0.2*r.Float64()), 0.004)
					}
				}
				continue
			}
			if text == "" {
				continue
			}
			notes, err := parseNotes(text)
			if err != nil {
				panic(fmt.Sprintf("%s, %s, section %c: %v", s.name, p.name, s.form[k], err))
			}
			for _, nt := range notes {
				velocity := 0.82 + 0.14*r.Float64()
				switch {
				case math.Mod(nt.at, 4) == 0:
					velocity += 0.1 // The first beat of a bar.
				case math.Mod(nt.at, 1) != 0:
					velocity -= 0.06
				}
				hold := nt.beats * beat
				if p.legato > 0 {
					hold *= p.legato
				}
				for _, pitch := range nt.pitches {
					put(p.inst(r, pitch, hold), bar+nt.at, velocity/math.Sqrt(float64(len(nt.pitches))), 0.009)
				}
			}
		}
		sum := res.rest
		if p.isMelody {
			sum = res.melody
		}
		for j, v := range track {
			sum[j] += p.gain * v
			dry[j] += p.gain * v
			send[j] += p.gain * p.send * v
			echo[j] += p.gain * p.echo * v
		}
	}
	delayed := circular(echo, s.isLoop(), delay(int(0.75*beat*musicRate), 0.4))
	wet := circular(send, s.isLoop(), reverb(s.reverb))
	for j := range dry {
		dry[j] += wet[j] + delayed[j]
	}
	hp := newFilter(highPass, 35, 0.7, musicRate)
	dry = circular(dry, s.isLoop(), hp.next)
	res.mix = master(dry, s.level)
	if !s.isLoop() {
		// A jingle starts and ends with silence.
		for j := range res.mix {
			res.mix[j] *= min(1, float64(j)/(0.003*musicRate), float64(n-1-j)/(0.4*musicRate))
		}
	}
	return res
}

// circular runs the samples through an effect. For a loop it does it three times and keeps the last result, so
// that the tails of the end are at the start.
func circular(s []float64, isLoop bool, effect func(float64) float64) []float64 {
	passes := 1
	if isLoop {
		passes = 3
	}
	out := make([]float64, len(s))
	for range passes {
		for i, v := range s {
			out[i] = effect(v)
		}
	}
	return out
}

// delay returns the repeats of a sound, without the sound itself.
func delay(n int, feedback float64) func(float64) float64 {
	line := make([]float64, n)
	lp := newFilter(lowPass, 3000, 0.7, musicRate)
	i := 0
	return func(x float64) float64 {
		y := line[i]
		line[i] = lp.next(x + feedback*y)
		i = (i + 1) % n
		return y
	}
}

// reverb is a small room after Schroeder: four combs and two all-pass filters.
func reverb(feedback float64) func(float64) float64 {
	combs := []func(float64) float64{}
	for _, n := range []int{655, 818, 906, 964} {
		combs = append(combs, delay(n, feedback))
	}
	allPass := func(n int) func(float64) float64 {
		line := make([]float64, n)
		i := 0
		return func(x float64) float64 {
			y := line[i] - 0.6*x
			line[i] = x + 0.6*y
			i = (i + 1) % n
			return y
		}
	}
	first, second := allPass(221), allPass(75)
	return func(x float64) float64 {
		sum := 0.0
		for _, c := range combs {
			sum += c(x)
		}
		return second(first(sum / 4))
	}
}

// master sets the loudness and limits the peaks softly.
func master(s []float64, level float64) []float64 {
	const knee, ceiling = 0.5, 0.88
	mean, sum := 0.0, 0.0
	for _, v := range s {
		mean += v / float64(len(s))
	}
	for _, v := range s {
		sum += (v - mean) * (v - mean)
	}
	gain := math.Pow(10, level/20) / math.Sqrt(sum/float64(len(s)))
	out := make([]float64, len(s))
	for i, v := range s {
		x := (v - mean) * gain
		if a := math.Abs(x); a > knee {
			x = math.Copysign(knee+(ceiling-knee)*math.Tanh((a-knee)/(ceiling-knee)), x)
		}
		out[i] = x
	}
	return out
}
