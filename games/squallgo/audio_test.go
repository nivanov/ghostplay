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

func soundTestAudio(t *testing.T) *audio {
	t.Helper()
	a, err := newAudio(true)
	if err != nil {
		t.Fatal(err)
	}
	a.gain = 1e-4
	t.Cleanup(a.stop)
	return a
}

// soundTestPlaying returns the names of the sounds that play, in order.
func soundTestPlaying(a *audio) []string {
	var names []string
	for name, snd := range a.sounds {
		if snd.IsPlaying() {
			names = append(names, name)
		}
	}
	slices.Sort(names)
	return names
}

func soundTestWant(t *testing.T, a *audio, when string, want ...string) {
	t.Helper()
	slices.Sort(want)
	if got := soundTestPlaying(a); !slices.Equal(got, want) {
		t.Errorf("%s: %v play, want %v", when, got, want)
	}
}

func TestAudioEveryEvent(t *testing.T) {
	a := soundTestAudio(t)
	used := map[string]bool{"overload": true, "menu_move": true, "menu_choose": true, "pause": true}
	for _, name := range trackFiles[1:] {
		used[name] = true
	}
	for kind := evShot; kind < eventKinds; kind++ {
		_, isSilent := eventSilent[kind]
		isLoop := kind == evOverload || kind == evOverloadEnd
		isHeard := false
		for creature := range creatureKinds {
			for threat := threatColumn; threat <= threatSwoop; threat++ {
				for n := range maxSparks + 1 {
					a.shot = n % 3
					name, rate := a.soundOf(event{kind: kind, creature: creature, threat: threat, n: n})
					if name == "" {
						continue
					}
					isHeard, used[name] = true, true
					if a.sounds[name] == nil || rate <= 0 || rate > 8 {
						t.Errorf("event %d: sound %q at rate %g", kind, name, rate)
					}
				}
			}
		}
		if n := soundBit(isHeard) + soundBit(isSilent) + soundBit(isLoop); n != 1 {
			t.Errorf("event %d: heard %t, silent %t, loop %t", kind, isHeard, isSilent, isLoop)
		}
	}
	for name := range a.sounds {
		if !used[name] {
			t.Errorf("%s is never played", name)
		}
	}
}

func soundBit(b bool) int {
	if b {
		return 1
	}
	return 0
}

func TestAudioPlay(t *testing.T) {
	a := soundTestAudio(t)
	w := &world{}
	a.play(w, []event{
		{kind: evKill, creature: murk, x: 96, y: 10}, {kind: evKill, creature: murk, x: 96, y: 10},
		{kind: evShot, x: 0, y: 66}, {kind: evShot, x: 0, y: 66}, {kind: evWon},
	})
	soundTestWant(t, a, "kills and shots", "burst_murk", "shot1")
	if b := a.sounds["burst_murk"].Balance(); math.Abs(b-0.7) > 1e-9 {
		t.Errorf("balance %g at the right edge", b)
	}
	if b := a.sounds["shot1"].Balance(); math.Abs(b+0.7) > 1e-9 {
		t.Errorf("balance %g at the left edge", b)
	}
	if shot, kill := a.sounds["shot1"].Volume(), a.sounds["burst_murk"].Volume(); shot >= kill {
		t.Errorf("a shot at %g, a burst at %g", shot, kill)
	}
	a.play(w, []event{{kind: evShot}})
	if !a.sounds["shot2"].IsPlaying() || a.sounds["shot2"].Balance() != 0 {
		t.Error("the shots don't take turns")
	}

	w.overloaded = true
	a.play(w, []event{{kind: evOverload}})
	if !a.sounds["overload"].IsPlaying() {
		t.Error("no hum in the overload")
	}
	a.setPaused(true)
	if a.sounds["overload"].IsPlaying() {
		t.Error("the hum goes on in a pause")
	}
	a.setPaused(false)
	w.overloaded = false
	a.play(w, nil)
	if a.sounds["overload"].IsPlaying() {
		t.Error("the hum goes on after the overload")
	}
}

func TestAudioSparksRise(t *testing.T) {
	a := soundTestAudio(t)
	for track := trackNone; track <= trackEnding; track++ {
		a.track = track
		last := 0.0
		for n := 1; n <= maxSparks; n++ {
			rate := a.sparkRate(n)
			if rate <= last || rate > 8 {
				t.Errorf("track %d, spark %d: rate %g after %g", track, n, rate, last)
			}
			last = rate
		}
	}
}

func TestAudioMusic(t *testing.T) {
	a := soundTestAudio(t)
	now := time.Unix(100, 0)
	step := func(d time.Duration) {
		now = now.Add(d)
		a.update(now)
	}
	volume := func(want float64) {
		t.Helper()
		got := a.sounds[trackFiles[a.track]].Volume() / (squallMusicVolume * a.gain)
		if math.Abs(got-want) > 1e-6 {
			t.Errorf("the music is at %g, want %g", got, want)
		}
	}
	step(0)
	a.music(regionTrack(1))
	soundTestWant(t, a, "region 1", "region1")
	volume(1)

	a.play(nil, []event{{kind: evBoltEnd, n: 3}})
	volume(1)
	a.play(nil, []event{{kind: evBoltEnd, n: 4}})
	volume(0.4)
	step(300 * time.Millisecond)
	volume(0.4)
	step(200 * time.Millisecond)
	volume(1)

	a.setPaused(true)
	volume(0.3)
	a.setPaused(false)
	volume(1)

	a.sounds["pause"].Stop(0)
	a.music(jingleWon)
	soundTestWant(t, a, "a jingle", "won")
	a.music(trackBoss)
	soundTestWant(t, a, "a track during a jingle", "won")
	a.sounds["won"].Stop(0)
	step(time.Millisecond)
	soundTestWant(t, a, "after the jingle", "boss")

	if a.toggle() || a.isOn() {
		t.Error("the sound is still on")
	}
	a.menuMove()
	step(time.Second)
	soundTestWant(t, a, "off")
	if !a.toggle() {
		t.Error("the sound is still off")
	}
	soundTestWant(t, a, "on again", "boss")
	a.stop()
	step(time.Second)
	soundTestWant(t, a, "stopped")
}

func TestAudioDrumLevel(t *testing.T) {
	a := soundTestAudio(t)
	now := time.Unix(100, 0)
	a.update(now)
	if l := a.drumLevel(now); l != 0 {
		t.Errorf("level %g without music", l)
	}
	for track := trackTitle; track <= trackEnding; track++ {
		a.music(track)
		hits := 0
		length := a.sounds[trackFiles[track]].Duration()
		for at := time.Duration(0); at < length; at += 50 * time.Millisecond {
			l := a.drumLevel(now.Add(at))
			if l < 0 || l > 1 {
				t.Fatalf("track %d: level %g", track, l)
			}
			if l > 0 {
				hits++
			}
		}
		if (hits == 0) != (track == trackCalm) {
			t.Errorf("track %d: %d times above 0", track, hits)
		}
	}
	a.music(trackRegion1)
	if l := a.drumLevel(now); math.Abs(l-0.6) > 1e-9 {
		t.Errorf("level %g on the first kick", l)
	}
	if regionTrack(0) != trackRegion1 || regionTrack(5) != trackRegion5 || regionTrack(9) != trackRegion5 {
		t.Error("regionTrack")
	}
}
