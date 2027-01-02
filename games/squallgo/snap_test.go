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
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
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

// go test ./games/squallgo -run SquallArtSnap -snap <folder> writes contact sheets.
var snapDir = flag.String("snap", "", "write pictures of scenes into this `folder`")

// snapCanvas writes path.png, with 8x16 pixels for each character, and path.txt.
func snapCanvas(t testing.TB, c *gp.Canvas, path string) {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, c.Width()*8, c.Height()*16))
	rgba := func(col gp.Color) color.RGBA { return color.RGBA{col.R, col.G, col.B, 255} }
	var text strings.Builder
	for y := range c.Height() {
		for x := range c.Width() {
			px := c.ZPixel(x, y).Px
			bg, _ := px.Bg()
			ch := px.Char
			if ch == 0 {
				ch = ' '
			}
			text.WriteRune(ch)
			for py := range 16 {
				for qx := range 8 {
					col := bg
					switch {
					case ch == '▀' && py < 8, ch == '▄' && py >= 8, ch == '█':
						col = px.Fg
					case ch > ' ' && ch <= '~' && py >= 1 && py < 15 && qx >= 1 && qx < 6:
						if snapFont[ch-' '][qx-1]>>((py-1)/2)&1 == 1 {
							col = px.Fg
						}
					case ch > '~' && ch != '▀' && ch != '▄' && py >= 6 && py < 10 && qx >= 2 && qx < 6:
						col = px.Fg
					}
					img.SetRGBA(x*8+qx, y*16+py, rgba(col))
				}
			}
		}
		text.WriteByte('\n')
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(path + ".png")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path+".txt", []byte(text.String()), 0o644); err != nil {
		t.Fatal(err)
	}
}

// snapFont has 5x7 glyphs from space to '~', a byte for each column, bit 0 on top.
var snapFont = [95][5]byte{
	{0, 0, 0, 0, 0}, {0, 0, 0x5F, 0, 0}, {0, 7, 0, 7, 0}, {0x14, 0x7F, 0x14, 0x7F, 0x14}, {0x24, 0x2A, 0x7F, 0x2A, 0x12},
	{0x23, 0x13, 8, 0x64, 0x62}, {0x36, 0x49, 0x55, 0x22, 0x50}, {0, 5, 3, 0, 0}, {0, 0x1C, 0x22, 0x41, 0}, {0, 0x41, 0x22, 0x1C, 0},
	{0x14, 8, 0x3E, 8, 0x14}, {8, 8, 0x3E, 8, 8}, {0, 0x50, 0x30, 0, 0}, {8, 8, 8, 8, 8}, {0, 0x60, 0x60, 0, 0},
	{0x20, 0x10, 8, 4, 2}, {0x3E, 0x51, 0x49, 0x45, 0x3E}, {0, 0x42, 0x7F, 0x40, 0}, {0x42, 0x61, 0x51, 0x49, 0x46}, {0x21, 0x41, 0x45, 0x4B, 0x31},
	{0x18, 0x14, 0x12, 0x7F, 0x10}, {0x27, 0x45, 0x45, 0x45, 0x39}, {0x3C, 0x4A, 0x49, 0x49, 0x30}, {1, 0x71, 9, 5, 3}, {0x36, 0x49, 0x49, 0x49, 0x36},
	{6, 0x49, 0x49, 0x29, 0x1E}, {0, 0x36, 0x36, 0, 0}, {0, 0x56, 0x36, 0, 0}, {8, 0x14, 0x22, 0x41, 0}, {0x14, 0x14, 0x14, 0x14, 0x14},
	{0, 0x41, 0x22, 0x14, 8}, {2, 1, 0x51, 9, 6}, {0x32, 0x49, 0x79, 0x41, 0x3E}, {0x7E, 0x11, 0x11, 0x11, 0x7E}, {0x7F, 0x49, 0x49, 0x49, 0x36},
	{0x3E, 0x41, 0x41, 0x41, 0x22}, {0x7F, 0x41, 0x41, 0x22, 0x1C}, {0x7F, 0x49, 0x49, 0x49, 0x41}, {0x7F, 9, 9, 9, 1}, {0x3E, 0x41, 0x49, 0x49, 0x7A},
	{0x7F, 8, 8, 8, 0x7F}, {0, 0x41, 0x7F, 0x41, 0}, {0x20, 0x40, 0x41, 0x3F, 1}, {0x7F, 8, 0x14, 0x22, 0x41}, {0x7F, 0x40, 0x40, 0x40, 0x40},
	{0x7F, 2, 0x0C, 2, 0x7F}, {0x7F, 4, 8, 0x10, 0x7F}, {0x3E, 0x41, 0x41, 0x41, 0x3E}, {0x7F, 9, 9, 9, 6}, {0x3E, 0x41, 0x51, 0x21, 0x5E},
	{0x7F, 9, 0x19, 0x29, 0x46}, {0x46, 0x49, 0x49, 0x49, 0x31}, {1, 1, 0x7F, 1, 1}, {0x3F, 0x40, 0x40, 0x40, 0x3F}, {0x1F, 0x20, 0x40, 0x20, 0x1F},
	{0x3F, 0x40, 0x38, 0x40, 0x3F}, {0x63, 0x14, 8, 0x14, 0x63}, {7, 8, 0x70, 8, 7}, {0x61, 0x51, 0x49, 0x45, 0x43}, {0, 0x7F, 0x41, 0x41, 0},
	{2, 4, 8, 0x10, 0x20}, {0, 0x41, 0x41, 0x7F, 0}, {4, 2, 1, 2, 4}, {0x40, 0x40, 0x40, 0x40, 0x40}, {0, 1, 2, 4, 0},
	{0x20, 0x54, 0x54, 0x54, 0x78}, {0x7F, 0x48, 0x44, 0x44, 0x38}, {0x38, 0x44, 0x44, 0x44, 0x20}, {0x38, 0x44, 0x44, 0x48, 0x7F}, {0x38, 0x54, 0x54, 0x54, 0x18},
	{8, 0x7E, 9, 1, 2}, {0x0C, 0x52, 0x52, 0x52, 0x3E}, {0x7F, 8, 4, 4, 0x78}, {0, 0x44, 0x7D, 0x40, 0}, {0x20, 0x40, 0x44, 0x3D, 0},
	{0x7F, 0x10, 0x28, 0x44, 0}, {0, 0x41, 0x7F, 0x40, 0}, {0x7C, 4, 0x18, 4, 0x78}, {0x7C, 8, 4, 4, 0x78}, {0x38, 0x44, 0x44, 0x44, 0x38},
	{0x7C, 0x14, 0x14, 0x14, 8}, {8, 0x14, 0x14, 0x18, 0x7C}, {0x7C, 8, 4, 4, 8}, {0x48, 0x54, 0x54, 0x54, 0x20}, {4, 0x3F, 0x44, 0x40, 0x20},
	{0x3C, 0x40, 0x40, 0x20, 0x7C}, {0x1C, 0x20, 0x40, 0x20, 0x1C}, {0x3C, 0x40, 0x30, 0x40, 0x3C}, {0x44, 0x28, 0x10, 0x28, 0x44}, {0x0C, 0x50, 0x50, 0x50, 0x3C},
	{0x44, 0x64, 0x54, 0x4C, 0x44}, {0, 8, 0x36, 0x41, 0}, {0, 0, 0x7F, 0, 0}, {0, 0x41, 0x36, 8, 0}, {0x10, 8, 8, 0x10, 8},
}

// squallSky returns a canvas with the sky of a region, a cloud band and the sea.
func squallSky(w, h, region, top, rows int, c *gp.Canvas) *gp.Canvas {
	if c == nil {
		c = gp.NewCanvas(gp.MustDim(w, h), gp.NewPixelBg(' ', colWhite, colBlack))
	}
	p := regionPalette(region)
	for y := range rows {
		for x := range w {
			bg := blend(p.skyTop, p.skyHorizon, float32(y)/float32(rows))
			if artNoise(float32(x)/9, float32(y)/3) > 0.62 {
				bg = p.cloud
			}
			if y >= rows-2 {
				bg = p.sea
			}
			c.DrawPixel(gp.NewPixelBg(' ', bg, bg), x, top+y, zSky)
		}
	}
	return c
}

func snapLabel(c *gp.Canvas, x, y int, s string) {
	for i, ch := range s {
		putChar(c, x+i, 2*y, zHUD, ch, colWhite)
	}
}

func TestSquallArtSnapCreatures(t *testing.T) {
	if *snapDir == "" {
		t.Skip("no -snap folder")
	}
	// A block for each region, 2 in a row. In a block: a row for each kind, and
	// rest, rest, dive, dive, warning and one special state.
	const bw, bh = 72, 31
	c := gp.NewCanvas(gp.MustDim(2*bw, 3*bh), gp.NewPixelBg(' ', colWhite, colBlack))
	for i := range 6 {
		ox, oy := i%2*bw, i/2*bh
		region := min(i+1, 5)
		p := regionPalette(region)
		for y := range bh - 1 {
			for x := range bw - 1 {
				bg := []gp.Color{p.skyTop, p.skyHorizon, p.cloud}[x*3/bw]
				c.DrawPixel(gp.NewPixelBg(' ', bg, bg), ox+x, oy+y, zSky)
			}
		}
		if i == 5 { // Skiffs and small things.
			for n, s := range []skiffLook{{}, {sparks: 2, dir: 1, spray: true}, {sparks: 5, dir: -1, spray: true}, {sparks: 11, spray: true}} {
				drawSkiff(c, ox+9+n%2*30, 2*oy+10+n/2*14, zSkiff, s)
			}
			y := 2*oy + 44
			drawShot(c, ox+8, y, zShot)
			drawEnemyShot(c, ox+16, y, zShot)
			drawHail(c, ox+24, y, zShot)
			drawSpark(c, ox+32, y, zSpark, 0)
			drawSpark(c, ox+40, y, zSpark, 1)
			continue
		}
		snapLabel(c, ox, oy, fmt.Sprint("region ", region))
		for k := range creatureKinds {
			special := []creatureLook{{glow: true}, {glow: true, tick: 8}, {eyesOnly: true}, {cracked: true}, {points: 2}}[k]
			for n, l := range []creatureLook{{look: -1}, {look: 1}, {dive: true}, {dive: true, look: 1}, {lit: true, points: 5}, special} {
				drawCreature(c, k, n%2, ox+6+n*12, 2*oy+7+int(k)*11, zCreature, l)
			}
		}
	}
	snapCanvas(t, c, filepath.Join(*snapDir, "creatures"))
}

func TestSquallArtSnapBosses(t *testing.T) {
	if *snapDir == "" {
		t.Skip("no -snap folder")
	}
	const rows = 22
	var c *gp.Canvas
	for i := range 5 {
		c = squallSky(112, 5*rows, i+1, i*rows, rows, c)
	}
	for phase := 1; phase <= 2; phase++ {
		x := 25 + (phase-1)*56
		l := bossLook{phase: phase, look: phase - 1, tick: 15}
		part := func(boss bossKind, kind partKind, dx, dy int, open bool) {
			l.boss = boss
			row := int(boss) - 1
			drawBossPart(c, x+dx, 2*rows*row+22+dy, zBoss+1, bossPart{kind: kind, open: open, alive: true}, l)
		}
		part(bossKettle, partBody, 0, 2, true)
		part(bossKettle, partLid, 0, -10, true)
		part(bossKettle, partSpout, 23, -2, true)
		part(bossChandelier, partBody, 0, -6, true)
		for n := range 6 {
			part(bossChandelier, partIcicle, -15+n*6, 10, true)
		}
		if phase == 1 {
			part(bossMurk, partEyes, 0, 0, true)
		} else {
			part(bossMurk, partEyes, -18, -5, true)
			part(bossMurk, partEyes, 2, 7, false)
			part(bossMurk, partEyes, 18, -6, true)
		}
		part(bossCoil, partCoil, -15, -3, true)
		part(bossCoil, partCoda, 16, -3, true)
		if phase == 1 {
			part(bossCoil, partWire, 1, 4, true)
		}
		part(bossEye, partBody, 0, 0, phase == 2)
	}
	snapCanvas(t, c, filepath.Join(*snapDir, "bosses"))
}

// squallDemo is a world with one of each thing of a storm.
func squallDemo() *world {
	w := &world{time: 100, crownUp: 3}
	w.skiff = skiff{x: toFix(40), vx: 1, alive: true, sparks: 6}
	at := func(x, y int) vec { return vec{toFix(x), toFix(y)} }
	for i, k := range []creatureKind{drizzlet, gustling, murk, hailback, stormcrown} {
		w.creatures = append(w.creatures, creature{id: i, kind: k, state: stSlot, health: 2, pos: at(12+i*18, 14+i%2*5)})
	}
	w.creatures = append(w.creatures,
		creature{id: 7, kind: drizzlet, state: stDiving, pos: at(30, 45)},
		creature{id: 8, kind: hailback, state: stWarning, health: 1, pos: at(70, 35)},
		creature{id: 9, kind: murk, state: stSlot, hidden: true, pos: at(20, 50)},
		creature{id: 10, kind: gustling, state: stDiving, flash: 1, pos: at(85, 50)},
		creature{id: 11, kind: drizzlet, state: stWaiting, pos: at(50, 40)})
	w.fogs = []fogBank{{pos: at(20, 50), w: 20, h: 8, left: 300}}
	w.shots = []shot{{pos: at(40, 55)}}
	w.enemyShots = []shot{{pos: at(32, 55)}}
	w.hail = []hailstone{{pos: at(68, 55)}}
	w.sparks = []spark{{pos: at(50, 60)}}
	return w
}

func TestSquallArtSnapField(t *testing.T) {
	if *snapDir == "" {
		t.Skip("no -snap folder")
	}
	c := squallSky(100, 40, 2, 0, 40, nil)
	x, y := fieldOrigin(100, 40)
	drawField(c, squallDemo(), x, y)
	snapCanvas(t, c, filepath.Join(*snapDir, "field"))

	at := func(x, y int) vec { return vec{toFix(x), toFix(y)} }
	c = squallSky(100, 40, 4, 0, 40, nil)
	w := &world{time: 7, boss: bossEye, bossPhase: 1}
	w.skiff = skiff{x: toFix(80), alive: true}
	w.threats = []threat{
		{kind: threatColumn, pos: at(8, 45), w: 12, h: 60, warn: 30, warnAll: 40, vel: vec{x: 1}},
		{kind: threatColumn, pos: at(24, 45), w: 12, h: 60},
		{kind: threatIcicle, pos: at(38, 20), w: 5, h: 10, warn: 40, warnAll: 40},
		{kind: threatIcicle, pos: at(46, 40), w: 5, h: 10},
		{kind: threatFan, pos: at(60, 20), warn: 40, warnAll: 40},
		{kind: threatCharge, pos: at(60, 72), w: 10, h: 6},
		{kind: threatCharge, pos: at(80, 72), w: 20, h: 6, warn: 40, warnAll: 40, vel: vec{x: -1}},
		{kind: threatSwoop, pos: at(80, 45), w: 20, h: 10},
	}
	drawField(c, w, x, y)
	snapCanvas(t, c, filepath.Join(*snapDir, "threats"))
}
