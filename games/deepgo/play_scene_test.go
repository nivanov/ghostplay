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
	"os"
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

// The points of a kill are shown for a while, and then they go.
func TestPointsGo(t *testing.T) {
	s := newTestGame(t).newScene()
	c := newPlayContext(80, 24, s)
	c.wait(cardFrames + 1)
	sleep(s.world())
	s.round.react([]event{{kind: evScore, at: pos{5, 5}, n: 1, points: 200}})
	if len(s.round.numbers) != 1 {
		t.Fatalf("%d numbers", len(s.round.numbers))
	}
	c.wait(digitLife + 1)
	if len(s.round.numbers) != 0 {
		t.Errorf("the points are still there after %d frames, age %d", digitLife, s.round.numbers[0].age)
	}
}

// Sparks and dust go out at a wall.
func TestParticlesStopAtWalls(t *testing.T) {
	s := newTestGame(t).newScene()
	c := newPlayContext(80, 24, s)
	c.wait(cardFrames + 1)
	sleep(s.world())
	s.round.fx.clear()
	// From the open row 1 down into the earth.
	s.round.fx.add(particle{x: 14, y: cellH*2 - 0.5, vy: 0.4, life: 40, chars: "*", colors: fireColors, stops: true})
	c.wait(5)
	if n := len(s.round.fx.parts); n != 0 {
		t.Errorf("%d particles in the earth", n)
	}
}

// The balance of a sound is the column in the frame, also when the camera doesn't follow the player.
func TestBalanceIsInFrame(t *testing.T) {
	s := newTestGame(t).newScene()
	c := newPlayContext(sceneW, sceneH, s)
	c.wait(cardFrames + 1)
	for _, tt := range []struct {
		x    int
		want float32
	}{{1, -0.7}, {roundW - 2, 0.7}, {roundW / 2, 0}} {
		if got := s.balance(pos{tt.x, 1}); got < tt.want-0.1 || got > tt.want+0.1 {
			t.Errorf("column %d: balance %v, want %v", tt.x, got, tt.want)
		}
	}
}

// The round card says "Digging..." while an endless round is made. When it is there, its card is shown.
func TestSlowEndlessRound(t *testing.T) {
	old := makeEndless
	defer func() { makeEndless = old }()
	made, asked := make(chan *round), make(chan int, 1)
	makeEndless = func(_ uint64, depth int) *round {
		asked <- depth
		return <-made
	}
	g := newTestGame(t)
	g.number = len(g.rounds) + 1
	s := g.roundScene()
	c := newPlayContext(80, 24, s)
	c.wait(2 * cardFrames)
	c.wantText(t, "Digging...")
	c.frame(gp.KeyRight) // A key doesn't end the card before there is a round.
	if s.phase != phaseCard {
		t.Fatalf("phase %v", s.phase)
	}
	if d := <-asked; d != 1 {
		t.Fatalf("depth %d", d)
	}
	r := playTestRound(t)
	r.name, r.isEndless, r.number = "Late", true, 1
	made <- r
	for i := 0; s.pending != nil && i < 100; i++ {
		c.wait(1)
	}
	c.wait(cardFrames / 2)
	c.wantText(t, "Endless round 1")
	c.wantText(t, "Late")
	c.wait(cardFrames)
	if s.phase != phasePlaying {
		t.Errorf("phase %v", s.phase)
	}
}

// Rounds from a folder don't count for the progress.
func TestCustomRoundsKeepNoHighScore(t *testing.T) {
	g := newTestGame(t)
	g.isCustom = true
	s := g.newScene()
	s.world().score = 1000
	g.record()
	if g.progress.HighScore != 0 {
		t.Errorf("high score %d", g.progress.HighScore)
	}
}

// A recorded win, played through the scene with a fake clock, leads to the next round.
func TestSceneRecordedWin(t *testing.T) {
	rounds, err := loadRounds()
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(winFile(rounds[0].number))
	if err != nil {
		t.Fatal(err)
	}
	v, err := decodeWin(string(data))
	if err != nil {
		t.Fatal(err)
	}
	g := newGame(rounds, 1, 1, &silence{}, &progress{})
	s := g.newScene()
	s.round.world = newWorld(rounds[0], v.seed) // The scene has a random seed.
	ticks := 0
	s.input = func(*world) action {
		a := action{}
		if ticks < len(v.actions) {
			a = v.actions[ticks]
		}
		ticks++
		return a
	}
	c := newPlayContext(80, 24, s)
	deaths := 0
	for range cardFrames + 4*len(v.actions) + startLives*deathFrames + wonFrames {
		was := s.phase
		c.wait(1)
		if s.phase == phaseDying && was != phaseDying {
			deaths++
		}
		if s.phase == phaseDone {
			break
		}
	}
	if s.world().phase != phaseWon || ticks != len(v.actions) {
		t.Fatalf("phase %v after %d of %d ticks, %d deaths", s.world().phase, ticks, len(v.actions), deaths)
	}
	if g.number != 2 || c.next != g.scene.ID() || g.score != s.world().score || g.progress.BestRound != 1 {
		t.Fatalf("round %d, score %d, best %d, switched to %q", g.number, g.score, g.progress.BestRound, c.next)
	}
	next := g.scene
	c = newPlayContext(80, 24, next)
	c.wait(2)
	c.wantText(t, "Round 2")
	c.wantText(t, rounds[1].name)
}

// The death animation of the player is on top of the creature that has caught them.
func TestDeathIsSeen(t *testing.T) {
	g := newTestGame(t)
	s := g.newScene()
	c := newPlayContext(80, 24, s)
	c.wait(cardFrames + 1)
	w := s.world()
	cr := &w.creatures[0]
	cr.mover = mover{at: w.player.at, to: w.player.at}
	c.wait(breakFrame + 8)
	if s.phase != phaseDying {
		t.Fatalf("phase %v", s.phase)
	}
	c.wantText(t, `_A\_`)
}

func TestCardWithoutHint(t *testing.T) {
	g := newTestGame(t)
	g.rounds[0].hint = ""
	_, lines := g.newScene().dialogContent()
	if len(lines) != 1 {
		t.Errorf("lines %q", lines)
	}
}

// Without a round, the status line has no creatures and no time.
func TestStatusLineWhileDigging(t *testing.T) {
	old := makeEndless
	defer func() { makeEndless = old }()
	made := make(chan *round)
	defer close(made)
	makeEndless = func(uint64, int) *round { return <-made }
	g := newTestGame(t)
	g.number = len(g.rounds) + 1
	c := newPlayContext(80, 24, g.roundScene())
	c.wait(2)
	if last := c.lines()[23]; strings.Contains(last, "oo×") || strings.Contains(last, "[") || !strings.Contains(last, "E1") {
		t.Errorf("status line %q", last)
	}
}

// The high score of an end screen is never below the score, also if it isn't kept.
func TestEndHighScore(t *testing.T) {
	g := playedGame(t, 2)
	g.isCustom = true
	var text strings.Builder
	for _, s := range newGameOverScene(g).results() {
		text.WriteString(s.text)
	}
	if !strings.Contains(text.String(), "High score 4200") {
		t.Errorf("results %q", text.String())
	}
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

// An endless round is made on another goroutine while the title demo and the card run. With -race, this
// shows that they share nothing.
func TestEndlessNextToDemo(t *testing.T) {
	if testing.Short() {
		t.Skip("the generator takes a while")
	}
	g := newTestGame(t)
	g.number = len(g.rounds) + 1
	s := g.roundScene()
	d := newDemo(g.rounds)
	c := newPlayContext(80, 24, s)
	for end := time.Now().Add(time.Minute); s.pending != nil; time.Sleep(time.Millisecond) {
		if time.Now().After(end) {
			t.Fatal("no endless round after a minute")
		}
		c.wait(1)
		d.update()
	}
	c.wait(1)
	c.wantText(t, "Endless round 1")
}
