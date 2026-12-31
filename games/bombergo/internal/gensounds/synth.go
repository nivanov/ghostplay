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
	"math"
	"math/rand/v2"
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

// Products that are added are converted with float64(), so that no platform fuses them into one
// instruction and all of them make the same files.

const (
	musicRate  = 22050
	effectRate = 44100
)

// polyBLEP is the correction of a step of a pulse wave at phase p, with dt cycles per sample.
func polyBLEP(p, dt float64) float64 {
	switch {
	case p < dt:
		x := p / dt
		return float64(2*x) - float64(x*x) - 1
	case p > 1-dt:
		x := (p - 1) / dt
		return float64(x*x) + float64(2*x) + 1
	}
	return 0
}

// pulse is a band-limited pulse wave without DC offset.
func pulse(p, dt, duty float64) float64 {
	v := -1.0
	if p < duty {
		v = 1
	}
	v += polyBLEP(p, dt)
	v -= polyBLEP(math.Mod(p-duty+1, 1), dt)
	return v - (float64(2*duty) - 1)
}

// triangle starts at 0.
func triangle(p float64) float64 {
	return 1 - float64(4*math.Abs(math.Mod(p+0.25, 1)-0.5))
}

func sine(cycles float64) float64 { return math.Sin(float64(2 * math.Pi * cycles)) }

// freq returns the frequency of a MIDI note number. 69 is A4.
func freq(note float64) float64 { return float64(440 * math.Pow(2, (note-69)/12)) }

// lowPass is a one-pole filter. For a loop it starts with the state from the end of the loop.
func lowPass(s []float64, rate int, cutoff float64, isLoop bool) {
	a := 1 - math.Exp(-2*math.Pi*cutoff/float64(rate))
	v := 0.0
	if isLoop {
		for _, x := range s[max(0, len(s)-rate/10):] {
			v += float64(a * (x - v))
		}
	}
	for i, x := range s {
		v += float64(a * (x - v))
		s[i] = v
	}
}

// highPass removes what a low-pass lets through.
func highPass(s []float64, rate int, cutoff float64) {
	low := append([]float64(nil), s...)
	lowPass(low, rate, cutoff, false)
	for i := range s {
		s[i] -= low[i]
	}
}

// whiteNoise returns n random values from -1 to 1. A fixed seed gives identical files.
func whiteNoise(seed uint64, n int) []float64 {
	r := rand.New(rand.NewPCG(1985, seed))
	s := make([]float64, n)
	for i := range s {
		s[i] = float64(2*r.Float64()) - 1
	}
	return s
}

// instrument is the sound of a pulse or triangle voice.
type instrument struct {
	duty                            float64 // Of the pulse wave. 0 is the triangle.
	volume                          float64
	attack, decay, sustain, release float64 // Seconds, and the level of sustain from 0 to 1.
	gate                            float64 // The part of the length of a note for which it is held.
	vibrato                         float64 // Depth in semitones. It starts after 0.18 seconds.
}

// envelope returns the volume of a note t seconds after its start, while it is held.
func (in instrument) envelope(t float64) float64 {
	switch {
	case t < in.attack:
		return t / in.attack
	case t < in.attack+in.decay:
		return 1 - float64((1-in.sustain)*(t-in.attack)/in.decay)
	}
	return in.sustain
}

// canvas is the buffer of a voice. In a loop, what is behind the end goes on at the start.
type canvas struct {
	s      []float64
	isLoop bool
}

func (c canvas) add(i int, v float64) {
	if i >= len(c.s) {
		if !c.isLoop {
			return
		}
		i %= len(c.s)
	}
	c.s[i] += v
}

// note plays an event of a pulse or triangle voice from the sample start on, held for n samples.
func (c canvas) note(in instrument, e event, start, n int) {
	const arpStep, slide = 1.0 / 30, 0.7 // Seconds per note of an arpeggio, part of a slide.
	held := max(int(float64(float64(n)*in.gate)), 1)
	release := int(float64(in.release * musicRate))
	phase, level := 0.0, 0.0
	for i := range held + release {
		t := float64(i) / musicRate
		pitch := e.pitches[int(t/arpStep)%len(e.pitches)]
		if e.slideTo != 0 {
			done := min(1, float64(i)/float64(float64(held)*slide))
			pitch += float64((e.slideTo - pitch) * done)
		}
		if in.vibrato != 0 && t > 0.18 {
			pitch += float64(in.vibrato * sine(float64(5.5*(t-0.18))))
		}
		dt := freq(pitch) / musicRate
		v := 0.0
		if in.duty == 0 {
			v = triangle(phase)
		} else {
			v = pulse(phase, dt, in.duty)
		}
		if i < held {
			level = in.envelope(t)
		}
		amp := level
		if i >= held {
			amp = float64(level * (1 - float64(i-held)/float64(release)))
		}
		// 2 ms at both ends against clicks.
		amp = float64(amp * min(1, t/0.002, float64(held+release-1-i)/(0.002*musicRate)))
		c.add(start+i, float64(v*amp*in.volume))
		phase = math.Mod(phase+dt, 1)
	}
}

// drum is a drum sound that is made of noise and of tones that slide down.
type drum struct {
	seconds       float64
	from, to      float64 // Frequencies of the tone.
	tone, noise   float64 // Volumes.
	low, high     float64 // Cutoffs of the noise, 0 is none.
	ring          float64 // Volume of the metal partials of an anvil.
	isFuseCrackle bool    // It lasts as long as its note.
}

var drums = map[byte]drum{
	'k': {seconds: 0.13, from: 150, to: 45, tone: 1, noise: 0.15, low: 1500},
	's': {seconds: 0.14, from: 240, to: 160, tone: 0.4, noise: 0.7, high: 900},
	'h': {seconds: 0.035, noise: 0.3, high: 6000},
	'o': {seconds: 0.16, noise: 0.25, high: 5000},
	'c': {seconds: 0.9, noise: 0.45, high: 3000},
	't': {seconds: 0.18, from: 180, to: 90, tone: 0.8, noise: 0.1, low: 2000},
	'm': {seconds: 0.16, from: 270, to: 140, tone: 0.7, noise: 0.1, low: 3000},
	'x': {seconds: 0.45, from: 110, to: 70, tone: 0.5, noise: 0.5, low: 3500, ring: 0.45},
	'f': {noise: 0.45, high: 3500, isFuseCrackle: true},
}

// samples returns the sound of the drum. n is the length of the note.
func (d drum) samples(seed uint64, n int) []float64 {
	if !d.isFuseCrackle {
		n = int(float64(d.seconds * musicRate))
	}
	s := whiteNoise(seed, n)
	if d.low != 0 {
		lowPass(s, musicRate, d.low, false)
	}
	if d.high != 0 {
		highPass(s, musicRate, d.high)
	}
	crackle := whiteNoise(seed+100, n/80+1)
	phase := 0.0
	for i := range s {
		rest := 1 - float64(i)/float64(n)
		decay := float64(rest * rest)
		if d.isFuseCrackle { // A hiss with sparks.
			spark := max(0, crackle[i/80])
			decay = float64(min(1, float64(i)/200, float64(n-1-i)/200) * (0.35 + float64(2*spark*spark*spark)))
		}
		v := float64(s[i] * d.noise * decay)
		if d.tone != 0 {
			v += float64(sine(phase) * d.tone * decay)
			phase += (d.to + float64((d.from-d.to)*decay)) / musicRate
		}
		if d.ring != 0 {
			t := float64(i) / musicRate
			metal := sine(float64(523*t)) + sine(float64(1291*t)) + float64(0.7*sine(float64(2137*t))) + float64(0.5*sine(float64(3319*t)))
			v += float64(metal * d.ring * 0.4 * decay * decay)
		}
		s[i] = float64(v * min(1, float64(i)/20))
	}
	return s
}
