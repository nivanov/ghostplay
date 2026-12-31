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

// This file has the sound effects. Those with a pitch use D F G A C, which fits the music of the title and of
// the regions 1, 2 and 4. For region 3 the game plays them a half step lower.

// clip is an effect in the making.
type clip []float64

func newClip(seconds float64) clip { return make(clip, int(seconds*effectRate)) }

// add puts f into the clip from the time at for the given seconds. f gets the time from its own start.
func (c clip) add(at, seconds float64, f func(t float64) float64) {
	start := int(at * effectRate)
	for i := range int(seconds * effectRate) {
		t := float64(i) / effectRate
		if start+i < len(c) {
			c[start+i] += f(t) * min(1, t/0.002, (seconds-t)/0.008)
		}
	}
}

// noiseBand adds noise through a filter whose frequency goes from from to to.
func (c clip) noiseBand(r *rand.Rand, at, seconds float64, kind filterKind, from, to, q float64,
	loudness func(t float64) float64) {
	f := &filter{}
	i := 0
	c.add(at, seconds, func(t float64) float64 {
		if i%32 == 0 {
			f.set(kind, from*math.Pow(to/from, t/seconds), q, effectRate)
		}
		i++
		return f.next(noise(r)) * loudness(t)
	})
}

// drop adds a sine whose pitch falls from from to to.
func (c clip) drop(at, seconds, from, to, fall, decay, gain float64) {
	phase := 0.0
	c.add(at, seconds, func(t float64) float64 {
		phase += (to + (from-to)*math.Exp(-t/fall)) / effectRate
		return gain * sine(phase) * math.Exp(-t/decay)
	})
}

// chime adds a bell at a MIDI note.
func (c clip) chime(at, seconds float64, note int, decay, gain float64) {
	f := freq(note)
	c.add(at, seconds, func(t float64) float64 {
		return gain * math.Exp(-t/decay) *
			(sine(f*t) + 0.35*sine(2.01*f*t)*math.Exp(-2*t/decay) + 0.2*sine(3*f*t+0.3*sine(f*t))*math.Exp(-4*t/decay))
	})
}

// reed adds a buzzing tone at a MIDI note.
func (c clip) reed(at, seconds float64, note int, cutoff, gain float64) {
	f, phase := freq(note), 0.0
	lp := newFilter(lowPass, cutoff, 1.2, effectRate)
	c.add(at, seconds, func(t float64) float64 {
		phase = math.Mod(phase+f/effectRate, 1)
		return gain * lp.next(pulse(phase, f/effectRate, 0.4)) * min(1, t/0.01) * (1 - 0.6*t/seconds)
	})
}

func dying(decay float64) func(float64) float64 {
	return func(t float64) float64 { return math.Exp(-t / decay) }
}

// finish fades both ends, removes the DC offset and scales the clip to the peak.
func (c clip) finish(peak float64) []float64 {
	n := 0.003 * effectRate
	sum, weight, top := 0.0, 0.0, 0.0
	window := func(i int) float64 { return min(1, float64(i)/n, float64(len(c)-1-i)/n) }
	for i := range c {
		c[i] *= window(i)
		sum += c[i]
		weight += window(i)
	}
	for i := range c {
		c[i] -= window(i) * sum / weight
		top = max(top, math.Abs(c[i]))
	}
	for i := range c {
		c[i] *= peak / top
	}
	return c
}

// The MIDI numbers of the notes of the effects.
const (
	d3, f3, g3 = 50, 53, 55
	d4, f4, a4 = 62, 65, 69
	c5, d5, f5 = 72, 74, 77
	g5, a5     = 79, 81
	c6, d6, a6 = 84, 86, 93
)

// dig is a bite of a spade into earth.
func dig(seed uint64, pitch float64) []float64 {
	r, c := newRand(seed), newClip(0.09)
	c.noiseBand(r, 0, 0.09, bandPass, pitch, pitch/2, 1.1, dying(0.022))
	c.noiseBand(r, 0.025, 0.04, highPass, 2500, 2500, 0.7, func(t float64) float64 { return 0.15 * math.Exp(-t/0.01) })
	c.drop(0, 0.06, pitch/4, pitch/8, 0.02, 0.02, 0.5)
	return c.finish(0.45)
}

// gold is two bright coins an octave apart. The game plays it higher along a trail.
func gold() []float64 {
	c := newClip(0.22)
	c.chime(0, 0.1, d5, 0.04, 0.7)
	c.chime(0.035, 0.185, d6, 0.06, 1)
	return c.finish(0.5)
}

// relic is a slow shining run.
func relic() []float64 {
	c := newClip(1.2)
	for i, n := range []int{d5, f5, a5, c6, d6, a6} {
		gain := 1 - 0.1*float64(i)
		c.chime(0.09*float64(i), 0.7, n, 0.22, gain)
		c.chime(0.09*float64(i)+0.12, 0.5, n, 0.15, 0.3*gain)
	}
	return c.finish(0.65)
}

// throwing is a swish that rises.
func throwing() []float64 {
	r, c := newRand(4), newClip(0.22)
	c.noiseBand(r, 0, 0.22, bandPass, 500, 2800, 2.5, func(t float64) float64 { return math.Sin(math.Pi * t / 0.22) })
	return c.finish(0.45)
}

// catch is a soft clasp of the hand: two short notes upward.
func catch() []float64 {
	c := newClip(0.16)
	c.chime(0, 0.07, g5-12, 0.025, 0.7)
	c.chime(0.05, 0.11, d5, 0.035, 1)
	c.drop(0, 0.04, 300, 150, 0.01, 0.012, 0.6)
	return c.finish(0.45)
}

// dazzle is a flash that rings and trembles.
func dazzle() []float64 {
	r, c := newRand(6), newClip(0.55)
	c.noiseBand(r, 0, 0.08, highPass, 3000, 6000, 0.7, dying(0.015))
	for _, v := range []struct {
		note int
		gain float64
	}{{a5, 1}, {d6, 0.7}, {a6, 0.3}} {
		f := freq(v.note)
		c.add(0.01, 0.54, func(t float64) float64 {
			return v.gain * sine(f*t+0.8*math.Exp(-t/0.1)*sine(f/2*t)) * math.Exp(-t/0.18) * (0.65 + 0.35*sine(18*t))
		})
	}
	return c.finish(0.55)
}

// kick is a hard low punch.
func kick() []float64 {
	r, c := newRand(7), newClip(0.2)
	c.drop(0, 0.2, 260, 55, 0.025, 0.06, 1)
	c.noiseBand(r, 0, 0.05, lowPass, 4000, 800, 0.7, dying(0.01))
	return c.finish(0.7)
}

// slideLoop is a rumble with a rattle that goes on as long as a creature slides.
func slideLoop() []float64 {
	const seconds = 0.5
	r := newRand(8)
	raw := make([]float64, int(seconds*effectRate))
	for i := range raw {
		raw[i] = noise(r)
	}
	low := newFilter(lowPass, 500, 0.8, effectRate)
	high := newFilter(bandPass, 1700, 2, effectRate)
	s := circular(raw, true, func(x float64) float64 { return low.next(x) + 0.35*high.next(x) })
	top, mean := 0.0, 0.0
	for i := range s {
		t := float64(i) / effectRate
		s[i] *= 0.65 + 0.35*sine(16*t) // 8 whole cycles.
		mean += s[i] / float64(len(s))
	}
	for i := range s {
		s[i] -= mean
		top = max(top, math.Abs(s[i]))
	}
	for i := range s {
		s[i] *= 0.45 / top
	}
	return s
}

// burst is the pop of creatures. More of them are louder and longer, and add a note to a chord.
func burst(n int) []float64 {
	seconds := 0.3 + 0.15*float64(n)
	r, c := newRand(uint64(9+n)), newClip(seconds)
	c.noiseBand(r, 0, seconds, lowPass, 5000, 200, 0.8, dying(seconds/5))
	c.drop(0, seconds, 200, 45, 0.04, seconds/4, 0.9)
	for i, note := range []int{d4, a4, d5, f5}[:n] {
		c.chime(0.05+0.07*float64(i), seconds-0.05-0.07*float64(i), note+12, 0.1+0.03*float64(n), 0.45)
	}
	return c.finish(0.52 + 0.08*float64(n))
}

// web is a dry tearing of threads.
func web() []float64 {
	r, c := newRand(14), newClip(0.16)
	for i := range 9 {
		c.noiseBand(r, 0.015*float64(i), 0.025, highPass, 3000+500*float64(i%3), 5000, 1.5, dying(0.005))
	}
	return c.finish(0.3)
}

// gas is a soft whoomp of a flame that catches.
func gas() []float64 {
	r, c := newRand(15), newClip(0.5)
	c.noiseBand(r, 0, 0.5, bandPass, 250, 2200, 1.2, func(t float64) float64 { return min(t/0.1, math.Exp(-(t-0.1)/0.12)) })
	c.drop(0.05, 0.3, 120, 60, 0.05, 0.09, 0.5)
	return c.finish(0.55)
}

// fire crackles.
func fire() []float64 {
	r, c := newRand(16), newClip(0.45)
	c.noiseBand(r, 0, 0.45, lowPass, 900, 500, 0.8, func(t float64) float64 { return 0.5 * math.Sin(math.Pi*t/0.45) })
	for range 22 {
		at, gain := 0.4*r.Float64(), 0.4+0.8*r.Float64()
		c.noiseBand(r, at, 0.02, bandPass, 1500+3000*r.Float64(), 2000, 2, func(t float64) float64 {
			return gain * math.Exp(-t/0.003)
		})
	}
	return c.finish(0.45)
}

// propBreaks is a crack of wood with splinters.
func propBreaks() []float64 {
	r, c := newRand(17), newClip(0.35)
	for _, at := range []float64{0, 0.055} {
		for _, f := range []float64{420, 1130} {
			c.add(at, 0.08, func(t float64) float64 { return sine(f*t) * math.Exp(-t/0.014) })
		}
		c.noiseBand(r, at, 0.06, bandPass, 2400, 1200, 1, dying(0.01))
	}
	for i := range 6 {
		c.noiseBand(r, 0.1+0.035*float64(i), 0.03, highPass, 2000, 3000, 1, dying(0.004))
	}
	return c.finish(0.6)
}

// shake is stone that trembles for the 8 ticks before it falls.
func shake() []float64 {
	r, c := newRand(18), newClip(0.55)
	c.noiseBand(r, 0, 0.55, lowPass, 320, 420, 1.5, func(t float64) float64 {
		return (0.3 + 0.7*t/0.55) * max(0, sine(15*t))
	})
	c.add(0, 0.55, func(t float64) float64 { return 0.12 * sine(73*t) * (0.5 + 0.5*sine(15*t)) })
	return c.finish(0.55)
}

// land is the blow of a heavy slab.
func land() []float64 {
	r, c := newRand(19), newClip(0.7)
	c.drop(0, 0.7, 110, 36, 0.05, 0.18, 1)
	c.noiseBand(r, 0, 0.6, lowPass, 1800, 150, 0.8, dying(0.09))
	c.noiseBand(r, 0.1, 0.4, highPass, 3000, 4000, 0.7, func(t float64) float64 { return 0.08 * math.Exp(-t/0.1) })
	return c.finish(0.8)
}

// gnaw is three scratching bites.
func gnaw() []float64 {
	r, c := newRand(20), newClip(0.36)
	for i := range 3 {
		c.noiseBand(r, 0.12*float64(i), 0.09, bandPass, 1500-200*float64(i), 700, 4, func(t float64) float64 {
			return math.Exp(-t/0.03) * max(0, sine(70*t))
		})
	}
	return c.finish(0.45)
}

// steal is a sly little run of a thief.
func steal() []float64 {
	c := newClip(0.45)
	for i, n := range []int{c6, a5, f5, c5} {
		c.reed(0.055*float64(i), 0.05, n, 3000, 0.7)
	}
	c.reed(0.26, 0.17, d6, 3000, 0.8)
	return c.finish(0.4)
}

// anger is a low growl of two horns that climbs.
func anger() []float64 {
	c := newClip(0.9)
	c.reed(0, 0.25, d3, 900, 1)
	c.reed(0.2, 0.25, f3, 1100, 1)
	c.reed(0.4, 0.5, g3, 1400, 1)
	c.reed(0.4, 0.5, d3, 900, 0.7)
	for i := range c {
		c[i] *= 0.75 + 0.25*sine(23*float64(i)/effectRate)
	}
	return c.finish(0.6)
}

// death is the lantern that breaks and a tune that falls.
func death() []float64 {
	r, c := newRand(23), newClip(1.3)
	c.noiseBand(r, 0, 0.3, highPass, 4000, 2000, 0.8, dying(0.05))
	for _, f := range []float64{2637, 3520, 4186} {
		c.add(0, 0.35, func(t float64) float64 { return 0.2 * sine(f*t) * math.Exp(-t/0.07) })
	}
	for i, n := range []int{d5, c5, a4, f4, d4} {
		c.reed(0.15+0.15*float64(i), 0.16, n, 1600, 0.6)
	}
	c.drop(0.9, 0.4, 130, 50, 0.08, 0.12, 0.9)
	return c.finish(0.7)
}

// life is a happy run upward.
func life() []float64 {
	c := newClip(0.75)
	for i, n := range []int{d5, g5, a5} {
		c.chime(0.08*float64(i), 0.15, n, 0.06, 0.8)
	}
	c.chime(0.24, 0.5, d6, 0.16, 1)
	return c.finish(0.6)
}

// roundWon is a short fanfare.
func roundWon() []float64 {
	c := newClip(1.2)
	for i, n := range []int{d4, f4, a4} {
		c.reed(0.1*float64(i), 0.09, n+12, 2500, 0.5)
		c.chime(0.1*float64(i), 0.15, n+12, 0.06, 0.6)
	}
	for _, n := range []int{d5, g5, a5, d6} {
		c.chime(0.32, 0.88, n, 0.3, 0.6)
	}
	c.reed(0.32, 0.5, d4, 1500, 0.35)
	return c.finish(0.65)
}

func effects() map[string][]float64 {
	return map[string][]float64{
		"dig1": dig(1, 900), "dig2": dig(2, 700), "dig3": dig(3, 1100),
		"gold": gold(), "relic": relic(), "throw": throwing(), "catch": catch(), "dazzle": dazzle(),
		"kick": kick(), "slide": slideLoop(),
		"burst1": burst(1), "burst2": burst(2), "burst3": burst(3), "burst4": burst(4),
		"web": web(), "gas": gas(), "fire": fire(), "prop": propBreaks(), "shake": shake(), "land": land(),
		"gnaw": gnaw(), "steal": steal(), "anger": anger(), "death": death(), "life": life(), "cleared": roundWon(),
	}
}
