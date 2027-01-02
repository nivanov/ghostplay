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
			r := c.canvas.ZPixel(x, y).Px.Char
			if r == '▀' {
				r = ' ' // Dots are not text.
			}
			sb.WriteRune(r)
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
// the halfway point at column 8. pit leaves a gap at columns 14 to 16. With a
// flue there is one at column 22 that leads into a room, and back.
func sceneLevel(t testing.TB, id, kind string, pit, flue bool) *level {
	t.Helper()
	grid := func() []string {
		all := make([]string, rows)
		for r := range all {
			all[r] = strings.Repeat(" ", 40)
			if r >= 11 {
				all[r] = strings.Repeat("#", 40)
			}
		}
		return all
	}
	put := func(all []string, row, col int, s string) { all[row] = all[row][:col] + s + all[row][col+len(s):] }
	main := grid()
	for r := 2; r <= 10; r++ {
		put(main, r, 30, "|")
	}
	put(main, 10, 2, "@")
	put(main, 10, 8, ":")
	if pit {
		put(main, 11, 14, "   ")
		put(main, 12, 14, "   ")
	}
	header, room := "name: Test "+id+"\nkind: "+kind+"\ntime: 300\n", ""
	if flue {
		put(main, 9, 22, "[]")
		put(main, 10, 22, "()")
		header += "flue: 22 cave 3\n"
		inside := grid()
		put(inside, 9, 10, "[]")
		put(inside, 10, 10, "()")
		room = "\nroom: cave underground\nexit: 10 main 22\n" + strings.Join(inside, "\n") + "\n"
	}
	return parseScene(t, id, header+"\nmap:\n"+strings.Join(main, "\n")+"\n"+room)
}

// castleLevel is a castle with a Warden on a bridge and the lever behind it.
func castleLevel(t testing.TB) *level {
	t.Helper()
	all := make([]string, rows)
	for r := range all {
		all[r] = strings.Repeat(" ", 46)
	}
	row := func(r int, s map[int]byte) {
		b := []byte(all[r])
		for i, c := range s {
			b[i] = c
		}
		all[r] = string(b)
	}
	ground := strings.Repeat("#", 20)
	row(9, map[int]byte{2: '@', 28: 'G', 36: '!'})
	all[10] = ground + strings.Repeat("=", 14) + ground[:12]
	all[11] = ground + strings.Repeat("^", 14) + ground[:12]
	all[12] = all[11]
	return parseScene(t, "1-4", "name: Test keep\nkind: castle\ntime: 300\nbridge: 20 10 14\n\nmap:\n"+strings.Join(all, "\n")+"\n")
}

func parseScene(t testing.TB, id, data string) *level {
	t.Helper()
	lv, err := parseLevel("levels/"+id+".txt", data)
	if err != nil {
		t.Fatal(err)
	}
	return lv
}

// fakeVoice is a sound that only notes what is done with it.
type fakeVoice struct {
	looping, paused       bool
	loops, replays, stops int
	volume, balance, rate float64
	length                time.Duration
}

func (v *fakeVoice) Replay(time.Duration)    { v.replays++; v.paused = false }
func (v *fakeVoice) Loop(time.Duration)      { v.looping, v.paused = true, false; v.loops++ }
func (v *fakeVoice) FadeIn(time.Duration)    { v.paused = false }
func (v *fakeVoice) Pause()                  { v.looping, v.paused = false, true }
func (v *fakeVoice) Stop(time.Duration)      { v.looping, v.paused = false, false; v.stops++ }
func (v *fakeVoice) SetVolume(x float64)     { v.volume = x }
func (v *fakeVoice) SetBalance(x float64)    { v.balance = x }
func (v *fakeVoice) SetRate(x float64)       { v.rate = x }
func (v *fakeVoice) Duration() time.Duration { return v.length }

// fakeSounds returns a soundboard with a fake voice for each file, and the
// voices.
func fakeSounds(t testing.TB) (*soundboard, map[string]*fakeVoice) {
	t.Helper()
	files, err := soundFiles.ReadDir("sounds")
	if err != nil {
		t.Fatal(err)
	}
	fakes, voices := map[string]*fakeVoice{}, map[string]voice{}
	for _, f := range files {
		name := strings.TrimSuffix(f.Name(), ".wav")
		fakes[name] = &fakeVoice{length: 300 * time.Millisecond}
		voices[name] = fakes[name]
	}
	return newSoundboard(voices), fakes
}

// loops returns the names of the loops that play.
func loops(fakes map[string]*fakeVoice) string {
	var all []string
	for name, v := range fakes {
		if v.looping {
			all = append(all, name)
		}
	}
	slices.Sort(all)
	return strings.Join(all, " ")
}

func sceneGame(t testing.TB, path string) *game {
	g, _ := soundGame(t, path)
	return g
}

func soundGame(t testing.TB, path string) (*game, map[string]*fakeVoice) {
	t.Helper()
	levels := map[stage]*level{
		{1, 1}: sceneLevel(t, "1-1", "surface", true, true),
		{1, 4}: castleLevel(t),
		{2, 1}: sceneLevel(t, "2-1", "underground", false, false),
	}
	snd, fakes := fakeSounds(t)
	g := newGame(openSave(path), snd)
	g.load = func(s stage) (*level, error) { return levels[s], nil }
	g.exists = func(s stage) bool { return levels[s] != nil }
	g.seed = func() uint64 { return 1 }
	return g, fakes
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
	g, fakes := soundGame(t, path)
	heard := func(when, want string) {
		t.Helper()
		if got := loops(fakes); got != want {
			t.Errorf("%s: loops %q, want %q", when, got, want)
		}
	}
	// The logo leads to the title.
	c := newContext(t, g, 96, 41)
	if next := g.logoOptions().NextScene; g.newLogo().ID() != "logo" || next != g.title.ID() {
		t.Errorf("the logo leads to %q", next)
	}
	c.wait(20)
	c.want("[Enter] Start")
	if n := strings.Count(c.text(), "Inspired by Super Mario Bros. (1985)"); n != 1 {
		t.Errorf("the credit is there %d times", n)
	}
	c.want("kitty, Ghostty, WezTerm or iTerm2")
	heard("title", "title")

	c.frame(gp.KeyEnter)
	c.frame(gp.KeyUnknown)
	c.want("Test 1-1")
	c.want("Clover Downs")
	c.want("x 3")
	heard("card", "")
	if fakes["card"].replays != 1 {
		t.Error("no card jingle")
	}
	c.waitFor("play", c.playing)
	c.wait(20)
	c.want("POINTS")
	c.want("RUN [X]")
	heard("play", "surface")

	// Walk into the pit behind the halfway point.
	fakes["lost"].length = 2900 * time.Millisecond
	c.frame(gp.KeyRight)
	c.waitFor("a lost life", func() bool { return g.play.phase == phaseDeath })
	heard("death", "")
	if fakes["lost"].replays != 1 {
		t.Error("no jingle for the lost life")
	}
	c.waitFor("the card", func() bool { return g.play.phase == phaseCard })
	c.frame(gp.KeyUnknown)
	c.want("x 2")
	if fakes["card"].replays != 1 {
		t.Error("the card cuts the jingle of the lost life")
	}
	c.waitFor("play", c.playing)
	heard("play while the jingle ends", "")
	c.wait(20)
	if col := g.play.w.p.x / tileSize; col != 8 {
		t.Errorf("start at column %d, want the halfway point 8", col)
	}

	// Pause: the world stands, and the music too.
	c.wait(20)
	c.frame(gp.KeyLoP)
	ticks := g.play.w.ticks
	c.wait(10)
	c.want("Continue")
	c.want("Sound on and off")
	heard("pause", "")
	if !fakes["surface"].paused || g.play.w.ticks != ticks {
		t.Error("the world or the music goes on during the pause")
	}
	c.frame(gp.KeyLoP)
	c.wait(1)
	heard("after the pause", "surface")
	if g.play.w.ticks == ticks {
		t.Error("the world doesn't go on")
	}

	// To the title and back.
	c.frame(gp.KeyEsc)
	ticks = g.play.w.ticks
	c.wait(20)
	c.want("[Enter] Continue 1-1")
	heard("title again", "title")
	c.frame(gp.KeyEnter)
	c.wait(1)
	if c.cur != g.play.screen || g.play.w.ticks != ticks+ticksPerFrame {
		t.Errorf("the level doesn't go on: %d ticks after %d", g.play.w.ticks, ticks)
	}
	heard("back in the level", "surface")

	// Down the flue into the room, and back out.
	w := g.play.w
	w.p.x, w.p.y, w.p.vx = 23*tileSize-w.p.w/2, 9*tileSize, 0
	c.wait(20)
	c.frame(gp.KeyDown)
	c.waitFor("the room", func() bool { return w.cur == 1 && w.status == statusPlay })
	c.wait(1)
	heard("room", "under")
	w.p.x, w.p.y, w.p.vx = 11*tileSize-w.p.w/2, 9*tileSize, 0
	c.wait(30)
	c.frame(gp.KeyDown)
	c.waitFor("the map again", func() bool { return w.cur == 0 && w.status == statusPlay })
	c.wait(60)
	if w.cur != 0 {
		t.Error("the latched duck takes the player down the flue again")
	}
	heard("map", "surface")

	// The rope, and then the castle with its lever.
	c.toRope()
	heard("rope", "")
	if fakes["rope"].replays != 1 {
		t.Error("no rope jingle")
	}
	c.waitFor("1-4", func() bool { return g.c.at == stage{1, 4} && g.play.phase == phaseCard })
	c.waitFor("play", c.playing)
	c.wait(15)
	heard("castle", "castle")
	w = g.play.w
	w.p.comet = 1 << 20
	c.wait(1)
	heard("comet", "comet")
	w.p.comet = 0
	c.wait(1)
	heard("after the comet", "castle")
	w.p.x, w.p.safe = 22*tileSize, 1<<20
	c.wait(1)
	heard("on the bridge", "boss")
	w.time = hurryTime + 1
	w.clock = timerTicks - 1
	c.wait(1)
	heard("hurry", "")
	c.wait(20)
	heard("after the hurry jingle", "boss")
	if fakes["boss"].rate != hurryRate {
		t.Errorf("rate %v in a hurry", fakes["boss"].rate)
	}
	w.p.x, w.p.y = 35*tileSize, 10*tileSize
	c.frame(gp.KeyRight)
	c.waitFor("the lever", func() bool { return w.status == statusLever })
	heard("lever", "")
	c.waitFor("the end of the castle", func() bool { return g.play.phase == phaseWin })
	if fakes["bell1"].replays != 1 || fakes["lever"].replays == 0 || fakes["bridge"].replays == 0 {
		t.Error("the bell, the lever or the bridge was not heard")
	}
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
	c.want("Points")
	heard("game over", "")
	if fakes["over"].replays != 1 {
		t.Error("no jingle for the game over")
	}
	c.frame(gp.KeyEnter)
	if g.c.ps.lives != 3 || g.c.ps.points != 0 || g.c.at != (stage{2, 1}) {
		t.Errorf("continue: %+v at %s", g.c.ps, g.c.at.id())
	}

	// The ending after the last level, then the second quest, and its ending.
	c.toRope()
	c.waitFor("the ending", func() bool { return c.cur == g.ending.screen })
	c.wait(80)
	if fakes["ending"].replays != 1 {
		t.Error("no ending music")
	}
	c.frame(gp.KeyEnter) // Skips the bells that are still to come.
	c.wait(1)
	c.want("[Enter] Second quest")
	c.want("Eight bells hang")
	if got := openSave(path); !got.Won || got.HighScore == 0 {
		t.Errorf("saved: %+v", got.saveData)
	}
	c.frame(gp.KeyEnter)
	if fakes["card"].stops != 0 || g.audio.(*soundboard).jingleName != "card" {
		t.Error("the card of the second quest is silent")
	}
	c.waitFor("play", c.playing)
	if g.c.quest != 2 || g.c.at != (stage{1, 1}) {
		t.Errorf("quest %d at %s", g.c.quest, g.c.at.id())
	}
	g.c.at = stage{2, 1} // The last level.
	g.play.start()
	c.toRope()
	c.waitFor("the second ending", func() bool { return c.cur == g.ending.screen })
	c.wait(20)
	c.frame(gp.KeyEnter)
	c.wait(1)
	c.want("both brothers")
	c.want("[Enter] Title")
	c.frame(gp.KeyEnter)
	c.wait(20)
	c.want("[Enter] Start")
	c.frame(gp.KeyLoQ)
	if !c.exited {
		t.Error("Q doesn't quit")
	}
	heard("quit", "")
}

func TestTooSmallPauses(t *testing.T) {
	g := sceneGame(t, t.TempDir()+"/"+saveName)
	c := newContext(t, g, 96, 41)
	c.wait(20)
	c.frame(gp.KeyEnter)
	c.waitFor("play", c.playing)
	c.term = gp.MustDim(80, 24)
	c.wait(1)
	if !g.play.paused {
		t.Fatal("a terminal that is too small doesn't pause the level")
	}
	time := g.play.w.time
	c.frame(gp.KeyLoP) // Stays paused while the terminal is too small.
	c.wait(60)
	if !g.play.paused || g.play.w.time != time {
		t.Errorf("paused %t, time %d, was %d", g.play.paused, g.play.w.time, time)
	}
	c.term = gp.MustDim(96, 41)
	c.wait(1)
	c.want("[P]")
	c.frame(gp.KeyLoP)
	if g.play.paused {
		t.Error("P doesn't go on")
	}
}

func TestPauseKeepsRun(t *testing.T) {
	g := sceneGame(t, t.TempDir()+"/"+saveName)
	c := newContext(t, g, 96, 41)
	c.wait(20)
	c.frame(gp.KeyEnter)
	c.waitFor("play", c.playing)
	c.wait(20)
	c.frame(gp.KeyLoP)
	c.frame(gp.KeyLoX)
	c.wait(5)
	c.frame(gp.KeyLoP)
	if g.play.paused || g.play.keys.runOn() {
		t.Errorf("paused %t, run %t: a key of the pause screen changed the run", g.play.paused, g.play.keys.runOn())
	}
}

func TestNameIsOneWord(t *testing.T) {
	for _, w := range []int{96, 200} {
		var p painter
		p.reset(w, 10, colorDark)
		drawBellName(&p, 0, 1000)
		var gaps []int
		gap, seen := 0, false
		for x := range w {
			empty := true
			for y := range p.h * 2 {
				empty = empty && p.at(x, y) == colorDark
			}
			switch {
			case empty:
				gap++
			case seen && gap > 0:
				gaps = append(gaps, gap)
				gap = 0
			default:
				gap, seen = 0, true
			}
		}
		if len(gaps) != len(gameName)-1 || slices.Min(gaps) != slices.Max(gaps) {
			t.Errorf("width %d: gaps between the letters %v", w, gaps)
		}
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
	g.begin(1, stage{2, 1})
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
