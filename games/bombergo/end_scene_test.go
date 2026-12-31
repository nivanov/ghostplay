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

func openEnd(t *testing.T, scene gp.Scene) (*endScene, *testContext) {
	t.Helper()
	return scene.(*endScene), sceneContext(t, scene)
}

func TestGameOverScene(t *testing.T) {
	for _, tt := range []struct {
		name string
		keys []gp.KeyboardKey
		menu bool
	}{
		{"continue", []gp.KeyboardKey{gp.KeyEnter}, false},
		{"menu", []gp.KeyboardKey{gp.KeyRight, gp.KeyEnter}, true},
		{"back to continue", []gp.KeyboardKey{gp.KeyRight, gp.KeyLeft, gp.KeyEnter}, false},
		{"escape", []gp.KeyboardKey{gp.KeyEsc}, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			g := newTestGame(classicRules, 12)
			g.round.lives, g.round.score = 0, 500
			s, c := openEnd(t, g.next())
			for _, key := range []gp.KeyboardKey{gp.KeyEnter, gp.KeyEsc, gp.KeyRight} { // Still from the game.
				c.frame(key)
			}
			c.wait(endIgnore)
			if s.isGone || s.isMenu || c.next != "" {
				t.Fatalf("early keys: gone %v, menu %v, next %q", s.isGone, s.isMenu, c.next)
			}
			for _, want := range []string{"Score 500", "[ Continue ]", "Menu"} {
				c.wantText(t, want)
			}
			for _, key := range tt.keys {
				c.frame(key)
			}
			c.playUntil(t, 30, "the end of the fade", func() bool { return c.next != "" })
			switch {
			case !c.isDeleted:
				t.Error("the scene stays")
			case tt.menu:
				if c.next != titleID || g.round.lives != 0 {
					t.Errorf("switched to %q with %d lives", c.next, g.round.lives)
				}
			default:
				p, ok := c.nextScene.(*playScene)
				if !ok || p.world.stage != 12 || g.round.lives != classicRules.lives || g.round.score != 0 {
					t.Errorf("switched to %q: %d lives, %d points", c.next, g.round.lives, g.round.score)
				}
			}
		})
	}
}

func TestEndingScene(t *testing.T) {
	g := newTestGame(normalRules, numStages)
	g.round.leg, g.round.score = legEnding, 777
	s, c := openEnd(t, g.next())
	var seen [numWorlds + 1]bool
	lines := map[string]bool{}
	for range 40 * gp.FPS {
		c.wait(1)
		seen[s.view.look.world] = true
		text := c.screenText()
		for _, line := range endingText {
			if strings.Contains(text, line) {
				lines[line] = true
			}
		}
		if len(lines) == len(endingText) {
			break
		}
	}
	for world := 1; world <= numWorlds; world++ {
		if !seen[world] {
			t.Errorf("world %d doesn't pass by", world)
		}
	}
	for _, line := range endingText {
		if !lines[line] {
			t.Errorf("line not shown: %q", line)
		}
	}
	c.wantText(t, "Score 777")
	c.wantText(t, "Press ENTER for the menu")
	c.frame(gp.KeyRight) // There is nothing to choose.
	c.frame(gp.KeyEnter)
	c.playUntil(t, 30, "the title", func() bool { return c.next != "" })
	if c.next != titleID || !c.isDeleted {
		t.Errorf("switched to %q, deleted %v", c.next, c.isDeleted)
	}
}
