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
	"strconv"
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

// Each kind of event of the world and the screens has a sound, a jingle or a
// reason to be silent, and only one of them.
func TestEveryEventIsHeardOrSilentForAReason(t *testing.T) {
	for k := evNone + 1; k < eventCount; k++ {
		_, isEffect := effectSounds[k]
		_, isJingle := jingleEvents[k]
		reason, isSilent := silentEvents[k]
		n := 0
		for _, ok := range []bool{isEffect, isJingle, isSilent} {
			if ok {
				n++
			}
		}
		if n != 1 || isSilent && reason == "" {
			t.Errorf("event %d: effect %v, jingle %v, silent %q", k, isEffect, isJingle, reason)
		}
	}
}

func TestSoundFilesLoadAndAreUsed(t *testing.T) {
	loaded, err := loadSounds()
	if err != nil {
		t.Fatal(err)
	}
	used := map[string]bool{}
	for _, e := range effectSounds {
		used[e.name] = true
	}
	for kind, name := range jingleEvents {
		if kind == evBellFree {
			for w := range numWorlds {
				used[name+strconv.Itoa(w+1)] = true
			}
			continue
		}
		used[name] = true
	}
	// What the scenes ask for, and the tracks of the levels.
	for _, name := range []string{"card", "over", "ending", trackTitle, trackBoss, trackComet} {
		used[name] = true
	}
	for world := 1; world <= numWorlds; world++ {
		for _, kind := range []levelKind{kindSurface, kindUnderground, kindTreetops, kindWater, kindCastle, kindWarp} {
			used[musicFor(world, kind)] = true
		}
	}
	for name := range used {
		if loaded.voices[name] == nil {
			t.Errorf("there is no sound %q", name)
		}
	}
	for name := range loaded.voices {
		if !used[name] {
			t.Errorf("sound %q is not used", name)
		}
	}
}

func TestEffectsOncePerTickAtTheirPlace(t *testing.T) {
	snd, fakes := fakeSounds(t)
	const scroll = 1000
	width := int32(viewTiles * tileUnits)
	snd.playEvents([]event{
		{kind: evKick, x: scroll}, {kind: evKick, x: scroll + width}, {kind: evFlip, x: scroll},
		{kind: evStomp, x: scroll + width}, {kind: evLever, x: scroll + width/2},
		{kind: evSpark, x: scroll - 500}, {kind: evMenuMove},
	}, scroll)
	if n := fakes["kick"].replays; n != 1 {
		t.Errorf("kick played %d times", n)
	}
	for name, want := range map[string]float64{"kick": -maxPan, "stomp": maxPan, "lever": 0, "spark": -maxPan, "menu_move": 0} {
		if got := fakes[name].balance; math.Abs(got-want) > 1e-9 {
			t.Errorf("%s: balance %v, want %v", name, got, want)
		}
	}
	snd.playEvents([]event{{kind: evJumpSmall}, {kind: evStomp}}, 0)
	if fakes["jump_small"].volume >= fakes["stomp"].volume {
		t.Error("the jump is not quiet")
	}
}

func TestPitches(t *testing.T) {
	snd, fakes := fakeSounds(t)
	last := 0.0
	for i := range 4 {
		snd.playEvents([]event{{kind: evChime, a: int16(i)}}, 0)
		if r := fakes["chime"].rate; r <= last {
			t.Errorf("chime %d: rate %v after %v", i, r, last)
		} else {
			last = r
		}
	}
	snd.playEvents([]event{{kind: evChime}}, 0)
	if fakes["chime"].rate != 1 {
		t.Error("a new chain doesn't start low")
	}
	// A door and the way through it have the note of the same bell.
	snd.playEvents([]event{{kind: evDoorNote, a: 8}}, 0)
	door := fakes["loop_right"].rate
	snd.playEvents([]event{{kind: evLoopRight, a: 8}}, 0)
	if door != fakes["loop_right"].rate || math.Abs(door-semitones(5)) > 1e-9 {
		t.Errorf("note 8: %v and %v", door, fakes["loop_right"].rate)
	}
	snd.playEvents([]event{{kind: evLoopWrong, a: 2}}, 0)
	if math.Abs(fakes["loop_wrong"].rate-semitones(1)) > 1e-9 {
		t.Errorf("wrong way: %v", fakes["loop_wrong"].rate)
	}
}

func TestCometAndJingles(t *testing.T) {
	snd, fakes := fakeSounds(t)
	snd.music("surface", false)
	snd.music(trackComet, false)
	if loops(fakes) != trackComet || !fakes["surface"].paused {
		t.Fatalf("comet: %q", loops(fakes))
	}
	snd.music("surface", false)
	if loops(fakes) != "surface" || fakes["surface"].stops != 0 {
		t.Errorf("the track of the level starts again: %q, %d stops", loops(fakes), fakes["surface"].stops)
	}
	// A comet that ends in another area: the old track stops.
	snd.music(trackComet, false)
	snd.music("under", false)
	if loops(fakes) != "under" || fakes["surface"].paused {
		t.Errorf("after the comet: %q", loops(fakes))
	}

	// A jingle holds the music, and the pause holds both.
	fakes["hurry"].length = 10 * gp.FrameTime
	snd.playEvents([]event{{kind: evHurry}}, 0)
	snd.music("under", true)
	if loops(fakes) != "" {
		t.Errorf("music under the jingle: %q", loops(fakes))
	}
	snd.pause(true)
	for range 100 {
		snd.frame()
	}
	snd.pause(false)
	if loops(fakes) != "" {
		t.Error("the jingle ran out during the pause")
	}
	for range 11 {
		snd.frame()
	}
	if loops(fakes) != "under" || fakes["under"].rate != hurryRate {
		t.Errorf("after the jingle: %q at %v", loops(fakes), fakes["under"].rate)
	}
}

func TestSoundOff(t *testing.T) {
	snd, fakes := fakeSounds(t)
	snd.music("surface", false)
	snd.setOn(false)
	snd.playEvents([]event{{kind: evStomp}, {kind: evLostLife}}, 0)
	snd.jingle("card")
	if loops(fakes) != "" || fakes["stomp"].replays+fakes["lost"].replays+fakes["card"].replays != 0 {
		t.Error("sound is heard while it is off")
	}
	snd.setOn(true)
	if loops(fakes) != "surface" {
		t.Errorf("the music doesn't come back: %q", loops(fakes))
	}
}

// The status line shows all values at their longest in the smallest terminal.
func TestStatusLineFits(t *testing.T) {
	var p painter
	p.reset(logicalW, levelH+hudRows, colorDark)
	drawHUD(&p, newView(p.w, p.h, 0, viewTiles), hudInfo{
		points: maxPoints, chimes: chimesForLife - 1, level: "8-4", time: 400, lives: maxLives,
		form: formTinder, fallback: true, soundOff: true,
	})
	var rows [hudRows]strings.Builder
	for y := range hudRows {
		for x := range p.w {
			if ch := p.letters[y*p.w+x].ch; ch != 0 {
				rows[y].WriteRune(ch)
			} else {
				rows[y].WriteByte(' ')
			}
		}
	}
	for row, want := range [hudRows][]string{
		{"POINTS", "CHIMES", "LEVEL", "TIME", "LIVES", "FORM", "RUN [X]"},
		{"9999990", "99", "8-4", "400", "99", "tinder", "off", "Sound off"},
	} {
		got := rows[row].String()
		for _, w := range want {
			i := strings.Index(got, w)
			if i < 0 {
				t.Errorf("row %d has no %q: %q", row, w, rows[row].String())
				continue
			}
			got = got[i+len(w):]
		}
	}
}

// The timer below hurryTime beats: its box comes and goes twice in a second.
func TestTimerBeats(t *testing.T) {
	beats, on := 0, false
	for frame := range int(time.Second / gp.FrameTime) {
		var p painter
		p.reset(logicalW, levelH+hudRows, colorDark)
		drawHUD(&p, newView(p.w, p.h, 0, viewTiles), hudInfo{time: hurryTime - 1, frame: frame, level: "1-1"})
		box := false
		for x := range p.w {
			box = box || p.at(x, 0) == hex(0xa3202a)
		}
		if box && !on {
			beats++
		}
		on = box
	}
	if beats != 2 {
		t.Errorf("%d beats in a second", beats)
	}
}

// The demo of the title plays the recorded win, and starts again.
func TestDemo(t *testing.T) {
	g := newGame(openSave(""), silence{})
	d := demo{g: g}
	d.step()
	if d.w == nil {
		t.Fatal("no demo")
	}
	for _, stage := range demoStages {
		first := d.w
		if first == nil || first.lv.id != stage.id() {
			t.Fatalf("expected demo of %s", stage.id())
		}
		for range 10000 {
			if first.status == statusWon || d.w != first {
				break
			}
			d.step()
		}
		if first.status != statusWon || d.w != first {
			t.Fatalf("%s demo ended without a win", stage.id())
		}
		for range demoRest - d.rest {
			d.step()
		}
		if d.w == first || d.w == nil {
			t.Fatalf("no new demo after %s", stage.id())
		}
	}
}

// The window of the demo follows the player, so that a jump stays in it.
func TestDemoFollowsThePlayer(t *testing.T) {
	g := newGame(openSave(""), silence{})
	d := demo{g: g, rows: demoMin}
	d.step()
	moved := false
	for range 600 {
		before := d.from
		d.step()
		v := newView(logicalW, hudRows+levelH, d.w.scroll, d.w.here().def.width)
		feet := v.y(d.w.p.y) / 2
		if d.w.status == statusPlay && d.w.p.onGround && (feet <= d.from || feet > d.from+d.rows && d.from < hudRows+levelH-d.rows) {
			t.Fatalf("the player is at row %d, the window at %d", feet, d.from)
		}
		moved = moved || d.from != before
	}
	if !moved {
		t.Error("the window never moves")
	}
}
