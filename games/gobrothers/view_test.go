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

func TestNoShakingAtConstantSpeed(t *testing.T) {
	long := []string{"  @", strings.Repeat("#", 400)}
	for _, in := range []action{{dir: 1}, {dir: 1, run: true}} {
		w := testWorld(t, formSmall, long...)
		steps(w, in, 200) // Full speed, and the view follows.
		x, y := -1, -1
		for range 400 {
			w.tick(in)
			v := newView(96, 41, w.scroll, w.here().def.width)
			gx, gy := v.x(w.p.x), v.y(w.p.y)
			if x >= 0 && (gx != x || gy != y) {
				t.Fatalf("run %v: the player moves on the screen from %d,%d to %d,%d", in.run, x, y, gx, gy)
			}
			x, y = gx, gy
		}
	}
}

func TestViewSizes(t *testing.T) {
	const width = 200 // Tiles.
	scroll := 50 * tileSize
	for _, tc := range []struct{ w, h, cols, x0, leftOfLogical, top int }{
		{96, 41, 96, 0, 0, 2},
		{144, 50, 144, 0, 24, 8},
		{200, 60, 192, 4, 24, 15},
	} {
		v := newView(tc.w, tc.h, scroll, width)
		if v.cols != tc.cols || v.x0 != tc.x0 || v.logicalX()-v.x0 != tc.leftOfLogical || v.top != tc.top {
			t.Errorf("%dx%d: %+v", tc.w, tc.h, v)
		}
	}
	// At the start there is nothing to the left of the level.
	if v := newView(200, 60, 0, width); v.left != 0 {
		t.Errorf("left of the level: %+v", v)
	}
	// A room of one view is centered.
	if v := newView(200, 60, 0, viewTiles); v.cols != 96 || v.x0 != 52 {
		t.Errorf("room: %+v", v)
	}
}

func TestStatusLine(t *testing.T) {
	var p painter
	p.reset(96, 41, colorDark)
	v := newView(96, 41, 0, 100)
	drawHUD(&p, v, hudInfo{
		points: maxPoints, chimes: chimesForLife - 1, level: "8-4", time: 999, lives: maxLives,
		form: formTinder, fallback: true, running: true, soundOff: true,
	})
	var lines [hudRows]string
	c := gp.NewCanvas(gp.MustDim(96, 41), gp.NewPixelBg(' ', colorDark, colorDark))
	p.flush(c, 0, 0)
	for y := range lines {
		for x := range 96 {
			lines[y] += string(c.ZPixel(x, y).Px.Char)
		}
	}
	for i, want := range [][]string{
		{"POINTS", "CHIMES", "LEVEL", "TIME", "LIVES", "FORM", "RUN [X]"},
		{"9999990", "99", "8-4", "999", "99", "tinder", "on", "Sound off"},
	} {
		rest := lines[i]
		for _, s := range want {
			_, after, ok := strings.Cut(rest, s)
			if !ok {
				t.Errorf("row %d: %q is missing or out of place in %q", i, s, lines[i])
			}
			rest = after
		}
	}
}

// lookWorld is a world of one view with the map lines at the bottom.
func lookWorld(t *testing.T, world int, kind string, lower ...string) *world {
	t.Helper()
	all := make([]string, rows)
	for i := range lower {
		all[rows-len(lower)+i] = lower[i]
	}
	for i := range all {
		all[i] += strings.Repeat(" ", 40-len(all[i]))
	}
	lv, err := parseLevel("levels/look.txt", fmt.Sprintf("name: Look\nkind: %s\ntime: 400\nworld: %d\n\nmap:\n%s\n",
		kind, world, strings.Join(all, "\n")))
	if err != nil {
		t.Fatal(err)
	}
	return newWorld(lv, 1, newPlayerState(), 1)
}

// dotsOf returns the number of dots of a color below the status line.
func dotsOf(p *painter, c gp.Color) int {
	n := 0
	for _, d := range p.dots[hudRows*2*p.w:] {
		if d == c {
			n++
		}
	}
	return n
}

// The light of the caves and castles does not dim the chimes.
func TestChimesKeepColorInTheDark(t *testing.T) {
	for _, kind := range []string{"underground", "castle"} {
		var p painter
		p.reset(96, 41, colorDark)
		drawScene(&p, lookWorld(t, 1, kind, "    o", "", "  @    |", "################"), newEffects())
		if dotsOf(&p, colorGold) == 0 {
			t.Errorf("%s: no dot of the chime has its color", kind)
		}
	}
}

// The light of an eel falls on what is around it, not on the eel.
func TestEelKeepsColorInItsLight(t *testing.T) {
	for _, kind := range []string{"surface", "castle"} {
		w := lookWorld(t, 4, kind, "  @    |", "################")
		e := w.newEnemy(spawn{kind: enemyEel, at: point{8, rows - 3}})
		e.state, e.phase, e.n, e.y = stateWalking, eelUp, 16, (rows-1)*tileSize
		w.here().enemies = []enemy{e}
		var p painter
		p.reset(96, 41, colorDark)
		drawScene(&p, w, newEffects())
		if dotsOf(&p, hex(enemyPictures[enemyEel].main)) == 0 {
			t.Errorf("%s: no dot of the eel has its color", kind)
		}
	}
}

// A light on one color changes only its brightness from step to step, so that
// the steps don't show as stripes of other hues.
func TestLightMapHasNoStripesOfHues(t *testing.T) {
	var p painter
	stone := hex(0x4a4652)
	p.reset(96, 41, stone)
	v := newView(96, 41, 0, 40)
	var buf lightMap
	darkLight(&p, v, 0.76, []glow{{x: 48, y: 40, r: 20, power: 0.5, color: lightOf(colorBronze)}}, &buf)
	byRed := map[uint8]gp.Color{}
	for _, c := range p.dots[hudRows*2*p.w:] {
		if o, ok := byRed[c.R]; ok && o != c {
			t.Fatalf("red %d is lit as %s and as %s", c.R, o.Hex(), c.Hex())
		}
		byRed[c.R] = c
	}
}

// The lines of a run keep away from the scarf: together they looked like a
// sword.
func TestSpeedLinesAreApartFromScarf(t *testing.T) {
	for _, f := range []form{formSmall, formBig} {
		w := lookWorld(t, 1, "surface", "  @                                  |", strings.Repeat("#", 40))
		w.ps.form = f
		steps(w, idle, 5)
		w.p.vx = runSpeed
		fx := newEffects()
		for range 20 {
			fx.scarf.update(scarfMotion(w, float32(runSpeed*ticksPerFrame*tileCols)/tileSize, 0, 0))
		}
		v := newView(96, 41, w.scroll, w.here().def.width)
		draw := func(vx int) *painter {
			w.p.vx = vx
			var p painter
			p.reset(96, 41, colorDark)
			fx.behind(&p, v, w)
			return &p
		}
		scarfOnly, both := draw(runSpeed-1), draw(runSpeed) // The same pose.
		lines := 0
		for i := range both.dots {
			if both.dots[i] == scarfOnly.dots[i] {
				continue
			}
			lines++
			for dy := -1; dy <= 1; dy++ {
				if c := scarfOnly.at(i%96, i/96+dy); c != colorDark {
					t.Fatalf("form %d: a speed line at %d,%d touches the scarf", f, i%96, i/96)
				}
			}
		}
		if lines == 0 {
			t.Errorf("form %d: no speed lines", f)
		}
	}
}

// Lightning lights the sky around the hills, without a straight edge across
// them.
func TestLightningLeavesHills(t *testing.T) {
	w := lookWorld(t, 7, "surface", "  @                                  |", strings.Repeat("#", 40))
	far := themeFor(7, kindSurface).hillNear
	w.ticks = lightningTicks // After the flash.
	var p painter
	p.reset(96, 41, colorDark)
	drawScene(&p, w, nil)
	flashed := gp.MixColors(far, colorWhite, 0.35)
	w.ticks = 0
	var q painter
	q.reset(96, 41, colorDark)
	drawScene(&q, w, nil)
	if dotsOf(&p, far) == 0 || dotsOf(&q, flashed) != 0 {
		t.Errorf("%d dots of the cliffs are lit by the flash", dotsOf(&q, flashed))
	}
	if p.at(0, hudRows*2) == q.at(0, hudRows*2) {
		t.Error("the sky does not flash")
	}
}
