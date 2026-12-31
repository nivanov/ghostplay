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
	"os"
	"os/exec"
	"slices"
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

// renderArena draws a world with its arena at 0, 0, without light.
func renderArena(w *world) (*arenaView, *gp.Canvas) {
	v := newArenaView(w, false)
	v.sprite.intro = 1000
	dim := gp.MustDim(w.w*tileW, w.h*tileH)
	c := &testContext{canvas: gp.NewCanvas(dim, bgPx), camera: gp.NewRect(0, 0, dim)}
	v.sprite.Render(c)
	return v, c.canvas
}

// changed returns the characters that differ between two pictures.
func changed(a, b *gp.Canvas) []gp.PosPixel {
	var all []gp.PosPixel
	for x, y := range gp.NewRect(0, 0, a.Dim()).Points() {
		if pa, pb := a.ZPixel(x, y).Px, b.ZPixel(x, y).Px; pa != pb {
			all = append(all, gp.PosPixel{Px: pb, X: x, Y: y})
		}
	}
	return all
}

// hidePlayer draws a world without its player.
func hidePlayer(w *world) *gp.Canvas {
	v, c := renderArena(w)
	v.sprite.hidden = true
	dim := c.Dim()
	ctx := &testContext{canvas: gp.NewCanvas(dim, bgPx), camera: gp.NewRect(0, 0, dim)}
	v.sprite.Render(ctx)
	return ctx.canvas
}

func TestArenaSpriteCells(t *testing.T) {
	w := testWorld(t, classicRules, 1, "", " @b")
	_, c := renderArena(w)
	k := looks[1]
	bgAt := func(x, y int) gp.Color {
		bg, _ := c.ZPixel(x, y).Px.Bg()
		return bg
	}
	// The pillar at tile 2, 2 has a light top and a dark front.
	if bgAt(2*tileW, 2*tileH) != k.pillar.Lighter(0.12) || bgAt(2*tileW, 2*tileH+2) != k.pillar.Darker(0.42) {
		t.Error("no pillar at tile 2, 2")
	}
	// The brick at tile 2, 1.
	for dy := range tileH {
		for dx := range tileW {
			if got, want := c.ZPixel(2*tileW+dx, tileH+dy).Px.Char, rune(brickArt[1][dy][dx]); got != want {
				t.Fatalf("brick at %d, %d: %q, want %q", dx, dy, got, want)
			}
		}
	}
	diff := changed(hidePlayer(w), c)
	if len(diff) < tileW {
		t.Fatalf("the player is only %d characters", len(diff))
	}
	for _, p := range diff {
		if !gp.NewRect(tileW, tileH, gp.MustDim(tileW, tileH)).Contains(p.X, p.Y) {
			t.Errorf("player outside of tile 1, 1 at %d, %d", p.X, p.Y)
		}
	}
}

func TestArenaSpriteBetweenTiles(t *testing.T) {
	for _, tt := range []struct {
		at       place
		col, row int
	}{
		{place{3, 1, 8, 8}, 18, 3},
		{place{3, 1, 0, 8}, 15, 3}, // Half a tile to the left.
		{place{3, 1, 15, 8}, 21, 3},
		{place{1, 3, 8, 0}, 6, 8}, // Rows are rounded: 7.5.
		{place{1, 3, 8, 12}, 6, 10},
	} {
		w := testWorld(t, classicRules, 1)
		w.player.place = placeAt(29, 11)
		_, empty := renderArena(w)
		e := putEnemy(w, typePuff, tt.at.x, tt.at.y)
		e.place = tt.at
		_, c := renderArena(w)
		box := gp.NewRect(tt.col, tt.row, gp.MustDim(tileW, tileH))
		diff := changed(empty, c)
		left, right := box.XMax(), box.X
		for _, p := range diff {
			left, right = min(left, p.X), max(right, p.X)
			if !box.Contains(p.X, p.Y) {
				t.Errorf("%+v: drawn at %d, %d outside of %+v", tt.at, p.X, p.Y, box)
				break
			}
		}
		if len(diff) == 0 || left > box.X+1 || right < box.XMax()-1 {
			t.Errorf("%+v: from column %d to %d, want %d to %d", tt.at, left, right, box.X, box.XMax())
		}
	}
}

// dots returns the colors of the parts of characters that something is made of.
func dots(px gp.Pixel) []gp.Color {
	bg, _ := px.Bg()
	switch px.Char {
	case ' ':
		return []gp.Color{bg, bg}
	case '▀':
		return []gp.Color{px.Fg, bg}
	case '▄':
		return []gp.Color{bg, px.Fg}
	default:
		return []gp.Color{px.Fg, px.Fg}
	}
}

// The floor of 8-bit colors is chosen when the program starts, so these run in a second process.
func TestArenaSpriteContrast(t *testing.T) {
	const env = "GHOSTPLAY_FORCE_8BIT_COLOR"
	if !gp.Uses8BitColors() {
		t.Run("8-bit", func(t *testing.T) {
			cmd := exec.Command(os.Args[0], "-test.run=^TestArenaSpriteContrast$", "-test.v")
			cmd.Env = append(os.Environ(), env+"=true")
			out, err := cmd.CombinedOutput()
			t.Logf("%s", out)
			if err != nil {
				t.Error(err)
			}
		})
	}
	seen := func(c gp.Color) gp.Color {
		if gp.Uses8BitColors() {
			return xterm(c)
		}
		return c
	}
	type actor struct {
		name string
		put  func(w *world)
	}
	actors := []actor{
		{"player", func(w *world) { w.player.place = placeAt(5, 5) }},
		{"bomb", func(w *world) { w.addBomb(w.cell(5, 5), fuseTicks, false) }},
		{"slag", func(w *world) { w.addBomb(w.cell(5, 5), fuseTicks, true) }},
	}
	for typ := typePuff; typ <= typeSpark; typ++ {
		actors = append(actors, actor{typ.String(), func(w *world) { putEnemy(w, typ, 5, 5) }})
	}
	for world := 1; world <= numWorlds; world++ {
		for _, a := range actors {
			w := testWorld(t, classicRules, world*10-9)
			w.player.place = placeAt(29, 11)
			var empty *gp.Canvas
			if a.name == "player" {
				empty = hidePlayer(w)
			} else {
				_, empty = renderArena(w)
			}
			a.put(w)
			_, c := renderArena(w)
			// The floors are the two colors of the checkerboard.
			var floors []gp.Color
			for _, f := range looks[world].floor {
				floors = append(floors, seen(f))
			}
			var ratios []float64 // Of each dot, to the floor that is closest to it.
			for _, p := range changed(empty, c) {
				if !gp.NewRect(5*tileW, 5*tileH, gp.MustDim(tileW, tileH)).Contains(p.X, p.Y) {
					continue
				}
				old := dots(empty.ZPixel(p.X, p.Y).Px)
				for i, d := range dots(p.Px) {
					if d == old[i] { // Transparent.
						continue
					}
					r := 21.0
					for _, f := range floors {
						r = min(r, contrast(seen(d), f))
					}
					ratios = append(ratios, r)
				}
			}
			if len(ratios) == 0 {
				t.Errorf("world %d, %s: not drawn", world, a.name)
				continue
			}
			slices.Sort(ratios)
			median := ratios[len(ratios)/2]
			clear := 0
			for _, r := range ratios {
				if r >= minContrast {
					clear++
				}
			}
			part := float64(clear) / float64(len(ratios))
			// Outlines and eyes are dark, so half of an actor has to stand out. A bomb is a dark ball with a
			// bright spark, so less is asked of it.
			least := float64(minContrast)
			if a.name == "bomb" || a.name == "slag" {
				least = 2.2
			}
			if median < least {
				t.Errorf("world %d, %s: median contrast %.1f, want %.1f; %.0f%% of it has %d or more",
					world, a.name, median, least, 100*part, minContrast)
			} else if part < 0.7 || median < 3.5 {
				t.Logf("hard to read: world %d, %s: median %.1f, %.0f%% has %d or more", world, a.name, median, 100*part, minContrast)
			}
		}
	}
}
