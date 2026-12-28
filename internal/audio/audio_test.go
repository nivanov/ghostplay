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

package audio

import (
	"encoding/binary"
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"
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

// tone.* are 0.25 s of a 440 Hz sine wave, stereo, 44100 Hz, with the right side at half the
// volume of the left side. tone32.wav has 32-bit floats. The MP3 encoder made the sound 5% quieter.
func TestDecode(t *testing.T) {
	for _, name := range []string{"tone.wav", "tone32.wav", "tone.mp3", "tone.ogg", "tone.flac"} {
		data, err := os.ReadFile(filepath.Join("testdata", name))
		if err != nil {
			t.Fatal(err)
		}
		clip, err := Decode(data, filepath.Ext(name))
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		// An MP3 file has padding at the start and the end, about 2300 frames here.
		if d := clip.Duration(); clip.rate != 44100 || d < 249*time.Millisecond || d > 320*time.Millisecond {
			t.Errorf("%s: rate = %d, duration = %v", name, clip.rate, d)
		}
		var peak [2]int
		crossings := 0
		mid := clip.frames[4410:8820] // 0.1 s, 44 periods.
		for i, f := range mid {
			peak[0], peak[1] = max(peak[0], int(f[0])), max(peak[1], int(f[1]))
			if i > 0 && mid[i-1][0] < 0 && f[0] >= 0 {
				crossings++
			}
		}
		if crossings < 43 || crossings > 45 {
			t.Errorf("%s: %d periods, want 44", name, crossings)
		}
		if math.Abs(float64(peak[0])-16384) > 1000 || math.Abs(float64(peak[1])-8192) > 1000 {
			t.Errorf("%s: peaks = %v, want about 16384 and 8192", name, peak)
		}
	}
}

func TestDecodeErrors(t *testing.T) {
	tone, err := os.ReadFile("testdata/tone.wav")
	if err != nil {
		t.Fatal(err)
	}
	noChannels := append([]byte(nil), tone...)
	noChannels[32] = 0 // Bytes per frame.
	for name, test := range map[string]struct {
		data []byte
		ext  string
	}{
		"extension": {tone, ".aiff"},
		"empty":     {nil, ".wav"},
		"garbage":   {[]byte("this is not a sound file"), ".mp3"},
		"no sound":  {tone[:44], ".wav"},
		"damaged":   {noChannels, ".wav"},
	} {
		if _, err := Decode(test.data, test.ext); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
	// A file that is cut off is played as far as it goes.
	if clip, err := Decode(tone[:44+4000], ".wav"); err != nil || len(clip.frames) < 900 || len(clip.frames) > 1000 {
		t.Errorf("cut off: %v", err)
	}
}

// newTestPlayer returns a player for a clip with n frames of the given values.
func newTestPlayer(n int, left, right float64) (*Mixer, *Player) {
	clip := &Clip{make([][2]int16, n), sampleRate}
	for i := range clip.frames {
		clip.frames[i] = [2]int16{toInt16(left), toInt16(right)}
	}
	m := &Mixer{}
	return m, m.NewPlayer(clip)
}

func read(m *Mixer, frames int) [][2]float32 {
	b := make([]byte, frames*frameSize)
	m.Read(b)
	res := make([][2]float32, frames)
	for i := range res {
		for ch := range res[i] {
			res[i][ch] = math.Float32frombits(binary.LittleEndian.Uint32(b[i*frameSize+ch*4:]))
		}
	}
	return res
}

func framesTime(n int) time.Duration { return time.Duration(n) * time.Second / sampleRate }

func near(a float32, b float64) bool { return math.Abs(float64(a)-b) < 0.01 }

func TestPlayOnce(t *testing.T) {
	m, p := newTestPlayer(100, 0.5, -0.25)
	if out := read(m, 10); out[0] != [2]float32{} {
		t.Errorf("stopped player has sound: %v", out[0])
	}
	ended := make(chan bool, 10)
	p.Play(false, 0, func() { ended <- true })
	out := read(m, 60)
	if out[0] != [2]float32{0.5, -0.25} || out[59] != out[0] || !p.IsPlaying() {
		t.Errorf("got %v and %v, playing = %v", out[0], out[59], p.IsPlaying())
	}
	if d := p.Position() - framesTime(60); d.Abs() > time.Microsecond {
		t.Errorf("position is off by %v", d)
	}
	p.Play(false, 0, func() { ended <- true }) // Doesn't start again or play twice.
	out = read(m, 60)
	if out[39] != [2]float32{0.5, -0.25} || out[40] != [2]float32{} {
		t.Errorf("at the end: %v, %v", out[39], out[40])
	}
	if p.IsPlaying() || p.Position() != 0 || len(m.playing) != 0 {
		t.Error("the player should be stopped and rewound")
	}
	<-ended
	if len(ended) > 0 {
		t.Error("the callback was called twice")
	}
}

func TestLoopAndStop(t *testing.T) {
	m, p := newTestPlayer(100, 0.5, 0.5)
	ended := make(chan bool, 10)
	p.Play(true, 0, func() { ended <- true })
	for i, f := range read(m, 250) {
		if f[0] != 0.5 {
			t.Fatalf("frame %d is %v", i, f[0])
		}
	}
	<-ended
	<-ended
	p.Stop(0)
	if p.IsPlaying() || p.Position() != 0 {
		t.Error("the player should be stopped and rewound")
	}
	p.Resume(0) // Once, because Stop clears the loop.
	read(m, 101)
	if p.IsPlaying() {
		t.Error("the player should not loop after Stop")
	}
	time.Sleep(10 * time.Millisecond)
	if len(ended) > 0 {
		t.Error("the callback was called after Stop")
	}
}

func TestPauseKeepsLoop(t *testing.T) {
	m, p := newTestPlayer(100, 0.5, 0.5)
	p.Play(true, 0, nil)
	read(m, 40)
	p.Toggle(0)
	if out := read(m, 10); p.IsPlaying() || out[0][0] != 0 {
		t.Error("the player should be paused")
	}
	if d := p.Position() - framesTime(40); d.Abs() > time.Microsecond {
		t.Errorf("position is off by %v", d)
	}
	p.Toggle(0)
	p.Pause()
	p.Resume(0)
	if n := len(m.playing); n != 1 {
		t.Errorf("the player is %d times in the mixer", n)
	}
	read(m, 100)
	if !p.IsPlaying() {
		t.Error("the player should still loop")
	}
	p.Replay(false, 0, nil)
	if p.Position() != 0 {
		t.Error("Replay should rewind")
	}
}

func TestFades(t *testing.T) {
	m, p := newTestPlayer(10000, 0.8, 0.8)
	p.SetVolume(0.5)
	p.Play(false, framesTime(1000), nil)
	out := read(m, 1200)
	if out[0][0] != 0 || !near(out[500][0], 0.2) || !near(out[1100][0], 0.4) {
		t.Errorf("fade in: %v, %v, %v", out[0][0], out[500][0], out[1100][0])
	}
	p.Stop(framesTime(1000))
	out = read(m, 500)
	if !near(out[0][0], 0.4) || !near(out[499][0], 0.2) || p.Volume() != 0.5 || !p.IsPlaying() {
		t.Errorf("fade out: %v, %v", out[0][0], out[499][0])
	}
	p.Play(false, 0, nil) // Cancels it.
	if out = read(m, 1000); !near(out[999][0], 0.4) {
		t.Errorf("canceled fade out: %v", out[999][0])
	}
	p.Stop(framesTime(1000))
	if out = read(m, 1100); out[1050][0] != 0 || p.IsPlaying() || p.Position() != 0 {
		t.Error("the player should be stopped and rewound after the fade")
	}
	p.Play(false, 0, nil)
	if out = read(m, 1); !near(out[0][0], 0.4) {
		t.Errorf("volume after a fade out: %v", out[0][0])
	}
}

func TestSettings(t *testing.T) {
	m, p := newTestPlayer(1000, 0.5, 0.5)
	p.Play(true, 0, nil)
	for _, test := range []struct{ bal, left, right float64 }{
		{-2, 0.5, 0}, {-0.5, 0.5, 0.25}, {0, 0.5, 0.5}, {0.5, 0.25, 0.5}, {1, 0, 0.5},
	} {
		p.SetBalance(test.bal)
		if f := read(m, 1)[0]; !near(f[0], test.left) || !near(f[1], test.right) {
			t.Errorf("balance %v: %v", test.bal, f)
		}
	}
	p.SetBalance(0)

	p.SetVolume(0.9)
	p.AdjustVolume(0.3)
	if v := p.Volume(); v != 1 {
		t.Errorf("volume = %v, want 1", v)
	}
	p.SetRate(100)
	if r := p.Rate(); r != maxRate {
		t.Errorf("rate = %v", r)
	}

	p.SetRate(2)
	p.Seek(framesTime(100))
	read(m, 50)
	if d := p.Position() - framesTime(200); d.Abs() > time.Microsecond {
		t.Errorf("rate 2: position is off by %v", d)
	}
	p.SetRate(0)
	if f := read(m, 50)[0]; f[0] != 0 || !p.IsPlaying() {
		t.Error("at the rate 0 the player should be silent and playing")
	}
	if d := p.Position() - framesTime(200); d.Abs() > time.Microsecond {
		t.Errorf("rate 0: position is off by %v", d)
	}
	p.Seek(time.Hour)
	if d := p.Position() - framesTime(1000); d.Abs() > time.Microsecond {
		t.Errorf("Seek after the end: position is off by %v", d)
	}
	p.Seek(-time.Hour)
	if p.Position() != 0 {
		t.Error("Seek before the start should rewind")
	}
}

func TestMix(t *testing.T) {
	m, a := newTestPlayer(100, 0.25, 0.75)
	b := m.NewPlayer(a.clip)
	a.Play(false, 0, nil)
	b.Play(false, 0, nil)
	if f := read(m, 1)[0]; f != [2]float32{0.5, 1} { // The right side is clipped.
		t.Errorf("mix = %v", f)
	}
}

func TestResample(t *testing.T) {
	// A 440 Hz sine wave at 48000 Hz must be the same wave at the rate of the output.
	clip := &Clip{make([][2]int16, 4800), 48000}
	wave := func(i, rate int) float64 { return 0.5 * math.Sin(2*math.Pi*440*float64(i)/float64(rate)) }
	for i := range clip.frames {
		clip.frames[i][0] = toInt16(wave(i, 48000))
	}
	m := &Mixer{}
	m.NewPlayer(clip).Play(false, 0, nil)
	for i, f := range read(m, 4000) {
		if want := wave(i, sampleRate); math.Abs(float64(f[0])-want) > 0.001 {
			t.Fatalf("frame %d = %v, want %v", i, f[0], want)
		}
	}
}
