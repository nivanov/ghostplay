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
	"strings"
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

func TestScenePlay(t *testing.T) {
	g := newTestGame(t)
	s := g.newScene()
	c := newPlayContext(80, 24, s)
	c.wait(2)
	c.wantText(t, "Round 1")
	c.wantText(t, "A test.")
	c.frame(gp.KeyRight) // It ends the card and starts the player.
	if s.phase != phasePlaying {
		t.Fatalf("phase %v", s.phase)
	}
	sleep(s.world())
	c.wait(30)
	if s.world().player.at.x < 4 {
		t.Errorf("at %v", s.world().player.at)
	}
	c.wantText(t, "A_o")
}

func TestScenePause(t *testing.T) {
	g := newTestGame(t)
	s := g.newScene()
	c := newPlayContext(80, 24, s)
	c.wait(cardFrames + 1)
	sleep(s.world())
	c.frame(gp.KeyLoP)
	c.wantText(t, "PAUSE")
	time := s.world().time
	c.wait(20)
	if s.world().time != time {
		t.Error("the world moves in the pause")
	}
	c.frame(gp.KeyLoP)
	c.wait(20)
	if s.world().time == time {
		t.Error("the world doesn't go on")
	}
}

func TestSceneDeathAndGameOver(t *testing.T) {
	g := newTestGame(t)
	s := g.newScene()
	c := newPlayContext(80, 24, s)
	c.wait(cardFrames + 1)
	sleep(s.world())
	lives := s.world().lives
	for i := range lives {
		c.frame(gp.KeyLoR)
		c.wait(3)
		if got := s.world().lives; got != lives-1-i {
			t.Fatalf("%d lives, want %d", got, lives-1-i)
		}
		c.wait(deathFrames + 3)
	}
	c.wait(deathFrames)
	wantEndScene(t, c, s, false)
}

// wantEndScene checks that the play scene has given way to an end screen.
func wantEndScene(t *testing.T, c *testContext, s *playScene, isWon bool) {
	t.Helper()
	end, ok := c.nextScene.(*endScene)
	if !ok || end.isWon != isWon || !c.isDeleted || c.next != end.ID() || s.phase != phaseDone {
		t.Errorf("switched to %q with %T, phase %v", c.next, c.nextScene, s.phase)
	}
}

func TestSceneWon(t *testing.T) {
	g := newTestGame(t)
	s := g.newScene()
	c := newPlayContext(80, 24, s)
	c.wait(cardFrames + 1)
	for i := range s.world().creatures {
		s.world().creatures[i].mood = moodDead
	}
	c.wait(3)
	if s.phase != phaseRoundWon {
		t.Fatalf("phase %v", s.phase)
	}
	c.wantText(t, "Round won!")
	c.wait(wonFrames)
	if g.number != 2 || c.next != g.scene.ID() || g.progress.BestRound != 1 {
		t.Errorf("round %d, switched to %q, best %d", g.number, c.next, g.progress.BestRound)
	}
	next := g.scene
	c = newPlayContext(80, 24, next)
	c.wait(cardFrames + 1)
	for i := range next.world().creatures {
		next.world().creatures[i].mood = moodDead
	}
	c.wait(wonFrames + 3)
	wantEndScene(t, c, next, true)
}

func TestSceneTitleAndBack(t *testing.T) {
	g := newTestGame(t)
	title := newTitleScene(g)
	tc := newTestContext(80, 24, title.BaseScene, title.objs...)
	tc.wait(1)
	tc.wantText(t, "[Enter] Start")
	tc.frame(gp.KeyEnter)
	s := g.scene
	if s == nil || tc.next != s.ID() {
		t.Fatalf("switched to %q", tc.next)
	}

	c := newPlayContext(80, 24, s)
	c.wait(cardFrames + 1)
	sleep(s.world())
	c.frame(gp.KeySpace)
	if c.next != titleID {
		t.Fatalf("switched to %q", c.next)
	}
	tc.wait(1)
	tc.wantText(t, "Continue")
	tc.frame(gp.KeyEnter)
	if tc.next != s.ID() {
		t.Fatalf("switched to %q", tc.next)
	}
	s.OnActivate()
	time := s.world().time
	c.wait(5)
	c.wantText(t, "Press a key to continue")
	if s.world().time != time {
		t.Error("the world moves before a key")
	}
	c.frame(gp.KeyLoC)
	c.wait(5)
	if s.world().time == time {
		t.Error("the world doesn't go on")
	}
}

func TestStatusLine(t *testing.T) {
	v := hudValues{
		round: "E999", score: 9999999, high: 9999999, lives: 6, left: 10,
		angerIn: 45 * ticksPerSecond, angerTicks: 45 * ticksPerSecond, isSoundOff: true,
	}
	parts, gap := layoutHud(v.parts(textColor, 0), 80)
	var line []string
	for _, p := range parts {
		line = append(line, p.label+p.value)
	}
	text := strings.Join(line, strings.Repeat(" ", gap))
	if n := len([]rune(text)); n > 80 {
		t.Errorf("%d columns: %q", n, text)
	}
	for _, want := range []string{"E999", "9999999", "¤¤¤¤¤¤", "oo×10", "[==========]", "Sound off"} {
		if !strings.Contains(text, want) {
			t.Errorf("%q isn't in %q", want, text)
		}
	}
	if parts, _ := layoutHud(v.parts(textColor, 0), 60); parts[len(parts)-2].label != "" {
		t.Error("the labels are not left out")
	}
}

func TestStatusLineOnScreen(t *testing.T) {
	g := newTestGame(t)
	s := g.newScene()
	s.world().score, s.world().lives, g.progress.HighScore = 9999999, 6, 9999999
	s.game.snd.toggle()
	c := newPlayContext(80, 24, s)
	c.wait(cardFrames + 1)
	last := c.lines()[23]
	for _, want := range []string{"9999999", "¤¤¤¤¤¤", "Sound off", "]"} {
		if !strings.Contains(last, want) {
			t.Errorf("%q isn't in %q", want, last)
		}
	}
}

func TestClock(t *testing.T) {
	var c tickClock
	count := func(frames int) (n int) {
		for range frames {
			if c.frame() {
				n++
			}
		}
		return n
	}
	if n := count(60); n != 30 {
		t.Errorf("%d ticks in 60 frames", n)
	}
	c.slow = true
	if n := count(60); n != 15 {
		t.Errorf("%d slow ticks", n)
	}
	c.hold = 10
	if n := count(10); n != 0 {
		t.Errorf("%d ticks while held", n)
	}
}
