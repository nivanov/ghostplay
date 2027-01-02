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

package particles

import (
	"math"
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

var spark = Particle{X: 10.5, Y: 5.5, Life: 4, Chars: "█b", Colors: []gp.Color{gp.ColorWhite, gp.ColorBlack}, Z: 3}

// play adds the new particles of e, and updates all of them once.
func play(e *Effects, ps []gp.Particle) []gp.Particle {
	ps = append(ps, e.Emit(nil)...)
	for _, p := range ps {
		p.Update(nil)
	}
	return ps
}

func TestEffectsParticle(t *testing.T) {
	e := NewEffects()
	p := spark
	p.VX, p.VY, p.Gravity = 1, -1, 0.5
	ended := 0
	p.OnEnd = func(x, y float32) {
		ended++
		if x != 14.5 || y != 6.5 {
			t.Errorf("ends at (%v,%v)", x, y)
		}
	}
	e.Add(p)
	var ps []gp.Particle
	for i, want := range []struct {
		x, y int
		ch   rune
	}{{11, 5, '█'}, {12, 5, '█'}, {13, 5, 'b'}} {
		ps = play(e, ps)
		if got := ps[0]; len(ps) != 1 || got.X() != want.x || got.Y() != want.y || got.Z() != 3 || got.Pixel().Char != want.ch || !got.IsAlive() {
			t.Errorf("frame %d: %d particles, the first one at (%d,%d) is %v", i, len(ps), got.X(), got.Y(), got.Pixel())
		}
	}
	if ps = play(e, ps); ps[0].IsAlive() || ended != 1 || ps[0].Pixel() != gp.XRayPixel {
		t.Errorf("alive = %t after its life, ended %d times", ps[0].IsAlive(), ended)
	}
}

func TestEffectsWalls(t *testing.T) {
	for _, tt := range []struct {
		action WallAction
		x      int
		alive  bool
	}{{PassWall, 13, true}, {EndAtWall, 11, false}, {BounceOffWall, 11, true}} {
		e := NewEffects()
		e.SetWall(func(x, _ int) bool { return x == 12 })
		p := spark
		p.VX, p.Wall = 1, tt.action
		e.Add(p)
		var ps []gp.Particle
		for range 3 {
			ps = play(e, ps)
		}
		if ps[0].X() != tt.x || ps[0].IsAlive() != tt.alive {
			t.Errorf("action %d: x = %d, alive = %t, want %d and %t", tt.action, ps[0].X(), ps[0].IsAlive(), tt.x, tt.alive)
		}
	}
}

func TestEffectsGroups(t *testing.T) {
	e := NewEffects()
	e.Burst(50, 0.5, spark)
	ps := e.Emit(nil)
	if len(ps) != 50 || len(e.Emit(nil)) != 0 {
		t.Fatalf("a burst has %d particles", len(ps))
	}
	for _, p := range ps {
		s := p.(*LiveParticle).spec
		if v := math.Hypot(float64(s.VX)/2, float64(s.VY)); v < 0.124 || v > 0.501 || s.Life < 2 || s.Life > 4 {
			t.Errorf("speed %v, life %d", v, s.Life)
		}
	}
	e.Gather(50, 6, spark)
	for _, p := range e.Emit(nil) {
		if p.X() == 10 && p.Y() == 5 {
			t.Error("starts at the target")
		}
		for range spark.Life {
			p.Update(nil)
		}
		if s := p.(*LiveParticle).spec; math.Abs(float64(s.X-10.5)) > 0.01 || math.Abs(float64(s.Y-5.5)) > 0.01 {
			t.Errorf("ends at (%v,%v)", s.X, s.Y)
		}
	}
	e.Sparkle(1, 1, spark.Colors, 2)
	if len(e.Emit(nil)) != 1 {
		t.Error("no sparkle")
	}
}

func TestEffectsFirework(t *testing.T) {
	e := NewEffects()
	e.Firework(40, 20, spark.Colors, 2)
	ps := play(e, nil)
	for len(ps) == 1 && ps[0].IsAlive() {
		ps = play(e, ps)
	}
	if ps = play(e, ps); len(ps) != 47 || len(e.flashes) != 1 {
		t.Errorf("%d particles and %d flashes after the explosion", len(ps), len(e.flashes))
	}
}

func TestEffectsClear(t *testing.T) {
	e := NewEffects()
	p := spark
	p.OnEnd = func(float32, float32) { t.Error("OnEnd is called after Clear") }
	e.Add(p)
	ps := play(e, nil)
	e.Add(p)
	e.Flash(1, 1, 5, shaders.RGB{R: 1}, 5)
	e.Update()
	e.Clear()
	if len(e.Emit(nil)) != 0 || len(e.flashes) != 0 || ps[0].IsAlive() || e.Tick() != 1 {
		t.Error("something is left")
	}
	for range 5 {
		ps[0].Update(nil)
	}
}

func TestEffectsPause(t *testing.T) {
	e := NewEffects()
	e.Pause()
	e.Add(spark)
	if len(e.Emit(nil)) != 0 {
		t.Error("particles while paused")
	}
	e.Resume()
	if len(e.Emit(nil)) != 1 {
		t.Error("the particle is lost")
	}
}

func TestEffectsFlash(t *testing.T) {
	e := NewEffects()
	e.Flash(5.5, 5.5, 4, shaders.RGB{R: 1}, 4)
	for i, want := range []float32{1, 0.75, 0.5, 0.25, 0} {
		var m shaders.LightMap
		m.Reset(gp.NewRect(0, 0, gp.MustDim(10, 10)), shaders.RGB{})
		e.AddFlashes(&m)
		if got := m.At(5, 5).R; got != want {
			t.Errorf("frame %d: light %v, want %v", i, got, want)
		}
		e.Update()
	}
}

func TestEffectsPanics(t *testing.T) {
	e := NewEffects()
	for name, f := range map[string]func(){
		"life":       func() { e.Add(Particle{Chars: "x", Colors: spark.Colors}) },
		"characters": func() { e.Burst(1, 1, Particle{Life: 1, Colors: spark.Colors}) },
		"colors":     func() { e.Gather(1, 1, Particle{Life: 1, Chars: "x"}) },
		"flash":      func() { e.Flash(0, 0, 1, shaders.RGB{}, 0) },
		"wave":       func() { e.Wave(0, 0, 1, shaders.RGB{}, 0, 0) },
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%s: no panic", name)
				}
			}()
			f()
		}()
	}
}

func TestAddAtMost(t *testing.T) {
	e := NewEffects()
	spark := Particle{X: 1, Y: 2, Life: 5, Chars: "*", Colors: []gp.Color{gp.ColorWhite}}
	e.Add(spark)
	for _, tt := range []struct{ n, want int }{{3, 3}, {20, 10}, {0, 0}, {-4, 0}} {
		if live := e.AddAtMost(tt.n, func() { e.Burst(10, 1, spark) }); len(live) != tt.want {
			t.Errorf("AddAtMost(%d) = %d particles, want %d", tt.n, len(live), tt.want)
		}
	}
	if n := len(e.Emit(nil)); n != 14 {
		t.Errorf("%d particles, want 14", n)
	}
}

func TestLiveParticle(t *testing.T) {
	e := NewEffects()
	p := e.Add(Particle{X: 1, Y: 2, VX: 1, Life: 5, Chars: "ab", Colors: []gp.Color{gp.ColorWhite}})
	p.Push(1, -0.5)
	p.Update(nil)
	if x, y := p.Pos(); x != 3 || y != 1.5 {
		t.Errorf("the particle is at %v, %v, want 3, 1.5", x, y)
	}
	e.SetGlyph(func(ch rune, x, y float32) (rune, bool) { return ch - 'a' + 'A', x == 3 && y == 1.5 })
	if px := p.Pixel(); px.Char != 'A' {
		t.Errorf("the particle is %v, want A", px)
	}
	p.Update(nil)
	if px := p.Pixel(); !px.IsXRay() {
		t.Errorf("the particle is %v, want it hidden", px)
	}
}

func TestFlashes(t *testing.T) {
	e := NewEffects()
	e.Flash(1, 2, 3, shaders.RGB{R: 1}, 4)
	e.Flash(5, 6, 7, shaders.RGB{G: 1}, 1)
	e.Update()
	got := slices.Collect(e.Flashes())
	if want := (Flash{X: 1, Y: 2, Radius: 3, Light: shaders.RGB{R: 0.75}}); len(got) != 1 || got[0] != want || e.NumFlashes() != 1 {
		t.Errorf("got %v, want only %v", got, want)
	}
}
