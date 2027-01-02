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
				if kind == "castle" {
					line[c] = '^' // Its light moves over the wall.
				}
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

// areaKinds are the kinds of areas that a level can have.
var areaKinds = []string{"surface", "underground", "treetops", "water", "castle"}

func TestBytesPerFrame(t *testing.T) {
	if eightBit {
		t.Skip("the limits are for 24-bit colors")
	}
	sizes := []struct{ w, h, limit int }{{96, 41, 60_000}, {200, 60, 120_000}}
	for _, size := range sizes {
		for world := 1; world <= numWorlds; world++ {
			line := ""
			for _, kind := range areaKinds {
				if testing.Short() && kind != areaKinds[(world-1)%len(areaKinds)] {
					continue
				}
				c := runContext(t, runLevel(t, world, kind), size.w, size.h)
				from := c.g.play.w.p.x
				got := median(c, size.w, size.h)
				// Swimming is slower than a run.
				least := 30
				if kind == "water" {
					least = 12
				}
				if moved := (c.g.play.w.p.x - from) / tileSize; moved < least {
					t.Fatalf("world %d %s: the run covers only %d tiles", world, kind, moved)
				}
				line += fmt.Sprintf("  %s %d", kind, got)
				if got > size.limit {
					t.Errorf("%dx%d world %d %s: %d bytes per frame, limit %d", size.w, size.h, world, kind, got, size.limit)
				}
			}
			t.Logf("%dx%d world %d, bytes per frame:%s", size.w, size.h, world, line)
		}
	}
}

// winBytes plays the recorded win of a level and returns the median bytes of
// the 120 frames from a third of the way on in which the level scrolls, and the
// number of frames that it found.
func winBytes(t *testing.T, s stage, win win, w, h int) (median, frames int) {
	t.Helper()
	lv, err := loadLevel(s.id())
	if err != nil {
		t.Fatal(err)
	}
	world := newWorld(lv, win.seed, newPlayerState(), win.quest)
	fx := newEffects()
	var p painter
	canvas := gp.NewCanvas(gp.MustDim(w, h), gp.NewPixelBg(' ', black, black))
	var out frameWriter
	var n []int
	var elapsed time.Duration
	from := len(win.actions) / 3
	for i := 0; i+ticksPerFrame <= len(win.actions) && len(n) < measured; i += ticksPerFrame {
		start := time.Now()
		scroll := world.scroll
		for _, in := range win.actions[i : i+ticksPerFrame] {
			fx.events(world, world.tick(in))
		}
		fx.update(world)
		if i < from {
			continue
		}
		p.reset(w, h, colorDark)
		drawHUD(&p, drawScene(&p, world, fx), hudInfo{level: s.id(), time: world.time})
		p.flush(canvas, 0, 0)
		// The first frame draws everything and does not count.
		first := out.last == nil
		if size := out.frame(canvas, w, h); !first && dotOf(world.scroll) != dotOf(scroll) {
			n = append(n, size)
			elapsed += time.Since(start)
		}
	}
	if len(n) == 0 {
		return 0, 0
	}
	slices.Sort(n)
	t.Logf("%dx%d %s: %d scrolling frames, median %d bytes, mean %v including byte count",
		w, h, s.id(), len(n), n[len(n)/2], elapsed/time.Duration(len(n)))
	return n[len(n)/2], len(n)
}

// The limits hold in the real levels, too, while their recorded wins scroll
// them.
func TestBytesPerFrameOfLevels(t *testing.T) {
	if eightBit {
		t.Skip("the limits are for 24-bit colors")
	}
	sizes := []struct{ w, h, limit int }{{96, 41, 60_000}, {200, 60, 120_000}}
	if testing.Short() {
		sizes = sizes[:1]
	}
	for _, size := range sizes {
		worst, worstID := 0, ""
		for s, ok := (stage{1, 1}), true; ok; s, ok = s.after() {
			win, err := loadWin(s.id(), 1)
			if err != nil {
				t.Errorf("no win of %s: %v", s.id(), err)
				continue
			}
			got, frames := winBytes(t, s, win, size.w, size.h)
			if frames < measured/2 {
				t.Errorf("%dx%d %s: only %d frames scroll", size.w, size.h, s.id(), frames)
			}
			if got > size.limit {
				t.Errorf("%dx%d %s: %d bytes per frame, limit %d", size.w, size.h, s.id(), got, size.limit)
			}
			if got > worst {
				worst, worstID = got, s.id()
			}
		}
		t.Logf("%dx%d, most bytes per frame: %d in %s", size.w, size.h, worst, worstID)
	}
}
