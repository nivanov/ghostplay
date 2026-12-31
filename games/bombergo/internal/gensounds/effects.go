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

const fade = 0.003 // Seconds of fade-in and fade-out.

func samples(seconds float64) int { return int(float64(seconds * effectRate)) }

// shape returns a value of a sound for the part t of its length, from 0 to 1.
type shape func(t float64) float64

func fixed(v float64) shape { return func(float64) float64 { return v } }

// slide goes exponentially from from to to.
func slide(from, to float64) shape {
	return func(t float64) float64 { return float64(from * math.Pow(to/from, t)) }
}

// dies goes from 1 to 0. A larger power is a shorter sound.
func dies(power float64) shape {
	return func(t float64) float64 { return math.Pow(1-t, power) }
}

// tone is a pulse with the duty, or a triangle for duty 0, with the frequency and volume.
func tone(duty, seconds float64, f, volume shape) []float64 {
	s := make([]float64, samples(seconds))
	phase := 0.0
	for i := range s {
		t := float64(i) / float64(len(s))
		dt := f(t) / effectRate
		v := 0.0
		if duty == 0 {
			v = triangle(phase)
		} else {
			v = pulse(phase, dt, duty)
		}
		s[i] = float64(v * volume(t))
		phase = math.Mod(phase+dt, 1)
	}
	return s
}

// noise is white noise through a low-pass filter whose cutoff can move.
func noise(seed uint64, seconds float64, cutoff, volume shape) []float64 {
	s := whiteNoise(seed, samples(seconds))
	v := 0.0
	for i := range s {
		t := float64(i) / float64(len(s))
		a := 1 - math.Exp(-2*math.Pi*cutoff(t)/effectRate)
		v += float64(a * (s[i] - v))
		s[i] = float64(v * volume(t))
	}
	return s
}

// mix adds sounds that start at the same time.
func mix(sounds ...[]float64) []float64 {
	var s []float64
	for _, snd := range sounds {
		if len(snd) > len(s) {
			s = append(s, make([]float64, len(snd)-len(s))...)
		}
		for i, v := range snd {
			s[i] += v
		}
	}
	return s
}

// after starts a sound some seconds later.
func after(seconds float64, s []float64) []float64 {
	return append(make([]float64, samples(seconds)), s...)
}

func scale(f float64, s []float64) []float64 {
	for i := range s {
		s[i] = float64(s[i] * f)
	}
	return s
}

// run plays MIDI notes one after the other, each seconds long. The last one rings for ring.
func run(duty, seconds, ring float64, notes ...float64) []float64 {
	var s []float64
	for i, n := range notes {
		long := seconds
		if i == len(notes)-1 {
			long = ring
		}
		note := tone(duty, long, fixed(freq(n)), slide(1, 0.25))
		fadeEnds(note)
		s = append(s, note...)
	}
	return s
}

func fadeEnds(s []float64) {
	n := samples(fade)
	for i := range s {
		s[i] *= min(1, float64(i)/float64(n), float64(len(s)-1-i)/float64(n))
	}
}

// finish softens the sound, removes the DC offset, fades both ends and scales it to the peak.
func finish(s []float64, peak float64) []float64 {
	lowPass(s, effectRate, 11000, false)
	n := samples(fade)
	sum, weight := 0.0, 0.0
	window := make([]float64, len(s))
	for i := range s {
		window[i] = min(1, float64(i)/float64(n), float64(len(s)-1-i)/float64(n))
		s[i] *= window[i]
		sum += s[i]
		weight += window[i]
	}
	for i := range s {
		s[i] -= float64(window[i] * sum / weight)
	}
	normalize(s, peak)
	return s
}

func normalize(s []float64, peak float64) {
	top := 0.0
	for _, v := range s {
		top = max(top, math.Abs(v))
	}
	for i := range s {
		s[i] *= peak / top
	}
}

// fuse is a quiet hiss with sparks that can be repeated without a click.
func fuse() []float64 {
	n := samples(1.5)
	s := whiteNoise(40, n)
	lowPass(s, effectRate, 7000, true)
	low := slices.Clone(s)
	lowPass(low, effectRate, 2500, true)
	sparks := whiteNoise(41, n/441) // One value for each 10 ms.
	for i := range s {
		spark := max(0, sparks[min(i/441, len(sparks)-1)])
		level := 0.3 + float64(2.5*math.Pow(spark, 6))
		level = float64(level * (1 + float64(0.15*sine(float64(9*i)/float64(n)))))
		s[i] = float64((s[i] - low[i]) * level)
	}
	mean := 0.0
	for _, v := range s {
		mean += v / float64(n)
	}
	for i := range s {
		s[i] -= mean
	}
	normalize(s, 0.22)
	return s
}

// explosion is a bang of noise that gets darker, over a low tone that falls.
func explosion(seed uint64, seconds, pitch, peak float64) []float64 {
	return finish(mix(
		noise(seed, seconds, slide(3500, 120), dies(2.5)),
		scale(0.5, noise(seed+1, seconds, slide(700, 80), dies(1.5))),
		scale(0.6, tone(0, seconds*0.7, slide(pitch, 28), dies(2))),
		scale(0.4, noise(seed+2, 0.03, fixed(7000), dies(1))),
	), peak)
}

// chain is a rising run for a chain reaction. Each level is higher and longer.
func chain(level int) []float64 {
	base := float64(64 + 5*level)
	notes := []float64{base, base + 4, base + 7}
	for i := range level - 1 {
		notes = append(notes, base+float64(12+4*i))
	}
	s := run(0.25, 0.045, 0.1, notes...)
	return finish(mix(s, scale(0.35, after(0.03, slices.Clone(s)))), 0.4+0.06*float64(level))
}

// swell goes up from 0 to 1 and down again.
func swell(t float64) float64 { return sine(t / 2) }

// effects returns a function for each sound effect by file name.
func effects() map[string]func() []float64 {
	return map[string]func() []float64{
		"step1": func() []float64 { return finish(tone(0, 0.04, slide(220, 140), dies(2)), 0.22) },
		"step2": func() []float64 { return finish(tone(0, 0.04, slide(260, 170), dies(2)), 0.22) },
		"bomb": func() []float64 {
			return finish(mix(tone(0, 0.14, slide(330, 70), dies(1.5)), scale(0.3, noise(1, 0.04, fixed(2500), dies(2)))), 0.55)
		},
		"fuse":       fuse,
		"explosion1": func() []float64 { return explosion(10, 0.55, 140, 0.7) },
		"explosion2": func() []float64 { return explosion(13, 0.95, 120, 0.8) },
		"explosion3": func() []float64 { return explosion(16, 1.4, 100, 0.88) },
		"brick": func() []float64 {
			return finish(mix(noise(2, 0.22, slide(4500, 500), dies(3)),
				after(0.05, noise(3, 0.12, fixed(2200), dies(2))),
				after(0.11, scale(0.7, noise(4, 0.1, fixed(1500), dies(2))))), 0.5)
		},
		"kill": func() []float64 {
			wobble := func(t float64) float64 { return float64(slide(900, 180)(t) * (1 + float64(0.12*sine(float64(7*t))))) }
			return finish(tone(0.25, 0.24, wobble, dies(1)), 0.45)
		},
		"all_dead":   func() []float64 { return finish(run(0.25, 0.08, 0.25, 72, 76, 79, 76, 84), 0.45) },
		"exit_found": func() []float64 { return finish(run(0.5, 0.09, 0.3, 67, 74, 79, 86), 0.4) },
		"power":      func() []float64 { return finish(run(0.25, 0.05, 0.18, 69, 73, 76, 81), 0.45) },
		"power_special": func() []float64 {
			s := run(0.125, 0.04, 0.22, 72, 76, 79, 84, 76, 79, 84, 88)
			return finish(mix(s, scale(0.5, after(0.06, slices.Clone(s)))), 0.5)
		},
		"kick": func() []float64 {
			return finish(mix(tone(0, 0.12, slide(190, 90), dies(2)), noise(5, 0.03, fixed(4000), dies(1))), 0.55)
		},
		"bomb_land": func() []float64 {
			return finish(mix(tone(0, 0.1, slide(130, 55), dies(2)), scale(0.4, noise(6, 0.06, fixed(900), dies(2)))), 0.5)
		},
		"no_throw": func() []float64 {
			buzz := tone(0.5, 0.07, fixed(123), fixed(1))
			fadeEnds(buzz)
			return finish(slices.Concat(buzz, make([]float64, samples(0.04)), buzz), 0.35)
		},
		"detonator": func() []float64 {
			return finish(mix(tone(0.125, 0.03, fixed(1800), dies(1)), after(0.05, tone(0.125, 0.09, slide(700, 2400), dies(1)))), 0.4)
		},
		"fire": func() []float64 {
			return finish(mix(noise(7, 0.45, slide(800, 5000), swell), scale(0.3, tone(0, 0.45, slide(80, 160), swell))), 0.45)
		},
		"belt": func() []float64 {
			tick := tone(0, 0.04, slide(500, 300), dies(2))
			return finish(mix(tick, after(0.07, slices.Clone(tick)), after(0.14, slices.Clone(tick))), 0.3)
		},
		"ice": func() []float64 {
			return finish(mix(tone(0, 0.3, slide(2600, 1700), dies(2)), scale(0.5, tone(0, 0.2, fixed(3520), dies(3))),
				scale(0.25, noise(8, 0.3, fixed(9000), dies(2)))), 0.35)
		},
		"portal": func() []float64 {
			warp := func(t float64) float64 { return float64(slide(200, 1600)(t) * (1 + float64(0.25*sine(float64(9*t))))) }
			s := tone(0, 0.5, warp, swell)
			return finish(mix(s, scale(0.5, after(0.06, slices.Clone(s)))), 0.45)
		},
		"floor_break": func() []float64 {
			return finish(mix(noise(9, 0.45, slide(2500, 200), dies(1.5)), tone(0, 0.45, slide(160, 40), dies(1)),
				after(0.08, noise(20, 0.06, fixed(5000), dies(2)))), 0.6)
		},
		"chain1": func() []float64 { return chain(1) },
		"chain2": func() []float64 { return chain(2) },
		"chain3": func() []float64 { return chain(3) },
		"chain4": func() []float64 { return chain(4) },
		"warning": func() []float64 {
			beep := tone(0.5, 0.18, fixed(784), fixed(1))
			fadeEnds(beep)
			return finish(slices.Concat(beep, make([]float64, samples(0.08)), beep), 0.45)
		},
		"boss_hit": func() []float64 {
			return finish(mix(tone(0.5, 0.25, slide(440, 90), dies(1.5)), noise(21, 0.12, fixed(3500), dies(2))), 0.6)
		},
		"boss_attack1": func() []float64 { // Roots break out: a rumble and cracks.
			s := mix(noise(22, 0.7, fixed(250), swell), scale(0.5, tone(0, 0.7, slide(45, 80), swell)))
			for i, at := range []float64{0.05, 0.16, 0.22, 0.35, 0.47} {
				s = mix(s, after(at, scale(0.35, noise(23+uint64(i), 0.05, fixed(3000), dies(3)))))
			}
			return finish(s, 0.65)
		},
		"boss_attack2": func() []float64 { // Slag spit: a gulp and a wet hiss.
			bubble := func(t float64) float64 { return float64(slide(500, 90)(t) * (1 + float64(0.4*sine(float64(11*t))))) }
			return finish(mix(tone(0, 0.3, bubble, dies(0.7)), after(0.08, noise(30, 0.42, slide(3000, 400), dies(1.5)))), 0.6)
		},
		"boss_attack3": func() []float64 { // Ice ray: a high shimmer for 1.1 seconds.
			shimmer := func(t float64) float64 { return float64(swell(t) * (0.6 + float64(0.4*sine(float64(22*t))))) }
			return finish(mix(tone(0, 1.1, slide(1200, 2400), shimmer), scale(0.6, tone(0, 1.1, slide(1810, 3600), shimmer)),
				scale(0.3, noise(31, 1.1, slide(4000, 12000), swell))), 0.45)
		},
		"boss_attack4": func() []float64 { // Electric ring: a buzz that crackles.
			buzz := func(t float64) float64 { return float64((1 - t) * (0.5 + float64(0.5*math.Abs(sine(float64(31*t)))))) }
			return finish(mix(tone(0.125, 0.55, slide(110, 440), buzz), scale(0.6, tone(0.5, 0.55, slide(113, 466), buzz)),
				scale(0.5, noise(32, 0.55, fixed(8000), buzz))), 0.5)
		},
		"boss_attack5": func() []float64 { // Void mix: a swell of detuned low tones.
			grow := func(t float64) float64 { return float64(t * t * min(1, (1-t)*12)) }
			return finish(mix(tone(0.5, 0.95, slide(55, 110), grow), tone(0.5, 0.95, slide(58.3, 103), grow),
				tone(0, 0.95, slide(880, 110), grow), noise(33, 0.95, slide(200, 4000), grow)), 0.65)
		},
		"secret_appears": func() []float64 {
			s := run(0.125, 0.06, 0.2, 83, 87, 90, 94, 92, 95)
			return finish(mix(s, scale(0.5, after(0.09, slices.Clone(s)))), 0.4)
		},
		"secret_taken": func() []float64 { return finish(run(0.25, 0.06, 0.22, 76, 83, 80, 88, 87, 92), 0.45) },
		"time_short":   func() []float64 { return finish(run(0.5, 0.08, 0.1, 81, 75, 81, 75, 81, 75), 0.45) },
		"time_over": func() []float64 {
			return finish(slices.Concat(run(0.25, 0.13, 0.13, 69, 68, 67), tone(0.25, 0.5, slide(370, 90), dies(0.5))), 0.5)
		},
		"menu_move":   func() []float64 { return finish(tone(0.25, 0.04, fixed(990), dies(1)), 0.3) },
		"menu_choose": func() []float64 { return finish(run(0.25, 0.05, 0.11, 76, 83), 0.4) },
		"pause":       func() []float64 { return finish(run(0.5, 0.07, 0.11, 79, 72, 79), 0.35) },
	}
}
