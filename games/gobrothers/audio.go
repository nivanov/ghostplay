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
	"path"
	"slices"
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

// The sound of the game. The events say what happened, and the screens say
// which music should be heard now. The soundboard plays the effects and jingles,
// and keeps one loop going.

//go:embed sounds/*.wav
var soundFiles embed.FS

const (
	musicVolume  = 0.45
	jingleVolume = 0.8
	effectVolume = 0.35
	jumpVolume   = 0.12 // Heard most often.

	maxPan    = 0.6  // Balance at the edges of the view.
	hurryRate = 1.25 // Of the music below hurryTime.

	trackComet = "comet"
	trackBoss  = "boss"
	trackTitle = "title"
)

// audio plays the sounds of the game.
type audio interface {
	// playEvents plays the effects and jingles of the events of a tick. scroll
	// is the left edge of the view in units, for the balance.
	playEvents(events []event, scroll int)
	// jingle plays a sound once and stops the one that plays. The music waits
	// until it is over. "" only stops.
	jingle(name string)
	// music says which loop should be heard now, "" for none.
	music(name string, hurried bool)
	// pause holds the music and the jingle.
	pause(paused bool)
	// frame is called once in each frame of a screen.
	frame()
	setOn(on bool)
}

// silence is audio that plays nothing.
type silence struct{}

func (silence) playEvents([]event, int) {}
func (silence) jingle(string)           {}
func (silence) music(string, bool)      {}
func (silence) pause(bool)              {}
func (silence) frame()                  {}
func (silence) setOn(bool)              {}

// voice is what the soundboard needs of a sound. *gp.Sound has it.
type voice interface {
	Replay(fadeIn time.Duration)
	Loop(fadeIn time.Duration)
	Pause()
	FadeIn(d time.Duration) // Goes on after Pause.
	Stop(fadeOut time.Duration)
	SetVolume(volume float64)
	SetBalance(balance float64)
	SetRate(rate float64)
	Duration() time.Duration
}

// effect is how an event sounds: a file, and the playback rate (0 for 1).
type effect struct {
	name string
	rate float64
}

// effectSounds are the sounds of the events. Each kind is here, in jingleEvents or
// in silentEvents.
var effectSounds = map[eventKind]effect{
	evJumpSmall: {name: "jump_small"}, evJumpBig: {name: "jump_big"}, evSwim: {name: "swim"},
	evSkid: {name: "skid"}, evStomp: {name: "stomp"}, evKick: {name: "kick"}, evHit: {name: "hit"},
	evLife: {name: "life"}, evBump: {name: "bump"}, evThud: {name: "bump", rate: 0.75},
	evBrickBreak: {name: "brick"}, evDrum: {name: "drum"}, evChime: {name: "chime"},
	evItemAppear: {name: "appear"}, evLoaf: {name: "loaf"}, evTinder: {name: "tinder"},
	evSpark: {name: "spark"}, evSparkEnd: {name: "spark_end"}, evShellWall: {name: "shell_wall"},
	evFlip: {name: "kick", rate: 0.85}, evKettle: {name: "kettle"}, evSpanner: {name: "spanner"},
	evMagpie: {name: "magpie"}, evBurrLand: {name: "burr"}, evRing: {name: "ring"},
	evWardenHop: {name: "bump", rate: 0.5}, evWardenHit: {name: "warden_hit"},
	evWardenFall: {name: "warden_hit", rate: 0.6}, evReveal: {name: "warden_hit", rate: 1.5},
	evLever: {name: "lever"}, evBridgeTile: {name: "bridge"}, evSplash: {name: "splash"},
	evLoopRight: {name: "loop_right"}, evLoopWrong: {name: "loop_wrong"},
	evDoorNote: {name: "loop_right"}, evFlue: {name: "flue"}, evVine: {name: "vine"},
	evSpring: {name: "spring"}, evRopeBreak: {name: "rope_break"},
	evTimePoint: {name: "time_points"}, evExtraBell: {name: "chime", rate: 0.75},
	evMenuMove: {name: "menu_move"}, evMenuChoose: {name: "menu_choose"}, evPause: {name: "pause"},
}

// jingleEvents start a jingle. evBellFree adds the number of the world.
var jingleEvents = map[eventKind]string{
	evLostLife: "lost", evRope: "rope", evHurry: "hurry", evBellFree: "bell",
}

// silentEvents have no sound of their own, each for a reason.
var silentEvents = map[eventKind]string{
	evLand:        "too frequent, dust shows it",
	evPoints:      "whatever gives points has its own sound",
	evDuck:        "the picture is enough",
	evComet:       "the music of the comet starts",
	evCometEnd:    "the music of the level comes back",
	evHeart:       "evLife follows",
	evSparkBounce: "too frequent",
	evSquash:      "evStomp plays",
	evCurl:        "evStomp plays",
	evUncurl:      "the shell moves again in plain sight",
	evShellStop:   "evStomp plays",
	evSkipHop:     "too frequent",
	evEel:         "seen before it can hurt",
	evEmber:       "too frequent",
	evJelly:       "too frequent",
	evLampsOut:    "the ring that puts them out sounds",
	evLoopBack:    "evLoopWrong has said it",
	evPuff:        "evFlue plays",
	evLiftFall:    "the lift is seen to fall",
	evWarp:        "evFlue has played",
	evHalfway:     "a mark in the level, nothing happens to hear",
	evRopeBell:    "the rope jingle rings",
	evWon:         "the jingles before it end the level",
}

// bellSemitones are the pitches of the eight bells of the motif, as semitones
// above the note of loop_right (C5): F4 C5 Bb4 D5 G4 A4 E5 F5.
var bellSemitones = [loopNoteCount]int{-7, 0, -2, 2, -5, -3, 4, 5}

// chimeSemitones are the steps by which chimes in a row rise.
var chimeSemitones = [...]int{0, 2, 4, 5, 7, 9, 11, 12}

// semitones returns the playback rate that raises a sound by n semitones.
func semitones(n int) float64 { return math.Pow(2, float64(n)/12) }

// soundboard is the audio of the game.
type soundboard struct {
	voices map[string]voice // By file name without ".wav".
	on     bool
	paused bool

	want    string // The loop that should be heard.
	hurried bool
	cur     string // The loop that was started or paused.
	kept    string // The loop of the level while the comet plays.
	looping bool

	jingleName string
	left       int // Frames of the jingle that are left.
}

// newSoundboard returns a soundboard with sounds. Missing ones are silent.
func newSoundboard(voices map[string]voice) *soundboard {
	return &soundboard{voices: voices, on: true}
}

// loadSounds loads all sounds. It is called before the engine takes the
// terminal, because it takes longer than a frame.
func loadSounds() (*soundboard, error) {
	files, err := fs.ReadDir(soundFiles, "sounds")
	if err != nil {
		return nil, err
	}
	voices := make(map[string]voice, len(files))
	for _, f := range files {
		snd, err := gp.LoadSound(soundFiles, path.Join("sounds", f.Name()))
		if err != nil {
			return nil, err
		}
		voices[strings.TrimSuffix(f.Name(), ".wav")] = snd
	}
	return newSoundboard(voices), nil
}

// volumeOf returns the volume of a sound.
func volumeOf(name string) float64 {
	switch name {
	case "jump_small", "jump_big":
		return jumpVolume
	case "card", "rope", "lost", "over", "hurry", "ending":
		return jingleVolume
	case trackTitle, trackBoss, trackComet, "surface", "night", "silent", "under", "water", "castle":
		return musicVolume
	}
	if strings.HasPrefix(name, "bell") {
		return jingleVolume
	}
	return effectVolume
}

// pan returns the balance of a sound at a position in units.
func pan(x, scroll int) float64 {
	const width = viewTiles * tileUnits
	return min(max(float64(x-scroll)/width*2*maxPan-maxPan, -maxPan), maxPan)
}

// effectOf returns how an event sounds, with the pitch that its numbers ask for.
func effectOf(e event) (effect, bool) {
	s, ok := effectSounds[e.kind]
	if !ok {
		return s, false
	}
	if s.rate == 0 {
		s.rate = 1
	}
	switch e.kind {
	case evChime:
		s.rate = semitones(chimeSemitones[min(max(int(e.a), 0), len(chimeSemitones)-1)])
	case evLoopRight, evDoorNote, evLoopWrong:
		if n := int(e.a); n >= 1 && n <= loopNoteCount {
			up := bellSemitones[n-1]
			if e.kind == evLoopWrong {
				up++ // loop_wrong is a B4.
			}
			s.rate = semitones(up)
		}
	}
	return s, true
}

func (b *soundboard) playEvents(events []event, scroll int) {
	var played []string
	for _, e := range events {
		if name, ok := jingleEvents[e.kind]; ok {
			if e.kind == evBellFree {
				name += strconv.Itoa(int(e.a))
			}
			b.jingle(name)
			continue
		}
		s, ok := effectOf(e)
		if !ok || !b.on || slices.Contains(played, s.name) {
			continue
		}
		played = append(played, s.name)
		v := b.voices[s.name]
		if v == nil {
			continue
		}
		balance := 0.0
		if e.kind != evMenuMove && e.kind != evMenuChoose && e.kind != evPause {
			balance = pan(int(e.x), scroll)
		}
		v.SetVolume(volumeOf(s.name))
		v.SetBalance(balance)
		v.SetRate(s.rate)
		v.Replay(0)
	}
}

func (b *soundboard) jingle(name string) {
	// The card of a new try stays silent while the jingle of the lost life plays.
	if name == "card" && b.jingleName == "lost" && b.left > 0 {
		return
	}
	if v := b.voices[b.jingleName]; v != nil {
		v.Stop(0)
	}
	b.jingleName, b.left = "", 0
	v := b.voices[name]
	if v == nil || !b.on {
		return
	}
	b.jingleName = name
	b.left = int(v.Duration()/gp.FrameTime) + 1
	v.SetVolume(volumeOf(name))
	v.Replay(0)
	b.update() // The music makes way at once.
}

func (b *soundboard) music(name string, hurried bool) {
	b.want, b.hurried = name, hurried
	b.update()
}

func (b *soundboard) pause(paused bool) {
	if b.paused == paused {
		return
	}
	b.paused = paused
	if v := b.voices[b.jingleName]; v != nil {
		if paused {
			v.Pause()
		} else {
			v.FadeIn(0)
		}
	}
	b.update()
}

func (b *soundboard) frame() {
	if !b.paused && b.left > 0 {
		if b.left--; b.left == 0 {
			b.jingleName = ""
		}
	}
	b.update()
}

func (b *soundboard) setOn(on bool) {
	if b.on == on {
		return
	}
	b.on = on
	if !on {
		b.jingle("")
		b.stopLoops()
	}
	b.update()
}

func (b *soundboard) stopLoops() {
	for _, name := range []string{b.cur, b.kept} {
		if v := b.voices[name]; v != nil {
			v.Stop(0)
		}
	}
	b.cur, b.kept, b.looping = "", "", false
}

// update makes the loop that plays the one that should be heard.
func (b *soundboard) update() {
	if !b.on {
		return
	}
	if b.want != b.cur {
		// The track of the level is only paused for the comet, and goes on.
		if b.want == trackComet && b.cur != "" {
			if v := b.voices[b.cur]; v != nil {
				v.Pause()
			}
			b.kept = b.cur
		} else {
			if v := b.voices[b.cur]; v != nil {
				v.Stop(0)
			}
			if v := b.voices[b.kept]; v != nil && b.kept != b.want {
				v.Stop(0)
			}
			b.kept = ""
		}
		b.cur, b.looping = b.want, false
	}
	v := b.voices[b.cur]
	if v == nil {
		return
	}
	rate := 1.0
	if b.hurried {
		rate = hurryRate
	}
	switch play := !b.paused && b.left == 0; {
	case play && !b.looping:
		v.SetVolume(volumeOf(b.cur))
		v.SetRate(rate)
		v.Loop(0)
		b.looping = true
	case play:
		v.SetRate(rate)
	case b.looping:
		v.Pause()
		b.looping = false
	}
}

// musicFor returns the track of an area of a world.
func musicFor(world int, kind levelKind) string {
	switch kind {
	case kindCastle:
		return "castle"
	case kindWater:
		return "water"
	case kindUnderground:
		return "under"
	}
	switch world {
	case 3, 6, 7:
		return "night"
	case 8:
		return "silent"
	}
	return "surface"
}

// trackOf returns the loop of a level as it is now: the comet, the Warden from
// the bridge on, or the track of the area. It is "" when the level is over or a
// life is lost.
func trackOf(w *world) (name string, hurried bool) {
	switch w.status {
	case statusPlay, statusVine, statusFlue:
	default:
		return "", false
	}
	hurried = w.time > 0 && w.time <= hurryTime
	a := w.here()
	switch br := a.def.bridge; {
	case w.p.comet > 0:
		return trackComet, hurried
	case a.def.kind == kindCastle && br.width > 0 && w.p.midX() >= br.col*tileSize:
		return trackBoss, hurried
	}
	return musicFor(w.lv.world, a.def.kind), hurried
}
