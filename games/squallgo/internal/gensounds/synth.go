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
	r := rand.New(rand.NewPCG(2027, seed))
	s := make([]float64, n)
	for i := range s {
		s[i] = float64(2*r.Float64()) - 1
	}
	return s
}

// timbre is the kind of a tone voice.
type timbre int

const (
	pluck timbre = iota // A plucked string: harmonics that die away, the high ones first.
	reed                // A reed organ: two detuned pulse waves.
	round               // A round bass: a sine with a soft octave.
	bell                // Partials that are not harmonic and ring for long.
)

// instrument is the sound of a tone voice.
type instrument struct {
	timbre          timbre
	volume          float64
	attack, release float64 // Seconds.
	decay           float64 // Seconds until a pluck or a bell has 37% of its volume.
	gate            float64 // The part of the length of a note for which it is held.
	vibrato         float64 // Depth in semitones of the reed. It starts after 0.18 seconds.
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

// The partials of a bell: frequency as a multiple of the note, volume, and how fast it dies.
var bellPartials = [...]struct{ ratio, volume, speed float64 }{
	{1, 0.7, 1}, {2.76, 0.25, 2.2}, {5.4, 0.1, 4},
}

// wave returns the sample t seconds after the start of a note, at phase p of the fundamental
// with dt cycles per sample. q is the phase of the second reed.
func (in instrument) wave(t, p, q, dt float64) float64 {
	switch in.timbre {
	case reed:
		return float64(0.5*pulse(math.Mod(p, 1), dt, 0.3)) + float64(0.5*pulse(q, float64(dt*1.006), 0.22))
	case round:
		return float64(0.8*sine(p)) + float64(0.22*sine(float64(2*p))) + float64(0.08*sine(float64(3*p)))
	case bell:
		v := 0.0
		for _, b := range bellPartials {
			if float64(dt*b.ratio) < 0.45 {
				v += float64(sine(float64(p*b.ratio)) * b.volume * math.Exp(-t*b.speed/in.decay))
			}
		}
		return v
	}
	v := 0.0
	for k := 1; k <= 7 && float64(dt*float64(k)) < 0.45; k++ {
		h := float64(k)
		v += float64(sine(float64(p*h)) / h * math.Exp(-t*(0.4+float64(0.6*h))/in.decay))
	}
	return float64(0.75 * v)
}

// note plays an event of a tone voice from the sample start on, held for n samples.
func (c canvas) note(in instrument, e event, start, n int) {
	const arpStep, slide = 1.0 / 30, 0.7 // Seconds per note of an arpeggio, part of a slide.
	held := max(int(float64(float64(n)*in.gate)), 1)
	release := int(float64(in.release * musicRate))
	// The phase p counts whole cycles, because the partials of a bell need them.
	p, q := 0.0, 0.0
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
		amp := min(1, t/max(in.attack, 0.002), float64(held+release-1-i)/(0.002*musicRate))
		if i >= held {
			amp = float64(amp * (1 - float64(i-held)/float64(release)))
		}
		c.add(start+i, float64(in.wave(t, p, q, dt)*amp*in.volume))
		p += dt
		q = math.Mod(q+float64(dt*1.006), 1)
	}
}

// drum is a sound of rain, thunder or the sea, made of noise and of a tone that slides down.
type drum struct {
	seconds     float64
	from, to    float64 // Frequencies of the tone.
	tone, noise float64 // Volumes.
	low, high   float64 // Cutoffs of the noise, 0 is none.
	swell       bool    // It rises and falls like a wave.
	ring        float64 // Frequency of a buoy bell, 0 is none.
	flash       float64 // How strong distant lightning answers the hit, 0 to 1.
}

var drums = map[byte]drum{
	'k': {seconds: 0.22, from: 120, to: 40, tone: 1, noise: 0.5, low: 500, flash: 0.6},       // Thunder kick.
	's': {seconds: 0.16, from: 220, to: 170, tone: 0.25, noise: 0.6, high: 1800, flash: 0.3}, // A gust of rain.
	'h': {seconds: 0.04, noise: 0.25, high: 6500},                                            // A drop.
	'o': {seconds: 0.25, noise: 0.18, high: 4000},                                            // A shower.
	'c': {seconds: 1.1, noise: 0.4, high: 2200, flash: 0.8},                                  // A crash.
	't': {seconds: 0.25, from: 150, to: 80, tone: 0.8, noise: 0.15, low: 1200, flash: 0.45},
	'm': {seconds: 0.2, from: 230, to: 130, tone: 0.7, noise: 0.15, low: 2000, flash: 0.35},
	'x': {seconds: 1.4, from: 70, to: 35, tone: 0.45, noise: 2.2, low: 220, flash: 1}, // A roll of thunder.
	'w': {seconds: 2.4, noise: 1.1, low: 700, swell: true},                            // A wave.
	'b': {seconds: 1.6, ring: 369.99, flash: 0.4},                                     // The buoy bell, F#4.
}

// samples returns the sound of the drum.
func (d drum) samples(seed uint64) []float64 {
	n := int(float64(d.seconds * musicRate))
	s := whiteNoise(seed, n)
	if d.low != 0 {
		lowPass(s, musicRate, d.low, false)
	}
	if d.high != 0 {
		highPass(s, musicRate, d.high)
	}
	phase := 0.0
	for i := range s {
		rest := 1 - float64(i)/float64(n)
		decay := float64(rest * rest)
		attack := min(1, float64(i)/20)
		if d.swell {
			x := sine(float64(0.5 * float64(i) / float64(n)))
			decay, attack = float64(x*x), 1
		}
		v := float64(s[i] * d.noise * decay)
		if d.tone != 0 {
			v += float64(sine(phase) * d.tone * decay)
			phase += (d.to + float64((d.from-d.to)*decay)) / musicRate
		}
		if d.ring != 0 {
			t := float64(i) / musicRate
			for _, b := range bellPartials {
				v += float64(sine(float64(d.ring*b.ratio*t)) * b.volume * math.Exp(-t*b.speed*3) * rest)
			}
		}
		s[i] = float64(v * attack)
	}
	return s
}
