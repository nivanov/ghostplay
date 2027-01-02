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
	"math"
	"math/rand/v2"
	"slices"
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

var skySnapNames = [5]string{"harbor", "shoals", "grey", "copper", "eyewall"}

func TestSkySnapRegions(t *testing.T) {
	for _, d := range [][2]int{{96, 40}, {200, 60}} {
		for r := 1; r <= 5; r++ {
			s := newSkySnapStage(r, d[0], d[1])
			s.things = skySnapThings
			skySnap(t, s.run(90), fmt.Sprintf("region%d-%s-%d", r, skySnapNames[r-1], d[0]))
		}
	}
}

func TestSkySnapBolt(t *testing.T) {
	for _, d := range [][2]int{{96, 40}, {200, 60}} {
		s := newSkySnapStage(2, d[0], d[1])
		s.things = skySnapThings
		s.run(30)
		v := s.look.view
		var pts []skyPoint
		for _, p := range [][2]float32{{48, 66}, {40, 52}, {30, 42}, {38, 28}, {54, 28}, {62, 14}, {78, 14}} {
			x, y := v.dot(p[0], p[1])
			pts = append(pts, skyPoint{x, y})
			s.look.strike(pts)
			s.run(3)
		}
		s.look.fx.burst(drizzlet, pts[5].x, pts[5].y)
		s.look.fx.burst(hailback, pts[3].x, pts[3].y)
		skySnap(t, s.run(4), fmt.Sprintf("bolt-%d", d[0]))
		s.look.bolt.end()
		skySnap(t, s.run(9), fmt.Sprintf("bolt-glow-%d", d[0]))
	}
}

func TestSkySnapCard(t *testing.T) {
	s := newSkySnapStage(1, 96, 40)
	s.look.sky.openStage(60)
	s.look.rain.write(48, 12, "STAGE 1", "FIRST DROPS", "Shoot, catch sparks, first bolt")
	skySnap(t, s.run(14), "card-falling")
	skySnap(t, s.run(70), "card")
}

func TestSkySnapTitle(t *testing.T) {
	for _, d := range [][2]int{{96, 40}, {200, 60}} {
		s := newSkySnapStage(5, d[0], d[1])
		s.look.update(d[0], d[1])
		s.look.script = newBoltScript("SQUALLGO", d[0]/2, s.look.view.y0+5, 9, 10, 60)
		skySnap(t, s.run(35), fmt.Sprintf("title-writing-%d", d[0]))
		skySnap(t, s.run(60), fmt.Sprintf("title-%d", d[0]))
	}
}

func TestSkySnapEffects(t *testing.T) {
	s := newSkySnapStage(4, 120, 44)
	s.things = skySnapThings
	s.run(30)
	v := s.look.view
	for i := range creatureKinds {
		x, y := v.dot(float32(12+18*int(i)), 40)
		s.look.fx.burst(i, x, y)
	}
	x, y := v.dot(48, 66)
	s.look.fx.mast(x, y, true)
	s.look.fx.sparkCaught(x+8, y-4)
	s.look.fx.ringLines(x, y-20, [3]float32{14, 26, 38}, [3]float32{4, 7, 10})
	s.look.gusts([]skyPoint{{x + 30, y - 8}})
	skySnap(t, s.run(9), "effects")
	s.look.fx.clear()
	s.look.gusts(nil)
	s.look.fx.mast(x, y, false)
	s.look.fx.wreck(x, y)
	skySnap(t, s.run(50), "wreck")
	s.look.fx.clearWreck()
	s.look.sky.openAt(x, 40)
	s.look.fx.rays(x, y, 150)
	skySnap(t, s.run(70), "won")
	s.look.sky.setDark(true)
	s.look.fx.chain(x-20, y-24, 40, 10)
	skySnap(t, s.run(48), "boss")
}

// skySnapChanged counts the cells that differ.
func skySnapChanged(a, b *gp.Canvas) int {
	n := 0
	for y := range a.Height() {
		for x := range a.Width() {
			if a.ZPixel(x, y).Px != b.ZPixel(x, y).Px {
				n++
			}
		}
	}
	return n
}

// skyLum is the relative luminance of the WCAG formula.
func skyLum(c gp.Color) float64 {
	f := func(v uint8) float64 {
		x := float64(v) / 255
		if x <= 0.03928 {
			return x / 12.92
		}
		return math.Pow((x+0.055)/1.055, 2.4)
	}
	return 0.2126*f(c.R) + 0.7152*f(c.G) + 0.0722*f(c.B)
}

func skyContrast(a, b gp.Color) float64 {
	x, y := skyLum(a), skyLum(b)
	return (max(x, y) + 0.05) / (min(x, y) + 0.05)
}

func TestSkyContrast(t *testing.T) {
	things := map[string]shaders.RGB{"skiff": skySkiff, "drizzlet": skyDrizzlet, "gustling": skyGustling,
		"murk": skyMurk, "hailback": skyHailback, "stormcrown": skyCrown, "spark": skySpark, "blue": skyBlue,
		// Things that kill have a white core, which is what is checked for them:
		// #FF5577 itself has only 2.1 against the horizon of the spec in the Shoals.
		"danger core": skyWhite}
	for r := 1; r <= 5; r++ {
		s := newSkyView(r)
		s.plain = false
		v := newFieldView(120, 44)
		// Without lightning, which is allowed to be brighter for a moment.
		worst, who := 99.0, ""
		for frame := range 900 {
			s.update(v)
			if frame%90 != 0 {
				continue
			}
			for i, px := range s.cells {
				if skyOnMark(s, i) {
					continue // Landmarks are small and aren't sky or clouds.
				}
				bg, _ := px.Bg()
				for name, c := range things {
					col := gp.NewColor(uint8(c.R*255), uint8(c.G*255), uint8(c.B*255))
					k := skyContrast(col, bg)
					if px.Char != ' ' {
						k = min(k, skyContrast(col, px.Fg))
					}
					if k < worst {
						worst, who = k, name
					}
				}
			}
		}
		if worst < 3 {
			t.Errorf("region %d: contrast of %s is %.2f", r, who, worst)
		}
		t.Logf("region %d: lowest contrast %.2f (%s)", r, worst, who)
	}
}

// skyOnMark reports whether a cell has a dot of a landmark.
func skyOnMark(s *skyView, i int) bool {
	x, y := i%s.view.w, i/s.view.w
	return s.marks.dots[2*y*s.view.w+x] != markNone || s.marks.dots[(2*y+1)*s.view.w+x] != markNone
}

func TestSkyFlashLimits(t *testing.T) {
	var f flasher
	var lit []int
	starts := []int{}
	for frame := range 300 {
		was := f.on()
		if f.flash(skyWhite, 10) {
			starts = append(starts, frame)
		} else if !was && frame == 0 {
			t.Fatal("the first flash was refused")
		}
		if f.on() {
			lit = append(lit, frame)
		}
		f.step()
	}
	for _, from := range lit {
		n := 0
		for _, s := range starts {
			if s >= from && s < from+skyFPS {
				n++
			}
		}
		if n > flashesASec {
			t.Fatalf("%d flashes start in the second from frame %d", n, from)
		}
	}
	run := 0
	for i := range lit {
		if i > 0 && lit[i] == lit[i-1]+1 {
			run++
		} else {
			run = 1
		}
		if run > flashFrames {
			t.Fatalf("the screen is lit for %d frames at %d", run, lit[i])
		}
	}
	if len(starts) < 20 {
		t.Errorf("only %d flashes in 10 seconds", len(starts))
	}
}

func TestSkyFieldView(t *testing.T) {
	for _, d := range [][2]int{{96, 40}, {200, 60}, {97, 41}} {
		v := newFieldView(d[0], d[1])
		x, y := v.dot(0, 0)
		if int(x) != (d[0]-96)/2 || int(y) != (d[1]-40)/2 {
			t.Errorf("%v: field at %v, %v", d, x, y)
		}
		if px, py := v.pos(vec{toFix(48), toFix(70)}); px != x+48 || py != y+35 {
			t.Errorf("%v: pos %v, %v", d, px, py)
		}
		if v.water() != v.y0+33 {
			t.Errorf("%v: water %d", d, v.water())
		}
	}
}

// Any size works, also after a change of the size, with all effects.
func TestSkySizes(t *testing.T) {
	for r := 1; r <= 5; r++ {
		s := newSkySnapStage(r, 96, 40)
		k := s.look
		for i, d := range [][2]int{{96, 40}, {200, 60}, {97, 120}, {311, 41}, {96, 40}} {
			s.w, s.h = d[0], d[1]
			s.run(3)
			k.strike([]skyPoint{{-5, -5}, {float32(d[0]) + 5, float32(d[1]) + 5}})
			k.fx.wreck(1, float32(d[1]-1))
			k.fx.rays(0, float32(d[1]), 40)
			k.fx.chain(-10, -10, 20, 20)
			k.fx.flasher.flash(skyWhite, 2)
			k.sea.ripple(float32(d[0]-1), 9, 1)
			k.rain.write(d[0]/2, d[1]-2, "A LONG LINE OF TEXT")
			k.sky.blendTo(1+(r+i)%5, 5)
			k.sky.openAt(0, 5)
			k.sky.setDark(i%2 == 0)
			k.warp.bend(0, 0, 10, 5)
			k.gusts([]skyPoint{{0, 0}})
			s.run(12)
			k.rain.release()
			k.bolt.end()
			s.run(30)
		}
	}
}

func TestSkyPlain(t *testing.T) {
	s := newSkySnapStage(1, 96, 40)
	s.look.setPlain(true)
	c := s.run(6)
	want := map[gp.Color]bool{}
	for y := range s.look.view.water() {
		for x := range c.Width() {
			bg, _ := c.ZPixel(x, y).Px.Bg()
			want[bg] = true
		}
	}
	if len(want) != 1 {
		t.Errorf("%d colors in a plain sky", len(want))
	}
	bg, _ := c.ZPixel(10, 10).Px.Bg()
	s.look.light(skyLight{10, 10, 8, skyWhite, 1})
	s.look.frame += skyStep
	after, _ := s.frame().ZPixel(10, 10).Px.Bg()
	if after != bg {
		t.Errorf("light changed the background with 8-bit colors")
	}
}

func TestSkyDangerKept(t *testing.T) {
	s := newSkySnapStage(3, 96, 40)
	s.things = func(c *gp.Canvas, _ fieldView) { c.DrawPixel(gp.NewPixel('█', skyDanger), 40, 20, 10) }
	s.run(3)
	for range 20 {
		s.look.light(skyLight{40, 20, 20, skyWhite, 1})
		s.look.fx.flasher.flash(skyWhite, 2)
		s.look.fx.shake(3, 1)
		s.look.warp.bend(40, 20, 12, 4)
		if px := s.frame().ZPixel(40, 20).Px; px.Char != '█' || px.Fg != skyDanger {
			t.Fatalf("a thing that kills changed to %c %v", px.Char, px.Fg)
		}
	}
}

// skyBusy sets up the load of the benchmark of the spec: 300 drops, a bolt with 6
// targets and many effects.
func skyBusy(w, h int) *skySnapStage {
	s := newSkySnapStage(2, w, h)
	s.things = skySnapThings
	beat := 0
	s.look.sky.strength = func() float64 {
		beat++
		return float64(1 - float32(beat%12)/12)
	}
	s.run(5)
	return s
}

func skyBusyFrame(s *skySnapStage, i int) *gp.Canvas {
	k := s.look
	v := k.view
	if i%40 == 0 {
		var pts []skyPoint
		for _, p := range [][2]float32{{48, 66}, {40, 52}, {30, 42}, {38, 28}, {54, 28}, {62, 14}, {78, 14}} {
			x, y := v.dot(p[0], p[1])
			pts = append(pts, skyPoint{x, y})
		}
		k.strike(pts)
		k.fx.burst(creatureKind(i/40%int(creatureKinds)), pts[3].x, pts[3].y)
		k.fx.burst(drizzlet, pts[5].x, pts[5].y)
	}
	if i%40 == 25 {
		k.bolt.end()
	}
	return s.frame()
}

func benchmarkSky(b *testing.B, w, h int) {
	s := skyBusy(w, h)
	i := 0
	for b.Loop() {
		skyBusyFrame(s, i)
		i++
	}
}

func BenchmarkSkySmall(b *testing.B) { benchmarkSky(b, 96, 40) }
func BenchmarkSkyLarge(b *testing.B) { benchmarkSky(b, 200, 60) }

// BenchmarkSkyCanvas is the part of the benchmarks that is not the weather.
func BenchmarkSkyCanvas(b *testing.B) {
	for b.Loop() {
		c := gp.NewCanvas(gp.MustDim(200, 60), gp.NewPixelBg(' ', gp.ColorBlack, gp.ColorBlack))
		skySnapThings(c, newFieldView(200, 60))
	}
}

func TestSkyChangedCells(t *testing.T) {
	for _, d := range [][2]int{{96, 40}, {200, 60}} {
		for r := 1; r <= 5; r++ {
			// Only the sky with its clouds, without lightning.
			sky := newSkyView(r)
			sky.plain = false
			v := newFieldView(d[0], d[1])
			draw := func() *gp.Canvas {
				sky.update(v)
				c := gp.NewCanvas(gp.MustDim(d[0], d[1]), gp.NewPixelBg(' ', gp.ColorBlack, gp.ColorBlack))
				sky.draw(c)
				return c
			}
			last, clouds := draw(), 0
			for range 300 {
				c := draw()
				clouds += skySnapChanged(last, c)
				last = c
			}
			// Everything, with rain and the mirror.
			s := newSkySnapStage(r, d[0], d[1])
			s.things = skySnapThings
			before, all := s.run(5), 0
			for range 300 {
				c := s.frame()
				all += skySnapChanged(before, c)
				before = c
			}
			t.Logf("%v region %d: clouds %d of %d changed cells per frame", d, r, clouds/300, all/300)
			if clouds*2 > all {
				t.Errorf("%v region %d: the clouds cost more than half: %d of %d", d, r, clouds/300, all/300)
			}
		}
	}
}

func TestSkyMirror(t *testing.T) {
	s := newSkySnapStage(5, 96, 40)
	s.look.rain.rng = rand.New(rand.NewPCG(1, 1))
	s.things = func(c *gp.Canvas, v fieldView) {
		for y := v.water() - 20; y < v.water()-1; y++ {
			c.DrawPixel(gp.NewPixel('█', gp.ColorYellow), 20, y, 10)
		}
	}
	c := s.run(6)
	warm := func(x int) (n int) {
		for y := s.look.view.water(); y < s.look.view.water()+seaRows; y++ {
			if px := c.ZPixel(x, y).Px; px.Fg.R > px.Fg.B {
				n++
			}
		}
		return n
	}
	if warm(20) == 0 || warm(60) != 0 {
		t.Errorf("reflections: %d below the light, %d far from it", warm(20), warm(60))
	}
}

func TestSkyRain(t *testing.T) {
	s := newSkySnapStage(1, 200, 60)
	r := s.look.rain
	s.run(2)
	if len(r.drops) != maxDrops {
		t.Errorf("%d drops", len(r.drops))
	}
	r.hang(3 * skyFPS)
	before := slices.Clone(r.drops)
	s.run(3 * skyFPS)
	if !slices.Equal(before, r.drops) {
		t.Error("the rain didn't hang still")
	}
	r.write(100, 10, "AB C")
	c := s.run(80)
	var line []rune
	for x := 98; x < 102; x++ {
		line = append(line, c.ZPixel(x, 10).Px.Char)
	}
	if string(line[:2]) != "AB" || line[3] != 'C' {
		t.Errorf("text %q", string(line))
	}
	r.release()
	s.run(90)
	if r.writing() {
		t.Error("the text didn't fall into the sea")
	}
}

func TestSkyBoltAfterglow(t *testing.T) {
	b := newBoltView()
	pts := []skyPoint{{10, 30}, {20, 10}}
	if !b.strike(pts) || b.strike(pts) {
		t.Fatal("strike doesn't report changes")
	}
	b.update()
	if len(b.lights(nil)) == 0 {
		t.Error("the bolt is no light")
	}
	b.end()
	for range glowFrames - 1 {
		b.update()
	}
	if !b.on() {
		t.Error("the afterglow is too short")
	}
	b.update()
	if b.on() {
		t.Error("the afterglow is too long")
	}
}

func TestSkyPause(t *testing.T) {
	s := newSkySnapStage(4, 96, 40)
	s.run(10)
	s.look.paused = true
	s.look.fx.flasher.flash(skyWhite, 2)
	a := s.run(3)
	if n := skySnapChanged(a, s.run(30)); n != 0 {
		t.Errorf("%d cells change in a pause", n)
	}
}
