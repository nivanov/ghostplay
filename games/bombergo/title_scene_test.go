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

// openTitle shows the title screen in a terminal.
func openTitle(w, h int, s *titleScene) *testContext {
	s.OnActivate()
	c := newTestContext(w, h, s.BaseScene, s.objs...)
	c.wait(1)
	return c
}

func newTestTitle(first start) *titleScene {
	return newTitleScene(first, &audio{}, openSave(""), false)
}

// sceneContext returns a context for a scene to which the game has switched.
func sceneContext(t *testing.T, scene gp.Scene) *testContext {
	t.Helper()
	var c *testContext
	switch s := scene.(type) {
	case *playScene:
		c = newPlayContext(96, 32, s)
	case *cardScene:
		c = newTestContext(96, 32, s.BaseScene, &cardSprite{gp.NewCanvasSprite("card", s.draw, nil), s})
	case *endScene:
		c = newTestContext(96, 32, s.BaseScene, s.objs...)
		s.OnActivate()
	default:
		t.Fatalf("unknown scene %T", scene)
	}
	c.wait(1)
	return c
}

// follow plays the current scene until it has added the next one and switched to it.
func follow(t *testing.T, c *testContext) (gp.Scene, *testContext) {
	t.Helper()
	c.playUntil(t, 400, "a new scene", func() bool { return c.next != "" })
	if c.nextScene == nil || c.next != c.nextScene.ID() {
		t.Fatalf("switched to %q, added %v", c.next, c.nextScene)
	}
	return c.nextScene, sceneContext(t, c.nextScene)
}

func followPlay(t *testing.T, c *testContext, kind worldKind, stage int) (*playScene, *testContext) {
	t.Helper()
	scene, c := follow(t, c)
	s, ok := scene.(*playScene)
	if !ok || s.world.kind != kind || s.world.stage != stage {
		t.Fatalf("got %T, want a world of kind %d, stage %d", scene, kind, stage)
	}
	c.skipIntro(s)
	return s, c
}

func followCard(t *testing.T, c *testContext, want string) *testContext {
	t.Helper()
	scene, c := follow(t, c)
	card, ok := scene.(*cardScene)
	if !ok {
		t.Fatalf("got %T, want the card %q", scene, want)
	}
	c.wait(20)
	if !strings.Contains(card.sub, want) {
		t.Errorf("card %q, want %q", card.sub, want)
	}
	c.wantText(t, card.sub)
	c.frame(gp.KeySpace) // A key ends it.
	if !c.isDeleted {
		t.Error("a key doesn't end the card")
	}
	return c
}

// win lets the player win the try.
func win(c *testContext, s *playScene) {
	s.world.state = stateWon
	c.wait(1)
}

func TestScenesFromTitleToEnding(t *testing.T) {
	title := newTestTitle(start{rules: normalRules})
	tc := openTitle(96, 32, title)
	tc.wait(20)
	tc.frame(gp.KeyEnter)
	c := followCard(t, tc, "World 1")
	s, c := followPlay(t, c, kindStage, 1)
	g := title.game

	c.frame(gp.KeyLoR) // A death.
	s, c = followPlay(t, c, kindStage, 1)
	if g.round.lives != normalRules.lives-1 {
		t.Errorf("%d lives after a death", g.round.lives)
	}
	c.frame(gp.KeyLoP)
	c.wantText(t, "PAUSE")
	c.frame(gp.KeyEsc)
	c.playUntil(t, 30, "the title", func() bool { return c.next == titleID })

	tc.next = ""
	tc = openTitle(96, 32, title)
	if title.row != rowContinue {
		t.Fatalf("row %d, want Continue", title.row)
	}
	tc.wantText(t, "Stage 1, 4 lives")
	tc.frame(gp.KeyEnter)
	tc.playUntil(t, 30, "Continue", func() bool { return tc.next != "" })
	if tc.next != s.ID() {
		t.Fatalf("Continue switched to %q, want %q", tc.next, s.ID())
	}
	s.OnActivate()
	c.next = ""
	c.frame(gp.KeyLoC)

	g.round.stage = 5
	win(c, s)
	c = followCard(t, c, "Nothing can hurt you")
	s, c = followPlay(t, c, kindBonus, 5)
	win(c, s)
	c.wantText(t, "Bonus: 0 points")
	s, c = followPlay(t, c, kindStage, 6)

	g.round.stage = 10
	win(c, s)
	c = followCard(t, c, "Stay out of the red tiles")
	s, c = followPlay(t, c, kindBoss, 10)
	c.wantText(t, "Thornmaw")
	win(c, s)
	c = followCard(t, c, "Nothing can hurt you")
	s, c = followPlay(t, c, kindBonus, 10)

	win(c, s)
	c = followCard(t, c, "World 2")
	s, c = followPlay(t, c, kindStage, 11)
	g.round.lives = 1
	c.frame(gp.KeyLoR)
	scene, c := follow(t, c)
	over, ok := scene.(*endScene)
	if !ok || over.isWon {
		t.Fatalf("no game over, but %T", scene)
	}
	c.wait(endIgnore)
	c.wantText(t, "[ Continue ]")
	c.frame(gp.KeyEnter)
	s, c = followPlay(t, c, kindStage, 11)
	if g.round.lives != normalRules.lives || g.round.score != 0 {
		t.Errorf("after Continue: %d lives, %d points", g.round.lives, g.round.score)
	}

	g.round.stage = numStages
	win(c, s)
	c = followCard(t, c, "Stay out of the red tiles")
	s, c = followPlay(t, c, kindBoss, numStages)
	win(c, s)
	scene, c = follow(t, c)
	end, ok := scene.(*endScene)
	if !ok || !end.isWon {
		t.Fatalf("no ending, but %T", scene)
	}
	c.wait(endIgnore)
	c.frame(gp.KeyEnter)
	c.playUntil(t, 30, "the title", func() bool { return c.next == titleID })
	if !c.isDeleted || g.save.mode(normalRules).Game != nil {
		t.Errorf("after the ending: deleted %v, saved %+v", c.isDeleted, g.save.mode(normalRules).Game)
	}
}

func TestTitleMenu(t *testing.T) {
	s := newTestTitle(start{rules: normalRules})
	c := openTitle(96, 32, s)
	press := func(key gp.KeyboardKey, row int) {
		t.Helper()
		c.frame(key)
		if s.row != row {
			t.Errorf("key %v: row %d, want %d", key, s.row, row)
		}
	}
	if s.row != rowNew {
		t.Fatalf("row %d without a saved game", s.row)
	}
	press(gp.KeyUp, rowWorld) // Continue is skipped.
	press(gp.KeyDown, rowNew)
	press(gp.KeyLoS, rowMode)
	press(gp.KeyLoW, rowNew)
	press(gp.KeyDown, rowMode)
	press(gp.KeyRight, rowMode)
	if s.rules != classicRules {
		t.Error("the mode doesn't change")
	}
	c.wantText(t, "Classic: the rules of 1985")
	press(gp.KeyLoA, rowMode)
	press(gp.KeyDown, rowWorld)
	press(gp.KeyRight, rowWorld)
	if s.rules != normalRules || s.world != 1 {
		t.Errorf("%s, world %d; only world 1 was reached", s.rules.name, s.world)
	}

	p := startPowers()
	s.save.Normal.Worlds[1], s.save.Normal.Worlds[2] = &p, &p
	for _, want := range []int{3, 2, 1} {
		c.frame(gp.KeyLeft)
		if s.world != want {
			t.Errorf("world %d, want %d", s.world, want)
		}
	}
	c.frame(gp.KeyLeft)
	press(gp.KeyUp, rowMode)
	press(gp.KeyRight, rowMode)
	if s.world != 1 {
		t.Errorf("world %d in Classic, which has only reached world 1", s.world)
	}
	press(gp.KeyRight, rowMode)
	press(gp.KeyDown, rowWorld)
	c.frame(gp.KeyRight)
	c.frame(gp.KeyRight)
	c.wantText(t, "< 3 Frozen lab >")
	c.frame(gp.KeyEnter)
	c.playUntil(t, 30, "the game", func() bool { return c.next != "" })
	if r := s.game.round; r.stage != 21 || r.rules != normalRules {
		t.Errorf("started stage %d of %s", r.stage, r.rules.name)
	}
}

func TestTitleFitsSmallTerminal(t *testing.T) {
	for _, tt := range []struct {
		name string
		s    *titleScene
		want []string
	}{
		{"new", newTestTitle(start{rules: normalRules}), []string{"New game", "World"}},
		{"long values", newTestTitle(start{rules: normalRules}), []string{"Permafrost, 99 lives", "Best score 999999999   Sound off"}},
		{"stage flag", newTestTitle(start{normalRules, 50}), []string{"Stage 50, not saved", "The void"}},
		{"save error", newTestTitle(start{rules: classicRules}), []string{"The game can't be saved, see the log", "3 lives, no extras"}},
	} {
		switch tt.name {
		case "long values":
			tt.s.save.Normal.Best = maxScore
			tt.s.save.Normal.Game = &gameSave{Stage: 30, Boss: true, Lives: maxLives, Powers: startPowers()}
		case "save error":
			tt.s.save.err = fmt.Errorf("no space")
		}
		c := openTitle(96, 32, tt.s)
		c.wait(60)
		for _, k := range titleKeys {
			c.wantText(t, k[0])
			c.wantText(t, k[1])
		}
		for _, want := range append(tt.want, "Continue", "Mode", "Enter: start") {
			c.wantText(t, want)
		}
		if tt.s.logo.w > 96 {
			t.Errorf("the logo is %d wide", tt.s.logo.w)
		}
		if clip := tt.s.demo.sprite.clip; !c.camera.ContainsRect(clip) {
			t.Errorf("%s: the arena at %+v is cut", tt.name, clip)
		}
		if y := tt.s.demo.frame.YMax() + 2 + numRows + 2; y >= 32 {
			t.Errorf("%s: the menu ends in row %d", tt.name, y)
		}
	}
}

func TestTitleStageFlag(t *testing.T) {
	s := newTestTitle(start{normalRules, 12})
	c := openTitle(96, 32, s)
	for _, key := range []gp.KeyboardKey{gp.KeyDown, gp.KeyRight, gp.KeyDown, gp.KeyRight, gp.KeyUp, gp.KeyUp} {
		c.frame(key)
	}
	if s.rules != normalRules || s.world != 1 {
		t.Errorf("the flags are changed: %s, world %d", s.rules.name, s.world)
	}
	c.frame(gp.KeyEnter)
	p, c2 := followPlay(t, c, kindStage, 12)

	// The player wins and leaves before the next stage starts. Continue has to go on at stage 13.
	win(c2, p)
	c2.frame(gp.KeyEsc)
	c2.playUntil(t, 30, "the title", func() bool { return c2.next == titleID })
	c = openTitle(96, 32, s)
	c.wantText(t, "Stage 13")
	if s.row != rowContinue {
		t.Fatalf("row %d, want Continue", s.row)
	}
	if r := s.newRound(); r.stage != 13 {
		t.Errorf("Continue shows stage 13 and starts stage %d", r.stage)
	}
}

// The demo arena has the size that fits into the terminal. Every world has to be made at each size.
func TestTitleDemoArenaSizes(t *testing.T) {
	for _, size := range [][2]int{{96, 32}, {100, 35}, {120, 40}, {186, 50}, {220, 60}} {
		s := newTestTitle(start{rules: normalRules})
		s.screen = gp.NewRect(0, 0, gp.MustDim(size[0], size[1]))
		w, h, _ := s.layout()
		for world := 1; world <= numWorlds; world++ {
			done := make(chan struct{})
			go func() { // It would hang the game.
				for seed := range uint64(20) {
					newDemoWorld(world, w, h, seed)
				}
				close(done)
			}()
			select {
			case <-done:
			case <-time.After(time.Second / 4):
				t.Fatalf("%dx%d: newDemoWorld(%d, %d, %d) doesn't return", size[0], size[1], world, w, h) // Only 1 goroutine is left behind.
			}
		}
	}
}

func TestTitleDemoChangesWorld(t *testing.T) {
	for _, tt := range []struct {
		name  string
		death int // The demo player dies after this many frames, or never with 0.
	}{{"alive", 0}, {"dying", demoTime / 3}} {
		s := newTestTitle(start{rules: normalRules})
		c := openTitle(186, 50, s) // Smaller terminals hang, see TestTitleDemoArenaSizes.
		var changes []int
		world := s.demo.look.world
		// Without drawing, which would make this slow.
		for i := 1; i <= 3*demoTime+100; i++ {
			s.demo.world.powers.Mystery = mysteryTicks // Nothing kills them by chance.
			if tt.death > 0 && i%tt.death == 0 {
				s.demo.world.state = stateDied
			}
			c.now = c.now.Add(gp.FrameTime)
			s.step(c)
			if w := s.demo.look.world; w != world {
				world, changes = w, append(changes, i)
			}
		}
		// A death starts the arena again. That must not keep the world for longer.
		if len(changes) != 3 || changes[0] > demoTime+10 {
			t.Errorf("%s: the world changed at frames %v, want every %d", tt.name, changes, demoTime)
		}
	}
}
