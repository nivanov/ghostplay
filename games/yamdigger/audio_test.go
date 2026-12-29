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
	"maps"
	"testing"

	"github.com/nivanov/ghostplay"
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

// silentAudio returns sounds that play without being heard.
func silentAudio(t *testing.T) *audio {
	t.Helper()
	a, err := loadAudio()
	if err != nil {
		t.Fatal(err)
	}
	for _, snd := range a.all {
		snd.SetVolume(0)
	}
	t.Cleanup(func() { a.stop(0) })
	return a
}

func TestPlayEvents(t *testing.T) {
	a := silentAudio(t)
	for kind := range evPlayerDied + 1 {
		a.playEvent(kind) // Also those without a sound.
	}
	for kind, snd := range maps.All(a.events) {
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
	a.playEvent(evYam)
	a.loopFall(true)
	if a.events[evYam].IsPlaying() || a.fall.IsPlaying() {
		t.Error("a sound starts although the sound is off")
	}
}

// TestFallLoop checks that the loop is heard only while the player falls.
func TestFallLoop(t *testing.T) {
	fall := func(t *testing.T) (*playScene, *testContext) {
		t.Helper()
		s, ctx := newTestScene(t)
		w := newTestWorld(t, "PP#", "  #", "  #", "  #", "  #", "  #", "  #")
		s.world, s.field.world = w, w
		ctx.frame(ghostplay.KeyRight)
		ctx.wait(6)
		if !w.player.falling || !s.snd.fall.IsPlaying() {
			t.Fatalf("falling = %t, playing = %t", w.player.falling, s.snd.fall.IsPlaying())
		}
		return s, ctx
	}
	wantSilence := func(t *testing.T, s *playScene) {
		t.Helper()
		if s.snd.fall.IsPlaying() {
			t.Error("the loop still plays")
		}
	}

	t.Run("landing", func(t *testing.T) {
		s, ctx := fall(t)
		ctx.wait(2 * second)
		wantSilence(t, s)
		wantAt(t, s.world, 1, 14)
	})
	t.Run("death", func(t *testing.T) {
		s, ctx := fall(t)
		p := &s.world.player
		for x := p.x(); x <= p.x()+1; x++ {
			for y := range mapH - 1 {
				s.world.cells[x][y] = cellLava1
			}
		}
		ctx.wait(5)
		if s.phase != phaseDying || !s.snd.events[evPlayerDied].IsPlaying() {
			t.Errorf("phase = %d, want the death with its sound", s.phase)
		}
		wantSilence(t, s)
	})
	t.Run("restart", func(t *testing.T) {
		s, ctx := fall(t)
		ctx.frame(ghostplay.KeyLoR)
		wantSilence(t, s)
		ctx.wait(deathTicks)
		wantSilence(t, s)
	})
	t.Run("pause", func(t *testing.T) {
		s, ctx := fall(t)
		ctx.frame(ghostplay.KeyLoP)
		wantSilence(t, s)
		ctx.frame(ghostplay.KeyLoP)
		if !s.snd.fall.IsPlaying() {
			t.Error("the loop should go on after the pause")
		}
	})
	t.Run("mute", func(t *testing.T) {
		s, ctx := fall(t)
		ctx.frame(ghostplay.KeyCtrlA)
		wantSilence(t, s)
		ctx.wantText(t, "Sound off")
		ctx.frame(ghostplay.KeyCtrlA)
		if !s.snd.fall.IsPlaying() {
			t.Error("the loop should go on")
		}
	})
	t.Run("scene change", func(t *testing.T) {
		s, _ := fall(t)
		s.OnDeactivate()
		wantSilence(t, s)
	})
}

// TestMusic checks that the music plays in the whole game, except during the win and game over sounds.
func TestMusic(t *testing.T) {
	s, ctx := newTestScene(t)
	music := s.snd.music
	want := func(when string, isPlaying bool) {
		t.Helper()
		if music.IsPlaying() != isPlaying {
			t.Errorf("%s: playing = %t, want %t", when, !isPlaying, isPlaying)
		}
	}
	ctx.wait(1)
	want("start", true)
	ctx.frame(ghostplay.KeyRight)
	ctx.frame(ghostplay.KeyLoP)
	want("pause", true)
	ctx.frame(ghostplay.KeyCtrlA)
	want("mute", false)
	ctx.frame(ghostplay.KeyCtrlA)
	want("sound on", true)

	s.snd.play(s.snd.lost)
	s.showEnd(false)
	music.Stop(0) // Skip the fade-out.
	ctx.wait(2)
	want("game over sound", false)
	s.snd.lost.Stop(0)
	ctx.wait(2)
	want("after the game over sound", true)

	ctx.frame(ghostplay.KeySpace)
	music.Stop(0)
	ctx.wait(2)
	want("leaving", false)
}
