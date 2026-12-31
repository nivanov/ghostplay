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
	"fmt"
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
var assets embed.FS

const (
	musicVolume  = 0.45
	jingleVolume = 0.8
	effectVolume = 0.35
	stepVolume   = 0.1
	fuseVolume   = 0.15

	pauseVolume = 0.3             // Part of the volume of the music in a pause.
	duckVolume  = 0.4             // The same after a large explosion.
	duckFrames  = int(gp.FPS) / 5 // 0.2 seconds.
	duckRange   = 4               // The smallest range of such an explosion.
	urgentRate  = 1.12            // Of the music when there is hardly any time left.
	farVolume   = 0.3             // The least part of the volume of an explosion out of view.
	maxBalance  = 0.7             // Never only on one side.
)

// audio has the sounds of all scenes. The zero value is silent.
type audio struct {
	on   bool                  // Whether the player wants to hear them.
	gain float64               // Of all volumes. Tests turn it down so that nothing is heard.
	base map[*gp.Sound]float64 // The volume of each sound.

	// Jingles and sounds that the scenes play.
	stageStart, stageWon, bossWon, died, gameOver *gp.Sound
	pause, menuMove, menuChoose                   *gp.Sound

	// Music.
	title, boss, bonus, mystery, ending *gp.Sound
	worlds                              [numWorlds]*gp.Sound

	fuse        *gp.Sound // A loop.
	steps       [2]*gp.Sound
	explosions  [3]*gp.Sound // By size.
	chains      [4]*gp.Sound // By level.
	bossAttack  [5]*gp.Sound
	kill, power *gp.Sound
	special     *gp.Sound // A special power-up is taken.
	events      map[eventKind]*gp.Sound

	music  *gp.Sound // The track of the scene. A jingle only pauses it.
	jingle *gp.Sound // The last one.
	step   int       // The next of the step sounds.
	duck   int       // Frames for which the music is still quieter.
}

// loadAudio loads all sounds before the game starts, because that takes longer than a frame.
func loadAudio() (*audio, error) {
	a := &audio{on: true, gain: 1, base: map[*gp.Sound]float64{}, events: map[eventKind]*gp.Sound{}}
	var err error
	load := func(name string, volume float64) *gp.Sound {
		if err != nil {
			return nil
		}
		var snd *gp.Sound
		if snd, err = gp.LoadSound(assets, "sounds/"+name+".wav"); err != nil {
			return nil
		}
		a.base[snd] = volume
		snd.SetVolume(volume)
		return snd
	}
	a.stageStart = load("stage_start", jingleVolume)
	a.stageWon = load("stage_won", jingleVolume)
	a.bossWon = load("boss_won", jingleVolume)
	a.died = load("died", jingleVolume)
	a.gameOver = load("game_over", jingleVolume)
	a.pause = load("pause", effectVolume)
	a.menuMove = load("menu_move", effectVolume)
	a.menuChoose = load("menu_choose", effectVolume)

	a.title = load("title", musicVolume)
	a.boss = load("boss", musicVolume)
	a.bonus = load("bonus", musicVolume)
	a.mystery = load("mystery", musicVolume)
	a.ending = load("ending", musicVolume)
	for i := range a.worlds {
		a.worlds[i] = load(fmt.Sprintf("world%d", i+1), musicVolume)
	}

	a.fuse = load("fuse", fuseVolume)
	for i := range a.steps {
		a.steps[i] = load(fmt.Sprintf("step%d", i+1), stepVolume)
	}
	for i := range a.explosions {
		a.explosions[i] = load(fmt.Sprintf("explosion%d", i+1), jingleVolume)
	}
	for i := range a.chains {
		a.chains[i] = load(fmt.Sprintf("chain%d", i+1), effectVolume)
	}
	for i := range a.bossAttack {
		a.bossAttack[i] = load(fmt.Sprintf("boss_attack%d", i+1), effectVolume)
	}
	a.kill = load("kill", effectVolume)
	a.power = load("power", effectVolume)
	a.special = load("power_special", effectVolume)

	for _, s := range []struct {
		name  string
		kinds []eventKind
	}{
		{"bomb", []eventKind{evBomb}},
		{"brick", []eventKind{evBrick}},
		{"exit_found", []eventKind{evExitFound, evPowerFound}},
		{"warning", []eventKind{evExitHit, evPowerHit, evEnemy, evBossWarns, evBossFlash}},
		{"all_dead", []eventKind{evAllDead}},
		{"time_short", []eventKind{evTimeShort}},
		{"time_over", []eventKind{evTimeOver}},
		{"secret_appears", []eventKind{evSecret}},
		{"secret_taken", []eventKind{evSecretTaken}},
		{"detonator", []eventKind{evDetonator}},
		{"kick", []eventKind{evKick, evThrow}},
		{"no_throw", []eventKind{evNoThrow}},
		{"bomb_land", []eventKind{evBombStops, evLand, evStun, evSlag}},
		{"fire", []eventKind{evFire}},
		{"belt", []eventKind{evBelt, evBeltsTurn}},
		{"ice", []eventKind{evIce}},
		{"portal", []eventKind{evPortal, evBossJumps}},
		{"floor_break", []eventKind{evHole}},
		{"boss_hit", []eventKind{evBossHit, evBossDead}},
	} {
		snd := load(s.name, effectVolume)
		for _, kind := range s.kinds {
			a.events[kind] = snd
		}
	}
	if err != nil {
		return nil, err
	}
	return a, nil
}

func (a *audio) isOn() bool { return a.on }

// setVolume sets a sound to a part of its volume.
func (a *audio) setVolume(snd *gp.Sound, part float64) { snd.SetVolume(a.base[snd] * a.gain * part) }

// play plays a sound once from the start.
func (a *audio) play(snd *gp.Sound) {
	if a.on && snd != nil {
		a.replay(snd, heard{volume: 1, rate: 1})
	}
}

func (a *audio) replay(snd *gp.Sound, h heard) {
	a.setVolume(snd, h.volume)
	snd.SetBalance(h.balance)
	snd.SetRate(h.rate)
	snd.Replay(0)
}

// playJingle plays a jingle. The music waits until it is over.
func (a *audio) playJingle(snd *gp.Sound) {
	if !a.on || snd == nil {
		return
	}
	if a.jingle != nil {
		a.jingle.Stop(0)
	}
	a.quiet()
	a.jingle = snd
	a.play(snd)
}

// quiet pauses the music and stops the fuse.
func (a *audio) quiet() {
	if a.music != nil {
		a.music.Pause()
	}
	a.loopFuse(false)
}

// heard is how a sound is played.
type heard struct{ volume, balance, rate float64 }

// playEvents starts the sounds for the events of a tick, each of them once at most.
func (a *audio) playEvents(events []event, v *arenaView) {
	if !a.on {
		return
	}
	sounds := map[*gp.Sound]heard{}
	var jingle *gp.Sound
	for _, e := range events {
		h := heard{volume: 1, rate: 1}
		var snd *gp.Sound
		switch e.kind {
		case evStep:
			snd = a.steps[a.step]
			a.step = 1 - a.step
		case evExplosion:
			snd = a.explosions[min(max(e.n-1, 0)/2, len(a.explosions)-1)]
			h.volume = loudness(v, e.cell)
			if e.n >= duckRange {
				a.duck = duckFrames
			}
		case evKill:
			snd = a.kill
			h.rate = 1 + float64(max(e.typ, typePuff)-typePuff)/numTypes
		case evPowerTaken:
			snd = a.power
			if power(e.n) >= powerWallPass {
				snd = a.special
			}
		case evChain:
			if level := int(e.typ); level > 0 {
				snd = a.chains[min(level, len(a.chains))-1]
			}
		case evBossAttacks:
			i := e.n - 1
			if v.world.extras.boss.world == numWorlds { // The last boss has all attacks, and its own sound.
				i = len(a.bossAttack) - 1
			}
			snd = a.bossAttack[min(max(i, 0), len(a.bossAttack)-1)]
		case evPlayerDied:
			jingle = a.died
		case evWon:
			jingle = a.stageWon
			if v.world.kind == kindBoss {
				jingle = a.bossWon
			}
		default:
			snd = a.events[e.kind]
		}
		if snd == nil {
			continue
		}
		h.balance = balance(v, e.cell)
		if old, ok := sounds[snd]; !ok || h.volume > old.volume {
			sounds[snd] = h
		}
	}
	for snd, h := range sounds {
		a.replay(snd, h)
	}
	a.playJingle(jingle)
}

// loudness returns the part of the volume of an explosion, which is lower the further it is out of view.
func loudness(v *arenaView, cell int) float64 {
	f := v.frame
	width := f.XMax() + 1 - f.X
	if width <= 0 {
		return 1
	}
	x, y := v.center(cell)
	dx := max(float64(f.X)-float64(x), float64(x)-float64(f.XMax()), 0)
	dy := max(float64(f.Y)-float64(y), float64(y)-float64(f.YMax()), 0)
	return max(1-math.Hypot(dx, 2*dy)/float64(width), farVolume) // A character is twice as high as wide.
}

// balance returns the side from which an event is heard. Events without a place have cell 0, which is
// always a wall, and are in the middle.
func balance(v *arenaView, cell int) float64 {
	f := v.frame
	half := float64(f.XMax()+1-f.X) / 2
	if cell == 0 || half <= 0 {
		return 0
	}
	x, _ := v.center(cell)
	return maxBalance * min(max((float64(x)-float64(f.X)-half)/half, -1), 1)
}

// trackOf returns the music of a play scene.
func (a *audio) trackOf(w *world) *gp.Sound {
	switch {
	case w.powers.Mystery > 0:
		return a.mystery
	case w.kind == kindBoss:
		return a.boss
	case w.kind == kindBonus:
		return a.bonus
	default:
		return a.worlds[worldOf(w.stage)-1]
	}
}

// update keeps the music and the fuse of a play scene going. It has to be called on each frame.
func (a *audio) update(s *playScene) {
	volume, rate := 1.0, 1.0
	if a.duck > 0 {
		a.duck--
		volume = duckVolume
	}
	if s.paused {
		volume = pauseVolume
	}
	if s.isUrgent() {
		rate = urgentRate
	}
	a.loopFuse(!s.isStill() && s.phase == phasePlay && !s.world.isDying() && s.world.hasFuse())
	if s.isWaiting {
		a.quiet()
		return
	}
	a.loopMusic(a.trackOf(s.world), volume, rate)
}

// hasFuse reports whether a bomb with a burning fuse lies there.
func (w *world) hasFuse() bool {
	for i := range w.bombs {
		if b := &w.bombs[i]; b.state == bombLies && (b.slag || !w.powers.Detonator) {
			return true
		}
	}
	return false
}

func (a *audio) loopFuse(isWanted bool) {
	switch isWanted = isWanted && a.on; {
	case a.fuse == nil:
	case !isWanted:
		a.fuse.Stop(0)
	case !a.fuse.IsPlaying():
		a.setVolume(a.fuse, 1)
		a.fuse.Loop(0)
	}
}

// loopMusic loops a track, unless a jingle plays. The same track goes on where it is.
func (a *audio) loopMusic(snd *gp.Sound, volume, rate float64) {
	if !a.on || snd == nil || a.jingle != nil && a.jingle.IsPlaying() {
		return
	}
	isNew := snd != a.music // Loop also cancels a fade-out.
	if isNew && a.music != nil {
		a.music.Stop(0)
	}
	a.music = snd
	a.setVolume(snd, volume)
	snd.SetRate(rate)
	if isNew || !snd.IsPlaying() {
		snd.Loop(0)
	}
}

// loopTitle plays the music of the title screen. It does nothing while a jingle plays.
func (a *audio) loopTitle() {
	a.loopFuse(false)
	a.loopMusic(a.title, 1, 1)
}

// playEnding plays the music of the ending once. It ends a jingle, and calling it again changes nothing.
func (a *audio) playEnding() {
	if !a.on || a.ending == nil || a.music == a.ending {
		return
	}
	a.stop(0)
	a.music = a.ending
	a.play(a.ending)
}

// stop ends all sounds.
func (a *audio) stop(fadeOut time.Duration) {
	for snd := range a.base {
		snd.Stop(fadeOut)
	}
	a.music, a.jingle, a.duck = nil, nil, 0
}

// toggle turns the sound on or off. It doesn't start any sound.
func (a *audio) toggle() {
	a.on = !a.on
	if !a.on {
		a.stop(0)
	}
}
