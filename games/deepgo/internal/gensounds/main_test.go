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
	"encoding/binary"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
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

func decode(data []byte) []float64 {
	s := make([]float64, (len(data)-44)/2)
	for i := range s {
		s[i] = float64(int16(binary.LittleEndian.Uint16(data[44+2*i:]))) / 32767
	}
	return s
}

func rms(s []float64) float64 {
	sum := 0.0
	for _, v := range s {
		sum += v * v
	}
	return 10 * math.Log10(sum/float64(len(s))+1e-12)
}

func TestFiles(t *testing.T) {
	music := map[string]float64{ // Seconds.
		"title": 30, "region1": 32, "region2": 30, "region3": 16 * 4 * 60 / 112.0, "region4": 16 * 4 * 60 / 140.0,
		"win": 5, "lost": 3,
	}
	effects := strings.Fields("dig1 dig2 dig3 gold relic throw catch dazzle kick slide burst1 burst2 burst3 " +
		"burst4 web gas fire prop shake land gnaw steal anger death life cleared")
	all := files()
	if len(all) != len(music)+len(effects) {
		t.Errorf("got %d files, want %d", len(all), len(music)+len(effects))
	}
	for _, name := range effects {
		if all[name+".wav"] == nil {
			t.Errorf("no %s.wav", name)
		}
	}
	for name, data := range all {
		base := strings.TrimSuffix(name, ".wav")
		seconds, isMusic := music[base]
		isLoop := base == "slide" || isMusic && base != "win" && base != "lost"
		want := effectRate
		if isMusic {
			want = musicRate
		}
		if string(data[:4]) != "RIFF" || string(data[8:16]) != "WAVEfmt " || len(data) <= 44 ||
			int(binary.LittleEndian.Uint32(data[4:])) != len(data)-8 ||
			int(binary.LittleEndian.Uint32(data[40:])) != len(data)-44 ||
			binary.LittleEndian.Uint16(data[22:]) != 1 || binary.LittleEndian.Uint16(data[34:]) != 16 {
			t.Errorf("%s: invalid header", name)
			continue
		}
		if len(data) > 2<<20 {
			t.Errorf("%s: %d bytes", name, len(data))
		}
		s := decode(data)
		peak, step := 0.0, 0.0
		for i, v := range s {
			peak = max(peak, math.Abs(v))
			if i > 0 {
				step = max(step, math.Abs(v-s[i-1]))
			}
		}
		if peak < 0.2 || peak > 0.9 {
			t.Errorf("%s: peak %g", name, peak)
		}
		first, last := s[0], s[len(s)-1]
		if isLoop {
			if d := math.Abs(first - last); d > step/2 {
				t.Errorf("%s: a jump of %g at the loop point, the largest step is %g", name, d, step)
			}
		} else if math.Abs(first) > 0.002 || math.Abs(last) > 0.002 {
			t.Errorf("%s: starts at %g and ends at %g", name, first, last)
		}
		if isMusic {
			if level := rms(s); level < -24 || level > -16 {
				t.Errorf("%s: RMS %.1f dBFS", name, level)
			}
			if got := float64(len(s)) / musicRate; math.Abs(got-seconds) > 0.001 {
				t.Errorf("%s: %g seconds, want %g", name, got, seconds)
			}
		} else if d := float64(len(s)) / effectRate; d > 1.5 {
			t.Errorf("%s: an effect of %g seconds", name, d)
		}
		if isLoop && isMusic {
			// No gaps: each tenth of a second has a sound.
			for i := 0; i+musicRate/10 <= len(s); i += musicRate / 20 {
				if level := rms(s[i : i+musicRate/10]); level < -45 {
					t.Errorf("%s: a gap of %.0f dBFS at %g seconds", name, level, float64(i)/musicRate)
					break
				}
			}
		}
		snd, err := gp.LoadSound(fstest.MapFS{name: {Data: data}}, name)
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if snd.SampleRate() != want {
			t.Errorf("%s: %d Hz", name, snd.SampleRate())
		}
		snd.Close()
	}
}

// The files on disk are what the generator makes, which also shows that it makes the same bytes each time.
func TestFilesAreUpToDate(t *testing.T) {
	all := files()
	paths, err := filepath.Glob("../../sounds/*.wav")
	if err != nil {
		t.Fatal(err)
	}
	if len(paths) != len(all) {
		t.Errorf("%d files on disk, the generator makes %d", len(paths), len(all))
	}
	for name, want := range all {
		got, err := os.ReadFile(filepath.Join("../../sounds", name))
		if err != nil {
			t.Error(err)
		} else if !bytes.Equal(got, want) {
			t.Errorf("%s differs, run the generator again", name)
		}
	}
}

func TestNotesAreInTheScale(t *testing.T) {
	for _, s := range songs() {
		var scale []int
		for _, name := range strings.Fields(s.scale) {
			pitch, err := parsePitch(name + "4")
			if err != nil {
				t.Fatal(err)
			}
			scale = append(scale, pitch%12)
		}
		for _, p := range s.parts {
			if p.drum != nil {
				continue
			}
			for letter, text := range p.sections {
				notes, err := parseNotes(text)
				if err != nil {
					t.Errorf("%s, %s %c: %v", s.name, p.name, letter, err)
					continue
				}
				for _, n := range notes {
					for _, pitch := range n.pitches {
						if !slices.Contains(scale, pitch%12) {
							t.Errorf("%s, %s %c: MIDI note %d isn't in %s", s.name, p.name, letter, pitch, s.scale)
						}
					}
				}
			}
		}
	}
}

// No part masks the tune: between 300 Hz and 3000 Hz, where the ear picks it out, it is louder than all the
// rest together.
func TestMelodyIsHeard(t *testing.T) {
	band := func(s []float64) float64 {
		hp, lp := newFilter(highPass, 300, 0.7, musicRate), newFilter(lowPass, 3000, 0.7, musicRate)
		out := make([]float64, len(s))
		for i, v := range s {
			out[i] = lp.next(hp.next(v))
		}
		return rms(out)
	}
	for _, s := range songs() {
		st := s.render()
		melody, rest := band(st.melody), band(st.rest)
		t.Logf("%s: tune %.1f dB, rest %.1f dB", s.name, melody, rest)
		if melody < rest+1 {
			t.Errorf("%s: the tune has %.1f dB and the rest %.1f dB", s.name, melody, rest)
		}
	}
}
