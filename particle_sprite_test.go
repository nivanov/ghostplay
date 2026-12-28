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

package ghostplay

import (
	"slices"
	"testing"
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

// testParticle moves right by 1 on each frame.
type testParticle struct {
	x, y, z, life int
	ch            rune
}

func (p *testParticle) Update(SceneObjectContext) { p.x++; p.life-- }
func (p *testParticle) X() int                    { return p.x }
func (p *testParticle) Y() int                    { return p.y }
func (p *testParticle) Z() int                    { return p.z }
func (p *testParticle) Pixel() Pixel              { return NewPixel(p.ch, ColorWhite) }
func (p *testParticle) IsAlive() bool             { return p.life > 0 }

// testEmitter emits copies of one element of waves on each frame.
type testEmitter struct {
	BaseParticleEmitter
	waves [][]testParticle
	idx   int
}

func newTestEmitter(waves ...[]testParticle) *testEmitter {
	return &testEmitter{BaseParticleEmitter: NewBaseParticleEmitter(""), waves: waves}
}

func (e *testEmitter) Reset() { e.idx = 0 }
func (e *testEmitter) Emit(BaseContext) []Particle {
	if e.IsPaused() || e.idx == len(e.waves) {
		return nil
	}
	var ps []Particle
	for _, p := range e.waves[e.idx] {
		ps = append(ps, &p)
	}
	e.idx++
	return ps
}

func TestBaseParticleEmitter(t *testing.T) {
	em := &testEmitter{BaseParticleEmitter: NewBaseParticleEmitter("em", "b", "a")}
	if em.ID() != "em" || !slices.Equal(em.Tags(), []string{"a", "b"}) || em.Origin() != "code" {
		t.Errorf("ID = %q, tags = %q, origin = %q", em.ID(), em.Tags(), em.Origin())
	}
	check := func(name string, want bool) {
		t.Helper()
		if em.IsPaused() != want {
			t.Errorf("%s: IsPaused = %t", name, !want)
		}
	}
	check("new", true)
	em.Resume()
	check("Resume", false)
	em.Reset()
	check("Reset", false)
	em.Toggle()
	check("Toggle", true)
	em.Toggle()
	check("Toggle again", false)
	em.Pause()
	check("Pause", true)
}

func TestParticleSprite(t *testing.T) {
	// The second emitter starts one frame later.
	em1 := newTestEmitter([]testParticle{{x: 0, y: 1, z: 5, life: 2, ch: 'a'}})
	em2 := newTestEmitter(nil, []testParticle{{x: 3, y: 0, z: 3, life: 2, ch: 'b'}})
	s := NewParticleSprite([]ParticleEmitter{em1, em2}, ParticleSpriteOptions{Collidable: true})
	var events string
	s.SetOnStart(func(SceneObjectContext) { events += "start " })
	s.SetOnEnd(func(SceneObjectContext) { events += "end " })

	frame := func(name string, rect Rect, z int, wantEvents string, want ...string) {
		t.Helper()
		events = ""
		ctx := &testContext{canvas: newTestCanvas(6, 2)}
		s.Update(ctx)
		s.Render(ctx)
		checkCanvas(t, name, ctx.canvas, want...)
		shape, ok := s.CollisionRect()
		if s.Rect() != rect || shape != rect || !ok || s.Z() != z {
			t.Errorf("%s: Rect = %v, CollisionRect = %v, %t, Z = %d, want %v and %d", name, s.Rect(), shape, ok, s.Z(), rect, z)
		}
		if events != wantEvents {
			t.Errorf("%s: events = %q, want %q", name, events, wantEvents)
		}
		if s.HasLiveParticles() == rect.IsEmpty() {
			t.Errorf("%s: HasLiveParticles = %t", name, s.HasLiveParticles())
		}
	}
	frame("paused", Rect{}, 0, "", "......", "......")
	for _, name := range []string{"first run", "second run"} {
		s.Reset()
		s.Resume()
		frame(name+", 1", testRect(1, 1, 1, 1), 5, "start ", "......", ".a....")
		frame(name+", 2", testRect(2, 0, 3, 2), 3, "", "....b.", "..a...")
		s.Pause() // The particles still move.
		frame(name+", 3", testRect(5, 0, 1, 1), 3, "", ".....b", "......")
		frame(name+", 4", Rect{}, 0, "end ", "......", "......")
		frame(name+", 5", Rect{}, 0, "", "......", "......")
	}
}

// New particles on the frame when the last ones die continue the effect.
func TestParticleSpriteContinues(t *testing.T) {
	wave := []testParticle{{life: 1, ch: 'a'}}
	em := newTestEmitter(wave, wave, wave)
	em.Resume()
	var events string
	s := NewParticleSprite([]ParticleEmitter{em}, ParticleSpriteOptions{
		OnStart: func(SceneObjectContext) { events += "start " },
		OnEnd:   func(SceneObjectContext) { events += "end " },
	})
	for range 5 {
		s.Update(&testContext{})
	}
	if want := "start end "; events != want {
		t.Errorf("events = %q, want %q", events, want)
	}
	if _, ok := s.CollisionRect(); ok {
		t.Error("it has a collision shape without Collidable")
	}
}

func TestParticleSpritePause(t *testing.T) {
	em1, em2 := newTestEmitter(), newTestEmitter()
	s := NewParticleSprite([]ParticleEmitter{em1, em2}, ParticleSpriteOptions{})
	check := func(name string, paused1, paused2, paused bool) {
		t.Helper()
		if em1.IsPaused() != paused1 || em2.IsPaused() != paused2 || s.IsPaused() != paused {
			t.Errorf("%s: IsPaused = %t, %t, sprite %t", name, em1.IsPaused(), em2.IsPaused(), s.IsPaused())
		}
	}
	check("new", true, true, true)
	em1.Resume()
	check("one active", false, true, false)
	s.Toggle()
	check("Toggle", true, false, false)
	s.Resume()
	check("Resume", false, false, false)
	s.Pause()
	check("Pause", true, true, true)
}

func TestNewParticleSprite(t *testing.T) {
	sh := ShaderFunc(func(SceneObjectContext, Rect, bool) {})
	s := NewParticleSprite([]ParticleEmitter{newTestEmitter()}, ParticleSpriteOptions{
		ID: "boom", Shaders: []Shader{sh}, Tags: []string{"fx"},
	})
	if s.ID() != "boom" || len(s.Shaders()) != 1 || !s.HasAnyTag("fx") {
		t.Errorf("ID = %q, %d shaders, tags = %q", s.ID(), len(s.Shaders()), s.Tags())
	}
	expectPanic(t, "no emitters", func() { NewParticleSprite(nil, ParticleSpriteOptions{}) })
}

// The engine skips sprites with an empty Rect, so an effect with one particle must not have one.
func TestParticleSpriteInGame(t *testing.T) {
	playTest(t, func(e *Engine, _ *gameDevice) error {
		em := newTestEmitter([]testParticle{{x: 1, y: 1, z: 1, life: 100, ch: 'a'}})
		em.Resume()
		s := NewParticleSprite([]ParticleEmitter{em}, ParticleSpriteOptions{})
		var got rune
		check := newActor("check", nil)
		check.shaders = []Shader{ShaderFunc(func(ctx SceneObjectContext, _ Rect, _ bool) {
			got = ctx.Canvas().ZPixel(2, 1).Px.Char
			ctx.ExitGame()
		})}
		err := e.StartGame(newTestScene("play", s, check))
		if got != 'a' {
			t.Errorf("drawn %q, want 'a'", got)
		}
		return err
	})
}
