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
	"slices"
	"strings"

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

// The looks of the events. stormLook has the effects; this file says which event
// has which one.

// silentLooks are the events that have no effect of their own, with the reason.
var silentLooks = map[eventKind]string{
	evClear: "the sparks that still fall are the picture; the win has the effects",
	evOver:  "the wreck of the last skiff is on the sea, and the end screen follows",
}

// showEvent starts the effects of an event. It reports false for an event that it
// doesn't know.
func (s *playScene) showEvent(view fieldView, e event) bool {
	k, w := s.look, s.w
	fx := k.fx
	x, y := view.dot(float32(e.x), float32(e.y))
	skiffX, mastRow := view.pos(vec{w.skiff.x, toFix(mastY)})
	water := float32(view.water())
	// puff is a small cloud of particles.
	puff := func(x, y float32, n int, chars string, color shaders.RGB, life int) {
		fx.spray(n, x, y, 0.1, 0.5, fxParticle{drag: 0.08, life: life, chars: chars, from: color, to: color.Scale(0.5)})
	}
	glow := func(radius float32, color gp.Color, life int) { fx.flare(x, y, radius, shaders.ToRGB(color), life) }
	switch e.kind {
	case evShot:
		fx.flare(skiffX, mastRow-1, 4, shaders.ToRGB(colSpark), 3)
	case evHit:
		puff(x, y, 4, "*+.", skyWhite, 8)
		glow(5, colWhite, 4)
	case evKill:
		fx.burst(e.creature, x, y)
		k.sea.ripple(x, 1, 0.4)
		switch {
		case e.n > 1:
			s.pop(x, y-2, fmt.Sprintf("x%d %d", e.n, e.points), colSpark)
		case e.n == 1:
			s.pop(x, y-2, fmt.Sprint(e.points), colSpark)
		}
	case evWarning:
		glow(6, colLitEye, 10)
	case evDive:
		puff(x, y-1, 5, "'`.", shaders.ToRGB(creatureColors[e.creature]), 12)
	case evEnemyShot:
		glow(5, colStorm, 5)
	case evShotGone:
		puff(x, y, 8, "*+.", shaders.ToRGB(colSparkEdge), 12)
	case evSpark:
		fx.sparkCaught(x, y)
	case evSparkLost:
		k.sea.ripple(x, 0, 0.8)
		fx.spray(5, x, water, 0.1, 0.4, fxParticle{gravity: 0.04, vy: -0.25, life: 12, chars: "'.",
			from: shaders.ToRGB(colSpark), to: shaders.ToRGB(colSparkEdge), sinks: true})
	case evBolt:
		fx.flare(skiffX, mastRow, 14, shaders.ToRGB(colSpark), 12)
		if e.n >= duckFrom {
			fx.flasher.flash(shaders.ToRGB(colSparkEdge), 2)
		}
	case evBoltJump:
		k.warp.bend(x, y, 10, 12)
		glow(12, colSparkEdge, 10)
		puff(x, y, 8, "*+.", shaders.ToRGB(colSpark), 12)
	case evBoltEnd:
		if b := w.bolt; b != nil {
			k.strike(boltPoints(view, b))
		}
		k.bolt.end()
	case evNoBolt:
		puff(skiffX, mastRow, 5, "·.", shaders.ToRGB(hudLabel), 10)
	case evOverload:
		s.pop(skiffX, mastRow-3, "OVERLOAD", colWhite)
		fx.flare(skiffX, mastRow, 16, shaders.ToRGB(colSparkEdge), 20)
		fx.shake(8, 0.3)
	case evOverloadEnd:
		puff(skiffX, mastRow, 10, "~-.", shaders.ToRGB(colSparkEdge), 16)
	case evGust:
		fx.spray(12, x, y, 0.3, 0.6, fxParticle{turn: 0.2, drag: 0.03, life: 20, chars: "~-.",
			from: shaders.ToRGB(creatureColors[gustling]), to: shaders.ToRGB(colSpray)})
		k.warp.bend(x, y, 12, 10)
	case evFog:
		puff(x, y, 20, "▒░░", shaders.ToRGB(colFog), 30)
	case evBell:
		k.sea.ripple(x, 0, 1)
		s.pop(x, y, "DONG", colBrass)
		glow(10, colBrass, 12)
	case evHailBreak:
		fx.spray(12, x, y, 0.4, 0.9, fxParticle{gravity: 0.04, drag: 0.07, life: 16, chars: "*'.",
			from: skyWhite, to: shaders.ToRGB(creatureColors[hailback]), sinks: true})
	case evCrownChooses:
		glow(14, creatureColors[stormcrown], 20)
	case evCrownKilled:
		k.rain.hang(3 * skyFPS)
		ex, ey := view.pos(w.eye)
		var rx, ry [3]float32
		for i := range rx {
			rx[i], ry[i] = float32(w.rings[i].dots()), float32(w.ringsY[i].dots())/2
		}
		fx.ringLines(ex, ey, rx, ry)
		fx.flasher.flash(shaders.ToRGB(creatureColors[stormcrown]), 1)
	case evCrownResume:
		ex, ey := view.pos(w.eye)
		fx.flare(ex, ey, 24, shaders.ToRGB(creatureColors[stormcrown]), 12)
	case evSquadBonus:
		s.pop(x, y, fmt.Sprintf("SQUAD +%d", e.points), creatureColors[stormcrown])
		glow(14, creatureColors[stormcrown], 16)
	case evSkiffLost:
		s.hold = lostHold
		fx.flasher.flash(skyWhite, 2)
		fx.wreck(x, y)
		fx.shake(14, 0.8)
		k.warp.bend(x, y, 16, 20)
		s.game.snd.music(jingleLost)
		s.game.snd.music(s.track())
	case evSkiffNew:
		fx.clearWreck()
		puff(x, y, 14, "*'.", shaders.ToRGB(colSpray), 18)
		k.sea.ripple(x, 2, 1)
	case evLife:
		s.pop(skiffX, mastRow-2, "EXTRA SKIFF", colSkiff)
		glow(12, colSkiff, 16)
	case evFigure:
		s.pop(skiffX, mastRow-4, fmt.Sprintf("FIGURE %d +%d", e.n, e.points), colSpark)
		glow(16, colSpark, 20)
	case evPerfect:
		s.pop(skiffX, mastRow-6, fmt.Sprintf("PERFECT +%d", e.points), colWhite)
		fx.rays(skiffX, mastRow, 2*skyFPS)
	case evAttackBegins:
		for _, dx := range []float32{-24, 20} {
			k.sky.glowAt(float32(view.x0+fieldCols/2)+dx, 14, 1)
		}
	case evBossAppears:
		s.bossIntro(view)
	case evBossWarning:
		k.sky.glowAt(x, float32(e.y), 0.8)
		glow(12, colStorm, 15)
	case evBossAttack:
		fx.shake(5, 0.3)
		glow(14, colStorm, 10)
	case evBossHit:
		puff(x, y, 5, "*+.", skyWhite, 10)
		glow(7, colWhite, 4)
	case evBossPhase:
		fx.flasher.flash(skyViolet, 2)
		fx.shake(20, 0.7)
		k.warp.bend(x, y, 24, 24)
	case evBossPart:
		fx.explosion(x, y)
		fx.shake(8, 0.4)
	case evBossOpens:
		glow(16, colSclera, 24)
		k.warp.bend(x, y, 14, 14)
	case evBossCloses:
		puff(x, y, 10, "▒░.", shaders.ToRGB(colStorm), 18)
	case evBossKilled:
		bx, by, bw, bh := x-10, y-5, float32(20), float32(10)
		for _, p := range w.parts {
			if p.kind == partBody {
				px, py := view.pos(p.pos)
				bx, by, bw, bh = px-float32(p.w)/2, py-float32(p.h)/4, float32(p.w), float32(p.h)/2
			}
		}
		fx.chain(bx, by, bw, bh)
		fx.flasher.flash(skyWhite, 2)
		if e.points > 0 {
			s.pop(x, y, fmt.Sprintf("+%d", e.points), colSpark)
		}
	case evWon:
		k.sky.openAt(skiffX, skyFPS)
		fx.rays(skiffX, mastRow+2, wonWait)
		s.game.snd.music(jingleWon)
	default:
		_, silent := silentLooks[e.kind]
		return silent
	}
	return true
}

// pop shows a short text at a place, or above the texts that are already there.
func (s *playScene) pop(x, y float32, text string, color gp.Color) {
	if len(s.pops) >= 12 {
		return
	}
	p := popup{x: int(x), y: max(int(y), 0), text: text, color: color}
	for i := 0; i < len(s.pops); i++ {
		o := s.pops[i]
		if artAbs(o.x-p.x) <= (len(o.text)+len(p.text))/2 && o.y-o.age/8 == p.y && p.y > 0 {
			p.y, i = p.y-1, -1
		}
	}
	s.pops = append(s.pops, p)
}

// bossIntro writes the name of the boss in lightning. Its eyes are there first.
func (s *playScene) bossIntro(view fieldView) {
	name := strings.ToUpper(bossNames[s.w.boss])
	// The widest letters that fit into the field.
	cw := 8
	for cw > 3 && len(name)*(cw+max(cw/4, 2)) > fieldCols {
		cw--
	}
	s.intro = introFrames
	s.look.sky.setDark(true)
	s.look.script = newBoltScript(name, view.x0+fieldCols/2, view.y0+20, cw, 7, introEyes)
}

// bounced shows a dull spark for each shot that a closed part of a boss stopped
// in the last tick. before are the shots as they were before that tick. The world
// has no event for it.
func (s *playScene) bounced(view fieldView, before []shot) {
	const reach = 3 // Dots around a part in which a shot that is gone has hit it.
	for _, old := range before {
		at := vec{old.pos.x + old.vel.x, old.pos.y + old.vel.y}
		if slices.ContainsFunc(s.w.shots, func(sh shot) bool { return sh.pos == at }) {
			continue
		}
		for i := range s.w.parts {
			p := &s.w.parts[i]
			if !p.alive || !p.solid || hurts(p) || !boxAt(p.pos, p.w+2*reach, p.h+2*reach).hits(boxAt(at, 1, 1)) {
				continue
			}
			x, y := view.pos(at)
			s.look.fx.spray(3, x, y+1, 0.15, 0.4, fxParticle{gravity: 0.05, drag: 0.08, life: 9,
				chars: "x'.", from: shaders.ToRGB(hudLabel), to: shaders.ToRGB(hudLabel).Scale(0.5)})
			break
		}
	}
}
