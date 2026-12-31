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
	"bytes"
	"math"
	"math/cmplx"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/fstest"

	gp "github.com/nivanov/ghostplay"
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

const soundDir = "../../sounds"

// The music with its length in bars. The jingles have none.
var musicBars = map[string]int{
	"title": 24, "world1": 24, "world2": 24, "world3": 24, "world4": 24, "world5": 24, "boss": 24,
	"bonus": 16, "mystery": 8, "ending": 24,
	"stage_start": 0, "stage_won": 0, "boss_won": 0, "died": 0, "game_over": 0,
}

var effectNames = strings.Fields(`step1 step2 bomb fuse explosion1 explosion2 explosion3 brick kill all_dead
	exit_found power power_special kick bomb_land no_throw detonator fire belt ice portal floor_break
	chain1 chain2 chain3 chain4 warning boss_hit boss_attack1 boss_attack2 boss_attack3 boss_attack4
	boss_attack5 secret_appears secret_taken time_short time_over menu_move menu_choose pause`)

var generated = sync.OnceValues(generate)

func all(t *testing.T) map[string]sound {
	t.Helper()
	s, err := generated()
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// measure returns the peak, the RMS level, the mean and the largest step between two samples.
func measure(s []float64) (peak, rms, mean, step float64) {
	for i, v := range s {
		peak = max(peak, math.Abs(v))
		rms += v * v
		mean += v
		if i > 0 {
			step = max(step, math.Abs(v-s[i-1]))
		}
	}
	return peak, math.Sqrt(rms / float64(len(s))), mean / float64(len(s)), step
}

func TestParse(t *testing.T) {
	events, n, err := parse("C5:2 ~:2 -:4 A3+C4+E4:4 C4>G4:4 | Bb4:16", false)
	if err != nil {
		t.Fatal(err)
	}
	if n != 32 || len(events) != 4 || events[0].length != 4 || events[0].pitches[0] != 72 ||
		len(events[1].pitches) != 3 || events[2].slideTo != 67 || events[3].pitches[0] != 70 {
		t.Errorf("got %d sixteenths and %+v", n, events)
	}
	if events, _, err := parse("k+h:2 -:2", true); err != nil || len(events) != 1 || events[0].drums != "kh" {
		t.Errorf("drums: %+v, %v", events, err)
	}
	for _, text := range []string{
		"H5:2", "C:2", "C9:2", "C#:2", "C5", "C5:0", "C5:x", "~:4", "C5:2 -:2 ~:2", "C4>:2",
		"C5:8 | C5:16", "C5:16 | C5:8", "C4+:2",
	} {
		if _, _, err := parse(text, false); err == nil {
			t.Errorf("%q: no error", text)
		}
	}
	for _, text := range []string{"q:2", "kh:2", "C4:2"} {
		if _, _, err := parse(text, true); err == nil {
			t.Errorf("drums %q: no error", text)
		}
	}
}

func TestFollow(t *testing.T) {
	got := follow("R:4 T:4 F:4 O:4", 36, "Am Bb")
	if want := "A2:4 C3:4 E3:4 A3:4 | A#2:4 D3:4 F3:4 A#3:4"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestVoicesHaveEqualLength(t *testing.T) {
	list := tracks()
	if len(list) != len(musicBars) {
		t.Errorf("got %d tracks, want %d", len(list), len(musicBars))
	}
	for _, tr := range list {
		_, n, err := tr.events()
		if err != nil {
			t.Errorf("%s: %v", tr.name, err)
			continue
		}
		bars, ok := musicBars[tr.name]
		if !ok {
			t.Errorf("%s: unknown track", tr.name)
		}
		if bars != 0 && n != bars*barLength {
			t.Errorf("%s: %d sixteenths, want %d bars", tr.name, n, bars)
		}
		if isLoop := bars != 0 && tr.name != "ending"; tr.isLoop != isLoop {
			t.Errorf("%s: loop = %t", tr.name, tr.isLoop)
		}
	}
	broken := track{name: "broken", bpm: 100, order: []string{"a"},
		parts: map[string]part{"a": {"C5:4", "C5:4", "C3:2", "k:4"}}}
	if _, err := broken.render(); err == nil || !strings.Contains(err.Error(), "bass") {
		t.Errorf("voices of different length: %v", err)
	}
	broken.order = []string{"b"}
	if _, err := broken.render(); err == nil {
		t.Error("an unknown part is no error")
	}
}

func TestSounds(t *testing.T) {
	sounds := all(t)
	if len(sounds) != len(musicBars)+len(effectNames) {
		t.Errorf("got %d sounds, want %d", len(sounds), len(musicBars)+len(effectNames))
	}
	for name := range musicBars {
		if _, ok := sounds[name+".wav"]; !ok {
			t.Errorf("%s is missing", name)
		}
	}
	for _, name := range effectNames {
		snd, ok := sounds[name+".wav"]
		if !ok {
			t.Errorf("%s is missing", name)
			continue
		}
		limit := 0.6
		switch {
		case strings.HasPrefix(name, "explosion"), name == "boss_attack3":
			limit = 1.4
		case name == "fuse":
			limit = 2
		case strings.HasPrefix(name, "boss_attack"), name == "time_over":
			limit = 1.1
		}
		if seconds := float64(len(snd.s)) / effectRate; snd.rate != effectRate || seconds > limit {
			t.Errorf("%s: %d Hz, %.2f s", name, snd.rate, seconds)
		}
	}
	size := 0
	for name, snd := range sounds {
		peak, rms, mean, step := measure(snd.s)
		if peak > math.Pow(10, -1.0/20) || rms < 0.01 {
			t.Errorf("%s: peak %g, RMS %g", name, peak, rms)
		}
		if math.Abs(mean) > 0.002 {
			t.Errorf("%s: DC offset %g", name, mean)
		}
		data := encode(snd)
		size += len(data)
		loaded, err := gp.LoadSound(fstest.MapFS{name: {Data: data}}, name)
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		n := int(loaded.Duration().Seconds()*float64(snd.rate) + 0.5)
		if loaded.SampleRate() != snd.rate || n != len(snd.s) || len(data) != 44+2*len(snd.s) {
			t.Errorf("%s: loaded %d samples at %d Hz", name, n, loaded.SampleRate())
		}
		loaded.Close()
		// The loops have no click, all others start and end silently.
		jump := math.Abs(snd.s[0] - snd.s[len(snd.s)-1])
		bars := musicBars[strings.TrimSuffix(name, ".wav")]
		if name == "fuse.wav" || bars != 0 && name != "ending.wav" {
			if jump > step {
				t.Errorf("%s: step %g at the loop point, %g inside", name, jump, step)
			}
		} else if math.Abs(snd.s[0]) > 0.01 || math.Abs(snd.s[len(snd.s)-1]) > 0.01 {
			t.Errorf("%s: starts at %g and ends at %g", name, snd.s[0], snd.s[len(snd.s)-1])
		}
	}
	if size >= 24_000_000 {
		t.Errorf("all files have %d bytes", size)
	}
}

func TestMusic(t *testing.T) {
	sounds := all(t)
	low, high := math.Inf(1), 0.0
	seen := map[string]string{}
	for _, tr := range tracks() {
		snd := sounds[tr.name+".wav"]
		_, rms, _, _ := measure(snd.s)
		low, high = min(low, rms), max(high, rms)
		if snd.rate != musicRate {
			t.Errorf("%s: %d Hz", tr.name, snd.rate)
		}
		seconds := float64(len(snd.s)) / musicRate
		if bars := musicBars[tr.name]; bars != 0 {
			if want := float64(bars*4) * 60 / tr.bpm; math.Abs(seconds-want) > 0.001 {
				t.Errorf("%s: %g s, want %g", tr.name, seconds, want)
			}
		} else if seconds < 1.5 || seconds > 5 {
			t.Errorf("%s: %g s", tr.name, seconds)
		}
		data := string(encode(snd))
		if other, ok := seen[data]; ok {
			t.Errorf("%s and %s are identical", tr.name, other)
		}
		seen[data] = tr.name
	}
	if db := 20 * math.Log10(high/low); db > 2 {
		t.Errorf("the RMS levels differ by %g dB", db)
	}
}

// The committed files are those that the generator makes.
func TestCommittedFiles(t *testing.T) {
	sounds := all(t)
	entries, err := os.ReadDir(soundDir)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	for name, snd := range sounds {
		data, err := os.ReadFile(filepath.Join(soundDir, name))
		if err != nil {
			t.Error(err)
		} else if !bytes.Equal(data, encode(snd)) {
			t.Errorf("%s differs from the generated file, run the generator", name)
		}
	}
	for _, name := range names {
		if _, ok := sounds[name]; !ok && !strings.HasPrefix(name, ".") {
			t.Errorf("%s isn't generated", name)
		}
	}
}

// level returns the amplitude of the frequency f in the samples, with a Hann window.
func level(s []float64, rate int, f float64) float64 {
	re, im := 0.0, 0.0
	for i, v := range s {
		window := 0.5 - 0.5*math.Cos(2*math.Pi*float64(i)/float64(len(s)))
		angle := 2 * math.Pi * f * float64(i) / float64(rate)
		re += v * window * math.Cos(angle)
		im += v * window * math.Sin(angle)
	}
	return 4 * math.Hypot(re, im) / float64(len(s))
}

// worstAlias returns the largest level between the harmonics of f, relative to that of f.
func worstAlias(s []float64, f float64) float64 {
	worst := 0.0
	for g := 50.0; g < 8000; g += 25 {
		if k := math.Round(g / f); k == 0 || math.Abs(g-k*f) > 60 {
			worst = max(worst, level(s, musicRate, g))
		}
	}
	return worst / level(s, musicRate, f)
}

func TestPulseIsBandLimited(t *testing.T) {
	const f = 2093 // C7.
	smooth, naive := make([]float64, 4096), make([]float64, 4096)
	phase := 0.0
	for i := range smooth {
		smooth[i] = pulse(phase, float64(f)/musicRate, 0.25)
		naive[i] = -0.5
		if phase < 0.25 {
			naive[i] = 1.5
		}
		phase = math.Mod(phase+float64(f)/musicRate, 1)
	}
	good, bad := worstAlias(smooth, f), worstAlias(naive, f)
	if good > 0.1 || good > bad/2 {
		t.Errorf("aliasing %g, %g without PolyBLEP", good, bad)
	}
}

func TestPitch(t *testing.T) {
	for name, want := range map[string]float64{"A4": 440, "C4": 261.63, "A2": 110, "F#5": 739.99} {
		p, err := parsePitch(name)
		if err != nil || math.Abs(freq(p)-want) > 0.01 {
			t.Errorf("%s: %g Hz, %v", name, freq(p), err)
		}
		c := canvas{s: make([]float64, musicRate)}
		c.note(instrument{volume: 1, sustain: 1, attack: 0.001, decay: 0.001, gate: 1}, event{pitches: []float64{p}}, 0, musicRate)
		cycles := 0
		for i := 1; i < len(c.s); i++ {
			if c.s[i-1] < 0 && c.s[i] >= 0 {
				cycles++
			}
		}
		if math.Abs(float64(cycles)-want) > 2 {
			t.Errorf("%s: %d cycles in a second", name, cycles)
		}
	}
}

// centroid is the mean frequency of the power spectrum, which is higher for brighter sounds.
func centroid(s []float64, rate int) float64 {
	const n = 1 << 16
	x := make([]complex128, n)
	for i, v := range s[:min(len(s), n)] {
		x[i] = complex(v, 0)
	}
	spectrum := fft(x)
	sum, weight := 0.0, 0.0
	for i, c := range spectrum[:n/2] {
		p := real(c)*real(c) + imag(c)*imag(c)
		sum += float64(i*rate) / n * p
		weight += p
	}
	return sum / weight
}

// fft is the Fourier transform of a slice whose length is a power of 2.
func fft(x []complex128) []complex128 {
	n := len(x)
	if n == 1 {
		return x
	}
	even, odd := make([]complex128, n/2), make([]complex128, n/2)
	for i := range n / 2 {
		even[i], odd[i] = x[2*i], x[2*i+1]
	}
	even, odd = fft(even), fft(odd)
	out := make([]complex128, n)
	for i := range n / 2 {
		t := cmplx.Rect(1, -2*math.Pi*float64(i)/float64(n)) * odd[i]
		out[i], out[i+n/2] = even[i]+t, even[i]-t
	}
	return out
}

func TestSpectra(t *testing.T) {
	sounds := all(t)
	bright := []string{"step1.wav", "explosion3.wav", "ice.wav", "brick.wav"}
	got := map[string]float64{}
	for _, name := range bright {
		got[name] = centroid(sounds[name].s, effectRate)
	}
	if !slices.IsSortedFunc(bright, func(a, b string) int { return int(got[a] - got[b]) }) {
		t.Errorf("centroids %v aren't rising in the order %v", got, bright)
	}
}

func TestChainsRise(t *testing.T) {
	sounds := all(t)
	low := 0.0
	for _, name := range []string{"chain1.wav", "chain2.wav", "chain3.wav", "chain4.wav"} {
		c := centroid(sounds[name].s, effectRate)
		if c <= low {
			t.Errorf("%s: centroid %g, %g before", name, c, low)
		}
		low = c
	}
}
