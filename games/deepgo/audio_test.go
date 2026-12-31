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

// quietAudio returns sounds that play without being heard.
func quietAudio(t *testing.T) *audio {
	t.Helper()
	a, err := loadAudio()
	if err != nil {
		t.Fatal(err)
	}
	for _, snd := range a.all {
		snd.SetVolume(1e-4)
	}
	t.Cleanup(func() {
		for _, snd := range a.all {
			snd.Close()
		}
	})
	return a
}

func playing(a *audio) []string {
	var names []string
	for name, snd := range a.effects {
		if snd.IsPlaying() {
			names = append(names, name)
		}
	}
	for track, snd := range a.tracks {
		if snd != nil && snd.IsPlaying() {
			names = append(names, trackFiles[track])
		}
	}
	slices.Sort(names)
	return names
}

func wantPlaying(t *testing.T, a *audio, when string, want ...string) {
	t.Helper()
	slices.Sort(want)
	if got := playing(a); !slices.Equal(got, want) {
		t.Errorf("%s: playing %v, want %v", when, got, want)
	}
}

func middle(pos) float32 { return 0 }

func TestEventSounds(t *testing.T) {
	for _, test := range []struct {
		event event
		want  string
	}{
		{event{kind: evDig}, "dig1"}, {event{kind: evGold, n: 1}, "gold"}, {event{kind: evRelic}, "relic"},
		{event{kind: evThrow}, "throw"}, {event{kind: evCatch}, "catch"}, {event{kind: evDazzle}, "dazzle"},
		{event{kind: evBurst, n: 1}, "burst1"}, {event{kind: evBurst, n: 3}, "burst3"},
		{event{kind: evBurst, n: 9}, "burst4"}, {event{kind: evKill, n: 2}, "burst2"},
		{event{kind: evWeave}, "web"}, {event{kind: evIgnite}, "gas"}, {event{kind: evFire}, "fire"},
		{event{kind: evPropBreaks}, "prop"}, {event{kind: evSlabShakes}, "shake"},
		{event{kind: evSlabLands}, "land"}, {event{kind: evGnaw}, "gnaw"}, {event{kind: evSteal}, "steal"},
		{event{kind: evAnger}, "anger"}, {event{kind: evDeath}, "death"}, {event{kind: evExtraLife}, "life"},
		{event{kind: evWon}, "cleared"},
	} {
		a := quietAudio(t)
		a.play([]event{test.event}, middle)
		wantPlaying(t, a, test.want, test.want)
	}
	// All events, also those without a sound.
	a := quietAudio(t)
	for kind := evDig; kind <= evWon; kind++ {
		a.play([]event{{kind: kind}}, nil)
	}
}

func TestSoundsOfATick(t *testing.T) {
	a := quietAudio(t)
	asked := 0
	balance := func(p pos) float32 { asked++; return float32(p.x) - 1 }
	a.play([]event{{kind: evBurst, n: 1}, {kind: evKill, n: 3}, {kind: evKill, n: 2}, {kind: evDig, at: pos{5, 0}},
		{kind: evDig, at: pos{0, 0}}}, balance)
	wantPlaying(t, a, "a tick", "burst3", "dig1")
	if asked != 2 {
		t.Errorf("asked %d times for the balance, want once for each sound", asked)
	}
	if got := a.effects["dig1"].Balance(); math.Abs(got-0.7) > 1e-6 {
		t.Errorf("balance = %g, want 0.7 at most", got)
	}
	a.play([]event{{kind: evDig}}, balance)
	if got := a.effects["dig2"].Balance(); math.Abs(got+0.7) > 1e-6 {
		t.Errorf("balance = %g, want -0.7 at least", got)
	}
}

func TestGoldRises(t *testing.T) {
	a := quietAudio(t)
	last := 0.0
	for n := 1; n <= len(goldSteps); n++ {
		a.play([]event{{kind: evGold, n: n}}, middle)
		rate := a.effects["gold"].Rate()
		if rate <= last {
			t.Errorf("gold %d: rate %g after %g", n, rate, last)
		}
		last = rate
	}
}

func TestSlideLoop(t *testing.T) {
	a := quietAudio(t)
	a.play([]event{{kind: evKick}, {kind: evKick}}, middle)
	wantPlaying(t, a, "two slides", "kick", "slide")
	a.play([]event{{kind: evBurst, n: 1}}, middle)
	if !a.effects["slide"].IsPlaying() {
		t.Error("the loop stops with one slide left")
	}
	a.play([]event{{kind: evBurst, n: 1}}, middle)
	if a.effects["slide"].IsPlaying() {
		t.Error("the loop doesn't stop with the last slide")
	}
	a.play([]event{{kind: evKick}}, middle)
	a.play([]event{{kind: evDeath}}, middle)
	if a.effects["slide"].IsPlaying() {
		t.Error("the loop goes on after a death")
	}
}

func TestMusic(t *testing.T) {
	a := quietAudio(t)
	for track, name := range trackFiles {
		a.music(track)
		wantPlaying(t, a, name, name)
	}
	a.music(musicNone)
	wantPlaying(t, a, "no music")

	a.music(3)
	a.angry(true)
	if got := a.tracks[3].Rate(); got != angryRate {
		t.Errorf("rate = %g during the anger", got)
	}
	a.play([]event{{kind: evCatch}}, middle)
	if want := angryRate * math.Pow(2, -1.0/12); math.Abs(a.effects["catch"].Rate()-want) > 1e-9 {
		t.Errorf("rate of an effect in region 3 = %g, want %g", a.effects["catch"].Rate(), want)
	}
	a.angry(false)
	if got := a.tracks[3].Rate(); got != 1 {
		t.Errorf("rate = %g after the anger", got)
	}
}

func TestPauseAndOff(t *testing.T) {
	a := quietAudio(t)
	a.music(1)
	a.play([]event{{kind: evKick}}, middle)
	a.pause(true)
	a.pause(true)
	wantPlaying(t, a, "pause")
	a.pause(false)
	wantPlaying(t, a, "after the pause", "kick", "region1", "slide")

	a.toggle()
	wantPlaying(t, a, "off")
	a.play([]event{{kind: evDig}, {kind: evKick}}, middle)
	a.music(2)
	a.pause(true)
	a.pause(false)
	wantPlaying(t, a, "still off")
	if a.isOn() {
		t.Error("isOn() = true")
	}
	a.music(2) // A new start of a round, without the slides of before.
	a.toggle()
	wantPlaying(t, a, "on again", "region2")

	a.pause(true)
	a.music(musicTitle)
	wantPlaying(t, a, "a new track during a pause")
	a.pause(false)
	wantPlaying(t, a, "after it", "title")
}

func TestSilentAudio(t *testing.T) {
	a := &audio{}
	a.music(1)
	a.angry(true)
	a.play([]event{{kind: evKick}}, middle)
	a.pause(true)
	a.pause(false)
	a.toggle()
	a.toggle()
}
