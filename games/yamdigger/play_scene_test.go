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
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/nivanov/ghostplay"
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

// testContext plays a scene without an engine, one frame at a time.
type testContext struct {
	ghostplay.SceneObjectContext
	dim    ghostplay.Dim
	objs   []ghostplay.SceneObject // In the order of the z-indexes.
	added  []ghostplay.SceneObject // From AddObject.
	next   string                  // Where the game switched to.
	canvas *ghostplay.Canvas
	owner  ghostplay.SceneObject
	key    ghostplay.KeyboardKey // KeyUnknown if no key is pressed.
	frames int64
	now    time.Time
}

func newTestContext(w, h int, objs ...ghostplay.SceneObject) *testContext {
	return &testContext{dim: ghostplay.MustDim(w, h), objs: objs, now: time.Now()}
}

func (c *testContext) Canvas() *ghostplay.Canvas           { return c.canvas }
func (c *testContext) CameraFrame() ghostplay.Rect         { return c.canvas.Rect() }
func (c *testContext) Frame() int64                        { return c.frames }
func (c *testContext) FrameStart() time.Time               { return c.now }
func (c *testContext) IsVisible() bool                     { return c.owner.IsVisible() }
func (c *testContext) AddObject(obj ghostplay.SceneObject) { c.added = append(c.added, obj) }
func (c *testContext) AddScene(ghostplay.Scene)            {}
func (c *testContext) DeleteScene(string)                  {}
func (c *testContext) SwitchScene(id string)               { c.next = id }
func (c *testContext) DeleteAndSwitchScene(id string)      { c.next = id }
func (c *testContext) DeleteObject(id string) {
	c.added = slices.DeleteFunc(c.added, func(o ghostplay.SceneObject) bool { return o.ID() == id })
}
func (c *testContext) KeyboardEvent() (ghostplay.KeyboardEvent, bool) {
	return ghostplay.KeyboardEvent{Key: c.key}, c.key != ghostplay.KeyUnknown
}

// frame plays one frame with a key.
func (c *testContext) frame(key ghostplay.KeyboardKey) {
	c.key = key
	c.frames++
	c.now = c.now.Add(ghostplay.FrameTime)
	c.canvas = ghostplay.NewCanvas(c.dim, bgPx)
	objs := slices.Concat(c.objs, c.added)
	for _, o := range objs {
		c.owner = o
		o.Update(c)
	}
	for _, o := range objs {
		if c.owner = o; o.IsVisible() {
			o.Render(c)
		}
	}
	for _, o := range objs {
		c.owner = o
		for _, sh := range o.Shaders() {
			sh.Render(c, o.Rect(), true)
		}
	}
}

// wait plays frames without a key.
func (c *testContext) wait(frames int) {
	for range frames {
		c.frame(ghostplay.KeyUnknown)
	}
}

func canvasText(c *ghostplay.Canvas) []string {
	var lines []string
	for y := range c.Height() {
		var sb strings.Builder
		for x := range c.Width() {
			sb.WriteRune(c.ZPixel(x, y).Px.Char)
		}
		lines = append(lines, strings.TrimRight(sb.String(), " "))
	}
	return lines
}

func (c *testContext) wantText(t *testing.T, want string) {
	t.Helper()
	if text := strings.Join(canvasText(c.canvas), "\n"); !strings.Contains(text, want) {
		t.Errorf("%q is not on the screen:\n%s", want, text)
	}
}

// newTestScene returns a scene that starts with the first LAND map.
func newTestScene(t *testing.T) (*playScene, *testContext) {
	t.Helper()
	levels, err := embeddedLevels()
	if err != nil {
		t.Fatal(err)
	}
	return newTestSceneOf(t, levels[numWarmups:], fieldW, fieldH+hudH)
}

func newTestSceneOf(t *testing.T, levels []*level, w, h int) (*playScene, *testContext) {
	t.Helper()
	s := newPlayScene(levels, 0, silentAudio(t))
	t.Cleanup(s.OnDeactivate)
	return s, newTestContext(w, h, s.control, s.field, s.end, s.sparks, s.shaders, s.pauseDlg, s.endDlg)
}

const (
	second     = ghostplay.FPS
	deathTicks = second + 3 // Frames for the fade after a death, and a new level.
)

func TestSceneTicks(t *testing.T) {
	s, ctx := newTestScene(t)
	ctx.wait(second)
	ctx.frame(ghostplay.KeyLoC)
	ctx.frame(ghostplay.KeyLoR)
	if s.world.ticks != 0 || s.phase != phaseReady || s.round.lives != startLives {
		t.Fatalf("ticks = %d, phase = %d, lives = %d before the first key", s.world.ticks, s.phase, s.round.lives)
	}
	ctx.wantText(t, "Level 1: press a direction or shooting key to start")
	ctx.frame(ghostplay.KeyUp)
	ctx.wait(second)
	if n := s.world.ticks; n < 17 || n > 19 {
		t.Errorf("%d ticks in a second, want 18", n)
	}
	if s.world.player.py >= playerStartY*cellH {
		t.Error("the key should be kept until the tick")
	}

	ctx.frame(ghostplay.KeyLoP)
	n := s.world.ticks
	ctx.frame(ghostplay.KeyDown)
	ctx.wait(second)
	if s.world.ticks != n || len(s.keys) != 0 {
		t.Error("the world moves or takes keys during the pause")
	}
	ctx.wantText(t, "PAUSE")
	ctx.frame(ghostplay.KeyUpP)
	ctx.wait(second)
	if s.world.ticks == n || s.pauseDlg.IsVisible() {
		t.Error("the game should go on after the pause")
	}
}

func TestSceneSpeeds(t *testing.T) {
	s, ctx := newTestScene(t)
	lockGuards(s.world)
	ctx.frame(ghostplay.KeyMinus)
	ctx.frame(ghostplay.KeyMinus)
	ctx.frame(ghostplay.KeyMinus)
	ctx.frame(ghostplay.KeyComma) // The player stays in place.
	for i, want := range speeds {
		if s.speed != i {
			t.Fatalf("speed = %d, want %d", s.speed, i)
		}
		n := s.world.ticks
		ctx.wait(second)
		if got := s.world.ticks - n; got < want-1 || got > want+1 {
			t.Errorf("speed %d: %d ticks in a second, want %d", i, got, want)
		}
		ctx.frame(ghostplay.KeyPlus)
	}
}

func TestSceneRunsOneTickAfterSlowFrame(t *testing.T) {
	s, ctx := newTestScene(t)
	ctx.frame(ghostplay.KeyRight)
	ctx.wait(5)
	n := s.world.ticks
	ctx.now = ctx.now.Add(5 * time.Second)
	ctx.wait(1)
	if got := s.world.ticks - n; got != 1 {
		t.Errorf("%d ticks in a slow frame, want 1", got)
	}
}

func TestSceneKeepsKeys(t *testing.T) {
	s, _ := newTestScene(t)
	for _, k := range []ghostplay.KeyboardKey{ghostplay.KeyLoX, ghostplay.KeyLoX, ghostplay.KeyUp, ghostplay.KeyLeft} {
		s.press(k)
	}
	if want := []action{actShootRight, actLeft}; !slices.Equal(s.keys, want) {
		t.Errorf("keys = %v, want %v", s.keys, want)
	}
}

func TestSceneGiveUp(t *testing.T) {
	s, ctx := newTestScene(t)
	for want := startLives - 1; want >= 0; want-- {
		ctx.frame(ghostplay.KeyRight)
		ctx.wait(5)
		ctx.frame(ghostplay.KeyLoP)
		n := s.world.ticks
		ctx.frame(ghostplay.KeyLoR)
		if !s.field.hidePlayer || len(s.fx.waves) == 0 {
			t.Error("the player should explode")
		}
		frames := 0
		for s.phase == phaseDying {
			ctx.wait(1)
			frames++
		}
		if frames < 26 || frames > 28 || !s.sparks.HasLiveParticles() {
			t.Errorf("the death takes %d frames, want 27 with particles", frames)
		}
		if s.round.lives != want || s.world.ticks != n || s.pauseDlg.IsVisible() {
			t.Fatalf("lives = %d, want %d; ticks = %d, want %d", s.round.lives, want, s.world.ticks, n)
		}
		ctx.wait(deathTicks)
		if want > 0 && (s.world.ticks != 0 || s.phase != phaseReady) {
			t.Fatalf("ticks = %d, phase = %d after a restart", s.world.ticks, s.phase)
		}
		if want > 0 && s.field.hidePlayer {
			t.Error("the player should be back")
		}
	}
	ctx.wantText(t, "GAME OVER")
	ctx.frame(ghostplay.KeyLoP)
	if s.paused {
		t.Error("a finished game can't be paused")
	}
	ctx.frame(ghostplay.KeySpace)
	ctx.wait(second)
	if ctx.next != "title" {
		t.Errorf("next scene = %q, want title", ctx.next)
	}
}

func TestSceneSkipLevel(t *testing.T) {
	for name, keys := range map[string][]ghostplay.KeyboardKey{
		"ready":   nil,
		"playing": {ghostplay.KeyRight},
		"paused":  {ghostplay.KeyRight, ghostplay.KeyLoP},
	} {
		t.Run(name, func(t *testing.T) {
			s, ctx := newTestScene(t)
			ctx.wait(second)
			for _, k := range keys {
				ctx.frame(k)
			}
			s.round.levelScore, s.round.score = 4000, 5000
			ctx.frame(ghostplay.KeyLoN)
			ctx.wait(second / 3) // Until the terminal repeats the key.
			for range 3 * second {
				ctx.frame(ghostplay.KeyLoN)
			}
			want := round{level: 1, lives: startLives, score: 4000 - skipCost, levelScore: 4000 - skipCost}
			if s.round != want || s.number != 2 || s.phase != phaseReady || s.paused {
				t.Fatalf("round = %+v, want %+v; number = %d, phase = %d, paused = %t",
					s.round, want, s.number, s.phase, s.paused)
			}
			ctx.wantText(t, "Level 2: press")
			ctx.wait(second)
			ctx.frame(ghostplay.KeyUpN)
			ctx.wait(second)
			if s.number != 3 {
				t.Errorf("number = %d after a second press, want 3", s.number)
			}
		})
	}
}

func TestSceneSkipLastLevel(t *testing.T) {
	levels, err := embeddedLevels()
	if err != nil {
		t.Fatal(err)
	}
	s, ctx := newTestSceneOf(t, levels[:1], fieldW, fieldH+hudH)
	s.round.score = 5000
	ctx.frame(ghostplay.KeyRight)
	ctx.frame(ghostplay.KeyLoN)
	if s.phase != phasePlay || s.round.score != 5000 {
		t.Errorf("phase = %d, score = %d", s.phase, s.round.score)
	}
}

func TestSceneSpaceLeaves(t *testing.T) {
	for name, prepare := range map[string]func(s *playScene, ctx *testContext){
		"ready":   func(*playScene, *testContext) {},
		"playing": func(_ *playScene, ctx *testContext) { ctx.frame(ghostplay.KeyRight); ctx.wait(5) },
		"paused":  func(_ *playScene, ctx *testContext) { ctx.frame(ghostplay.KeyRight); ctx.frame(ghostplay.KeyLoP) },
		"dying":   func(_ *playScene, ctx *testContext) { ctx.frame(ghostplay.KeyRight); ctx.frame(ghostplay.KeyLoR) },
		"fading": func(s *playScene, ctx *testContext) {
			ctx.frame(ghostplay.KeyRight)
			ctx.frame(ghostplay.KeyLoR)
			for s.phase != phaseFading {
				ctx.wait(1)
			}
			ctx.wait(3)
		},
	} {
		t.Run(name, func(t *testing.T) {
			s, ctx := newTestScene(t)
			ctx.wait(second)
			prepare(s, ctx)
			for range second { // Held down.
				ctx.frame(ghostplay.KeySpace)
			}
			if ctx.next != "title" {
				t.Errorf("next scene = %q, want title", ctx.next)
			}
		})
	}
}

func TestSceneContinue(t *testing.T) {
	leave := func(s *playScene, ctx *testContext) {
		ctx.frame(ghostplay.KeySpace)
		ctx.wait(second)
		s.OnDeactivate()
		s.OnActivate()
		ctx.wait(second)
	}
	for name, keys := range map[string][]ghostplay.KeyboardKey{
		"playing": {},
		"paused":  {ghostplay.KeyLoP},
	} {
		t.Run(name, func(t *testing.T) {
			s, ctx := newTestScene(t)
			ctx.frame(ghostplay.KeyRight)
			ctx.wantText(t, "Space - Menu")
			ctx.wait(second)
			for _, k := range keys {
				ctx.frame(k)
			}
			w, n := s.world, s.world.ticks
			s.round.score = 1234
			leave(s, ctx)
			if s.world != w || w.ticks != n || s.round.score != 1234 || s.paused || s.phase != phaseReady {
				t.Fatalf("ticks = %d, want %d; score = %d, paused = %t, phase = %d",
					w.ticks, n, s.round.score, s.paused, s.phase)
			}
			ctx.wantText(t, "Level 1: press a direction or shooting key to continue")
			ctx.frame(ghostplay.KeyLeft)
			ctx.wait(5)
			if w.ticks == n {
				t.Error("the world should move again")
			}
			leave(s, ctx) // A second time.
			ctx.frame(ghostplay.KeyLoR)
			if s.phase != phaseDying {
				t.Error("the player should be able to give up a continued level")
			}
		})
	}
	t.Run("dying", func(t *testing.T) {
		s, ctx := newTestScene(t)
		ctx.frame(ghostplay.KeyRight)
		ctx.wait(second)
		ctx.frame(ghostplay.KeyLoR)
		leave(s, ctx)
		if s.world.ticks != 0 || s.phase != phaseReady || s.round.lives != startLives-1 {
			t.Errorf("ticks = %d, phase = %d, lives = %d", s.world.ticks, s.phase, s.round.lives)
		}
	})
	t.Run("skipping", func(t *testing.T) {
		s, ctx := newTestScene(t)
		ctx.wait(second)
		ctx.frame(ghostplay.KeyLoN)
		ctx.wait(3)
		leave(s, ctx)
		if s.number != 2 || s.phase != phaseReady {
			t.Errorf("number = %d, phase = %d, want level 2", s.number, s.phase)
		}
	})
}

func TestTitleContinue(t *testing.T) {
	levels, err := embeddedLevels()
	if err != nil {
		t.Fatal(err)
	}
	s := newTitleScene(levels, 0, silentAudio(t))
	ctx := newTestContext(fieldW, fieldH+hudH, s.screen, s.sparks, s.shaders)
	// start returns the game that is played after the title screen with the given prompt.
	start := func(isNewGame bool, prompt string) *playScene {
		t.Helper()
		s.OnActivate()
		ctx.next = ""
		ctx.wait(second + 1)
		ctx.wantText(t, prompt)
		s.start(isNewGame)
		ctx.wait(second)
		if ctx.next != "play" {
			t.Fatalf("next scene = %q, want play", ctx.next)
		}
		return s.game
	}
	const first, again = "Press ENTER to start", "Press ENTER to continue the game or N to start a new one"
	game := start(false, first)
	if start(false, again) != game {
		t.Error("the game should be continued")
	}
	next := start(true, again)
	if next == game {
		t.Error("a new game should start")
	}
	next.round.lives = 0
	if start(false, first) == next {
		t.Error("a new game should start after a loss")
	}
}

// lockGuards keeps the guards at their start for a long time.
func lockGuards(w *world) {
	for i := range w.guards {
		w.guards[i].reborn = 1000
	}
}

// winLevel takes the last yam of a level, which is below the door, and climbs out.
func winLevel(t *testing.T, s *playScene, ctx *testContext) {
	t.Helper()
	ctx.wait(second) // Until the whole level is visible.
	w := s.world
	lockGuards(w)
	x := w.doorX
	for y := 1; y <= 3; y++ {
		w.cells[x][y], w.cells[x+1][y] = cellLadderL, cellLadderR
	}
	w.cells[x][3] = cellYam
	w.cells[x][4], w.cells[x+1][4] = cellSolid, cellSolid
	w.yamsLeft = 1
	w.player.actor = newActor(x, 3)
	ctx.frame(ghostplay.KeyLoX)
	ctx.wait(2)
	if !w.doorOpen || len(ctx.added) != 1 {
		t.Fatalf("doorOpen = %t, %d bubbles", w.doorOpen, len(ctx.added))
	}
	ctx.wantText(t, "+250")
	w.cells[x][3] = cellLadderL // The yam was in the place of this half.
	ctx.frame(ghostplay.KeyLoW)
	for range 10 * second {
		if s.phase != phasePlay {
			return
		}
		ctx.wait(1)
	}
	t.Fatal("the level isn't complete")
}

func TestSceneWin(t *testing.T) {
	levels, err := embeddedLevels()
	if err != nil {
		t.Fatal(err)
	}
	s, ctx := newTestSceneOf(t, levels[:2], 120, 40)
	for i := range 2 {
		winLevel(t, s, ctx)
		ctx.wantText(t, fmt.Sprintf("Level  %d/2", i+1)) // Also during the fade.
		ctx.wait(second)
	}
	if s.round.score != 2*(250+1500) || s.round.lives != startLives+2 {
		t.Errorf("score = %d, lives = %d", s.round.score, s.round.lives)
	}
	ctx.wantText(t, "YOU WIN!")
	ctx.wantText(t, "Score      003500")
	ctx.wantText(t, "Level      2 of 2")
}

func TestTitleScene(t *testing.T) {
	levels, err := embeddedLevels()
	if err != nil {
		t.Fatal(err)
	}
	for _, dim := range [][2]int{{100, 34}, {161, 51}} {
		s := newTitleScene(levels, 0, silentAudio(t))
		ctx := newTestContext(dim[0], dim[1], s.screen, s.sparks, s.shaders)
		s.OnActivate()
		ctx.wait(second + 1)
		ctx.wantText(t, "Maps from LAND, 1986")
		ctx.wantText(t, "Press ENTER to start")
		if !s.snd.intro.IsPlaying() {
			t.Error("the music should play")
		}
		s.toggleAudio()
		ctx.wait(1)
		ctx.wantText(t, "Sound off")
		if s.snd.intro.IsPlaying() {
			t.Error("Ctrl-A should stop the music")
		}
		s.toggleAudio()
		if !s.snd.intro.IsPlaying() {
			t.Error("Ctrl-A should start the music again")
		}
		s.fadeOut.Start()
		ctx.wait(second)
		if ctx.next != "play" {
			t.Errorf("next scene = %q, want play", ctx.next)
		}
		s.OnDeactivate()
	}
}

func TestStatusLineIsCentered(t *testing.T) {
	levels, err := embeddedLevels()
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range []int{fieldW, fieldW + 20} {
		s, ctx := newTestSceneOf(t, levels, w, fieldH+hudH)
		check := func(first, last string) {
			t.Helper()
			ctx.wait(1)
			lines := canvasText(ctx.canvas)
			line := lines[len(lines)-1]
			text := strings.TrimLeft(line, " ")
			left := len(line) - len(text)
			if right := w - len(line); right < left || right > left+1 {
				t.Errorf("width %d: %d columns to the left and %d to the right of %q", w, left, right, text)
			}
			if !strings.HasPrefix(text, first) || !strings.HasSuffix(text, last) {
				t.Errorf("width %d: the status line is %q", w, text)
			}
		}
		s.snd.on = true
		check("Score ", "Space - Menu")
		s.snd.on = false
		check("Score ", "Sound off")
	}
}
