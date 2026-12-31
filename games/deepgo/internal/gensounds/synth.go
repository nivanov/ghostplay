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

// This file has the oscillators, filters and instruments.

const (
	musicRate  = 22050
	effectRate = 44100
)

// newRand returns random numbers with a fixed seed, so that the files are always the same.
func newRand(seed uint64) *rand.Rand { return rand.New(rand.NewPCG(seed, 2027)) }

func noise(r *rand.Rand) float64 { return 2*r.Float64() - 1 }

func sine(cycles float64) float64 { return math.Sin(2 * math.Pi * cycles) }

// freq returns the frequency of a MIDI note number.
func freq(note int) float64 { return 440 * math.Pow(2, float64(note-69)/12) }

// blep removes most of the aliasing of a step of an oscillator. p is the phase and d its change per sample.
func blep(p, d float64) float64 {
	switch {
	case p < d:
		p /= d
		return p + p - p*p - 1
	case p > 1-d:
		p = (p - 1) / d
		return p*p + p + p + 1
	}
	return 0
}

func saw(p, d float64) float64 { return 2*p - 1 - blep(p, d) }

// pulse is high for the part width of each cycle.
func pulse(p, d, width float64) float64 {
	v := -1.0
	if p < width {
		v = 1
	}
	return v + blep(p, d) - blep(math.Mod(p+1-width, 1), d)
}

// filter is a biquad filter.
type filter struct {
	b0, b1, b2, a1, a2 float64
	x1, x2, y1, y2     float64
}

type filterKind int

const (
	lowPass filterKind = iota
	highPass
	bandPass
)

// set changes the frequency and the quality, and keeps the state.
func (f *filter) set(kind filterKind, cutoff, q float64, rate int) {
	w := 2 * math.Pi * min(cutoff, 0.45*float64(rate)) / float64(rate)
	alpha, cos := math.Sin(w)/(2*q), math.Cos(w)
	a0 := 1 + alpha
	switch kind {
	case lowPass:
		f.b0, f.b1, f.b2 = (1-cos)/2, 1-cos, (1-cos)/2
	case highPass:
		f.b0, f.b1, f.b2 = (1+cos)/2, -1-cos, (1+cos)/2
	case bandPass:
		f.b0, f.b1, f.b2 = alpha, 0, -alpha
	}
	f.b0, f.b1, f.b2 = f.b0/a0, f.b1/a0, f.b2/a0
	f.a1, f.a2 = -2*cos/a0, (1-alpha)/a0
}

func (f *filter) next(x float64) float64 {
	y := f.b0*x + f.b1*f.x1 + f.b2*f.x2 - f.a1*f.y1 - f.a2*f.y2
	f.x2, f.x1, f.y2, f.y1 = f.x1, x, f.y1, y
	return y
}

func newFilter(kind filterKind, cutoff, q float64, rate int) *filter {
	f := &filter{}
	f.set(kind, cutoff, q, rate)
	return f
}

// envelope returns the volume at the time t of a note that is held for hold seconds. It rises in attack
// seconds, falls to sustain in decay seconds and dies away in release seconds. It starts and ends at 0.
type envelope struct{ attack, decay, sustain, release float64 }

func (e envelope) at(t, hold float64) float64 {
	level := func(t float64) float64 {
		if t < e.attack {
			return t / e.attack
		}
		return e.sustain + (1-e.sustain)*math.Exp(-3*(t-e.attack)/e.decay)
	}
	if t < hold {
		return level(t)
	}
	x := max(0, 1-(t-hold)/e.release)
	return level(hold) * x * x
}

// instrument returns the samples of a note of the MIDI number note that is held for hold seconds, with the
// release after it.
type instrument func(r *rand.Rand, note int, hold float64) []float64

// voice makes an instrument from an envelope and a function that returns the next sample at the time t.
func voice(e envelope, osc func(r *rand.Rand, f float64) func(t float64) float64) instrument {
	return func(r *rand.Rand, note int, hold float64) []float64 {
		next := osc(r, freq(note))
		s := make([]float64, int((hold+e.release)*musicRate))
		for i := range s {
			t := float64(i) / musicRate
			s[i] = next(t) * e.at(t, hold)
		}
		return s
	}
}

// phaser returns a function that gives the phase of an oscillator sample by sample, and its change.
func phaser(f float64) func(bend float64) (p, d float64) {
	p := 0.0
	return func(bend float64) (float64, float64) {
		d := f * (1 + bend) / musicRate
		p = math.Mod(p+d, 1)
		return p, d
	}
}

// vibrato starts after a short time.
func vibrato(t, speed, depth float64) float64 {
	return depth * min(1, max(0, t-0.15)*4) * sine(speed*t)
}

// clarinet is a bass clarinet: a filtered square wave with a little breath.
var clarinet = voice(envelope{0.03, 0.2, 0.8, 0.09}, func(r *rand.Rand, f float64) func(float64) float64 {
	osc, lp := phaser(f), newFilter(lowPass, min(6*f, 1900), 0.9, musicRate)
	breath := newFilter(bandPass, 1400, 1, musicRate)
	return func(t float64) float64 {
		p, d := osc(vibrato(t, 5, 0.005))
		return lp.next(pulse(p, d, 0.5)) + 0.12*breath.next(noise(r))*math.Exp(-12*t)
	}
})

// pluck is a plucked string after Karplus and Strong.
var pluck = voice(envelope{0.003, 1.6, 0, 0.2}, func(r *rand.Rand, f float64) func(float64) float64 {
	// The period is not a whole number of samples.
	period := musicRate/f - 0.5
	line := make([]float64, int(period)+2)
	soft := newFilter(lowPass, 2500, 0.7, musicRate)
	for i := range line {
		line[i] = soft.next(noise(r))
	}
	i := 0
	return func(float64) float64 {
		n := len(line)
		whole := int(period)
		frac := period - float64(whole)
		a, b := line[(i-whole+n)%n], line[(i-whole-1+n)%n]
		v := a*(1-frac) + b*frac
		line[i] = 0.999 * (v + line[(i-whole-1+n)%n]*(1-frac) + line[(i-whole-2+2*n)%n]*frac) / 2
		i = (i + 1) % n
		return v
	}
})

// marimba is a warm wooden bar.
var marimba = voice(envelope{0.004, 0.6, 0.05, 0.12}, func(_ *rand.Rand, f float64) func(float64) float64 {
	return func(t float64) float64 {
		return sine(f*t) + 0.3*sine(3.93*f*t)*math.Exp(-14*t) + 0.08*sine(9.2*f*t)*math.Exp(-40*t) +
			0.15*sine(2*f*t)*math.Exp(-5*t)
	}
})

// walkingBass is a plucked double bass.
var walkingBass = voice(envelope{0.008, 0.6, 0.3, 0.06}, func(_ *rand.Rand, f float64) func(float64) float64 {
	return func(t float64) float64 {
		return math.Tanh(1.4 * (sine(f*t) + 0.45*sine(2*f*t)*math.Exp(-4*t) + 0.25*sine(3*f*t)*math.Exp(-9*t)))
	}
})

// stab is a short chord of a small organ.
var stab = voice(envelope{0.006, 0.12, 0.15, 0.05}, func(_ *rand.Rand, f float64) func(float64) float64 {
	osc, lp := phaser(f), newFilter(lowPass, 1300, 0.8, musicRate)
	return func(float64) float64 {
		p, d := osc(0)
		return lp.next(saw(p, d))
	}
})

// gear is the riff of the mine: a saw wave with a filter that snaps shut.
var gear = voice(envelope{0.004, 0.18, 0.3, 0.05}, func(_ *rand.Rand, f float64) func(float64) float64 {
	osc, lp := phaser(f), &filter{}
	i := 0
	return func(t float64) float64 {
		if i%32 == 0 {
			lp.set(lowPass, 350+1800*math.Exp(-18*t), 2.2, musicRate)
		}
		i++
		p, d := osc(0)
		return math.Tanh(1.5 * lp.next(saw(p, d)))
	}
})

// whistle is a narrow pulse, like a small steam pipe.
var whistle = voice(envelope{0.012, 0.3, 0.55, 0.08}, func(_ *rand.Rand, f float64) func(float64) float64 {
	osc, lp := phaser(f), newFilter(lowPass, 2600, 0.7, musicRate)
	return func(t float64) float64 {
		p, d := osc(vibrato(t, 6, 0.004))
		return lp.next(pulse(p, d, 0.25))
	}
})

// glass is a bell made with frequency modulation.
var glass = voice(envelope{0.005, 0.9, 0, 0.25}, func(_ *rand.Rand, f float64) func(float64) float64 {
	return func(t float64) float64 {
		return sine(f*t+0.22*math.Exp(-6*t)*sine(3*f*t)) + 0.15*sine(2*f*t)*math.Exp(-5*t)
	}
})

// flute is a soft lead with a slow attack.
var flute = voice(envelope{0.07, 0.5, 0.75, 0.2}, func(r *rand.Rand, f float64) func(float64) float64 {
	osc := phaser(f)
	p := 0.0
	air := newFilter(bandPass, 2*f, 3, musicRate)
	return func(t float64) float64 {
		_, d := osc(vibrato(t, 5, 0.006))
		p += d
		return sine(p) + 0.18*sine(2*p) + 0.06*sine(3*p) + 0.15*air.next(noise(r))
	}
})

// deep is a round and soft bass.
var deep = voice(envelope{0.03, 1.5, 0.5, 0.2}, func(_ *rand.Rand, f float64) func(float64) float64 {
	return func(t float64) float64 { return sine(f*t) + 0.2*sine(2*f*t) + 0.06*sine(3*f*t) }
})

// pad is a quiet bed of two voices that are a little out of tune.
var pad = voice(envelope{0.35, 1, 0.8, 0.6}, func(_ *rand.Rand, f float64) func(float64) float64 {
	tri := func(p float64) float64 { return 4*math.Abs(math.Mod(p, 1)-0.5) - 1 }
	return func(t float64) float64 { return (tri(f*1.003*t) + tri(f*0.997*t+0.3)) / 2 }
})

// brass is a low brass section: two saw waves with a filter that opens.
var brass = voice(envelope{0.035, 0.4, 0.75, 0.12}, func(_ *rand.Rand, f float64) func(float64) float64 {
	a, b, lp := phaser(f*1.004), phaser(f*0.996), &filter{}
	i := 0
	return func(t float64) float64 {
		if i%32 == 0 {
			lp.set(lowPass, 250+min(1, t/0.07)*(700+900*math.Exp(-5*t)+2*f), 1.1, musicRate)
		}
		i++
		p, d := a(vibrato(t, 5, 0.004))
		q, e := b(0)
		return math.Tanh(1.3 * lp.next((saw(p, d)+saw(q, e))/2))
	}
})

// drum returns the samples of a hit of a percussion instrument.
type drum func(r *rand.Rand) []float64

func hit(seconds float64, f func(t float64) float64) []float64 {
	s := make([]float64, int(seconds*musicRate))
	for i := range s {
		t := float64(i) / musicRate
		// Both ends are faded, so that there is no click.
		s[i] = f(t) * min(1, t/0.002, (seconds-t)/(seconds/4))
	}
	return s
}

// thump is a drum whose pitch falls from from to to.
func thump(from, to, seconds, noisy float64) drum {
	return func(r *rand.Rand) []float64 {
		phase := 0.0
		lp := newFilter(lowPass, 1800, 0.7, musicRate)
		return hit(seconds, func(t float64) float64 {
			phase += (to + (from-to)*math.Exp(-25*t)) / musicRate
			return math.Exp(-5*t/seconds)*sine(phase) + noisy*lp.next(noise(r))*math.Exp(-60*t)
		})
	}
}

// rustle is noise through a filter, for shakers and ticks.
func rustle(kind filterKind, cutoff, q, attack, decay float64) drum {
	return func(r *rand.Rand) []float64 {
		f := newFilter(kind, cutoff, q, musicRate)
		return hit(attack+4*decay, func(t float64) float64 {
			return f.next(noise(r)) * min(t/attack, math.Exp(-(t-attack)/decay))
		})
	}
}

// clank is a small piece of metal.
func clank(base float64) drum {
	return func(*rand.Rand) []float64 {
		return hit(0.18, func(t float64) float64 {
			return (sine(base*t) + 0.7*sine(1.47*base*t) + 0.5*sine(2.09*base*t)*math.Exp(-20*t)) * math.Exp(-28*t) / 2
		})
	}
}
