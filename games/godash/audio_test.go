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
	"testing"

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

// quietAudio returns sounds that play without being heard.
func quietAudio(t *testing.T) *audio {
	t.Helper()
	a, err := loadAudio()
	if err != nil {
		t.Fatal(err)
	}
	a.volume = 1e-4
	for _, snd := range a.all {
		snd.SetVolume(a.volume)
	}
	t.Cleanup(func() { a.stop(0) })
	return a
}

func everywhere(int) bool { return true }

func TestPlayEvents(t *testing.T) {
	a := quietAudio(t)
	for kind := range numEvents {
		a.playEvents([]event{{kind: kind}}, everywhere) // Also those without a sound.
	}
	for kind, snd := range a.events {
		if !snd.IsPlaying() {
			t.Errorf("event %d: %s doesn't play", kind, snd.Origin())
		}
	}
	a.toggle()
	for _, snd := range a.all {
		if snd.IsPlaying() {
			t.Errorf("%s plays although the sound is off", snd.Origin())
		}
	}
	a.playEvents([]event{{kind: evDig}}, everywhere)
	a.playTick(3)
	a.loopMusic()
	a.loop(a.amoeba, true, 0)
	for _, snd := range a.all {
		if snd.IsPlaying() {
			t.Errorf("%s starts although the sound is off", snd.Origin())
		}
	}
}

func TestFarBouldersAreQuiet(t *testing.T) {
	a := quietAudio(t)
	isNear := func(cell int) bool { return cell == 1 }
	boulder := a.events[evBoulderLand]
	a.playEvents([]event{{kind: evBoulderLand, cell: 2}}, isNear)
	far := boulder.Volume()
	a.playEvents([]event{{kind: evBoulderLand, cell: 2}, {kind: evBoulderLand, cell: 1}, {kind: evBoulderLand, cell: 2}}, isNear)
	if near := boulder.Volume(); far >= near || far == 0 {
		t.Errorf("volume = %g far away and %g close to the player", far, near)
	}
}

func TestLastSeconds(t *testing.T) {
	a := quietAudio(t)
	a.playTick(10)
	a.playTick(0)
	if a.tick.IsPlaying() {
		t.Error("there is a tone with 10 seconds or none left")
	}
	a.playTick(9)
	low := a.tick.Rate()
	a.playTick(1)
	if high := a.tick.Rate(); !a.tick.IsPlaying() || high <= low {
		t.Errorf("rate = %g with 9 seconds left and %g with 1", low, high)
	}
}

func TestSoundsInScene(t *testing.T) {
	g := newTestGame(t, 0, 7, 0) // With an amoeba.
	g.snd = quietAudio(t)
	s := g.newScene()
	c := newPlayContext(80, 24, s)
	c.wait(1)
	if !g.snd.music.IsPlaying() || !g.snd.cover.IsPlaying() {
		t.Error("no music and no sound at the start")
	}
	startCave(t, s, c)
	want := func(when string, isPlaying bool) {
		t.Helper()
		if got := g.snd.amoeba.IsPlaying(); got != isPlaying {
			t.Errorf("%s: the amoeba plays = %t, want %t", when, got, isPlaying)
		}
	}
	want("play", true)
	c.frame(gp.KeyLoP)
	want("pause", false)
	c.frame(gp.KeyLoP)
	want("after the pause", true)
	c.frame(gp.KeyCtrlA)
	want("sound off", false)
	c.wantText(t, "Sound off")
	c.frame(gp.KeyCtrlA)
	want("sound on", true)

	s.world.magic, s.world.magicTime = magicActive, 1000
	c.wait(1)
	if !g.snd.magic.IsPlaying() {
		t.Error("the magic wall has no sound")
	}
	c.wait(2 * gp.FPS)
	if g.snd.magic.IsPlaying() {
		t.Error("the sound of the magic wall doesn't stop")
	}

	c.frame(gp.KeyLoR)
	c.playOn(t)
	want("next try", false)
	if !g.snd.music.IsPlaying() {
		t.Error("the music stops between two tries")
	}
	s, c = c.nextPlay(t)
	c.wait(1)
	g.round.lives = 1
	c.frame(gp.KeyLoR)
	c.playOn(t)
	end := c.nextScene.(*endScene)
	end.OnActivate()
	if g.snd.music.IsPlaying() || !g.snd.lost.IsPlaying() {
		t.Error("the music plays during the game over sound")
	}
}
