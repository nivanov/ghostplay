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
	"reflect"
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

// fxAllEvents returns every kind of event, with all values that change what is shown.
func fxAllEvents(w *world) []event {
	cell, other := w.cell(3, 3), w.cell(7, 3)
	var events []event
	for k := range numEventKinds {
		e := event{kind: k, cell: cell, n: 1, typ: typePuff, dir: dirRight}
		switch k {
		case evExplosion:
			e.n = 5
		case evPortal:
			e.n = other
		case evPowerFound, evPowerHit, evPowerTaken:
			e.n = int(powerThrow)
		case evKill:
			for t := typePuff; t <= typeSpark; t++ {
				e.typ = t
				events = append(events, e)
			}
		case evEnemy:
			e.typ = typeSpark
		case evChain:
			for level, n := range []int{2, 3, 5, 7, 10} {
				e.n, e.typ = n, enemyType(level)
				events = append(events, e)
			}
		case evBossAttacks:
			for n := attackRoots; n <= attackRing; n++ {
				e.n = int(n)
				events = append(events, e)
			}
		}
		events = append(events, e)
	}
	return events
}

// fxWorld returns a world with an exit, so that the effects of the exit have a target.
func fxWorld(world int) *world {
	w := newWorld(normalRules, world*10-6, startPowers(), 5)
	w.tiles[w.cell(9, 3)] = tileExit
	return w
}

func fxView(w *world, isCalm bool) *arenaView {
	v := newArenaView(w, isCalm)
	v.frame = gp.NewRect(0, 0, gp.MustDim(120, 40))
	v.sprite.intro = introDone
	return v
}

// fxCopy returns a copy of a world that can be compared with it later.
func fxCopy(w *world) world {
	c := *w
	c.events = slices.Clone(w.events)
	return c
}

func TestEffectsOfAllEvents(t *testing.T) {
	for nr := 1; nr <= numWorlds; nr++ {
		// Without a scene.
		v := fxView(fxWorld(nr), false)
		before := fxCopy(v.world)
		for _, e := range fxAllEvents(v.world) {
			v.showEffects(nil, e)
		}
		for range 250 {
			v.update()
		}
		if !reflect.DeepEqual(before, fxCopy(v.world)) {
			t.Errorf("world %d: effects without a scene changed the world", nr)
		}

		// In a play scene, which draws them.
		g := newTestGame(normalRules, nr*10-6)
		s := newPlayScene(g, fxWorld(nr))
		s.input = func(*world) move { return move{} }
		c := newPlayContext(120, 40, s)
		c.skipIntro(s)
		s.phase = phaseDone // The world doesn't move, so all changes would be from the effects.
		before = fxCopy(s.world)
		events := fxAllEvents(s.world)
		for _, e := range events {
			s.showEffects(c, e)
			c.wait(1)
		}
		for _, e := range events { // All at once.
			s.showEffects(c, e)
		}
		c.wait(200)
		if !reflect.DeepEqual(before, fxCopy(s.world)) {
			t.Errorf("world %d: effects changed the world", nr)
		}
		if len(c.added) != 1 {
			t.Errorf("world %d: %d overlays", nr, len(c.added))
		}
	}
}

func TestEffectsOfLargestChainStayLimited(t *testing.T) {
	g := newTestGame(normalRules, 4)
	s := newPlayScene(g, fxWorld(1))
	s.input = func(*world) move { return move{} }
	c := newPlayContext(186, 41, s)
	c.skipIntro(s)
	w := s.world
	w.powers.Bombs, w.powers.Flame, w.enemies = 10, 5, [maxEnemies]enemy{}
	for x := 1; x < w.w-1; x++ {
		w.tiles[w.cell(x, 3)], w.extras.ground[w.cell(x, 3)] = tileFloor, groundPlain
	}
	for i := range 10 {
		cell := w.cell(1+2*i, 3)
		w.addBomb(cell, 3+min(i, 1)*fuseTicks, false) // The first one sets the others off.
	}
	most, stopped := 0, false
	for range 90 {
		c.wait(1)
		x := s.extras()
		most = max(most, len(x.live))
		stopped = stopped || s.stop > 0
		if len(x.live) > maxParticles || s.fx.NumFlashes() > maxFlashes || s.fx.Waves().Len() > maxWaves || len(x.anims) > maxAnims {
			t.Fatalf("too many: %d particles, %d flashes, %d waves, %d animations",
				len(x.live), s.fx.NumFlashes(), s.fx.Waves().Len(), len(x.anims))
		}
	}
	if most < 50 || !stopped {
		t.Errorf("%d particles at most, stopped: %v", most, stopped)
	}
}

func TestEffectsCalm(t *testing.T) {
	for _, isCalm := range []bool{false, true} {
		v := fxView(fxWorld(1), isCalm)
		shaken, stopped, white := false, false, false
		look := func() {
			x := v.extras()
			shaken = shaken || v.fx.Waves().IsShaking() || x.big > 0
			stopped = stopped || v.stop > 0
			white = white || x.white > 0
		}
		for _, e := range fxAllEvents(v.world) {
			v.showEffects(nil, e)
			look()
		}
		for range 200 {
			v.update()
			look()
		}
		if shaken == isCalm || stopped == isCalm || white == isCalm {
			t.Errorf("calm %v: shake %v, stop %v, white %v", isCalm, shaken, stopped, white)
		}
	}
}

func TestEffectsWhiteFlashIsRare(t *testing.T) {
	v := fxView(fxWorld(1), false)
	flashes := 0
	for range gp.FPS {
		v.update()
		v.showEffects(nil, event{kind: evExplosion, cell: v.world.cell(3, 3), n: 3})
		if x := v.extras(); x.white > 0 {
			flashes, x.white = flashes+1, 0
		}
	}
	if flashes < 1 || flashes > 3 {
		t.Errorf("%d flashes in a second", flashes)
	}
}

func TestEffectsSlowMotion(t *testing.T) {
	v := fxView(fxWorld(1), false)
	v.showEffects(nil, event{kind: evPlayerDied})
	if v.slow != gp.FPS/2 {
		t.Errorf("death: slow for %d frames", v.slow)
	}
	v.slow = 0
	v.showEffects(nil, event{kind: evBossDead, cell: v.world.cell(5, 5), n: 10000})
	for range 55 {
		v.update()
	}
	if v.slow == 0 {
		t.Error("boss: no slow motion")
	}
}

func TestEffectsOutOfView(t *testing.T) {
	v := fxView(fxWorld(1), false)
	v.frame = gp.NewRect(0, 0, gp.MustDim(60, 20))
	v.showEffects(nil, event{kind: evExplosion, cell: v.world.cell(29, 11), n: 5})
	if len(v.fx.Emit(nil)) != 0 || v.fx.Waves().IsShaking() {
		t.Error("effects far out of view")
	}
}
