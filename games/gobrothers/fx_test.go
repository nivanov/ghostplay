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
	"os"
	"slices"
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

// Tests and pictures of the backdrop, the weather, the light and the effects.
// The pictures are written with -run FxPictures -snap <folder>.

// fxLevel is a small level with all that the effects need: drums and bricks, a
// flue that can be entered, and in a castle a bridge over bronze.
func fxLevel(t testing.TB, world int, kind string) *level {
	t.Helper()
	all := []string{
		"", "", "", "", "", "", "",
		"       BB?B         ooo",
		"",
		"                  []",
		"  @               ()                                         |",
		"######################  ########################################",
		"######################  ########################################",
	}
	header := "flue: 18 room cave 2\n"
	if kind == "castle" {
		all[10] = "  @               ()                          G       !"
		all[11] = "######################  ################=============#########"
		all[12] = "######################^^################^^^^^^^^^^^^^#########"
		header += "bridge: 40 11 13\n"
	}
	for i := range all {
		all[i] += strings.Repeat(" ", 70-len(all[i]))
	}
	room := strings.Repeat("                \n", 9) +
		"             [] \n             () \n################\n################\n"
	data := "name: Effects\nkind: " + kind + "\ntime: 400\nworld: " + fmt.Sprint(world) + "\n" + header +
		"\nmap:\n" + strings.Join(all, "\n") + "\n\nroom: cave underground\nexit: 13 main 3\n" + room
	lv, err := parseLevel("levels/fx.txt", data)
	if err != nil {
		t.Fatal(err)
	}
	return lv
}

// fxShot plays a level with its effects, and draws it.
type fxShot struct {
	t  testing.TB
	w  *world
	fx *effects
	p  painter
}

func newFxShot(t testing.TB, world int, kind string, f form) *fxShot {
	ps := newPlayerState()
	ps.form = f
	return &fxShot{t: t, w: newWorld(fxLevel(t, world, kind), 1, ps, 1), fx: newEffects()}
}

// frames plays frames with the same keys.
func (s *fxShot) frames(n int, in action) {
	for range n {
		for range ticksPerFrame {
			s.fx.events(s.w, s.w.tick(in))
		}
		s.fx.update(s.w)
	}
}

func (s *fxShot) draw() []gp.Color {
	s.p.reset(96, 41, colorDark)
	drawScene(&s.p, s.w, s.fx)
	return slices.Clone(s.p.dots)
}

// write writes the picture as text and PNG, if -snap is given.
func (s *fxShot) write(name string) {
	s.draw()
	if *snapDir == "" {
		return
	}
	t := s.t.(*testing.T)
	if err := os.MkdirAll(*snapDir, 0o755); err != nil {
		t.Fatal(err)
	}
	c := &testContext{term: gp.MustDim(s.p.w, s.p.h)}
	c.canvas = gp.NewCanvas(c.term, gp.NewPixelBg(' ', colorDark, colorDark))
	s.p.flush(c.canvas, 0, 0)
	writeSnap(t, c, name)
}

// differ is the number of dots that are not the same.
func differ(a, b []gp.Color) int {
	n := 0
	for i := range a {
		if a[i] != b[i] {
			n++
		}
	}
	return n
}

func TestFxPictures(t *testing.T) {
	for world := 1; world <= numWorlds; world++ {
		for _, kind := range areaKinds {
			s := newFxShot(t, world, kind, formBig)
			s.frames(30, action{dir: 1})
			s.write(fmt.Sprintf("world%d-%s", world, kind))
		}
	}

	// 8 frames in a row of a run.
	s := newFxShot(t, 1, "surface", formBig)
	s.frames(30, run)
	last := s.draw()
	for i := range 8 {
		s.frames(1, run)
		if differ(last, s.draw()) == 0 {
			t.Errorf("frame %d of the run is the same as the one before", i)
		}
		last = s.draw()
		s.write(fmt.Sprintf("run%d", i))
	}

	// Each effect in its middle.
	x := func(s *fxShot) int32 { return int32(s.w.p.x / unit) }
	emit := func(s *fxShot, e event) { s.fx.events(s.w, []event{e}) }
	for _, c := range []struct {
		name  string
		world int
		kind  string
		setup func(s *fxShot)
	}{
		{"iris", 1, "surface", func(s *fxShot) { s.fx.iris.open(irisStartFrames); s.frames(8, idle) }},
		{"wave", 1, "surface", func(s *fxShot) {
			s.w.scroll, s.w.p.x = 47*tileSize, 55*tileSize
			s.frames(2, idle)
			s.fx.ringBell(s.w, 61*tileCols, 60, 4)
			s.frames(12, idle)
		}},
		{"arcs", 1, "surface", func(s *fxShot) {
			emit(s, event{kind: evDrum, x: 9 * tileUnits, y: 7 * tileUnits})
			emit(s, event{kind: evChime, x: 5 * tileUnits, y: 8 * tileUnits})
			s.frames(3, idle)
		}},
		{"brick", 1, "surface", func(s *fxShot) {
			emit(s, event{kind: evBrickBreak, x: 7 * tileUnits, y: 7 * tileUnits, a: 1})
			emit(s, event{kind: evPoints, x: 8 * tileUnits, y: 7 * tileUnits, a: 50})
			s.frames(6, idle)
		}},
		{"skid", 1, "surface", func(s *fxShot) { s.frames(35, run); s.frames(5, left) }},
		{"speed", 1, "surface", func(s *fxShot) { s.frames(40, run) }},
		{"land", 2, "surface", func(s *fxShot) {
			emit(s, event{kind: evLand, x: x(s) + 5, y: 11 * tileUnits, b: 8})
			s.frames(2, idle)
		}},
		{"comet", 3, "surface", func(s *fxShot) { s.w.p.comet = 600; s.frames(25, run) }},
		{"spark", 6, "underground", func(s *fxShot) {
			s.w.ps.form = formTinder
			s.frames(1, action{run: true, dir: 1})
			s.frames(5, idle)
		}},
		{"gray", 8, "surface", func(s *fxShot) { s.frames(20, right) }},
		{"spread", 8, "castle", func(s *fxShot) {
			emit(s, event{kind: evBellFree, x: x(s), y: 11 * tileUnits})
			s.frames(15, idle)
		}},
		{"lost", 1, "surface", func(s *fxShot) {
			s.frames(10, right)
			s.w.die(deathHit)
			s.fx.events(s.w, s.w.events)
			s.frames(30, idle)
		}},
		{"grow", 1, "surface", func(s *fxShot) {
			s.w.ps.form, s.w.p.h = formSmall, smallHeight
			s.w.grow(formBig)
			s.frames(9, idle)
		}},
		{"flue", 1, "surface", func(s *fxShot) {
			s.w.p.x, s.w.p.y = 18*tileSize+3*unit, 9*tileSize
			s.frames(7, duck)
		}},
		{"dark", 3, "castle", func(s *fxShot) {
			s.w.scroll, s.w.p.x = 36*tileSize, 40*tileSize
			s.frames(20, idle)
			s.w.here().boss.lamps = 60
		}},
		{"ring", 2, "castle", func(s *fxShot) {
			sh := shot{kind: shotRing}
			sh.w, sh.h = ringWidth, ringHeight
			sh.x, sh.y = 6*tileSize, 10*tileSize
			s.w.here().shots = append(s.w.here().shots, sh)
		}},
		{"bridge", 1, "castle", func(s *fxShot) {
			s.w.scroll, s.w.p.x = 40*tileSize, 52*tileSize
			s.frames(2, idle)
			s.w.pullLever(54, 10)
			s.frames(20, idle)
		}},
		{"bell", 1, "castle", func(s *fxShot) {
			s.w.scroll, s.w.p.x = 40*tileSize, 53*tileSize
			s.frames(2, idle)
			s.w.pullLever(54, 10)
			s.frames(75, idle)
		}},
	} {
		s := newFxShot(t, c.world, c.kind, formBig)
		s.frames(2, idle)
		c.setup(s)
		s.write("effect-" + c.name)
	}
}

// withColors runs a test of color effects also where there are 256 colors.
func withColors(t *testing.T) {
	old := eightBit
	eightBit = false
	t.Cleanup(func() { eightBit = old })
}

// Each effect changes the picture, and none changes the world.
func TestEffectsShow(t *testing.T) {
	withColors(t)
	for _, c := range []struct {
		name string
		add  func(s *fxShot)
	}{
		{"iris", func(s *fxShot) { s.fx.iris.open(20) }},
		{"wave", func(s *fxShot) { s.fx.wave = circleWave{x: 40, y: 40, age: 8, strength: 1, on: true} }},
		{"arc", func(s *fxShot) { s.fx.arcs = []arc{{x: 40, y: 30, age: 3, color: colorWhite}} }},
		{"shake", func(s *fxShot) { s.fx.shake = 3 }},
		{"lost life", func(s *fxShot) { s.fx.lost = grayFrames }},
		{"brick", func(s *fxShot) { s.fx.brick(40, 30, 1) }},
		{"bell", func(s *fxShot) { s.fx.bell = risingBell{x: 60, y: 60, age: 30, on: true} }},
		{"tail", func(s *fxShot) { s.fx.tail = [][2]int{{30, 40}, {26, 40}, {22, 40}} }},
	} {
		s := newFxShot(t, 1, "surface", formBig)
		before := s.draw()
		rng := s.w.rng
		c.add(s)
		if differ(before, s.draw()) == 0 {
			t.Errorf("%s does not show", c.name)
		}
		if s.w.rng != rng {
			t.Errorf("%s changes the world", c.name)
		}
	}
}

// The backdrop is the same each time, and a loop that sets the view back does
// not make it jump.
func TestBackdropDependsOnThePosition(t *testing.T) {
	for world := 1; world <= numWorlds; world++ {
		for _, kind := range areaKinds {
			w := newFxShot(t, world, kind, formSmall).w
			draw := func(scroll, shift int) []gp.Color {
				var p painter
				p.reset(96, 41, colorDark)
				v := newView(96, 41, scroll*tileSize, 70)
				drawBackdrop(&p, v, w, themeFor(world, w.here().def.kind), shift)
				return p.dots
			}
			if differ(draw(10, 0), draw(10, 0)) != 0 {
				t.Errorf("world %d %s: not the same twice", world, kind)
			}
			if n := differ(draw(10, 0), draw(6, 4*tileCols)); n != 0 {
				t.Errorf("world %d %s: %d dots jump when the view is set back", world, kind, n)
			}
		}
	}
}

// Weather covers at most 2% of the characters.
func TestWeatherIsThin(t *testing.T) {
	for world := 1; world <= numWorlds; world++ {
		s := newFxShot(t, world, "surface", formSmall)
		for _, ticks := range []int{10, 500, 3001} {
			s.w.ticks = ticks
			for _, size := range []struct{ w, h int }{{96, 41}, {200, 60}} {
				var p painter
				p.reset(size.w, size.h, colorDark)
				v := newView(size.w, size.h, 0, 70)
				drawWeather(&p, v, s.w, 0)
				n := 0
				for y := range p.h {
					for x := range p.w {
						if p.dots[2*y*p.w+x] != colorDark || p.dots[(2*y+1)*p.w+x] != colorDark {
							n++
						}
					}
				}
				if n == 0 || n > size.w*size.h/50 {
					t.Errorf("world %d, %dx%d: weather in %d characters", world, size.w, size.h, n)
				}
			}
		}
	}
}

// The light of the surface is added in at most 8 steps within its radius.
func TestSurfaceLightSteps(t *testing.T) {
	var p painter
	p.reset(96, 41, hex(0x202020))
	v := newView(96, 41, 0, 70)
	addLight(&p, v, glow{x: 48, y: 40, r: 14, power: 1, color: rgb{1, 1, 1}})
	seen := map[gp.Color]bool{}
	for i, c := range p.dots {
		if c == hex(0x202020) {
			continue
		}
		seen[c] = true
		if dx, dy := i%p.w-48, i/p.w-40; dx*dx+dy*dy > 14*14 {
			t.Fatalf("light outside of the radius at %d,%d", dx, dy)
		}
	}
	if len(seen) == 0 || len(seen) > surfaceSteps {
		t.Errorf("%d steps", len(seen))
	}
}

// World 8 has no color far from the player and all near them.
func TestSilentCityIsGray(t *testing.T) {
	withColors(t)
	s := newFxShot(t, 8, "surface", formBig)
	s.draw()
	far := s.p.at(90, 50)
	if diff := int(far.R) - int(far.B); diff < -2 || diff > 2 {
		t.Errorf("color %v far from the player", far)
	}
	colorful := false
	for y := 40; y < 70; y++ {
		for x := range 30 {
			c := s.p.at(x, y)
			colorful = colorful || abs(int(c.R)-int(c.B)) > 40
		}
	}
	if !colorful {
		t.Error("no color around the player")
	}
}

func TestShakingNeverInARun(t *testing.T) {
	s := newFxShot(t, 1, "surface", formSmall)
	s.frames(40, run)
	s.fx.shakeFor(s.w)
	if s.fx.shake != 0 {
		t.Error("shakes while the player runs")
	}
	s = newFxShot(t, 1, "surface", formSmall)
	s.fx.shakeFor(s.w)
	n := 0
	for ; s.fx.shake > 0 && n < 100; n++ {
		s.frames(1, idle)
	}
	if n == 0 || n > shakeFrames {
		t.Errorf("shakes for %d frames", n)
	}
}

// The scarf is straight at full speed. When the player stands, it ends above
// the ground on their back, also in a wind.
func TestScarf(t *testing.T) {
	var s scarf
	s.reset()
	for _, dir := range []int{1, -1} {
		for _, floor := range []float32{0, 2, 6} {
			for _, wind := range []float32{0, 0.8, -1.4} {
				for i := range 120 {
					s.update(scarfMove{dir: dir, wind: wind, standing: true, onGround: true, floor: floor})
					for k := 1; k < scarfPoints; k++ {
						if i > 20 && (s.y[k] > floor || s.x[k]*float32(-dir) < 0) {
							t.Fatalf("dir %d floor %v wind %v: in the ground or in front: %v %v", dir, floor, wind, s.x, s.y)
						}
					}
				}
			}
		}
	}
	full := float32(runSpeed*ticksPerFrame*tileCols) / tileSize
	for range 10 {
		s.update(scarfMove{vx: full, dir: 1, onGround: true, floor: 4})
	}
	if s.x[scarfPoints-1] > -6 || s.y[scarfPoints-1] > 2 || s.y[scarfPoints-1] < -2 {
		t.Errorf("not straight back: %v %v", s.x, s.y)
	}
}

// The ground has no holes behind a runner, and none to the side of one who
// stands.
func TestBentGroundIsWhole(t *testing.T) {
	s := newFxShot(t, 1, "surface", formSmall)
	s.frames(30, run)
	v := newView(96, 41, s.w.scroll, s.w.here().def.width)
	s.draw()
	y := v.top*2 + 11*tileDots
	under := v.x(s.w.p.midX())
	sky := s.p.at(under, y-20)
	for x := v.x0; x < under-3; x++ {
		if s.w.here().tileAt((x-v.x0+v.left)/tileCols, 11) != tileGround {
			continue
		}
		if c := s.p.at(x, y); c == s.p.at(x, y-1) || c == sky {
			t.Errorf("column %d: the upper edge of the ground is missing", x)
		}
	}
}

// With the lamps out, of a Warden only the eyes and the rim of the bell glow,
// and the player can still be seen.
func TestWhatGlowsInTheDark(t *testing.T) {
	s := newFxShot(t, 3, "castle", formBig)
	s.w.scroll, s.w.p.x = 36*tileSize, 40*tileSize
	s.frames(20, idle)
	s.w.here().boss.lamps = 60
	s.draw()
	v := newView(96, 41, s.w.scroll, s.w.here().def.width)
	e := &s.w.here().enemies[s.w.here().warden()]
	bright := 0
	for y := v.y(e.y) - 14; y < v.y(e.y); y++ {
		for x := v.x(e.x) - 2; x < v.x(e.x)+dotOf(e.w)+2; x++ {
			if luma(s.p.at(x, y)) > 100 {
				bright++
			}
		}
	}
	if bright == 0 || bright > 30 {
		t.Errorf("%d bright dots of the Warden", bright)
	}
	scarf := brotherColors(1, formBig)['f']
	if !slices.Contains(s.p.dots, scarf) {
		t.Error("the scarf does not show")
	}
}

// The lamps of the right way of a loop swing, and the picture of the lamps is
// the same after the world is set back.
func TestLoopLamps(t *testing.T) {
	lv := testLevel(t, "loop: 10 21 at 15 right 2 ways 2-5 7-10", "  @", strings.Repeat("#", 80))
	lv.areas[0].kind = kindCastle
	w := newWorld(lv, 1, newPlayerState(), 1)
	at := func(scroll, ticks int) []lamp {
		w.ticks = ticks
		all := loopLamps(newView(96, 41, scroll*tileSize, w.here().def.width), w)
		for i := range all {
			all[i].x -= scroll * tileCols // As seen on the screen.
		}
		return all
	}
	still, swung := at(8, 0), at(8, 16)
	if len(still) == 0 || len(still) != len(swung) {
		t.Fatalf("%d and %d lamps", len(still), len(swung))
	}
	for i := range still {
		if moved, right := still[i] != swung[i], still[i].y > 4*tileDots; moved != right {
			t.Errorf("lamp %+v: swings %v", still[i], moved)
		}
	}
	// At <to> the view is set back by the length of the loop to <from>. The
	// lamps between the ends of the view have to be at the same places.
	inView := func(all []lamp) []lamp {
		return slices.DeleteFunc(all, func(l lamp) bool { return l.x < 0 || l.x >= 96 })
	}
	if a, b := inView(at(14, 0)), inView(at(3, 0)); !slices.Equal(a, b) {
		t.Errorf("the lamps jump:\n%v\n%v", a, b)
	}
}

// With 8-bit colors the sky has one color for each band, and there is no light
// map and no color effect.
func TestFewColors(t *testing.T) {
	defer func(old bool) { eightBit = old }(eightBit)
	eightBit = true
	for _, kind := range []string{"underground", "castle"} {
		s := newFxShot(t, 8, kind, formBig)
		s.fx.lost = grayFrames
		s.fx.wave = circleWave{x: 40, y: 40, age: 8, strength: 1, on: true}
		var buf lightMap
		s.draw()
		v := newView(96, 41, s.w.scroll, s.w.here().def.width)
		before := slices.Clone(s.p.dots)
		applyLight(&s.p, v, s.w, 0, 0, &buf)
		silenceRings(&s.p, v, s.w)
		if differ(before, s.p.dots) != 0 || len(buf) != 0 {
			t.Errorf("%s: there is light", kind)
		}
		if s.fx.grade(&s.p, v, s.w) {
			t.Errorf("%s: the colors fade", kind)
		}
	}
}

// Through the scenes: world 8 is gray, the color runs over the city after the
// lever, and in the pause the world stands still while the scarf moves.
func TestEffectsInTheScenes(t *testing.T) {
	withColors(t)
	g := sceneGame(t, "")
	g.load = func(at stage) (*level, error) { return fxLevel(t, numWorlds, "castle"), nil }
	g.exists = func(stage) bool { return true }
	g.begin(1, stage{numWorlds, 4})
	c := newContext(t, g, 96, 41)
	c.cur = g.play.screen
	c.waitFor("play", c.playing)
	shot := func(name string) {
		if *snapDir != "" {
			if err := os.MkdirAll(*snapDir, 0o755); err != nil {
				t.Fatal(err)
			}
			writeSnap(t, c, "scene-"+name)
		}
	}
	// colorful is the number of characters of the level with a clear color.
	colorful := func() int {
		n := 0
		for y := hudRows; y < 41; y++ {
			for x := range 96 {
				bg, _ := c.canvas.ZPixel(x, y).Px.Bg()
				if int(max(bg.R, bg.G, bg.B))-int(min(bg.R, bg.G, bg.B)) > 40 {
					n++
				}
			}
		}
		return n
	}
	w := g.play.w
	w.scroll, w.p.x = 40*tileSize, 53*tileSize
	c.wait(30)
	shot("world8")
	before := colorful()

	scarfColor := brotherColors(1, w.ps.form)['f']
	scarfAt := func() string {
		var sb strings.Builder
		for y := hudRows; y < 41; y++ {
			for x := range 96 {
				px := c.canvas.ZPixel(x, y).Px
				bg, _ := px.Bg()
				dark := scarfColor.Darker(0.55) // As the pause darkens it.
				if bg == dark || px.Fg == dark {
					fmt.Fprint(&sb, x, ",", y, " ")
				}
			}
		}
		return sb.String()
	}
	c.frame(gp.KeyLoP)
	ticks, seen := w.ticks, map[string]bool{}
	for i := range 40 {
		c.wait(1)
		seen[scarfAt()] = true
		if i == 5 || i == 20 {
			shot(fmt.Sprintf("pause%d", i))
		}
	}
	if w.ticks != ticks || len(seen) < 2 {
		t.Errorf("paused: %d ticks, %d pictures of the scarf", w.ticks-ticks, len(seen))
	}
	c.frame(gp.KeyLoP)

	w.pullLever(54, 10)
	c.waitFor("the free bell", func() bool { return w.here().boss.freed })
	c.wait(60)
	shot("spread")
	if after := colorful(); after <= before+50 {
		t.Errorf("the color does not come back: %d characters before, %d after", before, after)
	}
}
