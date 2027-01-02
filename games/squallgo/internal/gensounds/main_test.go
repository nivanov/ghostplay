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

// The table of the spec. The jingles have no bars, and any tempo.
var wantTracks = map[string]struct {
	bpm    float64
	tonic  string
	scale  [7]int
	bars   int
	isLoop bool
}{
	"title":   {92, "D", dorian, 24, true},
	"region1": {126, "D", dorian, 24, true},
	"region2": {118, "B", minor, 24, true},
	"region3": {104, "F#", phrygian, 24, true},
	"region4": {138, "A", minor, 24, true},
	"region5": {146, "C", minor, 24, true},
	"calm":    {84, "D", major, 12, true},
	"boss":    {152, "E", minor, 24, true},
	"ending":  {92, "D", major, 24, false},
	"start":   {0, "D", dorian, 0, false},
	"won":     {0, "D", dorian, 0, false},
	"lost":    {0, "D", dorian, 0, false},
	"over":    {0, "D", dorian, 0, false},
}

var generated = sync.OnceValues(files)

func squallFiles(t *testing.T) (map[string]sound, map[string][]byte) {
	t.Helper()
	data, err := generated()
	if err != nil {
		t.Fatal(err)
	}
	all := map[string]sound{}
	for name, b := range data {
		if !strings.HasSuffix(name, ".wav") {
			continue
		}
		loaded, err := gp.LoadSound(fstest.MapFS{name: {Data: b}}, name)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		snd := sound{rate: loaded.SampleRate()}
		loaded.Close()
		for i := 44; i < len(b); i += 2 {
			snd.s = append(snd.s, float64(int16(uint16(b[i])|uint16(b[i+1])<<8))/math.MaxInt16)
		}
		all[strings.TrimSuffix(name, ".wav")] = snd
	}
	return all, data
}

func TestParse(t *testing.T) {
	events, n, err := parse("C5:2 ~:2 -:4 A3+C4+E4:4 C4>G4:4 | Bb4:16", false)
	if err != nil || n != 32 || len(events) != 4 || events[0].length != 4 || events[2].slideTo != 67 {
		t.Errorf("got %d sixteenths and %+v, %v", n, events, err)
	}
	for _, text := range []string{"H5:2", "C5", "C5:0", "~:4", "C5:8 | C5:16"} {
		if _, _, err := parse(text, false); err == nil {
			t.Errorf("%q: no error", text)
		}
	}
	if _, _, err := parse("q:2", true); err == nil {
		t.Error("an unknown drum is no error")
	}
}

func TestDegrees(t *testing.T) {
	k := key{2, dorian}
	if got, want := k.m(4, "1:1 8:1 0:1 -6:1 1+3:1 -:1"), "D4:1 D5:1 C4:1 D3:1 D4+F4:1 -:1"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	if got, want := k.follow("R:4 T:4 F:4 N:4", 2, "1 4"), "D2:4 F2:4 A2:4 D#2:4 | G2:4 B2:4 D3:4 G#2:4"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// degreesOf returns the degrees, from 0 to 6, of the melody. A chromatic note is -1.
func degreesOf(tr track, events []event) []int {
	var degrees []int
	for _, e := range events {
		pitch := (int(e.pitches[0]) - tr.key.tonic) % 12
		degrees = append(degrees, slices.Index(tr.key.scale[:], pitch))
	}
	return degrees
}

func hasTheme(degrees []int, theme [7]int) bool {
	for i := range len(degrees) - len(theme) + 1 {
		if slices.EqualFunc(degrees[i:i+len(theme)], theme[:], func(a, b int) bool { return a == b-1 }) {
			return true
		}
	}
	return false
}

func TestTracks(t *testing.T) {
	list := tracks()
	if len(list) != len(wantTracks) {
		t.Errorf("got %d tracks, want %d", len(list), len(wantTracks))
	}
	for _, tr := range list {
		want, ok := wantTracks[tr.name]
		events, n, err := tr.events()
		if !ok || err != nil {
			t.Errorf("%s: known %t, %v", tr.name, ok, err)
			continue
		}
		tonic, _ := parsePitch(want.tonic + "4")
		if tr.key.tonic != int(tonic)%12 || tr.key.scale != want.scale {
			t.Errorf("%s: key %+v", tr.name, tr.key)
		}
		if want.bars != 0 && (n != want.bars*barLength || tr.bpm != want.bpm) || tr.isLoop != want.isLoop {
			t.Errorf("%s: %d sixteenths at %g, loop %t", tr.name, n, tr.bpm, tr.isLoop)
		}
		// Every voice stays in the key. Only the bass of the boss is chromatic.
		for v := range percussion {
			outside := 0
			for _, e := range events[v] {
				for _, p := range e.pitches {
					if !slices.Contains(tr.key.scale[:], (int(p)-tr.key.tonic)%12) {
						outside++
					}
				}
			}
			if isChromatic := tr.name == "boss" && v == bass; (outside > 0) != isChromatic {
				t.Errorf("%s, %s: %d notes outside of the key", tr.name, voiceNames[v], outside)
			}
		}
		for v, voice := range events {
			if len(voice) == 0 && !(tr.name == "calm" && v == percussion) {
				t.Errorf("%s: no %s", tr.name, voiceNames[v])
			}
		}
		degrees := degreesOf(tr, events[lead])
		if tr.name == "ending" {
			if !hasTheme(degrees, themeHome) {
				t.Errorf("%s: the theme never comes home", tr.name)
			}
			continue
		}
		if !hasTheme(degrees, theme) || hasTheme(degrees, themeHome) {
			t.Errorf("%s: theme %t, home %t", tr.name, hasTheme(degrees, theme), hasTheme(degrees, themeHome))
		}
	}
	// Calm has plucked strings only.
	c := calm()
	for _, in := range c.voices {
		if in.timbre != pluck {
			t.Errorf("calm: timbre %d", in.timbre)
		}
	}
}

// The sections of a looped track differ from each other in melody.
func TestSectionsVary(t *testing.T) {
	for _, tr := range tracks() {
		seen := map[string]string{}
		for name, p := range tr.parts {
			if other, ok := seen[p[lead]]; ok {
				t.Errorf("%s: %s and %s have the same melody", tr.name, name, other)
			}
			seen[p[lead]] = name
		}
	}
}

// longestSilence returns the longest run of samples below the level, also over the loop point.
func longestSilence(s []float64, level float64) int {
	longest, run := 0, 0
	for i := range 2 * len(s) {
		if math.Abs(s[i%len(s)]) < level {
			run++
			longest = max(longest, run)
		} else {
			run = 0
		}
	}
	return longest
}

func TestSounds(t *testing.T) {
	all, data := squallFiles(t)
	size := 0
	for _, b := range data {
		size += len(b)
	}
	if size >= 24_000_000 {
		t.Errorf("all files have %d bytes", size)
	}
	for name, snd := range all {
		peak, sum, rms, step := 0.0, 0.0, 0.0, 0.0
		for i, v := range snd.s {
			peak = max(peak, math.Abs(v))
			sum += v
			rms += v * v
			if i > 0 {
				step = max(step, math.Abs(v-snd.s[i-1]))
			}
		}
		rms = math.Sqrt(rms / float64(len(snd.s)))
		if peak > math.Pow(10, -1.0/20) || rms < 0.01 || math.Abs(sum/float64(len(snd.s))) > 0.002 {
			t.Errorf("%s: peak %g, RMS %g, offset %g", name, peak, rms, sum/float64(len(snd.s)))
		}
		music, isMusic := wantTracks[name]
		rate, seconds := effectRate, float64(len(snd.s))/float64(snd.rate)
		if isMusic {
			rate = musicRate
		}
		if snd.rate != rate {
			t.Errorf("%s: %d Hz", name, snd.rate)
		}
		isLoop := music.isLoop || name == "overload"
		jump := math.Abs(snd.s[0] - snd.s[len(snd.s)-1])
		switch {
		case isLoop:
			if jump > step {
				t.Errorf("%s: step %g at the loop point, %g inside", name, jump, step)
			}
			if gap := longestSilence(snd.s, 0.01); gap > snd.rate {
				t.Errorf("%s: %d samples of silence", name, gap)
			}
		case math.Abs(snd.s[0]) > 0.01 || math.Abs(snd.s[len(snd.s)-1]) > 0.01:
			t.Errorf("%s: starts at %g and ends at %g", name, snd.s[0], snd.s[len(snd.s)-1])
		}
		switch {
		case !isMusic:
			if seconds > 1.5 {
				t.Errorf("%s: %g s", name, seconds)
			}
		case music.bars == 0:
			if seconds < 1.5 || seconds > 5 {
				t.Errorf("%s: %g s", name, seconds)
			}
		default:
			want := float64(music.bars*4) * 60 / music.bpm
			if !music.isLoop {
				want += 0.4
			}
			if math.Abs(seconds-want) > 0.001 {
				t.Errorf("%s: %g s, want %g", name, seconds, want)
			}
		}
	}
	low, high := math.Inf(1), 0.0
	for name := range wantTracks {
		sum := 0.0
		for _, v := range all[name].s {
			sum += v * v
		}
		rms := math.Sqrt(sum / float64(len(all[name].s)))
		low, high = min(low, rms), max(high, rms)
	}
	if db := 20 * math.Log10(high/low); db > 2 {
		t.Errorf("the RMS levels of the music differ by %g dB", db)
	}
}

func TestDrumTable(t *testing.T) {
	_, data := squallFiles(t)
	lines := strings.Split(strings.TrimSpace(string(data["drums.txt"])), "\n")
	if len(lines) != 9 {
		t.Errorf("%d lines for the 8 loops and the ending", len(lines))
	}
	for _, line := range lines {
		f := strings.Fields(line)
		if !wantTracks[f[0]].isLoop && f[0] != "ending" || len(f) < 3 && f[0] != "calm" {
			t.Errorf("line %q", line)
		}
	}
}

// The generator makes the same files again, and those are the committed ones.
func TestCommittedFiles(t *testing.T) {
	_, data := squallFiles(t)
	again, err := files()
	if err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(soundDir)
	if err != nil {
		t.Fatal(err)
	}
	for name, b := range data {
		if !bytes.Equal(b, again[name]) {
			t.Errorf("%s differs in a second run", name)
		}
		committed, err := os.ReadFile(filepath.Join(soundDir, name))
		if err != nil || !bytes.Equal(b, committed) {
			t.Errorf("%s differs from the generated file, run the generator (%v)", name, err)
		}
	}
	for _, e := range entries {
		if _, ok := data[e.Name()]; !ok && !strings.HasPrefix(e.Name(), ".") {
			t.Errorf("%s isn't generated", e.Name())
		}
	}
}
