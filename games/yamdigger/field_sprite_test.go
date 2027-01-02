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

// render returns the canvas with only the world.
func render(w *world, width, height int) *gp.Canvas {
	s := newFieldSprite()
	s.world = w
	ctx := &testContext{canvas: gp.NewCanvas(gp.MustDim(width, height), bgPx)}
	s.Render(ctx)
	return ctx.canvas
}

// wantArea compares a part of the canvas.
func wantArea(t *testing.T, c *gp.Canvas, x, y int, want ...string) {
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
			"▀▀▁▁▀▀▀▀ ▖▐▂▂▌        ▀▀",
			"▀▀▁▁▀▀  ▟▛▐▂▂▌        ▀▀",
			"▀▀ ▀▀▘                ▀▀",
			"▀▀ ▛▜                 ▀▀")
		wantArea(t, c, tt.x+30, tt.y, "▀▗▗▀", "▀▛▜▀") // In a wall, because the map has no gaps.
	}

	c := render(w, 100, 34)
	for _, tt := range []struct {
		name string
		x, y int
		want gp.Pixel
	}{
		{"brick", 2, 26, brickPixel(brickPx, 2, 26)},
		{"stone", 23, 26, stonePixel(23, 26, 0, false, false, shaders.RGB{})},
		{"lava", 14, 26, bgPx}, // The shader draws it.
		{"yam", 8, 27, gp.NewPixelBg('▟', yamLook['y'], gp.ColorBlack)},
		{"below the floor", 6, 27, bgPx},
		{"beside the head", 2, 28, bgPx},
		{"head", 3, 28, gp.NewPixelBg('▀', playerLook['h'], playerLook['d'])},
		{"body", 3, 29, gp.NewPixelBg('▛', playerLook['b'], gp.ColorBlack)},
	} {
		if got := c.ZPixel(tt.x, tt.y).Px; got != tt.want {
			t.Errorf("%s = %v, want %v", tt.name, got, tt.want)
		}
	}
}

// TestBricksAndStones checks that the player can tell bricks from stones everywhere.
func TestBricksAndStones(t *testing.T) {
	for x := range fieldW {
		for y := range fieldH {
			for row := range cellH {
				brick, stone := shaders.BgOf(brickPixel(brickPx, x, y)), shaders.BgOf(stonePixel(x, y, row, true, true, rimColor(1)))
				if brick.R < 2*brick.B || stone.R > 1.2*stone.B {
					t.Fatalf("(%d, %d): brick = %v, stone = %v", x, y, brick, stone)
				}
			}
		}
	}
}

// TestArtKeys checks that each picture has all its rows, columns and colors.
func TestArtKeys(t *testing.T) {
	arts := []art{
		standRightArt, standLeftArt, fallArt, shootRightArt, shootLeftArt,
		runRightArt[0], runRightArt[1], runLeftArt[0], runLeftArt[1], climbArt[0], climbArt[1],
	}
	check := func(a art, w int, looks ...artColors) {
		t.Helper()
		for y, row := range a.glyphs {
			runes := []rune(row)
			if len(runes) != w || len(a.fg[y]) != w || len(a.bg[y]) != w {
				t.Fatalf("%q has a wrong size: %q %q", a.glyphs, a.fg, a.bg)
			}
			for x, ch := range runes {
				for _, look := range looks {
					_, hasFg := look[a.fg[y][x]]
					_, hasBg := look[a.bg[y][x]]
					if ch != ' ' && !hasFg || !hasBg && a.bg[y][x] != '.' {
						t.Errorf("%q has no color at (%d, %d)", a.glyphs, x, y)
					}
				}
			}
		}
	}
	for _, a := range arts {
		check(a, actorW, playerLook, soulLook(soulColors[0]))
	}
	for _, a := range rebornArt {
		check(a, actorW, guardLook)
	}
	check(yamArt, cellW, yamLook)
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
	const closed, open = "▏▐▌▕", " ▞▚ "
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
	wantArea(t, ctx.canvas, 0, 0, "╭ EXIT ╮▀▀", "╰LOCKED╯▀▀") // Without a door.
	s.world.doorOpen = true
	ctx.wait(1)
	wantArea(t, ctx.canvas, 0, 0, "▀●▏▐▌▕●▀  EXIT  ▀", "▀●▏▐▌▕●▀ ◄◄◄◄◄◄ ▀")
	ctx.wantText(t, "▀ ◄◄◄◄◄◄ ▀")
	ctx.wait(unlockTime + slideTime)
	if line := canvasText(ctx.canvas)[0]; strings.Contains(line, "▐▌") {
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
		cut := func(line string) string { return string([]rune(line + strings.Repeat(" ", fieldW))[2:12]) }
		return [2]string{cut(lines[28]), cut(lines[29])}
	}
	for i, want := range [][2]string{
		{"  ▀▀▘     ", "  ▜▛▘     "}, // 1 column to the right.
		{"   ▀▀▘    ", "  ▗▛▜▖    "},
		{"    ▀▀▘   ", "   ▗▛▜▖   "},
		{"     ▀▀▘  ", "     ▜▛▘  "},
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
		"▀▀▐▂▂▌▀▀",
		"▀▀▐▀▀▌▀▀",
		"▀▀▐▛▀▘▀▀",
		"▀▀▐▂▂▌▀▀")
}

func TestLadderShades(t *testing.T) {
	w := newTestWorld(t, "[]", "[]", "PP")
	c := render(w, 100, 34)
	for y := 24; y < 28; y++ {
		for x, want := range []gp.Pixel{ladderPx, rungPx, rungPx, ladderRPx} {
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
		{"run right A", actor{px: 4, dir: dirRight}, poseRun, runRightArt[0]},
		{"run right B", actor{px: 6, dir: dirRight}, poseRun, runRightArt[1]},
		{"run left A", actor{px: 4, dir: dirLeft}, poseRun, runLeftArt[0]},
		{"run left B", actor{px: 6, dir: dirLeft}, poseRun, runLeftArt[1]},
		{"climb A", actor{px: 4, dir: dirUp}, poseClimb, climbArt[0]},
		{"climb B", actor{px: 4, py: 2, dir: dirDown}, poseClimb, climbArt[1]},
		{"fall", actor{px: 4, dir: dirDown, falling: true}, poseFall, fallArt},
		{"shoot right", actor{px: 4, last: dirRight}, poseShoot, shootRightArt},
		{"shoot left", actor{px: 4, last: dirLeft}, poseShoot, shootLeftArt},
		{"stand", actor{px: 4}, poseStand, standRightArt},
		{"stand left", actor{px: 4, last: dirLeft}, poseStand, standLeftArt},
		{"stand on a ladder", actor{px: 4, last: dirUp}, poseStand, climbArt[1]},
	} {
		if got := actorArt(&tt.a, tt.pose); got != tt.want {
			t.Errorf("%s = %q, want %q", tt.name, got.glyphs, tt.want.glyphs)
		}
	}
}

func TestRenderShot(t *testing.T) {
	w := newTestWorld(t, "PP  %")
	play(w, actShootRight, 2)
	wantArea(t, render(w, 100, 34), 2, 28, " ▀▀▂    ▁▁", " ▛▜▘    ▁▁")
	wants := [][2]string{{"██", "██"}, {"██", "██"}, {"▚▞", "▞▚"}, {"▚▞", "▞▚"}, {"  ", "  "}}
	for w.numHoles == 0 {
		w.tick(actNone)
	}
	for _, want := range wants {
		wantArea(t, render(w, 100, 34), 10, 28, want[:]...)
		w.tick(actNone)
	}
	for _, tt := range []struct {
		left uint16
		want [2]string
	}{
		{37, [2]string{"  ", "  "}},
		{36, [2]string{"  ", "▁▁"}},
		{25, [2]string{"  ", "▇▇"}},
		{24, [2]string{"  ", "██"}},
		{13, [2]string{"▇▇", "██"}},
		{12, [2]string{"▁▁", "▁▁"}},
		{1, [2]string{"▁▁", "▁▁"}},
	} {
		c := gp.NewCanvas(gp.MustDim(fieldW, cellH), bgPx)
		drawHole(c, hole{left: tt.left}, 0, 0, 0, 0, 0)
		wantArea(t, c, 0, 0, tt.want[:]...)
	}
}

func TestRenderGuards(t *testing.T) {
	w := newTestWorld(t, "GG  PP")
	g := &w.guards[0]
	body := func(want gp.Color) {
		t.Helper()
		if got, want := render(w, 100, 34).ZPixel(3, 29).Px, gp.NewPixelBg('▛', want, gp.ColorBlack); got != want {
			t.Errorf("body = %v, want %v", got, want)
		}
	}
	body(guardLook['b'])
	wantArea(t, render(w, 100, 34), 2, 28, " ▗▗ ", " ▛▜ ")
	g.hasYam = true
	body(thiefLook['b'])
	wantArea(t, render(w, 100, 34), 2, 28, "▄▗▗ ", " ▛▜ ")
	for reborn := rebornTicks; reborn > 0; reborn-- {
		g.reborn = reborn
		want := rebornArt[0].glyphs
		if reborn <= rebornLast {
			want = rebornArt[1].glyphs
		}
		wantArea(t, render(w, 100, 34), 2, 28, want[:]...)
	}
}
