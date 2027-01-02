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
	"slices"
	"strings"
	"testing"

	gp "github.com/nivanov/ghostplay"
	"github.com/nivanov/ghostplay/prefabs/shaders"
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

// playIn starts a try in a given world and waits until the player can move.
func playIn(w, h int, g *game, wd *world) (*playScene, *testContext) {
	s := newPlayScene(g, wd)
	g.scene = s
	c := newPlayContext(w, h, s)
	c.skipIntro(s)
	return s, c
}

// playOpen is a try on an arena without enemies and bricks.
func playOpen(t *testing.T, calm bool) (*playScene, *testContext) {
	t.Helper()
	g := newTestGame(normalRules, 1)
	g.isCalm = calm
	g.card() // It was shown before the try.
	return playIn(96, 32, g, testWorld(t, normalRules, 1))
}

// playUntil plays frames until done, and fails after the limit.
func (c *testContext) playUntil(t testing.TB, limit int, what string, done func() bool) {
	t.Helper()
	for range limit {
		if done() {
			return
		}
		c.wait(1)
	}
	t.Fatalf("not after %d frames: %s", limit, what)
}

// screenText returns all lines of the screen as one text.
func (c *testContext) screenText() string { return strings.Join(c.lines(), "\n") }

// recordedMoves returns the moves of the try with which the bot has won.
func recordedMoves(t *testing.T, w winCase) ([]move, uint64) {
	t.Helper()
	text, err := os.ReadFile(winPath(w))
	if err != nil {
		t.Fatal(err)
	}
	tries := strings.Split(strings.TrimSpace(string(text)), "\n")
	if len(tries) != 1 {
		t.Fatalf("%v needs %d tries, choose another win", w, len(tries))
	}
	moves, err := parseMoves(tries[0])
	if err != nil {
		t.Fatal(err)
	}
	return moves, w.trySeed(0)
}

func TestPlaySceneRecordedWins(t *testing.T) {
	for _, tt := range []struct {
		win   winCase
		stage int // Of the next world.
		leg   leg
	}{
		{winCase{classicRules, legStage, 11, 1}, 12, legStage},
		{winCase{normalRules, legBoss, 10, 2}, 10, legBonus},
	} {
		t.Run(tt.win.String(), func(t *testing.T) {
			moves, seed := recordedMoves(t, tt.win)
			r := tt.win.round()
			g := newGame(r, &audio{}, openSave(""), false)
			s, c := playIn(96, 32, g, r.newWorld(seed))
			used := 0
			s.input = func(*world) move {
				if used++; used > len(moves) {
					return move{}
				}
				return moves[used-1]
			}
			c.playUntil(t, len(moves)+200, "the win", func() bool { return s.phase == phaseWon || s.phase == phaseDead })
			// A tick after a lost or doubled key would end elsewhere.
			if s.phase != phaseWon || s.world.n != len(moves) {
				t.Fatalf("phase %d after %d ticks, want a win after %d", s.phase, s.world.n, len(moves))
			}
			if g.round.lives != r.lives+1 {
				t.Errorf("%d lives, want %d", g.round.lives, r.lives+1)
			}
			c.playUntil(t, bonusEndTime+2, "the next scene", func() bool { return c.isDeleted })
			if g.round.stage != tt.stage || g.round.leg != tt.leg || c.nextScene == nil || c.next != c.nextScene.ID() {
				t.Errorf("round %d/%d, switched to %q", g.round.stage, g.round.leg, c.next)
			}
		})
	}
}

func TestPlayScenePause(t *testing.T) {
	s, c := playOpen(t, false)
	c.wait(3)
	c.frame(gp.KeyLoP)
	n := s.world.n
	c.wait(20)
	if !s.paused || s.world.n != n {
		t.Errorf("paused %v, ticks %d to %d", s.paused, n, s.world.n)
	}
	for _, want := range []string{"PAUSE", "Continue", "Give up: lose a life"} {
		c.wantText(t, want)
	}
	c.frame(gp.KeyRight) // Keys of the game do nothing now.
	c.frame(gp.KeySpace)
	c.frame(gp.KeyUpP)
	c.wait(3)
	if s.paused || s.world.n <= n || s.world.hasFuse() || s.world.player.place != placeAt(1, 1) {
		t.Errorf("after the pause: paused %v, ticks %d, player %+v", s.paused, s.world.n, s.world.player.place)
	}
	if strings.Contains(c.screenText(), "PAUSE") {
		t.Error("the dialog is still there")
	}
}

func TestPlaySceneGiveUp(t *testing.T) {
	s, c := playOpen(t, false)
	lives := s.game.round.lives
	c.frame(gp.KeyLoR)
	if !s.world.isDying() {
		t.Fatal("R doesn't kill the player")
	}
	c.frame(gp.KeyLoR) // Only 1 life.
	c.playUntil(t, 200, "the next try", func() bool { return c.isDeleted })
	next, ok := c.nextScene.(*playScene)
	if s.game.round.lives != lives-1 || !ok || next == s || c.next != next.ID() {
		t.Errorf("%d lives of %d, next %q", s.game.round.lives, lives, c.next)
	}
}

func TestPlaySceneSkip(t *testing.T) {
	s, c := playOpen(t, false)
	lives := s.game.round.lives
	c.frame(gp.KeyLoP)
	c.wantText(t, "Skip this stage")
	for range 200 { // The key is held down.
		if c.isDeleted {
			break
		}
		c.frame(gp.KeyLoN)
	}
	next, ok := c.nextScene.(*playScene)
	if !ok || next == s || s.game.round.stage != 2 || s.game.round.lives != lives {
		t.Fatalf("stage %d with %d lives of %d, next %q", s.game.round.stage, s.game.round.lives, lives, c.next)
	}
	next.last = s.last
	next.press(gp.KeyLoN)
	if s.game.round.stage != 2 {
		t.Error("a key that is held down skips the next stage too")
	}
	next.last = next.last.Add(skipPause)
	next.press(gp.KeyUpN)
	if s.game.round.stage != 3 || s.game.round.powers.Bombs != 2 {
		t.Errorf("a new key: stage %d with %d bombs, want 3 and 2", s.game.round.stage, s.game.round.powers.Bombs)
	}
}

func TestPlaySceneNoSkipWhileDying(t *testing.T) {
	s, c := playOpen(t, false)
	lives := s.game.round.lives
	c.frame(gp.KeyLoR)
	c.frame(gp.KeyLoN)
	c.playUntil(t, 200, "the next try", func() bool { return c.isDeleted })
	if s.game.round.stage != 1 || s.game.round.lives != lives-1 {
		t.Errorf("stage %d with %d lives of %d", s.game.round.stage, s.game.round.lives, lives)
	}
}

func TestPlaySceneEscAndContinue(t *testing.T) {
	s, c := playOpen(t, false)
	for turn := range 2 { // The fade works a second time too.
		c.next = ""
		c.frame(gp.KeyEsc)
		c.playUntil(t, 30, "the title", func() bool { return c.next != "" })
		if c.next != titleID || c.isDeleted || s.game.scene != s {
			t.Fatalf("turn %d: switched to %q, deleted %v", turn, c.next, c.isDeleted)
		}
		s.OnActivate()
		n := s.world.n
		c.wait(20)
		if !s.isWaiting || s.world.n != n {
			t.Errorf("turn %d: waiting %v, ticks %d to %d", turn, s.isWaiting, n, s.world.n)
		}
		c.wantText(t, "Press a key to continue")
		c.wantText(t, "Press any key to go on")
		c.wantText(t, "[Esc]") // The screen isn't black after the fade.
		c.frame(gp.KeyLoC)
		c.wait(3)
		if s.isWaiting || s.world.n <= n {
			t.Errorf("turn %d: doesn't go on after a key", turn)
		}
	}
}

func TestPlaySceneEscDuringIntro(t *testing.T) {
	g := newTestGame(normalRules, 1)
	g.card()
	s := g.newScene()
	c := newPlayContext(96, 32, s)
	c.wait(5)
	c.frame(gp.KeyEsc)
	c.playUntil(t, 30, "the title", func() bool { return c.next != "" })
	if s.phase != phaseIntro {
		t.Fatalf("left in phase %d, want the intro", s.phase)
	}
	s.OnActivate()
	c.wait(2)
	if s.phase != phasePlay || s.flight != 0 || s.sprite.intro < introDone || !s.isWaiting {
		t.Errorf("phase %d, flight %d, intro %d, waiting %v", s.phase, s.flight, s.sprite.intro, s.isWaiting)
	}
	c.frame(gp.KeySpace) // The key that ends the wait isn't lost.
	c.wait(2)
	if s.isWaiting || !s.world.hasFuse() {
		t.Error("the first key doesn't place a bomb")
	}
	if strings.Contains(c.screenText(), "Press any key") {
		t.Error("the dialog is still there")
	}
}

func TestPlaySceneEscWhileDying(t *testing.T) {
	for _, lives := range []int{3, 1} {
		s, c := playOpen(t, false)
		s.game.round.lives = lives
		c.frame(gp.KeyLoR)
		c.frame(gp.KeyEsc)
		if s.game.round.lives != lives-1 || s.canContinue() {
			t.Errorf("%d lives: %d left after Esc, can continue %v", lives, s.game.round.lives, s.canContinue())
		}
		c.playUntil(t, 30, "the title", func() bool { return c.next != "" })
		if c.next != titleID || !c.isDeleted || s.game.scene != nil {
			t.Errorf("%d lives: switched to %q, deleted %v", lives, c.next, c.isDeleted)
		}
		saved, ok := s.game.save.mode(normalRules).round(normalRules)
		want := lives - 1
		if want == 0 { // Game over: there are new lives.
			want = normalRules.lives
		}
		if !ok || saved.lives != want {
			t.Errorf("%d lives: saved %v %d", lives, ok, saved.lives)
		}
	}
}

// The jump into the exit after the last boss is the end of the game, also if the player leaves during it.
func TestPlaySceneEscAfterLastBoss(t *testing.T) {
	g := newTestGame(normalRules, numStages)
	g.round.leg = legBoss
	s, c := playIn(96, 32, g, g.round.newWorld(1))
	g.save.start(&g.round)
	g.round.score = 12345
	s.world.state = stateWon
	c.wait(2)
	c.frame(gp.KeyEsc)
	c.playUntil(t, 30, "the title", func() bool { return c.next != "" })
	m := g.save.mode(normalRules)
	if m.Best != 12345 || m.Game != nil {
		t.Errorf("won the game and left: best %d, saved game %+v; want best 12345 and no game", m.Best, m.Game)
	}
}

func TestPlaySceneKeys(t *testing.T) {
	// A terminal repeats a key that is held, every frame at 33 ms and every third one at 90 ms.
	for _, every := range []int{1, 3} {
		s, c := playOpen(t, false)
		for i := range 30 {
			key := gp.KeyUnknown
			if i%every == 0 {
				key = gp.KeyRight
			}
			c.frame(key)
		}
		// 45 units per second for 1 second.
		if x := s.world.player.x; x < 3 || s.world.player.y != 1 {
			t.Errorf("every %d: player at %d, %d", every, x, s.world.player.y)
		}
		c.frame(gp.KeyLoC)
		at := s.world.player.place
		c.wait(10)
		if s.world.player.place != at {
			t.Errorf("every %d: C doesn't stop", every)
		}
		for i := range 30 {
			key := gp.KeyUnknown
			if i%every == 0 {
				key = gp.KeySpace
			}
			c.frame(key)
		}
		if got := s.world.bombsLeft(); got != s.world.powers.Bombs-1 {
			t.Errorf("every %d: %d bombs left", every, got)
		}
	}
}

func TestPlaySceneNoKeyLost(t *testing.T) {
	for _, tt := range []struct {
		name       string
		stop, slow int
	}{{"stop", 3, 0}, {"slow motion", 0, 20}, {"both", 3, 20}} {
		for _, key := range []gp.KeyboardKey{gp.KeySpace, gp.KeyRight} {
			s, c := playOpen(t, false)
			s.stop, s.slow = tt.stop, tt.slow
			c.frame(key)
			c.wait(12)
			if key == gp.KeySpace && !s.world.hasFuse() || key == gp.KeyRight && s.world.player.place == placeAt(1, 1) {
				t.Errorf("%s: key %v is lost", tt.name, key)
			}
		}
	}
}

// chainPlay lets 10 bombs of range 5 explode one after the other in view.
func chainPlay(t *testing.T, calm bool, see func(s *playScene, c *testContext)) {
	t.Helper()
	s, c := playOpen(t, calm)
	w := s.world
	w.powers.Bombs, w.powers.Flame, w.powers.FlamePass = 10, 5, true
	for i := range 10 {
		x, y := 1+i, 3
		if i >= 5 {
			x, y = 10-i, 5
		}
		if i == 4 || i == 5 {
			x, y = 5, 3+2*(i-4)
		}
		w.tiles[w.cell(x, y)] = tileFloor
		w.addBomb(w.cell(x, y), 3+min(i, 1)*fuseTicks, false)
	}
	level := 0
	for range 100 {
		c.wait(1)
		level = max(level, s.extras().chain.level)
		see(s, c)
	}
	if level != 4 {
		t.Fatalf("the chain only got to level %d", level)
	}
}

func TestPlaySceneCalm(t *testing.T) {
	for _, calm := range []bool{false, true} {
		var shaken, stopped, white bool
		chainPlay(t, calm, func(s *playScene, _ *testContext) {
			x := s.extras()
			shaken = shaken || s.fx.Waves().IsShaking() || x.big > 0
			stopped = stopped || s.stop > 0
			white = white || x.white > 0 || s.isXRay()
		})
		if shaken == calm || stopped == calm || white == calm {
			t.Errorf("calm %v: shake %v, stop %v, white %v", calm, shaken, stopped, white)
		}
	}
}

// TestPlaySceneXRay checks that the biggest chain shows outlines for a moment, but not in the calm mode and not
// during a pause.
func TestPlaySceneXRay(t *testing.T) {
	for _, calm := range []bool{false, true} {
		frames, want := 0, xrayTime
		if calm {
			want = 0
		}
		chainPlay(t, calm, func(s *playScene, _ *testContext) {
			if !s.isXRay() {
				return
			}
			frames++
			s.paused = true
			if s.isXRay() {
				t.Error("there are only outlines during a pause")
			}
			s.paused = false
		})
		if frames != want {
			t.Errorf("calm %v: outlines for %d frames, want %d", calm, frames, want)
		}
	}
}

// TestDrawOutlines checks that only the edge of a bright area shines, and that the status line stays as it is.
func TestDrawOutlines(t *testing.T) {
	c := gp.NewCanvas(gp.MustDim(20, 5), bgPx)
	c.FillRect(gp.NewRect(10, 0, gp.MustDim(10, 5)), 0, gp.SolidPixel(gp.NewPixelBg(' ', white, white)))
	c.FillRect(gp.NewRect(0, 4, gp.MustDim(20, 1)), hudZ, gp.SolidPixel(gp.NewPixelBg(' ', white, white)))
	drawOutlines(c, gp.NewRect(0, 0, gp.MustDim(20, 5)), shaders.RGB{R: 0, G: 1, B: 1})
	luma := func(x, y int) float32 { return c.ZPixel(x, y).Px.Luma() }
	if edge := min(luma(9, 1), luma(10, 1)); edge < 2*max(luma(2, 1), luma(17, 1)) {
		t.Errorf("the edge has brightness %.0f, and the areas %.0f and %.0f", edge, luma(2, 1), luma(17, 1))
	}
	if bg, _ := c.ZPixel(3, 4).Px.Bg(); bg != white {
		t.Errorf("the status line is %v", bg)
	}
}

func TestPlaySceneFlashesPerSecond(t *testing.T) {
	for _, calm := range []bool{false, true} {
		var last []float32
		var flashes []int
		frame := 0
		chainPlay(t, calm, func(_ *playScene, c *testContext) {
			var now []float32
			area := arenaRect(c.camera)
			for x, y := range area.Points() {
				bg := shaders.BgOf(c.canvas.ZPixel(x, y).Px)
				now = append(now, 0.3*bg.R+0.59*bg.G+0.11*bg.B)
			}
			num := 0
			for i := range last {
				if now[i]-last[i] > 0.2 {
					num++
				}
			}
			// A flash of the whole screen: most of it gets much brighter at once.
			if num > len(now)*6/10 {
				flashes = append(flashes, frame)
			}
			last = now
			frame++
		})
		most := 0
		for _, f := range flashes {
			most = max(most, len(slices.DeleteFunc(slices.Clone(flashes), func(o int) bool { return o < f || o >= f+gp.FPS })))
		}
		if most > 3 || calm && most > 0 || !calm && most == 0 {
			t.Errorf("calm %v: %d flashes in a second, at frames %v", calm, most, flashes)
		}
	}
}

// TestPlaySceneBossFallsIn checks the start of a boss fight, and that a message leaves the health visible.
func TestPlaySceneBossFallsIn(t *testing.T) {
	g := newTestGame(normalRules, 10)
	g.round.leg = legBoss
	s := newPlayScene(g, g.round.newWorld(1))
	c := newPlayContext(96, 32, s)
	bossDots := func() int {
		n := 0
		for x, y := range c.camera.Points() {
			if c.canvas.ZPixel(x, y).Z == bossZ {
				n++
			}
		}
		return n
	}
	c.wait(20)
	if n := bossDots(); n > 0 {
		t.Errorf("the boss is there before its shadow: %d characters", n)
	}
	c.skipIntro(s)
	c.wait(1)
	if bossDots() == 0 {
		t.Error("the boss is missing after the start")
	}
	s.isWaiting = true
	c.wait(1)
	c.wantText(t, "Press a key to continue")
	c.wantText(t, "Thornmaw █")
}

// TestPlayScenePauseLine checks that a line goes over the picture in a pause.
func TestPlayScenePauseLine(t *testing.T) {
	g := newTestGame(normalRules, 1)
	s := newPlayScene(g, g.round.newWorld(1))
	c := newPlayContext(96, 32, s)
	c.skipIntro(s)
	c.frame(gp.KeyLoP)
	c.wait(20)
	row := func(y int) float64 {
		sum := 0.0
		for x := range 96 {
			bg, _ := c.canvas.ZPixel(c.camera.X+x, c.camera.Y+y).Px.Bg()
			sum += float64(bg.R) + float64(bg.G) + float64(bg.B)
		}
		return sum
	}
	y := s.tick / 4 % arenaRect(c.camera).Height()
	before := row(y)
	c.wait(4)
	if after := row(y); after >= before {
		t.Errorf("row %d has the brightness %.0f with the line and %.0f without it", y, before, after)
	}
}
