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

package ghostplay

import (
	"io"
	"os"
	"runtime"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/nivanov/ghostplay/internal/audio"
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

// newTestSound returns a sound on a mixer without a device. Read from the mixer to play it.
func newTestSound(t *testing.T, m *audio.Mixer, tags ...string) *Sound {
	t.Helper()
	data, err := os.ReadFile("internal/audio/testdata/tone.wav")
	if err != nil {
		t.Fatal(err)
	}
	clip, err := audio.Decode(data, ".wav")
	if err != nil {
		t.Fatal(err)
	}
	s, err := newSound(m, clip, "tone.wav", tags...)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Close)
	return s
}

func TestSound(t *testing.T) {
	var m audio.Mixer
	s := newTestSound(t, &m)
	if s.Origin() != "tone.wav" || s.Duration() != 250*time.Millisecond || s.Volume() != 1 {
		t.Errorf("origin = %s, duration = %v, volume = %v", s.Origin(), s.Duration(), s.Volume())
	}
	ended := make(chan *Sound, 1)
	s.PlayFunc(0, func(s *Sound) { ended <- s })
	if !s.IsPlaying() {
		t.Error("the sound should be playing")
	}
	io.CopyN(io.Discard, &m, 1<<20)
	if got := <-ended; got != s || s.IsPlaying() {
		t.Error("the sound should have ended")
	}

	s.Loop(0)
	io.CopyN(io.Discard, &m, 1<<20)
	s.Toggle(0)
	if s.IsPlaying() || s.Position() == 0 {
		t.Error("the sound should be paused")
	}
	s.Rewind()
	if s.Position() != 0 {
		t.Error("the sound should be rewound")
	}
}

func TestSoundSamples(t *testing.T) {
	s := newTestSound(t, &audio.Mixer{}) // 440 Hz with peaks of 0.5 on the left and 0.25 on the right.
	n := 0
	var left, right float32
	for l, r := range s.Samples() {
		n++
		left, right = max(left, l, -l), max(right, r, -r)
	}
	if s.SampleRate() != 44100 || n != 11025 {
		t.Errorf("rate = %d, %d samples, want 44100 and 11025", s.SampleRate(), n)
	}
	if left < 0.49 || left > 0.51 || right < 0.24 || right > 0.26 {
		t.Errorf("peaks = %v and %v, want about 0.5 and 0.25", left, right)
	}
	for range s.Samples() {
		break // Must not panic.
	}
}

func TestSoundsByTag(t *testing.T) {
	var m audio.Mixer
	music, step, hop := newTestSound(t, &m, "music"), newTestSound(t, &m, "fx"), newTestSound(t, &m, "fx", "hop")
	if got := Sounds(); !slices.Equal(got, []*Sound{music, step, hop}) {
		t.Errorf("Sounds() has %d sounds", len(got))
	}
	for _, s := range Sounds() {
		s.Loop(0)
	}
	StopSounds(0, "fx")
	if !music.IsPlaying() || step.IsPlaying() || hop.IsPlaying() {
		t.Error("only the sounds with the tag should stop")
	}
	StopSounds(0)
	if music.IsPlaying() {
		t.Error("all sounds should stop")
	}
	step.Loop(0)
	step.Close()
	if got := Sounds("fx"); step.IsPlaying() || !slices.Equal(got, []*Sound{hop}) {
		t.Error("a closed sound should stop and be removed")
	}
}

func TestLoadSoundErrors(t *testing.T) {
	fsys := fstest.MapFS{"a.aiff": {}, "b.wav": {Data: []byte("not a sound")}}
	for _, name := range []string{"a.aiff", "b.wav", "missing.wav"} {
		if _, err := LoadSound(fsys, name); err == nil || !strings.Contains(err.Error(), name) {
			t.Errorf("%s: error = %v", name, err)
		}
	}
}

// TestLoadSound plays a sound on the audio device, with the volume 0. It also works without a
// device.
func TestLoadSound(t *testing.T) {
	s, err := LoadSound(os.DirFS("internal/audio/testdata"), "tone.ogg")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	s.SetVolume(0)
	ended := make(chan bool, 1)
	for range 2 {
		s.PlayFunc(0, func(*Sound) { ended <- true })
		select {
		case <-ended:
		case <-time.After(10 * time.Second):
			t.Fatal("the sound didn't end")
		}
		runtime.GC() // The device must stay open.
	}
}
