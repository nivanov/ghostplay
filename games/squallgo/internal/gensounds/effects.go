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

// The peak of all effects before the game sets their volume.
const effectPeak = 0.7

// fx is a sound effect that is made of layers.
type fx struct {
	s      []float64
	isLoop bool
}

func newFx(seconds float64) *fx { return &fx{s: make([]float64, int(float64(seconds*effectRate)))} }

// waveform is one period of a tone, for the phase p.
type waveform func(p float64) float64

func soft(p float64) float64 { return sine(p) }

// buzz is a narrow pulse, bright like a string that is struck hard.
func buzz(p float64) float64 {
	if math.Mod(p, 1) < 0.25 {
		return 0.9
	}
	return -0.3
}

// tone adds a tone that slides from one frequency to another. It starts at the second at, and
// dies away over its length.
func (f *fx) tone(at, seconds, from, to, volume float64, w waveform) *fx {
	start, n := int(float64(at*effectRate)), int(float64(seconds*effectRate))
	phase := 0.0
	for i := range min(n, len(f.s)-start) {
		x := float64(i) / float64(n)
		env := float64((1 - x) * (1 - x) * min(1, float64(i)/(0.003*effectRate)))
		f.s[start+i] += float64(w(math.Mod(phase, 1)) * env * volume)
		phase += (from + float64((to-from)*x)) / effectRate
	}
	return f
}

// note adds a plucked or struck note, a number of semitones above D4.
func (f *fx) note(at, seconds, semitone, volume float64) *fx {
	hz := freq(62 + semitone)
	return f.tone(at, seconds, hz, hz, volume, soft).
		tone(at, seconds*0.6, 2*hz, 2*hz, volume*0.4, soft).
		tone(at, seconds*0.35, 3*hz, 3*hz, volume*0.2, soft)
}

// bellNote adds a note of a bell.
func (f *fx) bellNote(at, seconds, semitone, volume float64) *fx {
	for _, b := range bellPartials {
		hz := float64(freq(62+semitone) * b.ratio)
		f.tone(at, seconds/b.speed, hz, hz, volume*b.volume, soft)
	}
	return f
}

// noise adds noise between two cutoffs. It rises over the part rise of its length and then
// dies away. A cutoff of 0 is none.
func (f *fx) noise(at, seconds, low, high, rise, volume float64, seed uint64) *fx {
	start, n := int(float64(at*effectRate)), int(float64(seconds*effectRate))
	s := whiteNoise(seed, n)
	if low != 0 {
		lowPass(s, effectRate, low, false)
	}
	if high != 0 {
		highPass(s, effectRate, high)
	}
	for i := range min(n, len(f.s)-start) {
		x := float64(i) / float64(n)
		env := min(1, float64(i)/(0.002*effectRate))
		if x < rise {
			env = float64(env * x / rise)
		} else {
			rest := (1 - x) / (1 - rise)
			env = float64(env * rest * rest)
		}
		f.s[start+i] += float64(s[i] * env * volume)
	}
	return f
}

// crackle adds count short sparks of electricity at random times.
func (f *fx) crackle(at, seconds float64, count int, volume float64, seed uint64) *fx {
	r := whiteNoise(seed, 2*count)
	for i := range count {
		t := float64(at + float64(seconds*math.Abs(r[2*i])))
		f.noise(t, 0.012, 0, 2500, 0.05, volume*(0.5+float64(0.5*math.Abs(r[2*i+1]))), seed+uint64(i)+1)
	}
	return f
}

// done removes the DC offset, fades both ends and sets the peak.
func (f *fx) done() []float64 {
	mean := 0.0
	for _, v := range f.s {
		mean += v / float64(len(f.s))
	}
	for i := range f.s {
		f.s[i] -= mean
	}
	if !f.isLoop {
		in, out := effectRate/1000, effectRate/100
		for i := range in {
			f.s[i] *= float64(i) / float64(in)
		}
		for i := range out {
			f.s[len(f.s)-1-i] *= float64(i) / float64(out)
		}
	}
	peak := 0.0
	for _, v := range f.s {
		peak = max(peak, math.Abs(v))
	}
	for i := range f.s {
		f.s[i] *= effectPeak / peak
	}
	return f.s
}

// bolt is the sound of a bolt with n targets: longer, deeper and richer for more of them.
func bolt(n int) []float64 {
	seconds := 0.3 + float64(0.09*float64(n))
	f := newFx(seconds).
		noise(0, 0.12, 0, 1800, 0.02, 1, uint64(100+n)).
		crackle(0, seconds*0.7, 8*n, 0.6, uint64(200+10*n)).
		noise(0.02, seconds-0.02, 300+float64(60*float64(n)), 0, 0.05, 2.5, uint64(300+n)).
		tone(0, seconds, 900, 60, 0.35, buzz)
	for i, step := range []float64{0, 7, 10, 14, 19, 24}[:n] {
		f.note(0.03*float64(i), 0.25, step, 0.2)
	}
	return f.done()
}

// overloadLoop is a low hum with sparks. All its tones have whole periods in its second.
func overloadLoop() []float64 {
	f := newFx(1)
	f.isLoop = true
	sparks := newFx(1).crackle(0.01, 0.95, 14, 0.5, 400)
	for i := range f.s {
		t := float64(i) / effectRate
		wobble := 0.75 + float64(0.25*sine(float64(8*t)))
		hum := float64(0.6*sine(float64(73*t))) + float64(0.3*sine(float64(146*t))) + float64(0.15*sine(float64(220*t)))
		f.s[i] = float64(hum*wobble) + sparks.s[i]
	}
	return f.done()
}

// effects returns the makers of all effects by name. Their notes are in D.
func effects() map[string]func() []float64 {
	e := map[string]func() []float64{}
	add := func(name string, seconds float64, build func(f *fx)) {
		e[name] = func() []float64 {
			f := newFx(seconds)
			build(f)
			return f.done()
		}
	}

	// The skiff.
	for i, hz := range []float64{760, 820, 700} {
		add([]string{"shot1", "shot2", "shot3"}[i], 0.07, func(f *fx) {
			f.tone(0, 0.07, hz, hz*0.4, 0.6, soft).noise(0, 0.03, 0, 3000, 0.05, 0.3, uint64(1+i))
		})
	}
	add("hit", 0.08, func(f *fx) { f.tone(0, 0.08, 330, 250, 0.7, buzz).noise(0, 0.04, 4000, 500, 0.02, 0.6, 5) })
	add("bell", 1.1, func(f *fx) { f.bellNote(0, 1.1, -12, 1) })
	add("spark", 0.16, func(f *fx) { f.bellNote(0, 0.16, 0, 1) })
	add("spark_lost", 0.14, func(f *fx) { f.tone(0, 0.14, 300, 90, 0.6, soft).noise(0, 0.1, 1200, 0, 0.1, 0.5, 6) })
	add("jump", 0.09, func(f *fx) { f.crackle(0, 0.05, 5, 0.8, 7).tone(0, 0.09, 1100, 500, 0.3, buzz) })
	add("no_bolt", 0.18, func(f *fx) { f.tone(0, 0.08, 150, 130, 0.7, buzz).tone(0.09, 0.09, 110, 95, 0.7, buzz) })
	e["overload"] = func() []float64 { return overloadLoop() }
	for n := 2; n <= 6; n++ {
		e["bolt"+string(rune('0'+n))] = func() []float64 { return bolt(n) }
	}
	add("skiff_lost", 0.9, func(f *fx) {
		f.noise(0, 0.5, 2500, 0, 0.02, 1.5, 8).tone(0, 0.8, 420, 45, 0.7, buzz).noise(0.15, 0.75, 250, 0, 0.1, 3, 9)
	})
	add("skiff_new", 0.5, func(f *fx) {
		f.noise(0, 0.4, 1500, 200, 0.7, 0.8, 10).note(0.1, 0.2, 0, 0.5).note(0.2, 0.2, 7, 0.5).note(0.3, 0.2, 12, 0.5)
	})
	add("new_life", 0.7, func(f *fx) {
		for i, s := range []float64{0, 7, 5, 9, 12} {
			f.bellNote(0.09*float64(i), 0.34, s+12, 0.5)
		}
	})
	add("squad_bonus", 0.45, func(f *fx) { f.note(0, 0.2, 7, 0.6).note(0.09, 0.2, 10, 0.6).note(0.18, 0.27, 14, 0.7) })
	add("figure", 0.6, func(f *fx) {
		f.bellNote(0, 0.4, 12, 0.5).bellNote(0.1, 0.4, 16, 0.5).bellNote(0.2, 0.4, 19, 0.6)
	})
	add("perfect", 1.2, func(f *fx) {
		for i, s := range []float64{0, 7, 5, 9, 7, 2, 12} {
			f.bellNote(0.1*float64(i), 0.5, s+12, 0.5)
		}
	})

	// The creatures.
	add("burst_drizzlet", 0.18, func(f *fx) {
		f.tone(0, 0.06, 500, 1500, 0.6, soft).noise(0.03, 0.15, 5000, 1500, 0.05, 0.8, 20).tone(0.08, 0.06, 900, 1700, 0.3, soft)
	})
	add("burst_gustling", 0.25, func(f *fx) { f.noise(0, 0.25, 2200, 600, 0.25, 1.6, 21).tone(0, 0.2, 600, 1300, 0.2, soft) })
	add("burst_murk", 0.35, func(f *fx) { f.noise(0, 0.35, 700, 0, 0.08, 2, 22).tone(0, 0.2, 180, 70, 0.5, soft) })
	add("burst_hailback", 0.22, func(f *fx) {
		f.noise(0, 0.08, 0, 3500, 0.02, 1, 23).bellNote(0, 0.2, 26, 0.3).bellNote(0.03, 0.18, 31, 0.25)
	})
	add("burst_stormcrown", 0.5, func(f *fx) {
		f.noise(0, 0.15, 3000, 0, 0.02, 1.2, 24)
		for i, s := range []float64{19, 15, 12, 7, 3} {
			f.bellNote(0.05*float64(i), 0.25, s, 0.35)
		}
	})
	add("warning", 0.3, func(f *fx) {
		for i := range 4 {
			f.tone(0.07*float64(i), 0.07, 590, 700, 0.4, buzz)
		}
	})
	add("dive_drizzlet", 0.35, func(f *fx) { f.tone(0, 0.35, 1300, 350, 0.5, soft).noise(0, 0.3, 4000, 1500, 0.4, 0.25, 30) })
	add("dive_gustling", 0.4, func(f *fx) { f.noise(0, 0.4, 1800, 500, 0.55, 1.4, 31).tone(0, 0.4, 420, 760, 0.25, soft) })
	add("dive_murk", 0.5, func(f *fx) { f.tone(0, 0.5, 210, 80, 0.7, soft).noise(0, 0.5, 500, 0, 0.3, 1.6, 32) })
	add("dive_hailback", 0.35, func(f *fx) { f.tone(0, 0.35, 900, 180, 0.4, buzz).noise(0, 0.3, 0, 4000, 0.6, 0.3, 33) })
	add("enemy_shot", 0.1, func(f *fx) { f.tone(0, 0.1, 480, 220, 0.5, buzz) })
	add("gust", 0.6, func(f *fx) { f.noise(0, 0.6, 900, 250, 0.45, 2, 34) })
	add("fog", 0.7, func(f *fx) { f.noise(0, 0.7, 600, 0, 0.5, 2, 35).tone(0, 0.7, 150, 140, 0.15, soft) })
	add("hail_break", 0.25, func(f *fx) {
		f.crackle(0, 0.12, 9, 0.7, 36).bellNote(0.02, 0.2, 22, 0.3).bellNote(0.07, 0.18, 29, 0.25)
	})
	add("crown_chooses", 0.45, func(f *fx) {
		for i, s := range []float64{0, 3, 7, 10, 14} {
			f.note(0.06*float64(i), 0.2, s+12, 0.4)
		}
	})
	add("crown_killed", 1.1, func(f *fx) {
		for _, s := range []float64{-12, 0, 7, 12, 19} {
			f.bellNote(0, 1.1, s, 0.35)
		}
		f.noise(0, 0.9, 400, 0, 0.05, 1.5, 37)
	})
	add("attack_begins", 1.2, func(f *fx) { f.noise(0, 1.2, 240, 0, 0.15, 5, 38).tone(0.05, 1, 80, 45, 0.4, soft) })

	// The bosses.
	add("boss_appears", 1.4, func(f *fx) {
		f.noise(0, 1.4, 300, 0, 0.4, 4, 40).tone(0, 1.3, 73, 73, 0.4, buzz).tone(0.35, 1, 104, 104, 0.3, buzz)
	})
	add("warn_column", 0.5, func(f *fx) { f.tone(0, 0.5, 200, 640, 0.5, buzz).noise(0, 0.5, 3000, 800, 0.8, 0.4, 41) })
	add("attack_column", 0.6, func(f *fx) { f.noise(0, 0.6, 2800, 300, 0.05, 1.6, 42).tone(0, 0.5, 130, 60, 0.4, buzz) })
	add("warn_icicle", 0.4, func(f *fx) { f.bellNote(0, 0.2, 31, 0.5).bellNote(0.18, 0.22, 30, 0.5) })
	add("attack_icicle", 0.35, func(f *fx) { f.tone(0, 0.3, 2100, 500, 0.4, soft).noise(0.2, 0.15, 0, 3000, 0.05, 0.7, 43) })
	add("warn_fan", 0.35, func(f *fx) {
		for i := range 3 {
			f.tone(0.1*float64(i), 0.09, 500+float64(120*float64(i)), 520+float64(120*float64(i)), 0.5, buzz)
		}
	})
	add("attack_fan", 0.3, func(f *fx) {
		f.tone(0, 0.25, 700, 200, 0.4, buzz).tone(0, 0.25, 940, 270, 0.3, buzz).noise(0, 0.2, 3000, 500, 0.1, 0.6, 44)
	})
	add("warn_charge", 0.6, func(f *fx) { f.tone(0, 0.6, 70, 140, 0.6, buzz).noise(0, 0.6, 400, 0, 0.85, 2, 45) })
	add("attack_charge", 0.7, func(f *fx) { f.noise(0, 0.7, 1400, 120, 0.15, 2.5, 46).tone(0, 0.6, 160, 90, 0.4, buzz) })
	add("warn_swoop", 0.5, func(f *fx) { f.tone(0, 0.25, 330, 500, 0.5, soft).tone(0.22, 0.28, 500, 260, 0.5, soft) })
	add("attack_swoop", 0.55, func(f *fx) { f.noise(0, 0.55, 1100, 200, 0.5, 2, 47).tone(0, 0.5, 520, 130, 0.3, soft) })
	add("boss_hit", 0.12, func(f *fx) { f.tone(0, 0.12, 190, 120, 0.8, buzz).noise(0, 0.05, 2500, 0, 0.02, 0.8, 48) })
	add("boss_phase", 1, func(f *fx) {
		f.noise(0, 0.9, 500, 0, 0.05, 2.5, 49).note(0.05, 0.4, -11, 0.6).note(0.3, 0.4, -6, 0.6).note(0.55, 0.45, 1, 0.6)
	})
	add("boss_part", 0.6, func(f *fx) {
		f.noise(0, 0.25, 3500, 0, 0.02, 1.5, 50).tone(0, 0.4, 300, 60, 0.6, buzz).crackle(0.1, 0.35, 10, 0.5, 51)
	})
	add("boss_opens", 0.3, func(f *fx) { f.note(0, 0.18, 0, 0.6).note(0.1, 0.2, 12, 0.6) })
	add("boss_closes", 0.3, func(f *fx) { f.note(0, 0.18, 7, 0.6).note(0.1, 0.2, -7, 0.6) })
	add("boss_killed", 1.4, func(f *fx) {
		f.noise(0, 1.4, 350, 0, 0.03, 5, 52).noise(0, 0.4, 4000, 0, 0.02, 1, 53).
			crackle(0, 0.8, 40, 0.5, 54).tone(0, 1.2, 250, 30, 0.6, buzz)
	})

	// Menus.
	add("menu_move", 0.05, func(f *fx) { f.note(0, 0.05, 12, 0.6) })
	add("menu_choose", 0.2, func(f *fx) { f.note(0, 0.1, 7, 0.6).note(0.07, 0.13, 14, 0.7) })
	add("pause", 0.25, func(f *fx) { f.bellNote(0, 0.12, 7, 0.6).bellNote(0.11, 0.14, 2, 0.6) })
	return e
}
