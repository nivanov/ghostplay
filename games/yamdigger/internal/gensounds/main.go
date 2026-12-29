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

// Gensounds synthesizes the sound effects of Yam Digger and writes them as WAV files. Run it from
// the root of the repository:
//
//	go run ./games/yamdigger/internal/gensounds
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

// falling is a warble that can be looped: it has a whole number of cycles, and its pitch is the
// same at both ends. It has no fades.
func falling() []float64 {
	const seconds, base, depth, peak = 0.2, 600, 150, 0.35
	s := make([]float64, samples(seconds))
	for i := range s {
		t := float64(i) / rate
		phase := base*t + depth*seconds/(2*math.Pi)*math.Sin(2*math.Pi*t/seconds)
		s[i] = peak * triangle(math.Mod(phase+1, 1))
	}
	return s
}

// effects returns the samples of all sound effects by file name.
func effects() map[string][]float64 {
	return map[string][]float64{
		"shot.wav":  finish(tone(square, 1400, 300, 0.12, 0.1), 0.5),
		"brick.wav": finish(mix(noise(6000, 0.09), tone(square, 220, 110, 0.05, 0)), 0.6),
		"fall.wav":  falling(),
		"land.wav":  finish(mix(tone(triangle, 180, 60, 0.1, 0), noise(1500, 0.05)), 0.6),
		"yam.wav":   finish(melody(square, 0.05, 660, 880, 1320), 0.45),
		"door.wav":  finish(melody(square, 0.1, 262, 330, 392, 523, 392, 523, 659, 784), 0.45),
		"guard_killed.wav": finish(mix(tone(square, 700, 80, 0.3, 0.1),
			noise(3000, 0.15)), 0.6),
		"died.wav": finish(append(melody(square, 0.11, 494, 466, 440, 415),
			tone(triangle, 392, 65, 0.4, 0)...), 0.6),
		"level_done.wav": finish(slices.Concat(
			melody(square, 0.12, 523, 659, 784),
			melody(square, 0.24, 1047),
			melody(square, 0.12, 880),
			melody(square, 0.18, 1047),
			melody(square, 0.48, 1319),
		), 0.5),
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
	out := flag.String("out", "games/yamdigger/sounds", "folder for the WAV files")
	flag.Parse()
	for name, s := range effects() {
		if err := os.WriteFile(filepath.Join(*out, name), encode(s), 0o644); err != nil {
			log.Fatal(err)
		}
	}
}
