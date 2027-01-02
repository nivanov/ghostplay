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

func squallBlank() *gp.Canvas {
	return gp.NewCanvas(gp.MustDim(100, 40), gp.NewPixelBg(' ', colWhite, colBlack))
}

// squallDots returns the dots of a canvas that are not black.
func squallDots(c *gp.Canvas) map[[2]int]gp.Color {
	dots := map[[2]int]gp.Color{}
	for y := range 2 * c.Height() {
		for x := range c.Width() {
			if col, ok := dotAt(c, x, y); ok && col != colBlack {
				dots[[2]int{x, y}] = col
			}
		}
	}
	return dots
}

func TestSquallArtShapesDifferInOneColor(t *testing.T) {
	mono := artStyle{mono: true, color: colWhite}
	shapes := map[string]map[[2]int]gp.Color{}
	names := [creatureKinds]string{"drizzlet", "gustling", "murk", "hailback", "stormcrown"}
	for k := range creatureKinds {
		for _, dive := range []bool{false, true} {
			c := squallBlank()
			drawCreature(c, k, 0, 20, 20, zCreature, creatureLook{dive: dive, style: mono})
			name := names[k]
			if dive {
				name += " dive"
			}
			shapes[name] = squallDots(c)
		}
	}
	c := squallBlank()
	drawSkiff(c, 20, 20, zSkiff, skiffLook{style: mono})
	shapes["skiff"] = squallDots(c)

	for a, sa := range shapes {
		for b, sb := range shapes {
			if a >= b || a == b+" dive" || b == a+" dive" {
				continue
			}
			diff := 0
			for d := range sa {
				if _, ok := sb[d]; !ok {
					diff++
				}
			}
			for d := range sb {
				if _, ok := sa[d]; !ok {
					diff++
				}
			}
			if diff < 10 {
				t.Errorf("%s and %s differ in only %d dots", a, b, diff)
			}
		}
	}
}

func TestSquallArtFramesDiffer(t *testing.T) {
	for k := range creatureKinds {
		for i, dive := range []bool{false, true} {
			var drawn []*gp.Canvas
			for frame := range creaturePics[k][i] {
				c := squallBlank()
				drawCreature(c, k, frame, 20, 20, zCreature, creatureLook{dive: dive})
				for _, before := range drawn {
					if squallEqual(before, c) {
						t.Errorf("kind %d, dive %v: frame %d is a repeat", k, dive, frame)
					}
				}
				drawn = append(drawn, c)
			}
			if len(drawn) < 2 || k == gustling && len(drawn) < 3 {
				t.Errorf("kind %d, dive %v: %d frames", k, dive, len(drawn))
			}
		}
	}
}

func squallEqual(a, b *gp.Canvas) bool {
	for y := range a.Height() {
		for x := range a.Width() {
			if a.ZPixel(x, y).Px != b.ZPixel(x, y).Px {
				return false
			}
		}
	}
	return true
}

func TestSquallArtEyesLookAtTheSkiff(t *testing.T) {
	for k := range creatureKinds {
		a, b := squallBlank(), squallBlank()
		drawCreature(a, k, 0, 20, 20, zCreature, creatureLook{look: -1})
		drawCreature(b, k, 0, 20, 20, zCreature, creatureLook{look: 1})
		if squallEqual(a, b) {
			t.Errorf("kind %d: the eyes don't move", k)
		}
	}
}

func TestSquallArtHalvesKeepTheBackground(t *testing.T) {
	sky := rgbHex(0x102030)
	c := gp.NewCanvas(gp.MustDim(4, 4), gp.NewPixelBg(' ', colWhite, sky))
	putDot(c, 1, 2, zCreature, colSkiff)
	if top, _ := dotAt(c, 1, 2); top != colSkiff {
		t.Errorf("upper dot is %v", top)
	}
	if bottom, _ := dotAt(c, 1, 3); bottom != sky {
		t.Errorf("lower dot is %v, want the sky", bottom)
	}
	putDot(c, 1, 3, zCreature, colFin)
	if top, _ := dotAt(c, 1, 2); top != colSkiff {
		t.Errorf("upper dot changed to %v", top)
	}
	putDot(c, 1, 2, zFog, colFin) // A lower layer doesn't cover a higher one.
	if top, _ := dotAt(c, 1, 2); top != colSkiff {
		t.Errorf("a lower layer changed the dot to %v", top)
	}
	putDot(c, -1, -3, zCreature, colFin) // Outside: nothing happens.
	putChar(c, 9, 9, zCreature, 'x', colFin)
}

func TestSquallArtContrast(t *testing.T) {
	if got := contrast(colWhite, colBlack); got < 20.9 || got > 21.1 {
		t.Fatalf("contrast of white and black is %.2f", got)
	}
	things := map[string]gp.Color{"spark": colSpark, "shot of the skiff": colSpark, "core of an enemy shot": colDangerCore}
	for k, col := range creatureColors {
		things[[]string{"drizzlet", "gustling", "murk", "hailback", "stormcrown"}[k]] = col
	}
	for region := 1; region <= 5; region++ {
		p := regionPalette(region)
		for name, col := range things {
			for where, bg := range map[string]gp.Color{"top": p.skyTop, "horizon": p.skyHorizon, "cloud": p.cloud} {
				if got := contrast(col, bg); got < 3 {
					t.Errorf("region %d, %s on %s: contrast %.2f", region, name, where, got)
				}
			}
		}
	}
}

func TestSquallArtDangerColorIsForDangerOnly(t *testing.T) {
	check := func(name string, c *gp.Canvas) {
		for y := range c.Height() {
			for x := range c.Width() {
				px := c.ZPixel(x, y).Px
				bg, _ := px.Bg()
				if bg == colDanger || px.Char != ' ' && px.Fg == colDanger {
					t.Fatalf("%s has the danger color at %d, %d", name, x, y)
				}
			}
		}
	}
	w := squallDemo()
	w.enemyShots, w.hail = nil, nil
	c := squallBlank()
	drawField(c, w, 2, 0)
	check("a storm without dangers", c)
	for boss := bossKettle; boss <= bossEye; boss++ {
		for phase := 1; phase <= 2; phase++ {
			for kind := partBody; kind <= partIris; kind++ {
				c = squallBlank()
				drawBossPart(c, 50, 40, zBoss, bossPart{kind: kind, open: true, alive: true}, bossLook{boss: boss, phase: phase})
				check("a boss part", c)
			}
		}
	}
	for region := 1; region <= 5; region++ {
		p := regionPalette(region)
		for _, col := range []gp.Color{p.skyTop, p.skyHorizon, p.cloud, p.sea, p.accent} {
			if col == colDanger {
				t.Errorf("region %d uses the danger color", region)
			}
		}
	}
}

func TestSquallArtThreatsUseTheDangerColor(t *testing.T) {
	has := func(c *gp.Canvas) bool {
		for d := range squallDots(c) {
			if col, _ := dotAt(c, d[0], d[1]); col == colDanger {
				return true
			}
		}
		for y := range c.Height() {
			for x := range c.Width() {
				if px := c.ZPixel(x, y).Px; px.Char != ' ' && px.Fg == colDanger {
					return true
				}
			}
		}
		return false
	}
	for kind := threatColumn; kind <= threatSwoop; kind++ {
		for _, warn := range []int{0, 40} {
			if kind == threatFan && warn == 0 {
				continue // The shots of a fan are enemy shots.
			}
			c := squallBlank()
			th := threat{kind: kind, pos: vec{toFix(40), toFix(40)}, w: 12, h: 8, warn: warn, warnAll: 40}
			drawField(c, &world{threats: []threat{th}}, 2, 0)
			if !has(c) {
				t.Errorf("threat %d with warn %d is not in the danger color", kind, warn)
			}
		}
	}
}

func TestSquallArtFieldSkips(t *testing.T) {
	draw := func(w *world) *gp.Canvas {
		c := squallBlank()
		drawField(c, w, 2, 0)
		return c
	}
	empty := draw(&world{})
	if !squallEqual(empty, draw(&world{creatures: []creature{{state: stWaiting, pos: vec{toFix(20), toFix(20)}}}})) {
		t.Error("a waiting creature is drawn")
	}
	if !squallEqual(empty, draw(&world{skiff: skiff{x: toFix(20)}})) {
		t.Error("a lost skiff is drawn")
	}
	if !squallEqual(empty, draw(&world{skiff: skiff{x: toFix(20), alive: true, safe: 6}})) {
		t.Error("a safe skiff doesn't blink")
	}
	if squallEqual(empty, draw(squallDemo())) {
		t.Error("the world is not drawn")
	}
}

func TestSquallArtPartSizes(t *testing.T) {
	for kind := partBody; kind <= partIris; kind++ {
		if w, h := bossPartSize(kind); w <= 0 || h <= 0 {
			t.Errorf("part %d has no size", kind)
		}
	}
}

// A small danger is seen by its white core, a warning by its red on a dark
// ground. The red alone has only 2.5 against the horizon of the Glass Shoals.
func TestSquallArtDangerStandsOut(t *testing.T) {
	if got := contrast(colDanger, colDangerEdge); got < 3 {
		t.Errorf("the danger color on its rim: contrast %.2f", got)
	}
	for region := 1; region <= 5; region++ {
		p := regionPalette(region)
		for where, bg := range map[string]gp.Color{"top": p.skyTop, "horizon": p.skyHorizon, "cloud": p.cloud} {
			if got := contrast(colDangerCore, bg); got < 3 {
				t.Errorf("region %d, core on %s: contrast %.2f", region, where, got)
			}
		}
	}
	for name, mark := range map[string]struct {
		draw  func(*gp.Canvas, int, int, int)
		white int
	}{"shot": {drawEnemyShot, 2}, "hail": {drawHail, 4}} {
		c := squallBlank()
		mark.draw(c, 20, 20, zShot)
		white := 0
		for d := range squallDots(c) {
			switch col, _ := dotAt(c, d[0], d[1]); col {
			case colDangerCore:
				white++
			case colDanger: // Only the mark and its rim are around it.
				for _, n := range [...][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
					col, ok := dotAt(c, d[0]+n[0], d[1]+n[1])
					if !ok || col != colDanger && col != colDangerCore && col != colDangerEdge {
						t.Errorf("%s: no rim at %d, %d", name, d[0]+n[0], d[1]+n[1])
					}
				}
			}
		}
		if white != mark.white {
			t.Errorf("%s: %d white dots", name, white)
		}
	}
}
