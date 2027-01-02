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

// figure is one picture of an actor or a thing: what draws it with its lower
// left corner near x, y.
type figure struct {
	name string
	draw func(p *painter, x, y int)
}

var poseNames = [poseCount]string{"stand", "run", "jump", "skid", "duck", "lost", "swim", "climb", "throw", "rope"}

// brotherFigures returns all pictures of a brother in a size.
func brotherFigures(quest int, f form) []figure {
	var all []figure
	for pose := range poseCount {
		for step := range pose.frames() {
			all = append(all, figure{fmt.Sprintf("%s%d", poseNames[pose], step), func(p *painter, x, y int) {
				drawBrother(p, x, y, pose, f != formSmall, false, step, brotherColors(quest, f))
			}})
		}
	}
	return all
}

// testEnemy is an awake enemy of a kind, out of its flue or the bronze.
func testEnemy(t testing.TB, kind enemyKind, state enemyState) *enemy {
	t.Helper()
	info := &enemyInfos[kind]
	e := &enemy{kind: kind, state: state, dir: -1, phase: 1, n: 22 * unit, clock: 100, timer: 100}
	e.w, e.h = info.w*unit, info.h*unit
	e.x, e.y = 4*tileSize, 8*tileSize
	switch kind {
	case enemyWheel, enemyWheelLong:
		e.phase = 0
	case enemyWarden:
		e.timer, e.n = 0, 0
	case enemyTinker:
		e.n = 0
	case enemyEel:
		e.phase = eelUp
	}
	return e
}

// enemyFigure draws an enemy with its box starting at x and its feet on y.
func enemyFigure(name string, e *enemy, ticks int) figure {
	return figure{name, func(p *painter, x, y int) { drawEnemy(p, e, x, y, dotOf(e.w), ticks) }}
}

func wardenFigure(t testing.TB, name string, state enemyState, look wardenLook, ticks, hit int) figure {
	e := testEnemy(t, enemyWarden, state)
	e.timer = hit
	return figure{name, func(p *painter, x, y int) { drawWardenLook(p, e, x, y, dotOf(e.w), ticks, look) }}
}

// thingFigures returns the items, the shots and the chime.
func thingFigures() []figure {
	var all []figure
	for i, n := range []string{"loaf", "tinder", "comet", "heart"} {
		all = append(all, figure{n, func(p *painter, x, y int) { drawItem(p, itemLoaf+itemKind(i), x, y, 0) }})
	}
	for i := range 4 {
		all = append(all, figure{fmt.Sprintf("chime%d", i), func(p *painter, x, y int) { drawChime(p, x, y-6, i*10) }})
	}
	shot := func(n string, kind shotKind, w, h, ticks int) {
		all = append(all, figure{n, func(p *painter, x, y int) { drawShot(p, kind, x, y-h, w, h, ticks) }})
	}
	shot("spark", shotSpark, 2, 2, 0)
	shot("spanner", shotSpanner, 3, 3, 0)
	shot("ring", shotRing, 9, 3, 0)
	return all
}

// mask returns the dots that a figure draws on black, without its edge.
func mask(f figure) (string, []int) {
	var p painter
	p.reset(100, 60, black)
	f.draw(&p, 40, 60)
	var dots []int
	minX, minY := p.w, p.h*2
	for i, c := range p.dots {
		if c != black && !isEdge(c) {
			dots = append(dots, i)
			minX, minY = min(minX, i%p.w), min(minY, i/p.w)
		}
	}
	var b strings.Builder
	for _, i := range dots {
		fmt.Fprintf(&b, "%d,%d;", i%p.w-minX, i/p.w-minY)
	}
	return b.String(), dots
}

func TestShapesDiffer(t *testing.T) {
	var all []figure
	for kind := range enemyKindCount {
		if kind != enemyWarden {
			all = append(all, enemyFigure(enemyInfos[kind].name, testEnemy(t, kind, stateWalking), 0))
		}
	}
	for _, kind := range []enemyKind{enemyRolySlate, enemyRolyAmber, enemyBeetle} {
		if kind != enemyRolyAmber { // Both Rolys curl up into the same shell.
			all = append(all, enemyFigure(enemyInfos[kind].name+" curled", testEnemy(t, kind, stateShell), 0))
		}
	}
	for w := 1; w <= numWorlds; w++ {
		all = append(all, wardenFigure(t, fmt.Sprintf("warden %d", w), stateWalking, wardenLook{world: w}, 0, 0))
	}
	all = append(all, wardenFigure(t, "empty bell", stateWalking, wardenLook{world: 8, revealed: true}, 0, 0))
	all = append(all, thingFigures()[:4]...)
	all = append(all, thingFigures()[4], thingFigures()[8], thingFigures()[9], thingFigures()[10])
	for _, quest := range []int{1, 2} {
		for _, f := range []form{formSmall, formBig} {
			for _, fig := range brotherFigures(quest, f) {
				if f == formBig && strings.HasPrefix(fig.name, "duck") {
					continue // The small picture.
				}
				fig.name = fmt.Sprintf("brother %d %d %s", quest, f, fig.name)
				all = append(all, fig)
			}
		}
	}
	seen := map[string]string{}
	for _, f := range all {
		m, _ := mask(f)
		if m == "" {
			t.Errorf("%s draws nothing", f.name)
		} else if other, ok := seen[m]; ok {
			t.Errorf("%s and %s have the same shape", f.name, other)
		}
		seen[m] = f.name
	}
}

// visible returns how much of the outline of a figure can be seen on a
// background of a theme: by its own contrast of 3, or by an edge. The outline is
// what is left and right of the ends of each row and above the top. Neither the
// lower side nor the gaps inside the picture are part of it.
func visible(f figure, th theme, bg gp.Color) float64 {
	_, dots := mask(f)
	p := painter{outline: outlineOf(th)}
	p.reset(100, 60, bg)
	f.draw(&p, 40, 60)
	own := map[int]bool{}
	for _, i := range dots {
		own[i] = true
	}
	// No color has a contrast of 3 to both the dark upper sky and the light lower
	// sky of world 2, so one outline can't have it. Its dark edge has 2.77 to
	// the upper sky.
	least := 3.0
	if bg == themeFor(2, kindSurface).skyTop {
		least = 2.75
	}
	var seen, all int
	for _, i := range dots {
		for _, n := range []int{i - 1, i + 1, i - p.w} {
			if n < 0 || own[n] || between(own, n, p.w) {
				continue
			}
			all++
			c := p.dots[i]
			e := p.dots[n]
			if contrast(c, bg) >= 3 || isEdge(e) && contrast(e, bg) >= least {
				seen++
			}
		}
	}
	if all == 0 {
		return 0
	}
	return float64(seen) / float64(all)
}

// between reports whether there are dots of the figure on both sides of a place
// in its row.
func between(own map[int]bool, n, w int) bool {
	var before, after bool
	for i := n - n%w; i < n-n%w+w; i++ {
		before, after = before || own[i] && i < n, after || own[i] && i > n
	}
	return before && after
}

// Two thirds of the outline of the player, the enemies, the chimes and of all
// that hurts have a contrast of 3 to every sky and hill.
func TestContrast(t *testing.T) {
	var all []figure
	for _, quest := range []int{1, 2} {
		for _, f := range []form{formSmall, formBig, formTinder} {
			for _, fig := range brotherFigures(quest, f) {
				fig.name = fmt.Sprintf("brother %d %d %s", quest, f, fig.name)
				all = append(all, fig)
			}
		}
	}
	for kind := range enemyKindCount {
		if kind == enemyWarden {
			continue
		}
		for _, s := range []enemyState{stateWalking, stateAsleep, stateShell} {
			if s == stateShell && enemyInfos[kind].stomp != stompCurl {
				continue
			}
			for _, ticks := range []int{0, 10} {
				name := fmt.Sprintf("%s state %d tick %d", enemyInfos[kind].name, s, ticks)
				all = append(all, enemyFigure(name, testEnemy(t, kind, s), ticks))
			}
		}
	}
	for w := 1; w <= numWorlds; w++ {
		all = append(all, wardenFigure(t, fmt.Sprintf("warden %d", w), stateWalking, wardenLook{world: w}, 0, 0))
	}
	all = append(all, wardenFigure(t, "empty bell", stateWalking, wardenLook{world: 8, revealed: true}, 0, 0))
	all = append(all, thingFigures()...)
	for world := 1; world <= numWorlds; world++ {
		for _, kind := range []levelKind{kindSurface, kindUnderground, kindCastle, kindWater} {
			th := themeFor(world, kind)
			for _, bg := range []gp.Color{th.skyTop, th.skyLow, th.hillFar, th.hillNear} {
				for _, f := range all {
					if v := visible(f, th, bg); v < 2.0/3 {
						t.Errorf("world %d kind %d: %s on %06x: %.0f%% of the outline can be seen", world, kind, f.name, bg.RGB(), v*100)
					}
				}
			}
		}
	}
}

// The background colors are those of the table of the spec.
func TestBackgroundColors(t *testing.T) {
	table := [numWorlds][6]int{
		{0x3e7cb8, 0xa9d6e5, 0x7fb6a8, 0x4f9a72, 0x7a4e2d, 0xffd166},
		{0x2b5c74, 0xf2c48d, 0x6f8f8c, 0x3f6f6b, 0x8a7350, 0xff9f6b},
		{0x0e1030, 0x3b2a5a, 0x2a2550, 0x1d1a3c, 0x4a3a58, 0xffb347},
		{0x4a90a4, 0xd8ebc2, 0x8dbf7a, 0x4e8c4a, 0x6b4a2b, 0xf25f5c},
		{0x6e8faf, 0xe6eef5, 0xb4c8da, 0x8aa6c1, 0x5e6e86, 0x7bdff2},
		{0x1a1214, 0x6b3420, 0x3d241f, 0x2a1817, 0x5a3a2c, 0xff7b3a},
		{0x1b262f, 0x4c6470, 0x33454f, 0x22313a, 0x4b4f4a, 0xc9f26b},
		{0x17171a, 0x4a4a50, 0x303036, 0x222227, 0x3e3e44, 0xe8e8ec},
	}
	for i, want := range table {
		th := themeFor(i+1, kindSurface)
		got := [6]int{th.skyTop.RGB(), th.skyLow.RGB(), th.hillFar.RGB(), th.hillNear.RGB(), th.ground.RGB(), th.accent.RGB()}
		if got != want {
			t.Errorf("world %d: colors %06x, want %06x", i+1, got, want)
		}
	}
}

func TestPictureSizes(t *testing.T) {
	check := func(name string, art []string, w, h int) {
		t.Helper()
		if h > 0 && len(art) != h {
			t.Errorf("%s has %d rows, want %d", name, len(art), h)
		}
		for i, line := range art {
			if len(line) != w {
				t.Errorf("%s row %d is %d wide, want %d: %q", name, i, len(line), w, line)
			}
		}
	}
	for pose := range poseCount {
		for step := range pose.frames() {
			for _, tam := range []bool{false, true} {
				name := fmt.Sprintf("brother %s%d tam=%v", poseNames[pose], step, tam)
				check(name+" small", brotherArt(pose, false, tam, step), 6, 6)
				h := 12
				if pose == poseDuck {
					h = 6
				}
				check(name+" big", brotherArt(pose, true, tam, step), 6, h)
			}
		}
	}
	for kind, pict := range enemyPictures {
		if enemyKind(kind) == enemyWarden {
			continue
		}
		for i, art := range pict.frames {
			check(fmt.Sprintf("%s %d", enemyInfos[kind].name, i), art, len(pict.frames[0][0]), len(pict.frames[0]))
		}
	}
	for _, shell := range [][4][]string{rolyShell, beetleShell} {
		for _, art := range shell {
			check("shell", art, 6, 0)
		}
	}
	for _, art := range lyingEel {
		check("lying eel", art, 9, 5)
	}
	for w := 1; w <= numWorlds; w++ {
		e := testEnemy(t, enemyWarden, stateWalking)
		for _, look := range []wardenLook{{world: w}, {world: w, mouth: true}, {world: w, revealed: true}} {
			for _, state := range []enemyState{stateWalking, stateFlipped} {
				for _, hit := range []int{0, 5} {
					e.state, e.timer = state, hit
					check(fmt.Sprintf("warden %d %+v", w, look), wardenArt(e, look, 0), 12, 12)
				}
			}
		}
	}
	for _, art := range chimeArt {
		check("chime", art, 6, 5)
	}
	for i := range numWorlds {
		check("cap", looks[i].capArt, 6, 3)
	}
}

// Nothing panics, in any state and at any place.
func TestDrawAll(t *testing.T) {
	var p painter
	p.reset(30, 12, black)
	places := []int{-40, -3, 0, 12, 28, 40}
	for kind := range enemyKindCount {
		for state := stateAsleep; state <= stateAway; state++ {
			for _, dir := range []int{-1, 1} {
				e := testEnemy(t, kind, state)
				e.dir, e.lying = dir, kind == enemyEel && dir > 0
				for _, ticks := range []int{0, 5, 37, 1000} {
					for _, timer := range []int{0, shellCurlTicks} {
						e.timer = timer
						for _, x := range places {
							drawEnemy(&p, e, x, x/2, dotOf(e.w), ticks)
							drawWardenLook(&p, e, x, x/2, 12, ticks, wardenLook{world: ticks % 10, mouth: true})
						}
					}
				}
			}
		}
	}
	for _, x := range places {
		for kind := itemGone; kind <= itemHeart; kind++ {
			drawItem(&p, kind, x, x, 13)
		}
		for kind := shotGone; kind <= shotRing; kind++ {
			drawShot(&p, kind, x, x, 2, 2, 13)
		}
		for pose := range poseCount {
			drawBrother(&p, x, x, pose, true, true, -7, brotherColors(2, formTinder))
			scarfKnot(pose, true, true, true, -7)
		}
		for world := range numWorlds + 2 {
			for kind := kindSurface; kind <= kindWarp; kind++ {
				th := themeFor(world, kind)
				for tl := range tileCount {
					for _, n := range []around{{}, {tl, tl, tl, tl}, {tileStone, tileGround, tileBrick, tileRope}} {
						drawTileAt(&p, tl, n, x, x, th, 100)
					}
				}
				drawLift(&p, x, x, 12, th)
				drawBelfrySwing(&p, x, x, th, -1)
				drawSpring(&p, x, x, th, 9)
				drawSoot(&p, x, x, world%2 == 0)
				drawPulley(&p, x, x)
			}
		}
	}
}

// sheetMap is a room of one view with all kinds of tiles.
var sheetMap = []string{
	"                ",
	"             |  ",
	"  B?Bm=====  |  ",
	"             |  ",
	" o h        X|  ",
	"    []     XX|  ",
	" XX ()  u XXX|  ",
	"XXX ()    III|  ",
	"              ! ",
	"        y  [] ==",
	"  @     #  ()   ",
	"#######^^###  ##",
	"#######^^###  ##",
}

// sheetWorld is the room as a level of a world, with lifts, a vine and a lying
// flue.
func sheetWorld(t testing.TB, world int, kind levelKind) *world {
	t.Helper()
	lv, err := parseLevel("levels/1-1.txt", "name: Sheet\nkind: surface\ntime: 400\nflue: 11 room r 2\n"+
		"lying: 8 3 3\nlift: 0 2 2 pair 4 1 0\n\nmap:\n"+strings.Join(sheetMap, "\n")+
		"\n\nroom: r underground\nexit: 5 main 3\n"+strings.Repeat("                \n", rows-2)+"     []         \n################\n")
	if err != nil {
		t.Fatal(err)
	}
	lv.world, lv.areas[0].kind = world, kind
	w := newWorld(lv, 1, newPlayerState(), 1)
	a := w.here()
	for row := 5; row < 9; row++ {
		a.setTile(7, row, tileVine)
	}
	return w
}

// sheet writes a picture as name.png, a dot 12x12 pixels, with its names as
// name.txt.
func sheet(t *testing.T, dir, name string, p *painter) {
	t.Helper()
	const s = 12
	img := image.NewRGBA(image.Rect(0, 0, p.w*s, p.h*2*s))
	rgb := func(c gp.Color) color.RGBA {
		if gp.Uses8BitColors() {
			c = from8Bit(c.Xterm())
		}
		return color.RGBA{c.R, c.G, c.B, 255}
	}
	var text strings.Builder
	for y := range p.h * 2 {
		for x := range p.w {
			for dy := range s {
				for dx := range s {
					img.SetRGBA(x*s+dx, y*s+dy, rgb(p.dots[y*p.w+x]))
				}
			}
		}
	}
	for y := range p.h {
		for x := range p.w {
			l := p.letters[y*p.w+x]
			if l.ch == 0 {
				text.WriteByte(' ')
				continue
			}
			text.WriteRune(l.ch)
			for dy := range 20 {
				for dx := range 12 {
					if glyphDot(l.ch, dx/4, dy/4) {
						img.SetRGBA(x*s+dx, y*2*s+2+dy, rgb(l.fg))
					}
				}
			}
		}
		text.WriteByte('\n')
	}
	if err := os.WriteFile(filepath.Join(dir, name+".txt"), []byte(text.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(filepath.Join(dir, name+".png"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
}

// from8Bit is the color of an index of the 256 colors, from 16 on.
func from8Bit(n uint8) gp.Color {
	if n >= 232 {
		v := 8 + 10*(n-232)
		return gp.NewColor(v, v, v)
	}
	steps := [6]uint8{0, 95, 135, 175, 215, 255}
	i := int(n) - 16
	return gp.NewColor(steps[i/36%6], steps[i/6%6], steps[i%6])
}

type sheetRow struct {
	name    string
	figures []figure
}

// rowSheet draws rows of figures with their names on the sky of a world, and
// the lower part of each row on its near hills.
func rowSheet(t *testing.T, dir, name string, world, cell, height int, table []sheetRow) {
	t.Helper()
	columns := 0
	for _, r := range table {
		columns = max(columns, len(r.figures))
	}
	th := themeFor(world, kindSurface)
	lines := (height+1)/2 + 2
	p := painter{outline: outlineOf(th)}
	p.reset(10+columns*cell, len(table)*lines, th.skyLow)
	for i, r := range table {
		y := i * lines
		p.fill(0, y*2+lines, p.w, lines-2, th.hillNear)
		p.fill(0, (y+lines)*2-2, p.w, 2, th.ground)
		p.text(0, y+1, r.name, colorWhite)
		for k, f := range r.figures {
			x := 10 + k*cell
			p.text(x, y, f.name, colorWhite)
			f.draw(&p, x+1, (y+lines)*2-2)
		}
	}
	sheet(t, dir, name, &p)
}

// writeSheets writes all pictures and the sets of tiles of all worlds.
func writeSheets(t *testing.T, dir string) {
	t.Helper()
	var brothers []sheetRow
	for _, quest := range []int{1, 2} {
		name := [2]string{"pip", "tam"}[quest-1]
		for i, f := range []form{formSmall, formBig, formTinder} {
			all := brotherFigures(quest, f)
			label := name + " " + []string{"small", "big", "tinder"}[i]
			brothers = append(brothers, sheetRow{label, all[:len(all)/2+1]}, sheetRow{"", all[len(all)/2+1:]})
		}
	}
	var enemies []sheetRow
	for kind := range enemyKindCount {
		if kind == enemyWarden {
			continue
		}
		walk := testEnemy(t, kind, stateWalking)
		right := testEnemy(t, kind, stateWalking)
		right.dir = 1
		r := sheetRow{strings.TrimPrefix(enemyInfos[kind].name, "long "), []figure{
			enemyFigure("walk", walk, 0), enemyFigure("step", walk, 10), enemyFigure("right", right, 0),
			enemyFigure("sleep", testEnemy(t, kind, stateAsleep), 0), enemyFigure("flip", testEnemy(t, kind, stateFlipped), 0),
		}}
		switch enemyInfos[kind].stomp {
		case stompSquash:
			r.figures = append(r.figures, enemyFigure("flat", testEnemy(t, kind, stateSquashed), 0))
		case stompCurl:
			waking := testEnemy(t, kind, stateShell)
			waking.timer = shellCurlTicks
			r.figures = append(r.figures, enemyFigure("curl", testEnemy(t, kind, stateShell), 0),
				enemyFigure("wake", waking, 0), enemyFigure("kick", testEnemy(t, kind, stateKicked), 0))
		}
		if kind == enemyEel {
			lying := testEnemy(t, kind, stateWalking)
			lying.lying = true
			r.figures = append(r.figures, enemyFigure("lying", lying, 0))
		}
		if kind == enemyWheel || kind == enemyWheelLong {
			continue // In a sheet of their own.
		}
		enemies = append(enemies, r)
	}
	var wardens []sheetRow
	for w := 1; w <= numWorlds; w++ {
		look := wardenLook{world: w}
		r := sheetRow{[]string{"dimmer", "brine", "gloam", "thresh", "rime", "slagg", "gale", "hush"}[w-1], []figure{
			wardenFigure(t, "sleep", stateAsleep, look, 0, 0), wardenFigure(t, "walk", stateWalking, look, 0, 0),
			wardenFigure(t, "step", stateWalking, look, 12, 0),
			wardenFigure(t, "mouth", stateWalking, wardenLook{world: w, mouth: true}, 0, 0),
			wardenFigure(t, "hit", stateWalking, look, 3, 5), wardenFigure(t, "fall", stateFlipped, look, 0, 0),
		}}
		if w == numWorlds {
			r.figures = append(r.figures, wardenFigure(t, "empty", stateWalking, wardenLook{world: w, revealed: true}, 0, 0))
		}
		wardens = append(wardens, r)
	}
	for _, world := range []int{1, 3, 5, 7} {
		rowSheet(t, dir, fmt.Sprintf("brothers-%d", world), world, 9, 12, brothers)
		rowSheet(t, dir, fmt.Sprintf("enemies-%d", world), world, 12, 10, enemies)
		rowSheet(t, dir, fmt.Sprintf("things-%d", world), world, 11, 7, []sheetRow{
			{"items", thingFigures()[:8]}, {"shots", thingFigures()[8:]},
		})
	}
	rowSheet(t, dir, "wardens-1", 1, 15, 14, wardens)
	rowSheet(t, dir, "wardens-8", 8, 15, 14, wardens)

	var p painter
	th := themeFor(1, kindSurface)
	p.reset(160, 40, th.skyLow)
	for i, kind := range []enemyKind{enemyWheel, enemyWheelLong} {
		e := testEnemy(t, kind, stateWalking)
		e.phase = 20
		drawEnemy(&p, e, 10+i*50, 20+i*10, dotOf(e.w), 0)
		p.text(2+i*50, 0, enemyInfos[kind].name, colorDark)
	}
	sheet(t, dir, "wheels", &p)
	motionSheets(t, dir)

	scene := func(name string, world int, kind levelKind) {
		var p painter
		p.reset(logicalW, levelH+hudRows, black)
		w := sheetWorld(t, world, kind)
		drawWorld(&p, w)
		p.text(1, 0, name, colorWhite)
		sheet(t, dir, name, &p)
	}
	for world := 1; world <= numWorlds; world++ {
		scene(fmt.Sprintf("tiles-%d", world), world, kindSurface)
	}
	scene("tiles-below", 1, kindUnderground)
	scene("tiles-castle", 4, kindCastle)
	scene("tiles-water", 2, kindWater)
}

// motionSheets writes the brothers of 1-1 in motion, with the colors of worlds
// 1, 3 and 5: 8 pictures of a run, a skid and a jump side by side, small and
// big.
func motionSheets(t *testing.T, dir string) {
	t.Helper()
	const cols, frames = 24, 8
	run := action{dir: 1, run: true}
	moves := []struct {
		name  string
		in    action
		ticks int // Between two pictures.
	}{
		{"run", run, 2},
		{"skid", action{dir: -1, run: true}, 2},
		{"jump", action{dir: 1, run: true, jump: true}, 6},
	}
	lv, err := loadLevel("1-1")
	if err != nil {
		t.Fatal(err)
	}
	for _, sheetOf := range []struct {
		big   bool
		world int
	}{{false, 1}, {false, 3}, {false, 5}, {true, 1}, {true, 3}, {true, 5}} {
		big := sheetOf.big
		lv.world = sheetOf.world
		var out painter
		const lines = 24 // Characters of a strip, high enough for a jump.
		out.reset(cols*frames, lines*len(moves), black)
		for i, m := range moves {
			ps := newPlayerState()
			if big {
				ps.form = formBig
			}
			w := newWorld(lv, 1, ps, 1)
			for range 50 {
				w.tick(run)
			}
			for f := range frames {
				for range m.ticks {
					w.tick(m.in)
				}
				var p painter
				p.reset(96, 41, black)
				v := drawWorld(&p, w)
				x0, y0 := v.x(w.p.x)-9, v.top*2+13*tileDots-lines*2-6
				for y := range lines * 2 {
					for x := range cols - 1 {
						out.dot(f*cols+x, i*lines*2+y, p.at(x0+x, y0+y))
					}
				}
			}
			out.text(1, i*lines, m.name, colorWhite)
		}
		name := "motion-small"
		if big {
			name = "motion-big"
		}
		sheet(t, dir, fmt.Sprintf("%s-%d", name, sheetOf.world), &out)
	}
}

// The outline of an actor is the same on every background and in the same places
// on every run: it depends on the picture and the theme only.
func TestOutlineStaysPut(t *testing.T) {
	th := themeFor(1, kindSurface)
	for _, f := range brotherFigures(1, formBig) {
		var on [2]painter
		for i, bg := range []gp.Color{th.skyTop, hex(0x010101)} {
			on[i].outline = outlineOf(th)
			on[i].reset(100, 60, bg)
			f.draw(&on[i], 40, 60)
		}
		for i := range on[0].dots {
			a, b := on[0].dots[i], on[1].dots[i]
			if (a != th.skyTop || b != hex(0x010101)) && a != b {
				t.Fatalf("%s: dot %d,%d depends on what is behind", f.name, i%on[0].w, i/on[0].w)
			}
		}
	}
}
