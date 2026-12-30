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

// newSpriteTest returns a sprite for a small world. The context shows the area inside of the steel wall.
func newSpriteTest(t *testing.T, rows ...string) (*caveSprite, *testContext) {
	t.Helper()
	s := newCaveSprite(newTestWorld(t, rows...), newSkin(testSets(t)[0].scheme(1)))
	c := newTestContext(80, 24, gp.NewScene("test", s.world.cave.sceneDim(), bgPx, s), s)
	return s, c
}

// wantCells checks the text of the first cells inside of the steel wall.
func wantCells(t *testing.T, c *testContext, name string, want ...string) {
	t.Helper()
	c.wait(1)
	var got []string
	for y := range want {
		var sb strings.Builder
		for x := range []rune(want[y]) {
			sb.WriteRune(c.canvas.ZPixel(cellW+x, cellH+y).Px.Char)
		}
		got = append(got, sb.String())
	}
	if !slices.Equal(got, want) {
		t.Errorf("%s:\n%s\nwant:\n%s", name, strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func TestDrawCells(t *testing.T) {
	_, c := newSpriteTest(t, "rdwMxWX")
	wantCells(t, c, "elements",
		`/""\/==\_|___|___|__o o o o `,
		`\__/\==/__|___|___|_ o o o o`)
}

func TestDrawBetweenTicks(t *testing.T) {
	s, c := newSpriteTest(t, "pwr ", " w  ", " wW ")
	s.world.tick(action{dir: dirDown})
	s.afterTick()
	s.progress = 0
	wantCells(t, c, "start",
		`▘▀▀*_|__/""\    `,
		` ▙▜ __|_\_,/    `,
		`    _|__        `)
	s.progress = 0.5
	wantCells(t, c, "in the middle",
		`    _|__        `,
		`▖▀▀*__|_/""\    `,
		` ▛▟ _|__\,_/    `)
	s.progress = 1
	wantCells(t, c, "end",
		`    _|__        `,
		`    __|_        `,
		` ▀▀*_|__/""\    `,
		` ▛▜ __|_\__/    `)
}

func TestDrawDigging(t *testing.T) {
	s, c := newSpriteTest(t, "p.w")
	s.world.tick(action{dir: dirRight})
	s.afterTick()
	s.progress = 0.5
	c.wait(1)
	row := func() string { return string([]rune(c.lines()[2])[cellW : 3*cellW]) }
	if got := row(); !strings.HasPrefix(got, "   ▀▀*") || strings.TrimSpace(got[len("   ▀▀*"):]) == "" {
		t.Errorf("%q in the middle of the step, want the player with dirt ahead", got)
	}
	s.progress = 1
	c.wait(1)
	if got := row(); got != "     ▀▀*" {
		t.Errorf("%q at the end of the step", got)
	}
}

func TestDrawPush(t *testing.T) {
	s, c := newSpriteTest(t, "pr  w", ".....")
	for !s.world.hasPushed() {
		s.world.tick(action{dir: dirRight})
	}
	s.afterTick()
	s.progress = 0.5
	c.wait(1)
	if got := string([]rune(c.lines()[2])[cellW : 4*cellW]); !strings.HasPrefix(got, `   ▀▀*/`) {
		t.Errorf("%q, want the player and the boulder side by side", got)
	}
}

func TestPlayerLooks(t *testing.T) {
	s, _ := newSpriteTest(t, " pw")
	if a := s.playerArt(); a != standArt {
		t.Errorf("the player stands like %q", a)
	}
	s.world.tick(action{dir: dirLeft, isSnap: true})
	s.afterTick()
	if a := s.playerArt(); a != snapArt.mirrored() {
		t.Errorf("a snap to the left looks like %q", a)
	}
	s.world.tick(action{})
	s.afterTick()
	if a := s.playerArt(); a != standArt.mirrored() {
		t.Errorf("the player looks like %q after it, want the same direction", a)
	}
	s.idle = 99
	if a := s.playerArt(); a != blinkArt.mirrored() {
		t.Errorf("no blink: %q", a)
	}
	s.idle = numIdleTicks + 6
	if a := s.playerArt(); a != tapArt.mirrored() {
		t.Errorf("no tap with the foot: %q", a)
	}
	if a := (art{`/<(a`, `\>)b`}).mirrored(); a != (art{`a)>\`, `b(</`}) {
		t.Errorf("mirrored = %q", a)
	}
}

// TestShapes checks that all elements can be told apart without colors.
func TestShapes(t *testing.T) {
	k := newSkin(testSets(t)[0].scheme(0))
	seen := map[string]element{}
	for e := range numElements {
		if e.isExplosion() || e.isDiamondBirth() || e.isBirth() {
			continue
		}
		var sb strings.Builder
		tl := k.tileOf(e, 3, 3, 0, 0)
		for _, row := range tl {
			for _, px := range row {
				ch := px.Char
				if px.IsXRay() {
					ch = ' '
				}
				sb.WriteRune(ch)
			}
		}
		if e == elPlayer {
			continue // It is drawn in another way.
		}
		// These look the same, because that is a part of the game or they only differ in how they move.
		as := e
		switch {
		case e == elMagicWall || e == elExpandingWall:
			as = elWall
		case e == elExitClosed:
			as = elSteel
		case e == elInbox:
			continue // It flashes.
		case e == elBoulderFalling || e == elDiamondFalling:
			as--
		case e.isFirefly():
			as = elFirefly
		case e.isButterfly():
			as = elButterfly
		}
		if other, ok := seen[sb.String()]; ok && other != as {
			t.Errorf("elements %d and %d look the same: %q", other, e, sb.String())
		}
		seen[sb.String()] = as
	}
}
