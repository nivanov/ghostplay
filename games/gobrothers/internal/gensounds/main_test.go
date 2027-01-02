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

// The loops of the table in the spec: bars, sixteenths for each bar and beat, and tempo.
var loops = map[string]struct {
	bars, bar, beat int
	bpm             float64
	key             key
}{
	"title":   {24, 16, 4, 100, fMajor},
	"surface": {32, 16, 4, 168, gMixolydian}, // Shortened from 48 bars for the size.
	"night":   {32, 16, 4, 152, eDorian},     // Shortened from 48 bars for the size.
	"silent":  {32, 16, 4, 120, bMinor},
	"under":   {24, 14, 4, 112, cMinor},
	"water":   {32, 12, 6, 96, dMajor},
	"castle":  {24, 16, 4, 144, fSharpPhrygian},
	"boss":    {16, 16, 4, 168, fSharpPhrygian},
	"comet":   {8, 16, 4, 184, aMajor},
}

var jingles = []string{"card", "rope", "lost", "over", "hurry",
	"bell1", "bell2", "bell3", "bell4", "bell5", "bell6", "bell7", "bell8"}

var effectNames = strings.Fields(`jump_small jump_big stomp kick shell_wall bump brick drum chime
	appear loaf tinder life hit spark spark_end flue vine spring skid swim rope_break kettle spanner
	burr magpie ring warden_hit bridge splash lever time_points loop_right loop_wrong menu_move
	menu_choose pause`)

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
func measure(s []float64) (peak, level, mean, step float64) {
	for i, v := range s {
		peak = max(peak, math.Abs(v))
		mean += v / float64(len(s))
		if i > 0 {
			step = max(step, math.Abs(v-s[i-1]))
		}
	}
	return peak, rms(s), mean, step
}

func track1(t *testing.T, name string) track {
	t.Helper()
	list := tracks()
	i := slices.IndexFunc(list, func(tr track) bool { return tr.name == name })
	if i < 0 {
		t.Fatalf("no track %s", name)
	}
	return list[i]
}

func TestParse(t *testing.T) {
	events, n, err := parse("C5:2 ~:2 -:4 A3+C4+E4:4 C4>G4:4 | Bb4:15 C#4!:1", 16, false)
	if err != nil {
		t.Fatal(err)
	}
	if n != 32 || len(events) != 5 || events[0].length != 4 || events[0].pitches[0] != 72 ||
		len(events[1].pitches) != 3 || events[2].slideTo != 67 || !events[4].isPassing || events[3].isPassing {
		t.Errorf("got %d sixteenths and %+v", n, events)
	}
	if _, n, err := parse("C5:14 | C5:14", 14, false); err != nil || n != 28 {
		t.Errorf("7/8: %d, %v", n, err)
	}
	if events, _, err := parse("k+h:2 -:2", 16, true); err != nil || len(events) != 1 || events[0].drums != "kh" {
		t.Errorf("drums: %+v, %v", events, err)
	}
	for _, text := range []string{"H5:2", "C:2", "C5", "C5:0", "~:4", "C4>:2", "C5:8 | C5:16", "C5:16 | C5:8"} {
		if _, _, err := parse(text, 16, false); err == nil {
			t.Errorf("%q: no error", text)
		}
	}
	for _, text := range []string{"q:2", "kh:2", "C4:2"} {
		if _, _, err := parse(text, 16, true); err == nil {
			t.Errorf("drums %q: no error", text)
		}
	}
}

func TestRecast(t *testing.T) {
	got := recast("G4:2 D5:2 F5:2 -:2 C4+E4:4", gMixolydian, eDorian, 0)
	if want := "E4:2 B4:2 D5:2 -:2 A3+C#4:4"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	for _, k := range []key{fMajor, gMixolydian, cMinor, fSharpPhrygian} {
		for d := range 60 {
			if got, ok := k.degree(k.note(d)); !ok || got != d {
				t.Fatalf("%v: degree %d gives %d", k, d, got)
			}
		}
	}
}

// The tracks have the keys, tempos and meters of the spec, and all voices have the same length.
func TestTracks(t *testing.T) {
	names := []string{"ending"}
	for name := range loops {
		names = append(names, name)
	}
	names = append(names, jingles...)
	var got []string
	for _, tr := range tracks() {
		got = append(got, tr.name)
		_, n, err := tr.events()
		if err != nil {
			t.Errorf("%s: %v", tr.name, err)
			continue
		}
		want, isLoop := loops[tr.name]
		if tr.isLoop != isLoop {
			t.Errorf("%s: loop = %t", tr.name, tr.isLoop)
		}
		if isLoop && (n != want.bars*want.bar || tr.bar != want.bar || tr.beat != want.beat ||
			tr.bpm != want.bpm || tr.key != want.key) {
			t.Errorf("%s: %d sixteenths at %g in %v", tr.name, n, tr.bpm, tr.key)
		}
	}
	slices.Sort(names)
	slices.Sort(got)
	if !slices.Equal(names, got) {
		t.Errorf("got tracks %v, want %v", got, names)
	}
	if tr := track1(t, "ending"); tr.bpm != 100 || tr.key != fMajor {
		t.Errorf("ending: %g, %v", tr.bpm, tr.key)
	} else if _, n, _ := tr.events(); n != 48*16 {
		t.Errorf("ending: %d sixteenths", n)
	}
	broken := track{name: "broken", bpm: 100, beat: 4, bar: 16, order: []string{"a"},
		parts: map[string]part{"a": {"C5:4", "C5:4", "C3:2"}}}
	if _, err := broken.render(); err == nil || !strings.Contains(err.Error(), "bass") {
		t.Errorf("voices of different length: %v", err)
	}
	broken.order = []string{"b"}
	if _, err := broken.render(); err == nil {
		t.Error("an unknown part is no error")
	}
}

func TestNotesAreInTheKey(t *testing.T) {
	for _, tr := range tracks() {
		events, _, err := tr.events()
		if err != nil {
			t.Fatal(err)
		}
		for v := range percussion {
			for _, e := range events[v] {
				if e.isPassing {
					continue
				}
				notes := slices.Clone(e.pitches)
				if e.slideTo != 0 {
					notes = append(notes, e.slideTo)
				}
				for _, p := range notes {
					if _, ok := tr.key.degree(int(p)); !ok {
						t.Errorf("%s, %s, bar %d: %s is outside of the key",
							tr.name, voiceNames[v], e.start/tr.bar+1, noteName(int(p)))
					}
				}
			}
		}
	}
}

// The surface theme has no syncopation: each note starts on an eighth, a note off the beat ends
// at the next beat, a note on a weak beat lasts one beat at most, and none crosses a bar line.
func TestSurfaceIsNotSyncopated(t *testing.T) {
	events, _, err := track1(t, "surface").events()
	if err != nil {
		t.Fatal(err)
	}
	for v, voice := range events {
		for _, e := range voice {
			inBar, inBeat := e.start%16, e.start%4
			length := e.length
			if v == percussion {
				length = 1 // A hit has no length.
			}
			if e.start%2 != 0 || inBeat != 0 && length > 4-inBeat ||
				(inBar == 4 || inBar == 12) && length > 4 || inBar+length > 16 {
				t.Errorf("%s, bar %d: a note at %d with %d sixteenths", voiceNames[v], e.start/16+1, inBar, e.length)
			}
		}
	}
	// The bass hops on the off-beats.
	for _, e := range events[bass] {
		if e.length != 2 {
			t.Errorf("bass note of %d sixteenths", e.length)
		}
	}
}

func TestMotif(t *testing.T) {
	var steps []int
	for _, name := range motif {
		p, err := parsePitch(name)
		if err != nil {
			t.Fatal(err)
		}
		d, ok := fMajor.degree(int(p))
		if !ok {
			t.Fatalf("%s is outside of F major", name)
		}
		first, _ := fMajor.degree(65) // F4.
		steps = append(steps, d-first+1)
	}
	if want := []int{1, 5, 4, 6, 2, 3, 7, 8}; !slices.Equal(steps, want) {
		t.Errorf("got steps %v, want %v", steps, want)
	}
	// The band theme and the dance start with it.
	for _, c := range []struct {
		text     string
		from, to key
	}{{themeStart, fMajor, fMajor}, {danceMotif, gMixolydian, fMajor}} {
		events, _, err := parse(recast(strings.ReplaceAll(c.text, "|", " "), c.from, c.to, 0), 16, false)
		if err != nil || len(events) < 8 {
			t.Fatal(err)
		}
		for i, name := range motif {
			p, _ := parsePitch(name)
			if got := int(events[i].pitches[0]); ((got-int(p))%12+12)%12 != 0 {
				t.Errorf("%q: note %d is %s, want %s", c.text, i+1, noteName(got), name)
			}
		}
	}
}

func TestBellJinglesGetVoices(t *testing.T) {
	for n := 1; n <= 8; n++ {
		voices := 0
		for _, text := range bellJingle(n).parts["a"] {
			if text != "" {
				voices++
			}
		}
		if voices != n {
			t.Errorf("bell%d has %d voices", n, voices)
		}
	}
}

func TestSounds(t *testing.T) {
	sounds := all(t)
	if want := len(loops) + 1 + len(jingles) + len(effectNames); len(sounds) != want {
		t.Errorf("got %d sounds, want %d", len(sounds), want)
	}
	for _, name := range effectNames {
		snd, ok := sounds[name+".wav"]
		if !ok {
			t.Errorf("%s is missing", name)
			continue
		}
		if seconds := float64(len(snd.s)) / effectRate; snd.rate != effectRate || seconds > 1.1 {
			t.Errorf("%s: %d Hz, %.2f s", name, snd.rate, seconds)
		}
	}
	size := 0
	for name, snd := range sounds {
		peak, level, mean, step := measure(snd.s)
		if peak > math.Pow(10, -1.0/20) || level < 0.01 {
			t.Errorf("%s: peak %g, RMS %g", name, peak, level)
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
		if _, ok := loops[strings.TrimSuffix(name, ".wav")]; ok {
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
	t.Logf("%d bytes", size)
}

func TestMusic(t *testing.T) {
	sounds := all(t)
	low, high := math.Inf(1), 0.0
	seen := map[string]string{}
	for _, tr := range tracks() {
		snd := sounds[tr.name+".wav"]
		_, level, _, _ := measure(snd.s)
		low, high = min(low, level), max(high, level)
		if snd.rate != musicRate {
			t.Errorf("%s: %d Hz", tr.name, snd.rate)
		}
		seconds := float64(len(snd.s)) / musicRate
		if l, ok := loops[tr.name]; ok {
			want := float64(l.bars*l.bar) / float64(l.beat) * 60 / l.bpm
			if math.Abs(seconds-want) > 0.001 {
				t.Errorf("%s: %g s, want %g", tr.name, seconds, want)
			}
		} else if tr.name == "ending" {
			if want := 48*4*60/100.0 + tr.tail; math.Abs(seconds-want) > 0.001 {
				t.Errorf("%s: %g s, want %g", tr.name, seconds, want)
			}
		} else if seconds < 1 || seconds > 6 {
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

func TestTwoRunsAreIdentical(t *testing.T) {
	first := all(t)
	second, err := generate()
	if err != nil {
		t.Fatal(err)
	}
	for name, snd := range first {
		if !bytes.Equal(encode(snd), encode(second[name])) {
			t.Errorf("%s differs between two runs", name)
		}
	}
}

// The committed files are those that the generator makes.
func TestCommittedFiles(t *testing.T) {
	sounds := all(t)
	entries, err := os.ReadDir(soundDir)
	if err != nil {
		t.Fatal(err)
	}
	for name, snd := range sounds {
		data, err := os.ReadFile(filepath.Join(soundDir, name))
		if err != nil {
			t.Error(err)
		} else if !bytes.Equal(data, encode(snd)) {
			t.Errorf("%s differs from the generated file, run the generator", name)
		}
	}
	for _, e := range entries {
		if _, ok := sounds[e.Name()]; !ok && !strings.HasPrefix(e.Name(), ".") {
			t.Errorf("%s isn't generated", e.Name())
		}
	}
}
