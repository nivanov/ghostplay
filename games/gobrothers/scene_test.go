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

// testContext plays the scenes without an engine, one frame at a time, in a
// terminal of any size.
type testContext struct {
	gp.SceneObjectContext
	t      testing.TB
	g      *game
	term   gp.Dim
	cur    *screen
	next   string
	canvas *gp.Canvas
	key    gp.KeyboardKey
	kb     fakeKeys
	frames int64
	now    time.Time
	exited bool
}

func newContext(t testing.TB, g *game, w, h int) *testContext {
	return &testContext{t: t, g: g, term: gp.MustDim(w, h), cur: g.title.screen, now: time.Unix(1000, 0)}
}

func (c *testContext) Canvas() *gp.Canvas    { return c.canvas }
func (c *testContext) CameraFrame() gp.Rect  { return gp.NewRect(0, 0, c.term) }
func (c *testContext) Frame() int64          { return c.frames }
func (c *testContext) FrameStart() time.Time { return c.now }
func (c *testContext) SwitchScene(id string) { c.next = id }
func (c *testContext) ExitGame()             { c.exited = true }
func (c *testContext) KeyboardEvent() (gp.KeyboardEvent, bool) {
	return gp.KeyboardEvent{Key: c.key}, c.key != gp.KeyUnknown
}
func (c *testContext) HasKeyReleases() bool            { return c.kb.HasKeyReleases() }
func (c *testContext) IsKeyDown(k gp.KeyboardKey) bool { return c.kb.IsKeyDown(k) }
func (c *testContext) LastKeyDown(k ...gp.KeyboardKey) (gp.KeyboardKey, bool) {
	return c.kb.LastKeyDown(k...)
}

// frame plays one frame with a key.
func (c *testContext) frame(key gp.KeyboardKey) {
	c.key = key
	c.frames++
	c.now = c.now.Add(gp.FrameTime)
	c.canvas = gp.NewCanvas(c.term, c.cur.BgPixel())
	for _, o := range c.cur.objects() {
		o.Update(c)
	}
	for _, o := range c.cur.objects() {
		if o.IsVisible() {
			o.Render(c)
		}
	}
	if c.next == "" {
		return
	}
	screens := []*screen{c.g.title.screen, c.g.play.screen, c.g.over.screen, c.g.ending.screen}
	i := slices.IndexFunc(screens, func(s *screen) bool { return s.ID() == c.next })
	c.cur, c.next = screens[i], ""
}

func (c *testContext) wait(frames int) {
	for range frames {
		c.frame(gp.KeyUnknown)
	}
}

// waitFor plays until ok is true.
func (c *testContext) waitFor(what string, ok func() bool) {
	c.t.Helper()
	for range 3000 {
		if ok() {
			return
		}
		c.frame(gp.KeyUnknown)
	}
	c.t.Fatalf("%s is not reached:\n%s", what, c.text())
}

func (c *testContext) text() string {
	var sb strings.Builder
	for y := range c.term.Height() {
		for x := range c.term.Width() {
			sb.WriteRune(c.canvas.ZPixel(x, y).Px.Char)
		}
		sb.WriteByte('\n')
	}
	return sb.String()
}

func (c *testContext) want(text string) {
	c.t.Helper()
	if !strings.Contains(c.text(), text) {
		c.t.Errorf("%q is not on the screen:\n%s", text, c.text())
	}
}

func (c *testContext) playing() bool { return c.cur == c.g.play.screen && c.g.play.phase == phasePlay }

// sceneLevel returns a level of 40 columns with ground, a rope at column 30 and
// the halfway point at column 8. pit leaves a gap at columns 14 to 16.
func sceneLevel(t testing.TB, id, kind string, pit bool) *level {
	t.Helper()
	all := make([]string, rows)
	for r := range all {
		line := []byte(strings.Repeat(" ", 40))
		switch {
		case r >= 11:
			line = []byte(strings.Repeat("#", 40))
			if pit {
				copy(line[14:], "   ")
			}
		case r >= 2:
			line[30] = '|'
		}
		if r == 10 {
			line[2], line[8] = '@', ':'
		}
		all[r] = string(line)
	}
	data := "name: Test " + id + "\nkind: " + kind + "\ntime: 300\n\nmap:\n" + strings.Join(all, "\n") + "\n"
	lv, err := parseLevel("levels/"+id+".txt", data)
	if err != nil {
		t.Fatal(err)
	}
	return lv
}

func sceneGame(t testing.TB, path string) *game {
	t.Helper()
	levels := map[stage]*level{
		{1, 1}: sceneLevel(t, "1-1", "surface", true),
		{1, 4}: sceneLevel(t, "1-4", "castle", false),
		{2, 1}: sceneLevel(t, "2-1", "underground", false),
	}
	g := newGame(openSave(path), silence{})
	g.load = func(s stage) (*level, error) { return levels[s], nil }
	g.exists = func(s stage) bool { return levels[s] != nil }
	g.seed = func() uint64 { return 1 }
	return g
}

// toRope puts the player just before the bell rope and walks into it.
func (c *testContext) toRope() {
	c.t.Helper()
	c.waitFor("play", c.playing)
	c.g.play.w.p.x = 28 * tileSize
	c.wait(20)
	c.frame(gp.KeyRight)
	c.waitFor("a win", func() bool { return c.g.play.phase == phaseWin })
}

func TestFlow(t *testing.T) {
	path := t.TempDir() + "/" + saveName
	g := sceneGame(t, path)
	c := newContext(t, g, 96, 41)
	c.wait(20)
	c.want("[Enter] Start")
	c.want("Inspired by Super Mario Bros. (1985)")
	c.want("kitty, Ghostty, WezTerm or iTerm2")
	c.frame(gp.KeyEnter)
	c.frame(gp.KeyUnknown)
	c.want("Test 1-1")
	c.want("x 3")
	c.waitFor("play", c.playing)
	c.want("POINTS")
	c.want("RUN [X]")

	// Walk into the pit behind the halfway point.
	c.wait(20)
	c.frame(gp.KeyRight)
	c.waitFor("a lost life", func() bool { return g.play.phase == phaseDeath })
	c.waitFor("the card", func() bool { return g.play.phase == phaseCard })
	c.frame(gp.KeyUnknown)
	c.want("x 2")
	c.waitFor("play", c.playing)
	if col := g.play.w.p.x / tileSize; col != 8 {
		t.Errorf("start at column %d, want the halfway point 8", col)
	}

	// Pause: the world stands.
	c.frame(gp.KeyLoP)
	ticks := g.play.w.ticks
	c.wait(10)
	c.want("PAUSE")
	if g.play.w.ticks != ticks {
		t.Error("the world moves during the pause")
	}
	c.frame(gp.KeyLoP)
	c.wait(1)
	if g.play.w.ticks == ticks {
		t.Error("the world doesn't go on")
	}

	// To the title and back.
	c.frame(gp.KeyEsc)
	ticks = g.play.w.ticks
	c.wait(20)
	c.want("[Enter] Continue 1-1")
	c.frame(gp.KeyEnter)
	c.wait(1)
	if c.cur != g.play.screen || g.play.w.ticks != ticks+ticksPerFrame {
		t.Errorf("the level doesn't go on: %d ticks after %d", g.play.w.ticks, ticks)
	}

	// Levels: the castle, then world 2.
	g.play.w.p.x = 20 * tileSize
	c.toRope()
	c.waitFor("1-4", func() bool { return g.c.at == stage{1, 4} && g.play.phase == phaseCard })
	c.toRope()
	c.waitFor("2-1", func() bool { return g.c.at == stage{2, 1} && g.play.phase == phaseCard })
	if got := openSave(path); got.Worlds[0] != 2 {
		t.Errorf("reached world %d, want 2", got.Worlds[0])
	}
	if g.c.ps.halfway || g.c.ps.points == 0 || g.c.ps.lives != 2 {
		t.Errorf("kept: %+v", g.c.ps)
	}

	// Game over, and continue at the first level of the world.
	c.waitFor("play", c.playing)
	g.play.w.ps.lives = 1
	g.play.w.p.y = (rows + 3) * tileSize
	c.waitFor("game over", func() bool { return c.cur == g.over.screen })
	c.wait(20)
	c.want("[Enter] Continue")
	c.frame(gp.KeyEnter)
	if g.c.ps.lives != 3 || g.c.ps.points != 0 || g.c.at != (stage{2, 1}) {
		t.Errorf("continue: %+v at %s", g.c.ps, g.c.at.id())
	}

	// The ending after the last level, then the second quest.
	c.toRope()
	c.waitFor("the ending", func() bool { return c.cur == g.ending.screen })
	c.wait(80)
	c.want("[Enter] Second quest")
	if got := openSave(path); !got.Won || got.HighScore == 0 {
		t.Errorf("saved: %+v", got.saveData)
	}
	c.frame(gp.KeyEnter)
	c.waitFor("play", c.playing)
	if g.c.quest != 2 || g.c.at != (stage{1, 1}) {
		t.Errorf("quest %d at %s", g.c.quest, g.c.at.id())
	}
	c.frame(gp.KeyLoQ)
	if !c.exited {
		t.Error("Q doesn't quit")
	}
}

func TestTitleChoice(t *testing.T) {
	g := sceneGame(t, t.TempDir()+"/"+saveName)
	c := newContext(t, g, 96, 41)
	c.wait(20)
	c.frame(gp.KeyRight)
	if g.world != 1 {
		t.Error("a world that wasn't reached can be chosen")
	}
	c.frame(gp.KeyLoT)
	if g.quest != 1 {
		t.Error("the second quest can be chosen before the win")
	}
	g.save.Worlds = [2]int{2, 1}
	g.save.Won = true
	c.frame(gp.KeyRight)
	c.frame(gp.KeyLoT)
	if g.quest != 2 || g.world != 1 {
		t.Errorf("quest %d world %d", g.quest, g.world)
	}
	c.frame(gp.KeyLoT)
	c.frame(gp.KeyRight)
	c.frame(gp.KeyEnter)
	if g.c == nil || g.c.at != (stage{2, 1}) {
		t.Errorf("not started at world 2: %+v", g.c)
	}
}

func TestSoundToggle(t *testing.T) {
	path := t.TempDir() + "/" + saveName
	g := sceneGame(t, path)
	c := newContext(t, g, 96, 41)
	c.frame(gp.KeyCtrlA)
	if openSave(path).Sound {
		t.Error("sound off is not saved")
	}
	g.begin(1, stage{1, 1})
	c.cur = g.play.screen
	c.waitFor("play", c.playing)
	c.want("Sound off")
}

func TestStartedWithLevelIsNotSaved(t *testing.T) {
	path := t.TempDir() + "/" + saveName
	g := sceneGame(t, path)
	g.save.readOnly = true
	g.begin(1, stage{1, 4})
	c := newContext(t, g, 96, 41)
	c.cur = g.play.screen
	c.toRope()
	c.frame(gp.KeyLoQ)
	if s := openSave(path); s.saveData != newSaveData() {
		t.Errorf("saved: %+v", s.saveData)
	}
}

func TestSkipsMissingLevels(t *testing.T) {
	exists := func(s stage) bool { return s == stage{1, 1} || s == stage{3, 2} }
	c, ok := newCampaign(1, stage{1, 2}, exists)
	if !ok || c.at != (stage{3, 2}) {
		t.Fatalf("at %+v", c)
	}
	if c.advance(exists) {
		t.Error("more levels after the last one")
	}
	c.continueGame(exists)
	if c.at != (stage{3, 2}) {
		t.Errorf("continue at %s", c.at.id())
	}
	if !c.warp(1, exists) || c.at != (stage{1, 1}) {
		t.Errorf("warp to %s", c.at.id())
	}
}

func TestFlags(t *testing.T) {
	if o, err := parseOptions([]string{"-level", "1-1", "-quest", "2", "-save", "x.json"}); err != nil ||
		o != (options{at: stage{1, 1}, quest: 2, save: "x.json"}) {
		t.Errorf("%+v %v", o, err)
	}
	for _, args := range [][]string{{"-level", "9-1"}, {"-level", "1-01"}, {"-level", "8-3x"}, {"-quest", "3"}} {
		if _, err := parseOptions(args); err == nil {
			t.Errorf("%v: no error", args)
		}
	}
}
