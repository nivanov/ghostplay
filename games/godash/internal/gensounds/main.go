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

// Gensounds synthesizes the sound effects of GoDash and writes them as WAV files. Run it from
// the root of the repository:
//
//	go run ./games/godash/internal/gensounds
package main

import (
	"bytes"
	"encoding/binary"
	"flag"
	"log"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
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

const (
	rate = 44100 // Samples per second, mono, 16 bits.
	fade = 0.004 // Seconds of fade-in and fade-out.
)

// wave returns a value from -1 to 1 for a phase from 0 to 1.
type wave func(phase float64) float64

func square(p float64) float64 {
	if p < 0.5 {
		return 1
	}
	return -1
}

// triangle starts at 0.
func triangle(p float64) float64 { return 1 - 4*math.Abs(math.Mod(p+0.25, 1)-0.5) }

func samples(seconds float64) int { return int(seconds * rate) }

// tone slides from the frequency from to the frequency to. Its volume goes down linearly from 1
// to end.
func tone(w wave, from, to, seconds, end float64) []float64 {
	s := make([]float64, samples(seconds))
	phase := 0.0
	for i := range s {
		t := float64(i) / float64(len(s))
		s[i] = w(phase) * (1 - (1-end)*t)
		phase = math.Mod(phase+from*math.Pow(to/from, t)/rate, 1)
	}
	return s
}

// noise is white noise that changes its value freq times per second and dies away.
func noise(freq, seconds float64) []float64 {
	r := rand.New(rand.NewPCG(1983, 1)) // A fixed seed gives identical files.
	s := make([]float64, samples(seconds))
	hold := max(int(rate/freq), 1)
	v := 0.0
	for i := range s {
		if i%hold == 0 {
			v = 2*r.Float64() - 1
		}
		d := 1 - float64(i)/float64(len(s))
		s[i] = v * d * d
	}
	return s
}

// mix adds two sounds that start at the same time.
func mix(a, b []float64) []float64 {
	if len(a) < len(b) {
		a, b = b, a
	}
	s := slices.Clone(a)
	for i, v := range b {
		s[i] += v
	}
	return s
}

// melody plays the notes one after the other, each seconds long.
func melody(w wave, seconds float64, freqs ...float64) []float64 {
	var s []float64
	for _, f := range freqs {
		s = append(s, finish(tone(w, f, f, seconds, 0.4), 1)...)
	}
	return s
}

// finish fades both ends, removes the DC offset and scales the sound to the peak.
func finish(s []float64, peak float64) []float64 {
	n := samples(fade)
	window := make([]float64, len(s))
	sum, weight := 0.0, 0.0
	for i := range s {
		window[i] = min(1, float64(i)/float64(n), float64(len(s)-1-i)/float64(n))
		s[i] *= window[i]
		sum += s[i]
		weight += window[i]
	}
	top := 0.0
	for i := range s {
		s[i] -= window[i] * sum / weight
		top = max(top, math.Abs(s[i]))
	}
	for i := range s {
		s[i] *= peak / top
	}
	return s
}

// loop returns a sound that can be repeated without a click: f gets the part of it from 0 to 1, and has to
// return the same for 0 and 1. It has no fades.
func loop(seconds, peak float64, f func(t float64) float64) []float64 {
	s := make([]float64, samples(seconds))
	top, sum := 0.0, 0.0
	for i := range s {
		s[i] = f(float64(i) / float64(len(s)))
		sum += s[i]
	}
	for i := range s {
		s[i] -= sum / float64(len(s))
		top = max(top, math.Abs(s[i]))
	}
	for i := range s {
		s[i] *= peak / top
	}
	return s
}

func sine(cycles float64) float64 { return math.Sin(2 * math.Pi * cycles) }

// amoeba is a deep bubbling.
func amoeba() []float64 {
	return loop(2, 0.35, func(t float64) float64 {
		pitch := 180*t + 3*sine(3*t) + 2*sine(5*t)
		return sine(pitch)*(0.6+0.4*sine(8*t)) + 0.5*sine(2*pitch)*max(0, sine(11*t))
	})
}

// magic is a high shimmer.
func magic() []float64 {
	return loop(1, 0.3, func(t float64) float64 {
		tremble := 0.6 + 0.4*sine(12*t)
		return tremble * (sine(1046*t+1.2*sine(6*t)) + 0.6*sine(1568*t+0.8*sine(9*t)) + 0.3*sine(2637*t))
	})
}

// uncover is the rustle of the cells at the start of a cave.
func uncover() []float64 {
	s := make([]float64, samples(1.1))
	r := rand.New(rand.NewPCG(1984, 1))
	for t := 0.0; t < 1; t += 0.028 {
		click := tone(triangle, 500+1500*r.Float64(), 300, 0.03, 0)
		copy(s[samples(t):], click)
	}
	return s
}

// bell is a note with an overtone that dies away.
func bell(freq, seconds float64) []float64 {
	return mix(tone(triangle, freq, freq, seconds, 0), scale(tone(triangle, 2.76*freq, 2.76*freq, seconds/2, 0), 0.4))
}

func scale(s []float64, f float64) []float64 {
	for i := range s {
		s[i] *= f
	}
	return s
}

// effects returns the samples of all sound effects by file name.
func effects() map[string][]float64 {
	return map[string][]float64{
		"dig.wav":     finish(noise(5000, 0.05), 0.35),
		"step.wav":    finish(tone(triangle, 260, 180, 0.03, 0), 0.25),
		"boulder.wav": finish(mix(tone(triangle, 140, 45, 0.16, 0), noise(1200, 0.08)), 0.6),
		"diamond.wav": finish(bell(1319, 0.25), 0.4), // Is played in 8 pitches.
		"take.wav":    finish(melody(square, 0.04, 880, 1175, 1760), 0.45),
		"push.wav":    finish(mix(noise(900, 0.12), tone(triangle, 90, 70, 0.12, 0.2)), 0.5),
		"explosion.wav": finish(mix(mix(noise(2500, 0.7), noise(500, 0.9)),
			tone(triangle, 120, 30, 0.6, 0)), 0.7),
		"exit.wav":    finish(slices.Concat(melody(square, 0.07, 523, 659, 784, 1047), bell(1568, 0.5)), 0.5),
		"born.wav":    finish(tone(square, 220, 1320, 0.22, 0.2), 0.4),
		"tick.wav":    finish(tone(square, 660, 660, 0.12, 0.3), 0.4), // Is played higher for each second.
		"timeout.wav": finish(append(melody(square, 0.16, 440, 415, 392), tone(square, 370, 92, 0.7, 0)...), 0.5),
		"cover.wav":   finish(uncover(), 0.35),
		"count.wav":   finish(tone(square, 990, 1100, 0.04, 0.3), 0.3),
		"life.wav":    finish(melody(square, 0.09, 659, 784, 1319, 1047, 1175, 1568), 0.5),
		"done.wav":    finish(slices.Concat(melody(square, 0.1, 523, 659, 784), bell(1047, 0.5)), 0.5),
		"amoeba.wav":  amoeba(),
		"magic.wav":   magic(),
	}
}

// encode returns the samples as a 16-bit mono WAV file.
func encode(s []float64) []byte {
	var b bytes.Buffer
	le := binary.LittleEndian
	size := uint32(2 * len(s))
	b.WriteString("RIFF")
	b.Write(le.AppendUint32(nil, 36+size))
	b.WriteString("WAVEfmt ")
	for _, v := range []any{
		uint32(16),           // Size of the format chunk.
		uint16(1), uint16(1), // PCM, one channel.
		uint32(rate), uint32(2 * rate), // Samples and bytes per second.
		uint16(2), uint16(16), // Bytes and bits per sample.
	} {
		binary.Write(&b, le, v) // Writing to a buffer can't fail.
	}
	b.WriteString("data")
	b.Write(le.AppendUint32(nil, size))
	for _, v := range s {
		b.Write(le.AppendUint16(nil, uint16(int16(math.Round(v*math.MaxInt16)))))
	}
	return b.Bytes()
}

func main() {
	out := flag.String("out", "games/godash/sounds", "folder for the WAV files")
	flag.Parse()
	for name, s := range effects() {
		if err := os.WriteFile(filepath.Join(*out, name), encode(s), 0o644); err != nil {
			log.Fatal(err)
		}
	}
}
