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
