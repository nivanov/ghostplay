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
	"fmt"
	"io/fs"
	"maps"
	"math"
	"path"
	"slices"
	"strings"
	"testing"
	"time"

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

// audioQuiet returns sounds that play without being heard.
func audioQuiet(t *testing.T) *audio {
	t.Helper()
	a, err := loadAudio()
	if err != nil {
		t.Fatal(err)
	}
	a.gain = 1e-4
	for snd := range a.base {
		a.setVolume(snd, 1)
	}
	t.Cleanup(func() { a.stop(0) })
	return a
}

// audioView returns a view of the first stage of a world, of which the left part is visible.
func audioView(stage int) *arenaView {
	v := newArenaView(newWorld(normalRules, stage, powers{Bombs: 1, Flame: 1}, 1), false)
	v.frame = gp.NewRect(0, 0, gp.MustDim(60, 40))
	return v
}

// audioPlaying returns the names of the sounds that play.
func audioPlaying(a *audio) map[string]bool {
	names := map[string]bool{}
	for snd := range a.base {
		if snd.IsPlaying() {
			names[strings.TrimSuffix(path.Base(snd.Origin()), ".wav")] = true
		}
	}
	return names
}

func audioWant(t *testing.T, a *audio, when string, want ...string) {
	t.Helper()
	got := slices.Sorted(maps.Keys(audioPlaying(a)))
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("%s: %v plays, want %v", when, got, want)
	}
}

func TestAudioLoadsAllFiles(t *testing.T) {
	a := audioQuiet(t)
	files, err := fs.Glob(assets, "sounds/*.wav")
	if err != nil || len(files) != len(a.base) {
		t.Errorf("%d sounds are used of %d files, error %v", len(a.base), len(files), err)
	}
}

func TestAudioEvents(t *testing.T) {
	a := audioQuiet(t)
	v := audioView(1)
	cell := v.world.cell(1, 1)
	for _, c := range []struct {
		e    event
		want string // Empty if there is no sound.
	}{
		{event{kind: evBomb}, "bomb"},
		{event{kind: evExplosion, n: 1}, "explosion1"},
		{event{kind: evExplosion, n: 2}, "explosion1"},
		{event{kind: evExplosion, n: 3}, "explosion2"},
		{event{kind: evExplosion, n: 4}, "explosion2"},
		{event{kind: evExplosion, n: 5}, "explosion3"},
		{event{kind: evBrick}, "brick"},
		{event{kind: evBrickGone}, ""},
		{event{kind: evExitFound}, "exit_found"},
		{event{kind: evExitHit}, "warning"},
		{event{kind: evPowerFound}, "exit_found"},
		{event{kind: evPowerHit}, "warning"},
		{event{kind: evPowerTaken, n: int(powerSpeed)}, "power"},
		{event{kind: evPowerTaken, n: int(powerKick)}, "power_special"},
		{event{kind: evKill, typ: typePuff}, "kill"},
		{event{kind: evAllDead}, "all_dead"},
		{event{kind: evPlayerDied}, "died"},
		{event{kind: evTimeShort}, "time_short"},
		{event{kind: evTimeOver}, "time_over"},
		{event{kind: evEnemy}, "warning"},
		{event{kind: evSecret}, "secret_appears"},
		{event{kind: evSecretTaken}, "secret_taken"},
		{event{kind: evSecretGone}, ""},
		{event{kind: evMysteryEnds}, ""},
		{event{kind: evDetonator}, "detonator"},
		{event{kind: evWon}, "stage_won"},
		{event{kind: evKick}, "kick"},
		{event{kind: evBombStops}, "bomb_land"},
		{event{kind: evThrow}, "kick"},
		{event{kind: evNoThrow}, "no_throw"},
		{event{kind: evLand}, "bomb_land"},
		{event{kind: evStun}, "bomb_land"},
		{event{kind: evFire}, "fire"},
		{event{kind: evBelt}, "belt"},
		{event{kind: evIce}, "ice"},
		{event{kind: evPortal}, "portal"},
		{event{kind: evCrack}, ""},
		{event{kind: evHole}, "floor_break"},
		{event{kind: evHoleClosed}, ""},
		{event{kind: evChain, typ: 0}, ""},
		{event{kind: evChain, typ: 1}, "chain1"},
		{event{kind: evChain, typ: 4}, "chain4"},
		{event{kind: evChainEnd}, ""},
		{event{kind: evBossWarns}, "warning"},
		{event{kind: evBossAttacks, n: 1}, "boss_attack1"},
		{event{kind: evBossAttacks, n: 4}, "boss_attack4"},
		{event{kind: evBossHit}, "boss_hit"},
		{event{kind: evBossJumps}, "portal"},
		{event{kind: evBossFlash}, "warning"},
		{event{kind: evBossDead}, "boss_hit"},
		{event{kind: evSlag}, "bomb_land"},
		{event{kind: evBeltsTurn}, "belt"},
	} {
		a.stop(0)
		c.e.cell = cell
		a.playEvents([]event{c.e}, v)
		var want []string
		if c.want != "" {
			want = []string{c.want}
		}
		audioWant(t, a, fmt.Sprintf("event %d n=%d", c.e.kind, c.e.n), want...)
	}

	a.stop(0)
	v.world.extras.boss.world = numWorlds
	v.world.kind = kindBoss
	a.playEvents([]event{{kind: evBossAttacks, n: 2}}, v)
	audioWant(t, a, "the last boss", "boss_attack5")
	a.stop(0)
	a.playEvents([]event{{kind: evWon}}, v)
	audioWant(t, a, "a boss is beaten", "boss_won")
}

func TestAudioStepsAlternate(t *testing.T) {
	a := audioQuiet(t)
	v := audioView(1)
	for _, want := range []string{"step1", "step2", "step1"} {
		a.stop(0)
		a.playEvents([]event{{kind: evStep, cell: 32}}, v)
		audioWant(t, a, "step", want)
	}
}

func TestAudioKillRates(t *testing.T) {
	a := audioQuiet(t)
	v := audioView(1)
	rates := map[float64]bool{}
	for typ := typePuff; typ <= typeSpark; typ++ {
		a.playEvents([]event{{kind: evKill, typ: typ, cell: 32}}, v)
		rates[a.kill.Rate()] = true
	}
	if len(rates) != numTypes {
		t.Errorf("%d rates for %d types", len(rates), numTypes)
	}
}

func TestAudioPlace(t *testing.T) {
	a := audioQuiet(t)
	v := audioView(1)
	explode := func(cells ...int) (volume, balance float64) {
		var events []event
		for _, c := range cells {
			events = append(events, event{kind: evExplosion, n: 1, cell: c})
		}
		a.playEvents(events, v)
		return a.explosions[0].Volume(), a.explosions[0].Balance()
	}
	left, mid, far := v.world.cell(1, 1), v.world.cell(8, 1), v.world.cell(29, 11)
	near, leftBal := explode(left)
	farVol, rightBal := explode(far)
	if farVol <= 0 || farVol >= near {
		t.Errorf("volume %g in view and %g far away", near, farVol)
	}
	if leftBal >= 0 || rightBal <= 0 {
		t.Errorf("balance %g on the left and %g on the right", leftBal, rightBal)
	}
	// One sound once, as loud as the closest one.
	if vol, bal := explode(far, mid, far); vol != near || bal == rightBal {
		t.Errorf("volume %g and balance %g for several explosions", vol, bal)
	}
	a.playEvents([]event{{kind: evTimeShort}}, v)
	if b := a.events[evTimeShort].Balance(); b != 0 {
		t.Errorf("balance %g of a sound without a place", b)
	}
}

func TestAudioMusic(t *testing.T) {
	a := audioQuiet(t)
	g := newTestGame(normalRules, 1)
	s := g.newScene()
	s.phase = phasePlay
	w := s.world
	for _, c := range []struct {
		when  string
		setup func()
		want  []string
	}{
		{"world 1", func() {}, []string{"world1"}},
		{"world 5", func() { w.stage = 41 }, []string{"world5"}},
		{"boss", func() { w.kind = kindBoss }, []string{"boss"}},
		{"bonus", func() { w.kind = kindBonus }, []string{"bonus"}},
		{"mystery", func() { w.powers.Mystery = 100 }, []string{"mystery"}},
		{"a bomb", func() { w.kind, w.stage, w.powers.Mystery = kindStage, 1, 0; w.addBomb(w.cell(1, 1), 100, false) }, []string{"world1", "fuse"}},
		{"detonator", func() { w.powers.Detonator = true }, []string{"world1"}},
		{"pause", func() { w.powers.Detonator = false; s.paused = true }, []string{"world1"}},
		{"waiting", func() { s.paused, s.isWaiting = false, true }, nil},
		{"going on", func() { s.isWaiting = false }, []string{"world1", "fuse"}},
	} {
		c.setup()
		a.update(s)
		audioWant(t, a, c.when, c.want...)
	}

	volume := func() float64 { a.update(s); return a.music.Volume() }
	full := volume()
	s.paused = true
	if got := volume(); math.Abs(got-pauseVolume*full) > 1e-9 {
		t.Errorf("volume %g in a pause, %g before", got, full)
	}
	s.paused = false

	a.playEvents([]event{{kind: evExplosion, n: duckRange - 1}}, s.arenaView)
	if got := volume(); got != full {
		t.Errorf("volume %g after a small explosion", got)
	}
	a.playEvents([]event{{kind: evExplosion, n: duckRange}}, s.arenaView)
	for range duckFrames {
		if got := volume(); got >= full {
			t.Errorf("volume %g after a large explosion", got)
		}
	}
	if got := volume(); got != full {
		t.Errorf("volume %g, want %g again", got, full)
	}

	if r := a.music.Rate(); r != 1 {
		t.Errorf("rate %g", r)
	}
	w.timeLeft = shortTime - 1
	a.update(s)
	if r := a.music.Rate(); r != urgentRate {
		t.Errorf("rate %g when the time is short", r)
	}
}

func TestAudioJingle(t *testing.T) {
	a := audioQuiet(t)
	s := newTestGame(normalRules, 1).newScene()
	a.update(s)
	a.playJingle(a.stageStart)
	a.update(s)
	audioWant(t, a, "jingle", "stage_start")
	a.jingle.Stop(0) // It is over.
	a.update(s)
	audioWant(t, a, "after the jingle", "world1")

	a.stop(time.Second)
	a.update(s)
	if a.worlds[0].Stop(0); a.worlds[0].IsPlaying() {
		t.Error("the music doesn't stop")
	}

	a.playJingle(a.gameOver)
	a.loopTitle()
	audioWant(t, a, "title waits", "game_over")
	a.jingle.Stop(0)
	a.loopTitle()
	audioWant(t, a, "title", "title")
	a.playJingle(a.bossWon)
	a.playEnding()
	a.playEnding()
	audioWant(t, a, "ending", "ending")
}

func TestAudioOff(t *testing.T) {
	a := audioQuiet(t)
	s := newTestGame(normalRules, 1).newScene()
	a.update(s)
	a.toggle()
	if a.isOn() {
		t.Error("still on")
	}
	audioUseAll(a, s)
	audioWant(t, a, "sound off")
	a.toggle()
	a.update(s)
	audioWant(t, a, "sound on again", "world1", "fuse") // There is a bomb now.
}

func TestAudioSilent(t *testing.T) {
	a := &audio{}
	s := newTestGame(normalRules, 1).newScene()
	for range 2 { // Off, and then on without any sound.
		audioUseAll(a, s)
		a.toggle()
	}
}

// audioUseAll calls all methods except toggle.
func audioUseAll(a *audio, s *playScene) {
	s.world.addBomb(s.world.cell(1, 1), 100, false)
	s.phase = phasePlay
	a.play(a.pause)
	a.playJingle(a.died)
	for kind := range numEventKinds {
		a.playEvents([]event{{kind: kind, n: 1, typ: 1}}, s.arenaView)
	}
	a.update(s)
	a.loopTitle()
	a.playEnding()
	a.stop(0)
}
