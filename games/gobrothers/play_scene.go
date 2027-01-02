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

// The scene in which levels are played: card, play, death, win, next level and
// game over.

type phase uint8

const (
	phaseCard phase = iota
	phasePlay
	phaseDeath // The life is over.
	phaseWin   // The level is done.
)

const (
	cardFrames  = 90 / ticksPerFrame
	deathFrames = 30
	winFrames   = 30
)

type playScene struct {
	*screen
	keys    *control
	w       *world
	phase   phase
	wait    int // Frames of the current phase that are left.
	paused  bool
	warp    int  // World of a warp that was taken, 0 for none.
	entered bool // The keys have to be reset.
	fx      *effects
}

func newPlayScene(g *game) *playScene {
	s := &playScene{keys: &control{}, fx: newEffects()}
	s.screen = newScreen(g, "play", s.update, s.draw)
	return s
}

// start shows the card of the current level and gets its world ready.
func (s *playScene) start() {
	g := s.g
	s.paused, s.warp, s.w = false, 0, nil
	s.fx.reset()
	s.phase, s.wait, s.entered = phaseCard, cardFrames, true
	lv, err := g.load(g.c.at)
	if err != nil {
		saveLog().Errorf("can't load level %s: %v", g.c.at.id(), err)
		return
	}
	s.w = newWorld(lv, g.seed(), g.c.ps, g.c.quest)
	g.record()
	g.audio.music("", false)
	g.audio.jingle("card")
}

// resume goes on with a level that was left for the title.
func (s *playScene) resume() {
	s.paused, s.entered = false, true
}

// sound says which loop is heard after this frame.
func (s *playScene) sound() {
	s.g.audio.pause(s.paused)
	if s.phase == phaseCard || s.w == nil {
		s.g.audio.music("", false)
		return
	}
	s.g.audio.music(trackOf(s.w))
}

func (s *playScene) update(ctx gp.SceneObjectContext, key gp.KeyboardKey) {
	g := s.g
	if s.w == nil { // The level could not be loaded.
		g.c = nil
		switchTo(ctx, g.title.screen)
		return
	}
	now := ctx.FrameStart()
	if s.entered {
		s.entered = false
		s.keys.reset(now)
	}
	// A key of the pause screen is not one of the game: X would switch the run.
	if !s.paused {
		s.keys.frame(now, ctx, key)
	}
	switch key {
	case gp.KeyEsc:
		g.record()
		g.audio.jingle("")
		switchTo(ctx, g.title.screen)
		return
	case gp.KeyLoP, gp.KeyUpP:
		if s.phase == phasePlay {
			s.paused = !s.paused
			if !s.paused {
				s.keys.reset(now)
			}
			s.sound()
			g.audio.playEvents([]event{{kind: evPause}}, 0)
			return
		}
	}
	// In a terminal that became too small the level can't be seen, so it waits.
	if term := ctx.CameraFrame(); s.phase == phasePlay && !s.paused && (term.Width() < logicalW || term.Height() < levelH+hudRows) {
		s.paused = true
		s.sound()
	}
	if s.paused {
		s.fx.blowInWind(s.w)
		return
	}
	if s.phase != phaseCard {
		defer s.effectsFrame()
	}
	switch s.phase {
	case phaseCard:
		if s.wait--; s.wait <= 0 {
			s.phase = phasePlay
			s.keys.enter(now)
		}
	case phasePlay:
		s.tick()
	case phaseDeath:
		if s.wait--; s.wait <= 0 {
			s.endLife(ctx)
		}
	case phaseWin:
		if s.wait--; s.wait <= 0 {
			s.endLevel(ctx)
		}
	}
	s.sound()
}

// tick plays the ticks of a frame: never more, so that the game slows down
// after a slow frame and doesn't jump.
func (s *playScene) tick() {
	for range ticksPerFrame {
		events := s.w.tick(s.keys.tick())
		s.g.audio.playEvents(events, s.w.scroll/unit)
		s.fx.events(s.w, events)
		for _, e := range events {
			switch e.kind {
			case evWarp:
				s.warp = int(e.a)
			case evFlue:
				// A latched duck of the fallback would take the player straight back
				// down the flue that they come out of.
				s.keys.duck = false
			}
		}
		if s.warp > 0 {
			s.phase, s.wait = phaseWin, winFrames
			return
		}
		switch s.w.status {
		case statusDead:
			s.phase, s.wait = phaseDeath, deathFrames
			return
		case statusWon:
			s.phase, s.wait = phaseWin, winFrames
			return
		}
	}
}

// effectsFrame moves the effects, unless the level has just been left.
func (s *playScene) effectsFrame() {
	if s.phase != phaseCard && s.w != nil {
		s.fx.update(s.w)
	}
}

// endLife starts the level again, or ends the game.
func (s *playScene) endLife(ctx gp.SceneObjectContext) {
	g := s.g
	g.c.ps = s.w.ps
	if !g.c.over() {
		s.start()
		return
	}
	g.record()
	g.audio.jingle("over")
	switchTo(ctx, g.over.screen)
}

// endLevel goes to the next level, or to the ending.
func (s *playScene) endLevel(ctx gp.SceneObjectContext) {
	g := s.g
	g.c.ps = s.w.ps
	more := false
	if s.warp > 0 {
		more = g.c.warp(s.warp, g.exists)
	} else {
		more = g.c.advance(g.exists)
	}
	if more {
		s.start()
		return
	}
	g.save.Won = true
	g.record()
	g.audio.jingle("ending")
	switchTo(ctx, g.ending.screen)
}

func (s *playScene) draw(ctx gp.SceneObjectContext, p *painter) {
	if s.w == nil {
		return
	}
	if s.phase == phaseCard {
		drawCard(p, s.g.c, s.w)
		return
	}
	v := drawScene(p, s.w, s.fx)
	drawHUD(p, v, s.hud(ctx))
	if s.paused {
		drawPause(p, ctx.HasKeyReleases(), nil)
	}
}

// hud collects what the status line shows.
func (s *playScene) hud(ctx gp.SceneObjectContext) hudInfo {
	w := s.w
	return hudInfo{
		points: w.ps.points, chimes: w.ps.chimes, level: s.g.c.at.id(), time: w.time,
		lives: w.ps.lives, form: w.ps.form,
		fallback: !ctx.HasKeyReleases(), running: s.keys.runOn(),
		soundOff: !s.g.save.Sound, frame: s.age,
	}
}
