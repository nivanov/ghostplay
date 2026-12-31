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
	"math"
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
var soundFiles embed.FS

const (
	musicVolume = 0.5
	musicFade   = time.Second
	angryRate   = 1.06 // Of the music and the effects with a pitch during the anger.
	maxBalance  = 0.7
)

// goldSteps are the half steps by which the gold rises along a trail, in the scale of the effects.
var goldSteps = [...]int{0, 3, 5, 7, 10, 12, 15, 17}

// audio plays the sounds of all scenes. Without loaded sounds it is silent.
type audio struct {
	isOff, isPaused, isAngry bool
	track                    int          // musicNone, a region, or one of the other tracks.
	tracks                   [8]*gp.Sound // By track.
	effects                  map[string]*gp.Sound
	all                      []*gp.Sound
	held                     []*gp.Sound // Those that a pause has stopped.
	slides                   int         // Kicks without a burst yet.
	digs                     int         // To take the variants of the dig sound in turn.
}

var _ sounds = (*audio)(nil)

// effectVolumes has all effects and how loud each one is.
var effectVolumes = map[string]float64{
	"dig1": 0.3, "dig2": 0.3, "dig3": 0.3, "gold": 0.4, "relic": 0.6, "throw": 0.4, "catch": 0.35,
	"dazzle": 0.5, "kick": 0.6, "slide": 0.35, "burst1": 0.6, "burst2": 0.65, "burst3": 0.7, "burst4": 0.75,
	"web": 0.35, "gas": 0.55, "fire": 0.35, "prop": 0.55, "shake": 0.5, "land": 0.7, "gnaw": 0.3,
	"steal": 0.45, "anger": 0.55, "death": 0.65, "life": 0.55, "cleared": 0.55,
}

// trackFiles are the files of the music by track.
var trackFiles = map[int]string{
	1: "region1", 2: "region2", 3: "region3", 4: "region4",
	musicTitle: "title", musicWin: "win", musicLost: "lost",
}

// loadAudio loads all sounds before the game starts, because that takes longer than a frame.
func loadAudio() (*audio, error) {
	a := &audio{effects: map[string]*gp.Sound{}}
	load := func(name string, volume float64) (*gp.Sound, error) {
		snd, err := gp.LoadSound(soundFiles, "sounds/"+name+".wav")
		if err != nil {
			return nil, err
		}
		snd.SetVolume(volume)
		a.all = append(a.all, snd)
		return snd, nil
	}
	for name, volume := range effectVolumes {
		snd, err := load(name, volume)
		if err != nil {
			return nil, err
		}
		a.effects[name] = snd
	}
	for track, name := range trackFiles {
		snd, err := load(name, musicVolume)
		if err != nil {
			return nil, err
		}
		a.tracks[track] = snd
	}
	return a, nil
}

// effectNames returns the name of the effect for an event, or "" for an event without one. Some effects have
// several files.
func effectName(e event) string {
	switch e.kind {
	case evDig, evGnawed:
		return "dig"
	case evGold:
		return "gold"
	case evRelic:
		return "relic"
	case evTearWeb, evBurnWeb, evWeave:
		return "web"
	case evThrow:
		return "throw"
	case evCatch:
		return "catch"
	case evDazzle:
		return "dazzle"
	case evKick, evTake:
		return "kick"
	case evBurst, evKill:
		return "burst"
	case evIgnite:
		return "gas"
	case evFire:
		return "fire"
	case evPropBreaks:
		return "prop"
	case evSlabShakes:
		return "shake"
	case evSlabLands:
		return "land"
	case evGnaw:
		return "gnaw"
	case evSteal:
		return "steal"
	case evAnger:
		return "anger"
	case evDeath:
		return "death"
	case evExtraLife:
		return "life"
	case evWon:
		return "cleared"
	}
	return ""
}

// isPitched reports whether the effect has notes, which have to fit the music.
func isPitched(name string) bool {
	switch name {
	case "gold", "relic", "catch", "dazzle", "burst", "steal", "anger", "death", "life", "cleared":
		return true
	}
	return false
}

// pitch returns the rate that makes the effects with a pitch fit the music that plays.
func (a *audio) pitch() float64 {
	rate := 1.0
	if a.track == 3 {
		rate = math.Pow(2, -1.0/12) // The scale of region 3 is a half step below that of the effects.
	}
	if a.isAngry {
		rate *= angryRate
	}
	return rate
}

// play plays the sounds for the events of a tick, each of them once at most. balance returns where a cell is,
// from -0.7 on the left of the screen to 0.7 on the right.
func (a *audio) play(events []event, balance func(pos) float32) {
	// Of several events with the same effect, the one with the largest number counts.
	var names []string
	found := map[string]event{}
	for _, e := range events {
		switch e.kind {
		case evKick:
			a.slides++
		case evBurst:
			a.slides = max(0, a.slides-1)
		case evDeath, evRestart, evWon:
			a.slides = 0
		}
		name := effectName(e)
		if name == "" {
			continue
		}
		old, ok := found[name]
		if !ok {
			names = append(names, name)
		}
		if !ok || e.n > old.n {
			found[name] = e
		}
	}
	a.loopSlide()
	if a.isOff {
		return
	}
	for _, name := range names {
		e := found[name]
		rate := 1.0
		if isPitched(name) {
			rate = a.pitch()
		}
		file := name
		switch name {
		case "dig":
			file = []string{"dig1", "dig2", "dig3"}[a.digs%3]
			a.digs++
		case "gold":
			step := goldSteps[min(max(e.n, 1), len(goldSteps))-1]
			rate *= math.Pow(2, float64(step)/12)
		case "burst":
			file = []string{"burst1", "burst2", "burst3", "burst4"}[min(max(e.n, 1), 4)-1]
		}
		snd := a.effects[file]
		if snd == nil {
			continue
		}
		var side float32
		if balance != nil && e.kind != evAnger && e.kind != evExtraLife && e.kind != evWon {
			side = max(-maxBalance, min(maxBalance, balance(e.at)))
		}
		snd.SetBalance(float64(side))
		snd.SetRate(rate)
		if name == "fire" {
			snd.Play(0) // A fire that spreads doesn't start the crackle again in each tick.
		} else {
			snd.Replay(0)
		}
	}
}

// loopSlide starts or stops the rumble of the slides.
func (a *audio) loopSlide() {
	snd := a.effects["slide"]
	if snd == nil || a.isPaused {
		return
	}
	switch isWanted := a.slides > 0 && !a.isOff; {
	case isWanted && !snd.IsPlaying():
		snd.Loop(0)
	case !isWanted && snd.IsPlaying():
		snd.Stop(0)
	}
}

// music starts a track, or goes on if it plays. musicNone stops. The tracks for a won and a lost game are
// played once, the others again and again.
func (a *audio) music(track int) {
	a.slides = 0
	a.loopSlide()
	if track == a.track {
		return
	}
	if old := a.tracks[a.track]; old != nil {
		old.Stop(0)
	}
	a.held = nil // What a pause has stopped belongs to the old track.
	a.track, a.isAngry = track, false
	a.startMusic()
}

// startMusic plays the track from the start.
func (a *audio) startMusic() {
	snd := a.tracks[a.track]
	if snd == nil || a.isOff {
		return
	}
	a.setMusicRate()
	if a.track == musicWin || a.track == musicLost {
		snd.Replay(0)
	} else {
		snd.Loop(musicFade)
	}
	if a.isPaused {
		snd.Pause()
		a.held = append(a.held, snd)
	}
}

func (a *audio) setMusicRate() {
	snd := a.tracks[a.track]
	if snd == nil {
		return
	}
	rate := 1.0
	if a.isAngry {
		rate = angryRate
	}
	snd.SetRate(rate)
}

// angry makes the music of a region faster during the anger.
func (a *audio) angry(on bool) {
	a.isAngry = on && a.track >= 1 && a.track <= 4
	a.setMusicRate()
}

// pause holds the sounds that play, or lets them go on. It can be called in each frame.
func (a *audio) pause(on bool) {
	if on == a.isPaused {
		return
	}
	a.isPaused = on
	if on {
		for _, snd := range a.all {
			if snd.IsPlaying() {
				snd.Pause()
				a.held = append(a.held, snd)
			}
		}
		return
	}
	for _, snd := range a.held {
		snd.FadeIn(0)
	}
	a.held = nil
}

// toggle turns all sound on or off. With the sound on again, the music of a loop starts again.
func (a *audio) toggle() {
	a.isOff = !a.isOff
	if a.isOff {
		for _, snd := range a.all {
			snd.Stop(0)
		}
		a.held = nil
	} else if a.track != musicWin && a.track != musicLost {
		a.startMusic()
	}
}

func (a *audio) isOn() bool { return !a.isOff }
