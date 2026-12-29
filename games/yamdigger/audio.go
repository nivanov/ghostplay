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
	"time"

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

//go:embed sounds/*.wav
var assets embed.FS

// audio has the sounds of all scenes.
type audio struct {
	on     bool // Whether the player wants to hear them.
	intro  *ghostplay.Sound
	music  *ghostplay.Sound // A loop for the levels and the end screens.
	fall   *ghostplay.Sound // A loop.
	won    *ghostplay.Sound
	lost   *ghostplay.Sound
	events map[eventKind]*ghostplay.Sound // The effects for the events of the world.
	all    []*ghostplay.Sound
}

// loadAudio loads all sounds before the game starts, because that takes longer than a frame.
func loadAudio() (*audio, error) {
	a := &audio{on: true, events: map[eventKind]*ghostplay.Sound{}}
	load := func(name string, volume float64) (*ghostplay.Sound, error) {
		snd, err := ghostplay.LoadSound(assets, "sounds/"+name)
		if err != nil {
			return nil, err
		}
		snd.SetVolume(volume)
		a.all = append(a.all, snd)
		return snd, nil
	}
	for _, s := range []struct {
		snd    **ghostplay.Sound
		name   string
		volume float64
	}{
		{&a.intro, "intro.wav", 0.5},
		{&a.music, "gameplay_loop.wav", 0.6},
		{&a.fall, "fall.wav", 0.22},
		{&a.won, "you_won.wav", 1},
		{&a.lost, "you_lost.wav", 1},
	} {
		snd, err := load(s.name, s.volume)
		if err != nil {
			return nil, err
		}
		*s.snd = snd
	}
	for kind, name := range map[eventKind]string{
		evLand:        "land.wav",
		evShot:        "shot.wav",
		evBrickHit:    "brick.wav",
		evYam:         "yam.wav",
		evDoorOpen:    "door.wav",
		evGuardKilled: "guard_killed.wav",
		evPlayerDied:  "died.wav",
		evLevelDone:   "level_done.wav",
	} {
		snd, err := load(name, 0.25)
		if err != nil {
			return nil, err
		}
		a.events[kind] = snd
	}
	return a, nil
}

// play plays a sound once from the start.
func (a *audio) play(snd *ghostplay.Sound) {
	if a.on {
		snd.Replay(0)
	}
}

// playEvent plays the sound for an event, if it has one.
func (a *audio) playEvent(kind eventKind) {
	if snd, ok := a.events[kind]; ok {
		a.play(snd)
	}
}

// loopMusic starts the music of the game if it doesn't play yet. It waits for the end of the win and game
// over sounds.
func (a *audio) loopMusic() {
	if a.on && !a.music.IsPlaying() && !a.won.IsPlaying() && !a.lost.IsPlaying() {
		a.music.Loop(2 * time.Second)
	}
}

// loopFall starts or stops the loop for a falling player.
func (a *audio) loopFall(isFalling bool) {
	switch isFalling = isFalling && a.on; {
	case isFalling && !a.fall.IsPlaying():
		a.fall.Loop(0)
	case !isFalling && a.fall.IsPlaying():
		a.fall.Stop(0)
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
