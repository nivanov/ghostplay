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
	"testing"

	"github.com/nivanov/ghostplay"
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

var (
	_ ghostplay.Particle        = (*ConfettiParticle)(nil)
	_ ghostplay.ParticleEmitter = (*ConfettiEmitter)(nil)
)

func testOptions() ConfettiOptions {
	return ConfettiOptions{
		MaxAge: 15,
		Colors: []ghostplay.Color{ghostplay.ColorWhite},
		BgFg:   ghostplay.ColorBlack,
		Char:   func(age int) rune { return rune('a' + age) },
		Z:      3,
	}
}

func expectPanic(t *testing.T, name string, f func()) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Errorf("%s should panic", name)
		}
	}()
	f()
}

// The Scala version calculates the speed from the absolute position. The path has to be the same.
func TestConfettiParticlePath(t *testing.T) {
	scalaPath := func(start int, speed, s1, s2 float32) func() int {
		pos, dist := float32(start), speed*15
		f := ghostplay.LagrangePoly([][2]float32{{pos, 1}, {pos + dist/4, s1}, {pos + dist, s2}})
		return func() int {
			pos += speed * f(pos)
			return round(pos)
		}
	}
	for _, speed := range [][2]float32{{1.7, 0.9}, {-1.7, -0.9}, {0.3, -0.61}, {-0.77, 0.13}} {
		p := NewConfettiParticle(40, 12, speed[0], speed[1], testOptions())
		wantX, wantY := scalaPath(40, speed[0], 0.5, 0.3), scalaPath(12, speed[1], 0.4, 0.2)
		if p.X() != 40 || p.Y() != 12 {
			t.Errorf("speed %v: starts at (%d, %d)", speed, p.X(), p.Y())
		}
		for age := 1; p.IsAlive(); age++ {
			p.Update(nil)
			if x, y := wantX(), wantY(); p.X() != x || p.Y() != y {
				t.Errorf("speed %v, age %d: at (%d, %d), want (%d, %d)", speed, age, p.X(), p.Y(), x, y)
			}
		}
	}
}

func TestConfettiParticleNoSpeed(t *testing.T) {
	p := NewConfettiParticle(4, -2, 0, 0, testOptions())
	for p.IsAlive() {
		p.Update(nil)
		if p.X() != 4 || p.Y() != -2 {
			t.Fatalf("at (%d, %d), want (4, -2)", p.X(), p.Y())
		}
	}
}

func TestConfettiParticlePixel(t *testing.T) {
	opts := testOptions()
	p := NewConfettiParticle(0, 0, 1, 1, opts)
	want := ghostplay.ColorGradient(ghostplay.ColorWhite, ghostplay.ColorBlack, opts.MaxAge)
	for i, c := range want {
		if !p.IsAlive() {
			t.Fatalf("dead at age %d", i)
		}
		p.Update(nil)
		// The color depends only on the age, so a second call returns the same.
		for range 2 {
			if got, want := p.Pixel(), ghostplay.NewPixel(rune('a'+i+1), c); got != want {
				t.Errorf("age %d: got %v, want %v", i+1, got, want)
			}
		}
	}
	if p.IsAlive() || p.Z() != 3 {
		t.Errorf("at the end: IsAlive = %t, Z = %d", p.IsAlive(), p.Z())
	}
}

func TestConfettiEmitter(t *testing.T) {
	calls := 0
	em := NewConfettiEmitter(func() (x, y int) { calls++; return calls, -calls }, 4, testOptions())
	if ps := em.Emit(nil); ps != nil {
		t.Errorf("%d particles from a paused emitter", len(ps))
	}
	em.Resume()
	for run := range 2 {
		for frame := range 20 {
			want := 4
			if frame >= 15 {
				want = 0
			}
			start := calls
			ps := em.Emit(nil)
			if len(ps) != want {
				t.Errorf("run %d, frame %d: %d particles, want %d", run, frame, len(ps), want)
			}
			for i, p := range ps {
				if n := start + i + 1; p.X() != n || p.Y() != -n {
					t.Errorf("particle starts at (%d, %d), want (%d, %d)", p.X(), p.Y(), n, -n)
				}
			}
		}
		em.Reset()
	}
}

// The whole effect: 15 frames of emission, and the last particles live for 15 frames.
func TestConfettiInSprite(t *testing.T) {
	em := NewConfettiEmitter(func() (x, y int) { return 50, 20 }, 10, testOptions())
	s := ghostplay.NewParticleSprite([]ghostplay.ParticleEmitter{em}, ghostplay.ParticleSpriteOptions{})
	s.Resume()
	frames := 0
	area := ghostplay.NewRect(50-27, 20-15, ghostplay.MustDim(2*27+1, 2*15+1))
	for s.Update(nil); s.HasLiveParticles() && frames < 100; s.Update(nil) {
		frames++
		if !area.ContainsRect(s.Rect()) {
			t.Errorf("frame %d: Rect = %v is outside %v", frames, s.Rect(), area)
		}
	}
	if frames != 29 {
		t.Errorf("the effect took %d frames, want 29", frames)
	}
}

func TestConfettiPanics(t *testing.T) {
	pos := func() (x, y int) { return 0, 0 }
	for name, change := range map[string]func(o *ConfettiOptions){
		"no MaxAge": func(o *ConfettiOptions) { o.MaxAge = 0 },
		"no Colors": func(o *ConfettiOptions) { o.Colors = nil },
		"no Char":   func(o *ConfettiOptions) { o.Char = nil },
	} {
		opts := testOptions()
		change(&opts)
		expectPanic(t, name+" in particle", func() { NewConfettiParticle(0, 0, 1, 1, opts) })
		expectPanic(t, name+" in emitter", func() { NewConfettiEmitter(pos, 1, opts) })
	}
	expectPanic(t, "no position", func() { NewConfettiEmitter(nil, 1, testOptions()) })
	expectPanic(t, "no particles", func() { NewConfettiEmitter(pos, 0, testOptions()) })
}
