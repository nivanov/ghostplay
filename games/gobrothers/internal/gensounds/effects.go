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

import "math"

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

// swell goes from 0 to 1 and back.
func swell(t float64) float64 { return math.Sin(float64(math.Pi * t)) }

// tone is a pulse with the duty, or a triangle for duty 0, with the frequency and volume.
func tone(duty, seconds float64, f, volume shape) []float64 {
	s := make([]float64, samples(seconds))
	phase := 0.0
	for i := range s {
		t := float64(i) / float64(len(s))
		dt := f(t) / effectRate
		v := triangle(phase)
		if duty != 0 {
			v = pulse(phase, dt, duty)
		}
		s[i] = float64(v * volume(t))
		phase = math.Mod(phase+dt, 1)
	}
	return s
}

// hiss is noise between two cutoffs, 0 is none.
func hiss(seed uint64, seconds, low, high float64, volume shape) []float64 {
	s := whiteNoise(seed, samples(seconds))
	if low != 0 {
		lowPass(s, effectRate, low, false)
	}
	if high != 0 {
		highPass(s, effectRate, high)
	}
	for i := range s {
		s[i] *= volume(float64(i) / float64(len(s)))
	}
	return s
}

// wind is noise through a low-pass whose cutoff moves.
func wind(seed uint64, seconds float64, cutoff, volume shape) []float64 {
	s := whiteNoise(seed, samples(seconds))
	v := 0.0
	for i, x := range s {
		t := float64(i) / float64(len(s))
		a := 1 - math.Exp(-2*math.Pi*cutoff(t)/effectRate)
		v += float64(a * (x - v))
		s[i] = float64(v * volume(t))
	}
	return s
}

// strike is a bell.
func strike(note string, ring, damp, volume float64) []float64 {
	p, err := parsePitch(note)
	if err != nil {
		panic(err) // The notes are constants.
	}
	s := strikeBell(effectRate, freq(p), ring, damp)
	for i := range s {
		s[i] *= volume
	}
	return s
}

// at is a sound that starts after some seconds.
type at struct {
	seconds float64
	s       []float64
}

// mix adds sounds.
func mix(parts ...at) []float64 {
	n := 0
	for _, p := range parts {
		n = max(n, samples(p.seconds)+len(p.s))
	}
	s := make([]float64, n)
	for _, p := range parts {
		for i, v := range p.s {
			s[samples(p.seconds)+i] += v
		}
	}
	return s
}

// finish removes the DC offset, fades both ends and sets the peak.
func finish(s []float64, peak float64) []float64 {
	highPass(s, effectRate, 25)
	n := samples(fade)
	mean := 0.0
	for i := range s {
		s[i] *= min(1, float64(i)/float64(n), float64(len(s)-1-i)/float64(n))
		mean += s[i] / float64(len(s))
	}
	top := 0.0
	for i := range s {
		// The mean is taken out in the middle, so that both ends stay silent.
		s[i] -= float64(mean * min(1, float64(i)/float64(n), float64(len(s)-1-i)/float64(n)))
		top = max(top, math.Abs(s[i]))
	}
	for i := range s {
		s[i] *= peak / top
	}
	return s
}

// effects returns all sound effects by name. The volumes of the peaks set how loud they are
// next to each other: a jump is heard all the time and is quiet.
func effects() map[string]func() []float64 {
	e := map[string]func() []float64{}
	add := func(name string, peak float64, make func() []float64) {
		e[name] = func() []float64 { return finish(make(), peak) }
	}

	// A jump is a push from the ground and a breath of air, with a pitch that sinks.
	jump := func(seed uint64, seconds, from, to float64) []float64 {
		return mix(
			at{0, tone(0, seconds*0.7, slide(from, to), dies(1.5))},
			at{0, wind(seed, seconds, func(t float64) float64 { return 500 + float64(1800*swell(t)) }, func(t float64) float64 { return float64(1.8 * swell(t)) })},
		)
	}
	add("jump_small", 0.22, func() []float64 { return jump(1, 0.13, 330, 250) })
	add("jump_big", 0.26, func() []float64 { return jump(2, 0.17, 220, 160) })
	add("stomp", 0.6, func() []float64 {
		return mix(
			at{0, tone(0, 0.11, slide(210, 55), dies(1))},
			at{0, hiss(3, 0.07, 1400, 0, dies(2))},
		)
	})
	add("kick", 0.55, func() []float64 {
		return mix(
			at{0, tone(0.5, 0.05, slide(160, 110), dies(2))},
			at{0, hiss(4, 0.09, 3000, 600, dies(3))},
		)
	})
	add("shell_wall", 0.45, func() []float64 {
		return mix(
			at{0, tone(0.25, 0.05, fixed(523), dies(2))},
			at{0, tone(0, 0.09, fixed(1397), dies(3))},
		)
	})
	add("bump", 0.45, func() []float64 { return tone(0, 0.1, slide(130, 80), dies(1.2)) })
	add("brick", 0.65, func() []float64 {
		crumb := func(seed uint64) []float64 { return hiss(seed, 0.05, 2500, 300, dies(3)) }
		return mix(
			at{0, hiss(5, 0.16, 1800, 0, dies(2))},
			at{0, tone(0, 0.1, slide(170, 60), dies(1))},
			at{0.07, crumb(6)}, at{0.14, crumb(7)}, at{0.22, crumb(8)},
		)
	})
	add("drum", 0.65, func() []float64 {
		return mix(
			at{0, tone(0, 0.18, slide(165, 95), dies(2))},
			at{0, hiss(9, 0.04, 2500, 200, dies(2))},
			at{0.02, strike("E5", 0.3, 0.5, 0.4)},
		)
	})
	// One strike of a small bell with its octave. The game raises it with the rate.
	add("chime", 0.42, func() []float64 {
		return mix(at{0, strike("A6", 0.34, 0.3, 1)}, at{0, strike("A5", 0.22, 1, 0.5)})
	})
	// Something comes out of a block: a bell that swells while the air rises.
	add("appear", 0.45, func() []float64 {
		var parts []at
		for i, n := range []string{"C5", "Bb4", "D5", "G5", "E5", "A5"} {
			parts = append(parts, at{float64(float64(i) * 0.065), strike(n, 0.17, 1, 0.3+float64(0.1*float64(i)))})
		}
		return mix(parts...)
	})
	add("loaf", 0.55, func() []float64 {
		return mix(
			at{0, tone(0.5, 0.09, fixed(174.6), dies(0.5))},
			at{0.11, tone(0.5, 0.09, fixed(261.6), dies(0.5))},
			at{0.22, tone(0.5, 0.2, fixed(349.2), dies(1))},
			at{0.22, strike("F5", 0.35, 0, 0.7)},
		)
	})
	add("tinder", 0.55, func() []float64 {
		return mix(
			at{0, wind(10, 0.35, slide(400, 6000), swell)},
			at{0.05, hiss(11, 0.04, 0, 3000, dies(3))},
			at{0.13, hiss(12, 0.04, 0, 3500, dies(3))},
			at{0.18, strike("D6", 0.3, 0.4, 0.35)},
		)
	})
	add("life", 0.55, func() []float64 {
		return mix(
			at{0, strike("F5", 0.6, 0, 0.8)},
			at{0.16, strike("E5", 0.5, 0, 0.6)},
			at{0.24, strike("A5", 0.5, 0, 0.7)},
			at{0.40, strike("F6", 0.65, 0, 0.9)},
		)
	})
	add("hit", 0.6, func() []float64 {
		wobble := func(t float64) float64 { return float64(196*math.Pow(0.6, t)) + float64(30*sine(float64(9*t))) }
		return mix(at{0, tone(0.125, 0.4, wobble, dies(1))}, at{0, hiss(13, 0.08, 2000, 0, dies(2))})
	})
	add("spark", 0.35, func() []float64 {
		return mix(
			at{0, hiss(14, 0.09, 0, 2500, dies(2))},
			at{0, tone(0.125, 0.07, slide(1500, 700), dies(2))},
		)
	})
	add("spark_end", 0.3, func() []float64 {
		return mix(
			at{0, wind(15, 0.1, slide(5000, 500), dies(2))},
			at{0, tone(0, 0.05, fixed(300), dies(2))},
		)
	})
	add("flue", 0.5, func() []float64 {
		hollow := func(t float64) float64 { return float64(240*math.Pow(0.45, t)) + float64(12*sine(float64(14*t))) }
		return mix(
			at{0, wind(16, 0.65, slide(1600, 250), swell)},
			at{0, tone(0, 0.65, hollow, swell)},
		)
	})
	add("vine", 0.45, func() []float64 {
		var parts []at
		for i := range 11 { // Leaves that creak, higher and higher.
			f := 280 * math.Pow(2, float64(i)/9)
			parts = append(parts,
				at{float64(float64(i) * 0.06), tone(0.25, 0.05, slide(f*1.06, f), swell)},
				at{float64(float64(i) * 0.06), hiss(uint64(20+i), 0.04, 5000, 1500, swell)})
		}
		return mix(parts...)
	})
	add("spring", 0.5, func() []float64 {
		boing := func(t float64) float64 { return float64(190 * (1 + float64(0.5*float64(sine(float64(6*t))*(1-t))))) }
		return tone(0.5, 0.28, boing, dies(1.3))
	})
	add("skid", 0.3, func() []float64 {
		rough := func(t float64) float64 { return float64(swell(t) * (1 + float64(0.6*sine(float64(17*t))))) }
		return hiss(31, 0.22, 3500, 900, rough)
	})
	add("swim", 0.3, func() []float64 {
		return mix(
			at{0, wind(32, 0.17, func(t float64) float64 { return 300 + float64(900*swell(t)) }, swell)},
			at{0.05, tone(0, 0.05, slide(420, 620), swell)},
		)
	})
	add("rope_break", 0.65, func() []float64 {
		return mix(
			at{0, hiss(33, 0.05, 0, 1200, dies(1))},
			at{0, tone(0.125, 0.3, slide(310, 70), dies(2))},
			at{0.06, wind(34, 0.3, slide(2000, 200), dies(2))},
		)
	})
	add("kettle", 0.4, func() []float64 {
		whistle := func(t float64) float64 { return float64(1175*(1-float64(0.08*t))) + float64(20*sine(float64(12*t))) }
		return mix(
			at{0, tone(0, 0.45, whistle, func(t float64) float64 { return min(1, t*6, (1-t)*3) })},
			at{0, hiss(35, 0.45, 0, 3000, func(t float64) float64 { return float64(0.35 * swell(t)) })},
			at{0, hiss(36, 0.09, 700, 0, dies(1))},
		)
	})
	add("spanner", 0.35, func() []float64 {
		spin := func(t float64) float64 { return math.Abs(sine(float64(3 * t))) }
		return mix(at{0, wind(37, 0.2, fixed(2500), spin)}, at{0, tone(0, 0.2, fixed(880), func(t float64) float64 { return float64(0.3 * spin(t) * (1 - t)) })})
	})
	add("burr", 0.4, func() []float64 {
		return mix(
			at{0, tone(0, 0.12, slide(150, 90), dies(1))},
			at{0.03, hiss(38, 0.03, 0, 2000, dies(2))},
			at{0.09, hiss(39, 0.03, 0, 2000, dies(2))},
			at{0.14, hiss(40, 0.03, 0, 2000, dies(3))},
		)
	})
	add("magpie", 0.4, func() []float64 {
		caw := func(seed uint64, f float64) []float64 {
			return mix(
				at{0, tone(0.125, 0.07, func(t float64) float64 { return float64(f * (1 + float64(0.25*sine(float64(5*t))))) }, swell)},
				at{0, hiss(seed, 0.07, 4000, 1500, swell)},
			)
		}
		return mix(at{0, caw(41, 900)}, at{0.09, caw(42, 820)}, at{0.18, caw(43, 950)})
	})
	// A ring of silence is a bell backwards: it grows out of nothing and stops.
	add("ring", 0.45, func() []float64 {
		s := strike("F#4", 0.5, 0, 1)
		for i, j := 0, len(s)-1; i < j; i, j = i+1, j-1 {
			s[i], s[j] = s[j], s[i]
		}
		return s
	})
	add("warden_hit", 0.65, func() []float64 {
		return mix(
			at{0, strike("G3", 0.4, 0, 1)},
			at{0, strike("G#3", 0.4, 0, 0.7)},
			at{0, hiss(44, 0.06, 2000, 0, dies(2))},
		)
	})
	add("bridge", 0.45, func() []float64 {
		return mix(
			at{0, tone(0, 0.1, slide(120, 60), dies(1))},
			at{0, hiss(45, 0.06, 900, 0, dies(2))},
		)
	})
	add("splash", 0.55, func() []float64 {
		return mix(
			at{0, wind(46, 0.45, slide(5000, 400), dies(1.5))},
			at{0.12, tone(0, 0.08, slide(200, 380), swell)},
			at{0.24, tone(0, 0.07, slide(260, 460), swell)},
		)
	})
	add("lever", 0.55, func() []float64 {
		return mix(
			at{0, tone(0.5, 0.03, fixed(220), dies(1))},
			at{0.09, tone(0.5, 0.05, fixed(147), dies(1))},
			at{0.09, hiss(47, 0.08, 1500, 0, dies(2))},
		)
	})
	add("time_points", 0.25, func() []float64 {
		return tone(0.25, 0.035, fixed(1568), dies(1))
	})
	// The right way of a loop has a soft bell, the wrong one the same bell muted and dull.
	add("loop_right", 0.45, func() []float64 { return strike("C5", 0.8, 0.3, 1) })
	add("loop_wrong", 0.45, func() []float64 {
		s := mix(at{0, strike("B4", 0.18, 6, 1)}, at{0, hiss(48, 0.04, 800, 0, dies(2))})
		lowPass(s, effectRate, 1200, false)
		return s
	})
	add("menu_move", 0.3, func() []float64 { return tone(0.25, 0.04, fixed(698.5), dies(1.5)) })
	add("menu_choose", 0.45, func() []float64 {
		return mix(at{0, strike("C6", 0.25, 0.5, 1)}, at{0, strike("F5", 0.25, 0.5, 0.7)})
	})
	add("pause", 0.4, func() []float64 {
		return mix(
			at{0, strike("A4", 0.25, 1, 1)},
			at{0.1, strike("A4", 0.25, 3, 0.6)},
		)
	})
	return e
}
