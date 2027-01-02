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
	"unicode/utf8"

	gp "github.com/nivanov/ghostplay"
	"github.com/nivanov/ghostplay/internal/ansi"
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

// The writer of the engine is private (terminal.go), so frameWriter counts the
// bytes of a frame with the same rules as terminal.render: only characters that
// changed are written, the cursor position is left out only directly after a
// printable ASCII character, and a color only if it is the same as the last one.
// The sequences are those of the engine. If render changes, this has to change.
type frameWriter struct{ last []gp.Pixel }

func (f *frameWriter) frame(c *gp.Canvas, w, h int) int {
	redraw := f.last == nil
	if redraw {
		f.last = make([]gp.Pixel, w*h)
	}
	n := len(ansi.SyncOutputOn) + len(ansi.CursorHide)
	var prev gp.Pixel
	drawn, known, nextX, nextY := false, false, 0, 0
	for y := range h {
		for x := range w {
			px := c.ZPixel(x, y).Px
			if !redraw && px == f.last[y*w+x] {
				continue
			}
			narrow := px.Char >= ' ' && px.Char <= '~'
			if !narrow || !known || x != nextX || y != nextY {
				n += len(ansi.CursorPos(x, y))
			}
			bg, hasBg := px.Bg()
			prevBg, prevHasBg := prev.Bg()
			if !drawn {
				n += len(ansi.ResetAll)
			}
			if !drawn || px.Fg != prev.Fg {
				n += len(px.Fg.FgANSI())
			}
			if hasBg && (!drawn || !prevHasBg || bg != prevBg) {
				n += len(bg.BgANSI())
			} else if !hasBg && drawn && prevHasBg {
				n += len(ansi.ResetBg)
			}
			n += utf8.RuneLen(px.Char)
			f.last[y*w+x] = px
			prev, drawn = px, true
			nextX, nextY, known = x+1, y, narrow
		}
	}
	if !drawn {
		return n - len(ansi.SyncOutputOn)
	}
	return n + len(ansi.SyncOutputOff)
}

// runLevel is a long flat level of a world with blocks, chimes, platforms and
// enemies, but nothing that stops a run.
func runLevel(t testing.TB, world int, kind string) *level {
	t.Helper()
	all := make([]string, rows)
	const width = 120
	for r := range all {
		line := []byte(strings.Repeat(" ", width))
		for c := range width {
			switch {
			case r >= 11:
				line[c] = '#'
			case r == 7 && c%11 < 5 && c > 6:
				line[c] = "BB?BP"[c%11]
			case r == 3 && c%17 < 4 && c > 6:
				line[c] = "B=oo"[c%17]
			case r == 5 && c%9 == 3:
				line[c] = 'o'
			case r == 10 && c%13 == 12:
				line[c] = 'c'
			}
		}
		if r == 10 {
			line[2], line[width-3] = '@', '|'
		}
		all[r] = string(line)
	}
	data := "name: Run\nkind: " + kind + "\ntime: 400\nworld: " + string(rune('0'+world)) +
		"\n\nmap:\n" + strings.Join(all, "\n") + "\n"
	lv, err := parseLevel("levels/run.txt", data)
	if err != nil {
		t.Fatal(err)
	}
	return lv
}

// runContext returns a context that plays a level with a run to the right that
// has reached full speed.
func runContext(t testing.TB, lv *level, w, h int) *testContext {
	t.Helper()
	g := sceneGame(t, "")
	g.load = func(stage) (*level, error) { return lv, nil }
	g.exists = func(stage) bool { return true }
	g.begin(1, stage{1, 1})
	c := newContext(t, g, w, h)
	c.cur = g.play.screen
	c.waitFor("play", c.playing)
	g.play.w.p.comet = 1 << 30 // Enemies don't stop the run.
	c.kb = fakeKeys{releases: true, down: []gp.KeyboardKey{gp.KeyRight, gp.KeyLoX}}
	c.wait(40)
	return c
}

const measured = 120 // Frames.

func median(c *testContext, w, h int) int {
	var out frameWriter
	c.wait(1)
	out.frame(c.canvas, w, h)
	n := make([]int, measured)
	for i := range n {
		c.wait(1)
		n[i] = out.frame(c.canvas, w, h)
	}
	slices.Sort(n)
	return n[measured/2]
}

func TestBytesPerFrame(t *testing.T) {
	if gp.Uses8BitColors() {
		t.Skip("the limits are for 24-bit colors")
	}
	sizes := []struct{ w, h, limit int }{{96, 41, 60_000}, {200, 60, 120_000}}
	for _, size := range sizes {
		for world := 1; world <= numWorlds; world++ {
			kind := []string{"surface", "underground", "treetops", "castle"}[(world-1)%4]
			c := runContext(t, runLevel(t, world, kind), size.w, size.h)
			from := c.g.play.w.p.x
			got := median(c, size.w, size.h)
			if moved := (c.g.play.w.p.x - from) / tileSize; moved < 30 {
				t.Fatalf("world %d: the run covers only %d tiles", world, moved)
			}
			t.Logf("%dx%d world %d (%s): %d bytes per frame", size.w, size.h, world, kind, got)
			if got > size.limit {
				t.Errorf("%dx%d world %d: %d bytes per frame, limit %d", size.w, size.h, world, got, size.limit)
			}
		}
	}
}

func BenchmarkFrame(b *testing.B) {
	for _, size := range []struct {
		name string
		w, h int
	}{{"96x41", 96, 41}, {"200x60", 200, 60}} {
		b.Run(size.name, func(b *testing.B) {
			lv := runLevel(b, 1, "surface")
			c := runContext(b, lv, size.w, size.h)
			for b.Loop() {
				if c.g.play.w.p.x > 100*tileSize {
					b.StopTimer()
					c = runContext(b, lv, size.w, size.h)
					b.StartTimer()
				}
				c.wait(1)
			}
		})
	}
}
