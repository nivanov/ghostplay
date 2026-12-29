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

// render returns the canvas with only the world.
func render(w *world, width, height int) *ghostplay.Canvas {
	s := newFieldSprite()
	s.world = w
	ctx := &testContext{canvas: ghostplay.NewCanvas(ghostplay.MustDim(width, height), bgPx)}
	s.Render(ctx)
	return ctx.canvas
}

// wantArea compares a part of the canvas.
func wantArea(t *testing.T, c *ghostplay.Canvas, x, y int, want ...string) {
	t.Helper()
	lines := canvasText(c)
	for i := range want {
		line := []rune(lines[y+i] + strings.Repeat(" ", fieldW))
		if got := string(line[x : x+len([]rune(want[i]))]); got != want[i] {
			t.Errorf("(%d, %d) = %q, want %q", x, y+i, got, want[i])
		}
	}
}

func TestRenderCells(t *testing.T) {
	w := newTestWorld(t, "%#^$[]1234", "PP        ")
	for _, tt := range []struct{ width, height, x, y int }{{100, 34, 0, 0}, {120, 40, 10, 3}} {
		c := render(w, tt.width, tt.height)
		wantArea(t, c, tt.x, tt.y+26,
			"::_|::==  |--|~^^~~~^^::",
			"::|_::  ()|--|^~~~^^~^::",
			":: o-                 ::",
			":: |\\                 ::")
		wantArea(t, c, tt.x+30, tt.y, ":@-:", ":|\\:") // In a wall, because the map has no gaps.
	}

	c := render(w, 100, 34)
	for _, tt := range []struct {
		name string
		x, y int
		want ghostplay.Pixel
	}{
		{"brick", 2, 26, brickPx.WithChar('_')},
		{"solid", 0, 26, solidPx.WithChar(':')},
		{"lava", 14, 26, lavaPx.WithChar('~')},
		{"yam", 8, 27, yamPx.WithChar('(').WithBg(ghostplay.ColorBlack)},
		{"below the floor", 6, 27, bgPx},
		{"beside the head", 2, 28, bgPx},
		{"player", 3, 28, playerPx.WithChar('o').WithBg(ghostplay.ColorBlack)},
	} {
		if got := c.ZPixel(tt.x, tt.y).Px; got != tt.want {
			t.Errorf("%s = %v, want %v", tt.name, got, tt.want)
		}
	}
}

func TestDoorLook(t *testing.T) {
	text := func(frames int) string {
		var sb strings.Builder
		for x := range doorW {
			ch, _, _ := doorLook(x, 0, frames, 0)
			sb.WriteRune(ch)
		}
		return sb.String()
	}
	const closed, open = "=][=", ` /\ `
	for _, tt := range []struct {
		frames int
		want   string
	}{{1, closed}, {unlockTime, closed}, {unlockTime + slideTime, open}, {1000, open}} {
		if got := text(tt.frames); got != tt.want {
			t.Errorf("%d frames: %q, want %q", tt.frames, got, tt.want)
		}
	}
	if got := text(unlockTime + slideTime/2); got == closed || got == open {
		t.Errorf("%q in the middle of the animation", got)
	}
}

func TestDoorOnScreen(t *testing.T) {
	s, ctx := newTestScene(t)
	lockGuards(s.world)
	ctx.wait(second)
	wantArea(t, ctx.canvas, 0, 0, "╭ EXIT ╮::", "╰LOCKED╯::") // Without a door.
	s.world.doorOpen = true
	ctx.wait(1)
	wantArea(t, ctx.canvas, 0, 0, ":*=][=*:  EXIT  :", ":*=][=*: <<<<<< :")
	ctx.wantText(t, ": <<<<<< :")
	ctx.wait(unlockTime + slideTime)
	if line := canvasText(ctx.canvas)[0]; strings.Contains(line, "][") {
		t.Errorf("the door is still closed: %q", line)
	}
	s.startLevel()
	ctx.wait(second)
	ctx.wantText(t, "LOCKED")
}

// TestRenderBetweenCells checks actors on their way to the next cell.
func TestRenderBetweenCells(t *testing.T) {
	w := newTestWorld(t, "PP   ")
	rows := func() [2]string {
		lines := canvasText(render(w, 100, 34))
		return [2]string{lines[28][2:12], lines[29][2:12]}
	}
	for i, want := range [][2]string{
		{"  o-      ", "  |\\      "}, // 1 column to the right.
		{"   o/     ", "   />     "},
		{"    o/    ", "    />    "},
		{"     o-   ", "     |\\   "},
	} {
		in := actNone
		if i == 0 {
			in = actRight
		}
		w.tick(in)
		if got := rows(); got != want {
			t.Errorf("tick %d: %q, want %q", i+1, got, want)
		}
	}

	w = newTestWorld(t, "[]", "[]", "PP")
	w.cells[1][14], w.cells[2][14] = cellLadderL, cellLadderR
	play(w, actUp, 2)
	wantArea(t, render(w, 100, 34), 0, 26,
		"::|--|::",
		`::\o-|::`,
		`::||\|::`,
		"::|--|::")
}

func TestLadderShades(t *testing.T) {
	w := newTestWorld(t, "[]", "[]", "PP")
	c := render(w, 100, 34)
	for y := 24; y < 28; y++ {
		for x, want := range []ghostplay.Pixel{ladderPx, rungPx, rungPx, ladderRPx} {
			if got := c.ZPixel(2+x, y).Px; got.Fg != want.Fg {
				t.Errorf("(%d, %d) %c = %v, want %v", 2+x, y, got.Char, got.Fg, want.Fg)
			}
		}
	}
}

func TestRenderPoses(t *testing.T) {
	for _, tt := range []struct {
		name string
		a    actor
		pose pose
		want art
	}{
		{"run right A", actor{px: 4, dir: dirRight}, poseRun, art{" o/ ", " /> "}},
		{"run right B", actor{px: 6, dir: dirRight}, poseRun, art{" o- ", " |\\ "}},
		{"run left A", actor{px: 4, dir: dirLeft}, poseRun, art{" \\o ", " <\\ "}},
		{"run left B", actor{px: 6, dir: dirLeft}, poseRun, art{" -o ", " /| "}},
		{"climb A", actor{px: 4, dir: dirUp}, poseClimb, art{"\\o  ", " |\\ "}},
		{"climb B", actor{px: 4, py: 2, dir: dirDown}, poseClimb, art{" o/ ", "/|  "}},
		{"fall", actor{px: 4, dir: dirDown, falling: true}, poseFall, art{"\\o/ ", " || "}},
		{"shoot right", actor{px: 4, last: dirRight}, poseShoot, art{" o__", " |\\ "}},
		{"shoot left", actor{px: 4, last: dirLeft}, poseShoot, art{"__o ", " /| "}},
		{"stand", actor{px: 4}, poseStand, art{" o- ", " |\\ "}},
		{"stand left", actor{px: 4, last: dirLeft}, poseStand, art{" -o ", " /| "}},
		{"stand on a ladder", actor{px: 4, last: dirUp}, poseStand, art{" o/ ", "/|  "}},
	} {
		if got := actorArt(&tt.a, tt.pose); got != tt.want {
			t.Errorf("%s = %q, want %q", tt.name, got, tt.want)
		}
	}
}

func TestRenderShot(t *testing.T) {
	w := newTestWorld(t, "PP  %")
	play(w, actShootRight, 2)
	wantArea(t, render(w, 100, 34), 2, 28, " o_-    _|", " |\\     |_")
	wants := [][2]string{{"**", "**"}, {"**", "**"}, {"''", "''"}, {"''", "''"}, {"  ", "  "}}
	for w.numHoles == 0 {
		w.tick(actNone)
	}
	for _, want := range wants {
		wantArea(t, render(w, 100, 34), 10, 28, want[:]...)
		w.tick(actNone)
	}
	for _, tt := range []struct {
		left uint16
		want art
		px   ghostplay.Pixel
	}{
		{37, art{"", ""}, holePx},
		{36, art{"  ", ".."}, holePx},
		{25, art{"  ", ".."}, holePx},
		{24, art{"::", "::"}, holePx},
		{13, art{"::", "::"}, holePx},
		{12, art{"_|", "|_"}, dimBrickPx},
		{1, art{"_|", "|_"}, dimBrickPx},
	} {
		if got, px := holeLook(hole{left: tt.left}); got != tt.want || px != tt.px {
			t.Errorf("%d ticks left: %q %v, want %q %v", tt.left, got, px, tt.want, tt.px)
		}
	}
}

func TestRenderGuards(t *testing.T) {
	w := newTestWorld(t, "GG  PP")
	g := &w.guards[0]
	head := func(want ghostplay.Pixel) {
		t.Helper()
		if got := render(w, 100, 34).ZPixel(3, 28).Px; got != want.WithBg(ghostplay.ColorBlack) {
			t.Errorf("head = %v, want %v", got, want)
		}
	}
	head(guardPx.WithChar('@'))
	g.hasYam = true
	head(thiefPx.WithChar('%'))
	wantArea(t, render(w, 100, 34), 2, 28, " %- ", " |\\ ")
	if got, want := render(w, 100, 34).ZPixel(3, 29).Px, thiefPx.WithChar('|').WithBg(ghostplay.ColorBlack); got != want {
		t.Errorf("body with a yam = %v, want %v", got, want)
	}
	for reborn := rebornTicks; reborn > 0; reborn-- {
		g.reborn = reborn
		want := []string{"    ", " @  "}
		if reborn <= 2 {
			want = []string{" @  ", " |  "}
		}
		wantArea(t, render(w, 100, 34), 2, 28, want...)
	}
}
