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
	"io/fs"
	"math"
	gopath "path"
	"strconv"
	"strings"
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

//go:embed sounds
var soundFiles embed.FS

const (
	squallMusicVolume  = 0.5
	squallJingleVolume = 0.8
	squallEffectVolume = 0.4
	squallShotVolume   = 0.14 // A shot is heard most often.
	squallLoopVolume   = 0.25 // Of the overload.

	pauseLevel = 0.3 // Part of the volume of the music in a pause.
	duckLevel  = 0.4 // The same after a large bolt.
	duckTime   = 400 * time.Millisecond
	duckFrom   = 4 // The smallest number of targets of such a bolt.

	squallBalance = 0.7                    // Never only on one side.
	drumFade      = 250 * time.Millisecond // In which the strength of a drum hit goes to 0.
)

// musicTrack is a track of the music or a jingle.
type musicTrack int

const (
	trackNone musicTrack = iota
	trackTitle
	trackRegion1
	trackRegion2
	trackRegion3
	trackRegion4
	trackRegion5
	trackCalm
	trackBoss
	trackEnding // It is played once.
	jingleStart
	jingleWon
	jingleLost
	jingleOver
	musicTracks // Number of tracks.
)

// trackFiles are the names of the files of the tracks.
var trackFiles = [musicTracks]string{
	"", "title", "region1", "region2", "region3", "region4", "region5", "calm", "boss", "ending",
	"start", "won", "lost", "over",
}

// regionTrack returns the music of region 1 to 5.
func regionTrack(region int) musicTrack {
	return trackRegion1 + musicTrack(min(max(region, 1), 5)-1)
}

// The scale of each track, as semitones above D4, for the sound of a caught spark.
var trackScales = [musicTracks][8]int{
	trackNone:    {0, 0, 2, 3, 5, 7, 9, 10}, // The first entry is the tonic.
	trackTitle:   {0, 0, 2, 3, 5, 7, 9, 10},
	trackRegion1: {0, 0, 2, 3, 5, 7, 9, 10},
	trackRegion2: {-3, 0, 2, 3, 5, 7, 8, 10},
	trackRegion3: {4, 0, 1, 3, 5, 7, 8, 10},
	trackRegion4: {-5, 0, 2, 3, 5, 7, 8, 10},
	trackRegion5: {-2, 0, 2, 3, 5, 7, 8, 10},
	trackCalm:    {0, 0, 2, 4, 5, 7, 9, 11},
	trackBoss:    {2, 0, 2, 3, 5, 7, 8, 10},
	trackEnding:  {0, 0, 2, 4, 5, 7, 9, 11},
}

var (
	soundCreatures = [creatureKinds]string{"drizzlet", "gustling", "murk", "hailback", "stormcrown"}
	threatNames    = [...]string{threatColumn: "column", threatIcicle: "icicle", threatFan: "fan",
		threatCharge: "charge", threatSwoop: "swoop"}
)

// eventSounds are the sounds of the events that depend on nothing but their kind.
var eventSounds = map[eventKind]string{
	evHit: "hit", evWarning: "warning", evEnemyShot: "enemy_shot", evSparkLost: "spark_lost",
	evNoBolt: "no_bolt", evGust: "gust", evFog: "fog", evBell: "bell", evHailBreak: "hail_break",
	evCrownChooses: "crown_chooses", evCrownKilled: "crown_killed", evSquadBonus: "squad_bonus",
	evSkiffLost: "skiff_lost", evSkiffNew: "skiff_new", evLife: "new_life", evFigure: "figure",
	evPerfect: "perfect", evAttackBegins: "attack_begins", evBossAppears: "boss_appears",
	evBossHit: "boss_hit", evBossPhase: "boss_phase", evBossPart: "boss_part",
	evBossOpens: "boss_opens", evBossCloses: "boss_closes", evBossKilled: "boss_killed",
}

// eventSilent are the events that have no sound on purpose, with the reason.
var eventSilent = map[eventKind]string{
	evShotGone:    "the bolt that removes the shot is heard",
	evBoltEnd:     "the bolt is heard; it only turns the music down",
	evCrownResume: "the rings only turn again",
	evClear:       "the scene plays the jingle of the end",
	evWon:         "the scene plays the jingle",
	evOver:        "the scene plays the jingle",
}

// drumHit is a hit of a drum that distant lightning answers.
type drumHit struct {
	at       time.Duration
	strength float64
}

type drumLoop struct {
	length time.Duration
	hits   []drumHit
}

// audio has the sounds of all scenes. The zero value is silent.
type audio struct {
	on     bool
	gain   float64 // Of all volumes. Tests turn it down so that nothing is heard.
	sounds map[string]*gp.Sound
	drums  map[string]drumLoop

	track  musicTrack    // The music of the scene, also while a jingle plays.
	jingle musicTrack    // The jingle that plays, or trackNone.
	pos    time.Duration // How long the track has played.
	last   time.Time     // Of the last update.
	duckIn time.Duration // The music is still quieter for this long.

	paused, humming bool
	shot            int // The next of the shot sounds.
}

// newAudio loads all sounds, which takes longer than a frame.
func newAudio(on bool) (*audio, error) {
	a := &audio{on: on, gain: 1, sounds: map[string]*gp.Sound{}}
	names, err := fs.Glob(soundFiles, "sounds/*.wav")
	if err != nil {
		return nil, err
	}
	for _, file := range names {
		snd, err := gp.LoadSound(soundFiles, file)
		if err != nil {
			return nil, err
		}
		a.sounds[strings.TrimSuffix(gopath.Base(file), ".wav")] = snd
	}
	text, err := soundFiles.ReadFile("sounds/drums.txt")
	if err != nil {
		return nil, err
	}
	a.drums, err = parseDrums(string(text))
	return a, err
}

// parseDrums reads the table of the generator: name, length and hits, all in seconds.
func parseDrums(text string) (map[string]drumLoop, error) {
	seconds := func(s string) (time.Duration, error) {
		v, err := strconv.ParseFloat(s, 64)
		return time.Duration(v * float64(time.Second)), err
	}
	loops := map[string]drumLoop{}
	for _, line := range strings.Split(strings.TrimSpace(text), "\n") {
		f := strings.Fields(line)
		if len(f) < 2 {
			return nil, strconv.ErrSyntax
		}
		var l drumLoop
		var err error
		if l.length, err = seconds(f[1]); err != nil {
			return nil, err
		}
		for _, hit := range f[2:] {
			at, strength, _ := strings.Cut(hit, ":")
			var h drumHit
			if h.at, err = seconds(at); err != nil {
				return nil, err
			}
			if h.strength, err = strconv.ParseFloat(strength, 64); err != nil {
				return nil, err
			}
			l.hits = append(l.hits, h)
		}
		loops[f[0]] = l
	}
	return loops, nil
}

func (a *audio) isOn() bool { return a.on }

// toggle turns the sound on or off and returns the new state.
func (a *audio) toggle() bool {
	a.on = !a.on
	if !a.on {
		a.silence()
		return false
	}
	a.startMusic()
	a.loopOverload()
	return true
}

// silence stops all that can be heard, and keeps what should play.
func (a *audio) silence() {
	for _, snd := range a.sounds {
		snd.Stop(0)
	}
	a.jingle = trackNone
}

// stop ends all sounds and the music.
func (a *audio) stop() {
	a.silence()
	a.track, a.pos, a.duckIn, a.paused, a.humming = trackNone, 0, 0, false, false
}

// sound plays a sound once from the start.
func (a *audio) sound(name string, volume, balance, rate float64) {
	snd := a.sounds[name]
	if !a.on || snd == nil {
		return
	}
	snd.SetVolume(volume * a.gain)
	snd.SetBalance(balance)
	snd.SetRate(rate)
	snd.Replay(0)
}

// menuMove plays the sound of a move in a menu.
func (a *audio) menuMove() { a.sound("menu_move", squallEffectVolume, 0, 1) }

// menuChoose plays the sound of a choice in a menu.
func (a *audio) menuChoose() { a.sound("menu_choose", squallEffectVolume, 0, 1) }

// heardSound is how a sound of a tick is played.
type heardSound struct{ balance, rate float64 }

// balanceOf returns the balance for a column of the field in dots.
func balanceOf(x int) float64 {
	const half = fieldW / 2
	return squallBalance * min(max(float64(x-half)/half, -1), 1)
}

// sparkRate returns the rate for the n-th spark, so that it rises in the scale of the track.
func (a *audio) sparkRate(n int) float64 {
	scale := trackScales[a.track]
	step := min(max(n, 1), maxSparks) - 1
	return math.Pow(2, float64(scale[0]+scale[1+step%7]+12*(step/7))/12)
}

// soundOf returns the name and the rate of the sound of an event. The name is empty without one.
func (a *audio) soundOf(e event) (name string, rate float64) {
	rate = 1
	creature := soundCreatures[min(e.creature, creatureKinds-1)]
	switch e.kind {
	case evShot:
		name = "shot" + strconv.Itoa(a.shot+1)
	case evKill:
		name = "burst_" + creature
	case evDive:
		if e.creature != stormcrown { // It never dives.
			name = "dive_" + creature
		}
	case evSpark:
		name, rate = "spark", a.sparkRate(e.n)
	case evBolt:
		name = "bolt" + strconv.Itoa(min(max(e.n, 2), 6))
	case evBoltJump:
		name, rate = "jump", 1+0.12*float64(max(e.n, 1)-1)
	case evBossWarning:
		name = "warn_" + threatNames[e.threat]
	case evBossAttack:
		name = "attack_" + threatNames[e.threat]
	default:
		name = eventSounds[e.kind]
	}
	return name, rate
}

// play plays the sounds of the events of a frame, each of them once at most. It has to be
// called on each frame of a stage, because the hum of the overload follows the world.
func (a *audio) play(w *world, evs []event) {
	heard := map[string]heardSound{}
	for _, e := range evs {
		switch e.kind {
		case evOverload:
			a.overload(true)
		case evOverloadEnd:
			a.overload(false)
		case evBoltEnd:
			if e.n >= duckFrom {
				a.duck()
			}
		}
		name, rate := a.soundOf(e)
		if name == "" {
			continue
		}
		h := heardSound{rate: rate}
		if e.x != 0 || e.y != 0 { // Events without a place are in the middle.
			h.balance = balanceOf(e.x)
		}
		heard[name] = h
	}
	for name, h := range heard {
		volume := squallEffectVolume
		if strings.HasPrefix(name, "shot") {
			volume = squallShotVolume
			a.shot = (a.shot + 1) % 3
		}
		a.sound(name, volume, h.balance, h.rate)
	}
	if w != nil {
		a.overload(w.overloaded)
	}
}

// overload starts or ends the hum of the overload.
func (a *audio) overload(on bool) {
	a.humming = on
	a.loopOverload()
}

func (a *audio) loopOverload() {
	snd := a.sounds["overload"]
	switch {
	case snd == nil:
	case !a.on || !a.humming || a.paused:
		snd.Stop(0)
	case !snd.IsPlaying():
		snd.SetVolume(squallLoopVolume * a.gain)
		snd.Loop(0)
	}
}

// music sets the music. The track that plays goes on where it is. A jingle stops the music
// until the jingle is over; a track that is set meanwhile starts then.
func (a *audio) music(t musicTrack) {
	if t >= jingleStart {
		if !a.on {
			return
		}
		a.stopSounds(trackTitle, musicTracks)
		a.jingle = t
		a.sound(trackFiles[t], squallJingleVolume, 0, 1)
		return
	}
	if t == a.track {
		return
	}
	a.stopSounds(trackTitle, jingleStart)
	a.track, a.pos, a.duckIn = t, 0, 0
	if a.jingle == trackNone {
		a.startMusic()
	}
}

// stopSounds stops the tracks from one up to, but without, another.
func (a *audio) stopSounds(from, to musicTrack) {
	for _, name := range trackFiles[from:to] {
		if snd := a.sounds[name]; snd != nil {
			snd.Stop(0)
		}
	}
}

// musicLevel returns the part of the volume that the music has now.
func (a *audio) musicLevel() float64 {
	switch {
	case a.paused:
		return pauseLevel
	case a.duckIn > 0:
		return duckLevel
	}
	return 1
}

// startMusic plays the track from where it was, and sets its volume.
func (a *audio) startMusic() {
	snd := a.sounds[trackFiles[a.track]]
	if !a.on || snd == nil || a.jingle != trackNone {
		return
	}
	snd.SetVolume(squallMusicVolume * a.gain * a.musicLevel())
	switch {
	case snd.IsPlaying():
	case a.track != trackEnding:
		snd.Loop(0)
		snd.Seek(a.pos % max(snd.Duration(), 1))
	case a.pos < snd.Duration():
		snd.Play(0)
		snd.Seek(a.pos)
	}
}

// duck turns the music down for a moment.
func (a *audio) duck() {
	a.duckIn = duckTime
	a.startMusic()
}

// setPaused turns the music down in a pause, and stops the hum.
func (a *audio) setPaused(paused bool) {
	if paused == a.paused {
		return
	}
	a.paused = paused
	a.sound("pause", squallEffectVolume, 0, 1)
	a.startMusic()
	a.loopOverload()
}

// update keeps the time of the music and its volume. It has to be called on each frame.
func (a *audio) update(now time.Time) {
	var dt time.Duration
	if !a.last.IsZero() {
		dt = max(now.Sub(a.last), 0)
	}
	a.last = now
	if !a.paused {
		a.duckIn = max(a.duckIn-dt, 0)
	}
	if a.jingle != trackNone {
		if snd := a.sounds[trackFiles[a.jingle]]; snd != nil && snd.IsPlaying() {
			return
		}
		a.jingle = trackNone
	} else {
		a.pos += dt
	}
	a.startMusic()
}

// drumLevel returns the strength from 0 to 1 of the drum hit of the music at the time, for
// distant lightning. It also follows the tempo when the sound is off.
func (a *audio) drumLevel(now time.Time) float64 {
	loop := a.drums[trackFiles[a.track]]
	if loop.length <= 0 || a.jingle != trackNone || a.paused {
		return 0
	}
	pos := a.pos
	if !a.last.IsZero() {
		pos += max(now.Sub(a.last), 0)
	}
	if a.track == trackEnding && pos >= loop.length {
		return 0
	}
	pos %= loop.length
	level := 0.0
	for _, h := range loop.hits {
		if since := pos - h.at; since >= 0 && since < drumFade {
			level = max(level, h.strength*(1-float64(since)/float64(drumFade)))
		}
	}
	return level
}
