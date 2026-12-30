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
	"embed"
	"math/rand/v2"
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

//go:embed sounds/*.wav
var assets embed.FS

const (
	musicFade    = 2 * time.Second
	effectVolume = 0.3
	farVolume    = 0.3 // Part of the volume for what happens far away from the visible part of the cave.
	numPitches   = 8   // Of a diamond that lands.
	tickSeconds  = 9   // The last seconds of a cave are heard.
)

// audio has the sounds of all scenes. Without sounds, as in most tests, it is silent.
type audio struct {
	on     bool    // Whether the player wants to hear them.
	volume float64 // Of the sounds for events.
	intro  *gp.Sound
	music  *gp.Sound // A loop for the caves and the last screen.
	won    *gp.Sound
	lost   *gp.Sound
	amoeba *gp.Sound // A loop.
	magic  *gp.Sound // A loop.

	cover, count, life, tick, diamond *gp.Sound
	events                            map[eventKind]*gp.Sound // The effects for the events of the world.
	all                               []*gp.Sound
}

// loadAudio loads all sounds before the game starts, because that takes longer than a frame.
func loadAudio() (*audio, error) {
	a := &audio{on: true, volume: effectVolume, events: map[eventKind]*gp.Sound{}}
	load := func(name string, volume float64) (*gp.Sound, error) {
		snd, err := gp.LoadSound(assets, "sounds/"+name+".wav")
		if err != nil {
			return nil, err
		}
		snd.SetVolume(volume)
		a.all = append(a.all, snd)
		return snd, nil
	}
	for _, s := range []struct {
		snd    **gp.Sound
		name   string
		volume float64
	}{
		{&a.intro, "intro", 0.5},
		{&a.music, "gameplay_loop", 0.45},
		{&a.won, "you_won", 1},
		{&a.lost, "you_lost", 1},
		{&a.amoeba, "amoeba", 0.25},
		{&a.magic, "magic", 0.2},
		{&a.cover, "cover", effectVolume},
		{&a.count, "count", effectVolume},
		{&a.life, "life", effectVolume},
		{&a.tick, "tick", effectVolume},
		{&a.diamond, "diamond", effectVolume},
	} {
		snd, err := load(s.name, s.volume)
		if err != nil {
			return nil, err
		}
		*s.snd = snd
	}
	for _, s := range []struct {
		name  string
		kinds []eventKind
	}{
		{"step", []eventKind{evStep}},
		{"dig", []eventKind{evDig}},
		{"take", []eventKind{evDiamond}},
		{"push", []eventKind{evPush, evWallGrow}},
		{"boulder", []eventKind{evBoulderLand}},
		{"explosion", []eventKind{evExplosion, evDiamondExplosion, evPlayerDied}},
		{"exit", []eventKind{evExitOpen}},
		{"born", []eventKind{evBorn}},
		{"timeout", []eventKind{evTimeout}},
		{"done", []eventKind{evWon}},
	} {
		snd, err := load(s.name, effectVolume)
		if err != nil {
			return nil, err
		}
		for _, kind := range s.kinds {
			a.events[kind] = snd
		}
	}
	a.events[evDiamondLand] = a.diamond
	return a, nil
}

func (a *audio) isOn() bool { return a.on }

// play plays a sound once from the start.
func (a *audio) play(snd *gp.Sound) {
	if a.on && snd != nil {
		snd.Replay(0)
	}
}

// playEvents plays the sounds for the events of a tick, each of them once at most. isNear reports whether
// something happens so close that it is loud.
func (a *audio) playEvents(events []event, isNear func(cell int) bool) {
	if !a.on {
		return
	}
	volumes := map[*gp.Sound]float64{}
	for _, e := range events {
		snd := a.events[e.kind]
		if snd == nil {
			continue
		}
		volume := a.volume
		if (e.kind == evBoulderLand || e.kind == evDiamondLand) && !isNear(e.cell) {
			volume *= farVolume
		}
		volumes[snd] = max(volumes[snd], volume)
	}
	for snd, volume := range volumes {
		snd.SetVolume(volume)
		if snd == a.diamond {
			snd.SetRate(1 + float64(rand.IntN(numPitches))/numPitches) // Up to nearly an octave higher.
		}
		snd.Replay(0)
	}
}

// playTick plays the tone for one of the last seconds. It gets higher from one to the next.
func (a *audio) playTick(secondsLeft int) {
	if a.on && a.tick != nil && secondsLeft > 0 && secondsLeft <= tickSeconds {
		a.tick.SetRate(1 + float64(tickSeconds-secondsLeft)*0.1)
		a.tick.Replay(0)
	}
}

// loop starts or stops a loop if it isn't in the right state yet.
func (a *audio) loop(snd *gp.Sound, isWanted bool, fade time.Duration) {
	if snd == nil {
		return
	}
	switch isWanted = isWanted && a.on; {
	case isWanted && !snd.IsPlaying():
		snd.Loop(fade)
	case !isWanted && snd.IsPlaying():
		snd.Stop(0)
	}
}

// loopMusic starts the music of the game if it doesn't play yet. It waits for the end of the win and game
// over sounds.
func (a *audio) loopMusic() {
	if a.on && a.music != nil && !a.won.IsPlaying() && !a.lost.IsPlaying() {
		a.loop(a.music, true, musicFade)
	}
}

func (a *audio) stop(fadeOut time.Duration) {
	for _, snd := range a.all {
		snd.Stop(fadeOut)
	}
}

// toggle turns the sound on or off. It doesn't start any sound.
func (a *audio) toggle() {
	a.on = !a.on
	if !a.on {
		a.stop(0)
	}
}
