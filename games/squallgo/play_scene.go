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
	"math/rand/v2"
	"time"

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

const (
	tickTime = time.Second / tickRate

	lostHold    = 4              // Frames of standstill when the skiff is lost.
	cardShown   = 3 * gp.FPS     // Frames until the card falls into the sea.
	wonWait     = 2 * gp.FPS     // Frames between the win of a stage and the next one.
	bossWait    = 4 * gp.FPS     // The same after a boss.
	bossSkyAt   = chainFrames    // Frames after that win until the sky turns.
	overWait    = 5 * gp.FPS / 2 // Frames between the last life and the end screen.
	introFrames = 3 * gp.FPS     // The name of a boss is on the screen.
	introEyes   = 3 * gp.FPS / 2 // In which only its eyes are there.
	popFrames   = 4 * gp.FPS / 3 // Life of the points at a place.
	slowdown    = 3              // Of a bolt with many targets.
	slowFrom    = 5              // Its smallest number of targets.
	drumStep    = float64(0.25)  // Rise of the drum level that counts as a hit.
)

// popup is a short text where the player got points.
type popup struct {
	x, y, age int // The middle, in characters.
	text      string
	color     gp.Color
}

// playScene is a game, from its first stage to its end.
type playScene struct {
	*gp.BaseScene
	objs []gp.SceneObject
	game *game
	look *stormLook
	st   *stage
	w    *world

	isEndless bool
	number    int // Of the stage, or of the endless stage.
	failed    bool

	age     int // Frames of the stage.
	keyWait int // Frames until keys count.
	paused  bool
	waiting bool // The player is on the title.
	hold    int  // Frames of standstill.
	elapsed time.Duration
	last    time.Time
	wonAge  int
	overAge int
	intro   int // Frames that are left of the intro of a boss.
	card    bool

	// show, if set, replaces the tick of the world. Tests of the drawing set it.
	show   func(*world) []event
	events []event // Of the frame, for the sound.
	before []shot  // The shots before the last tick, to see those that bounce.
	pops   []popup
	drum   float64
}

// newPlayScene returns a game that starts with stage number, with what the skiff
// has from before. Endless stages count from 1.
func newPlayScene(g *game, number int, endless bool, carry skiffState) (*playScene, error) {
	s := &playScene{game: g, isEndless: endless, number: number, keyWait: sceneQuiet}
	st, err := s.read(number)
	if err != nil {
		return nil, err
	}
	s.look = newStormLook(st.region)
	s.start(st, carry)
	s.objs = newSceneObjects(s.update, s.draw, s.look.shaders())
	s.BaseScene = newBaseScene(g.sceneID("play"), s.objs)
	return s, nil
}

func (s *playScene) read(number int) (*stage, error) {
	if s.isEndless {
		return s.game.endless(s.game.seed, number)
	}
	return s.game.load(number)
}

// start puts the player at the start of a stage.
func (s *playScene) start(st *stage, carry skiffState) {
	s.st = st
	s.w = newWorld(st, s.game.stageSeed(s.number, s.isEndless), carry)
	s.age, s.hold, s.elapsed, s.wonAge, s.overAge, s.intro = 0, 0, 0, 0, 0, 0
	s.card, s.pops = true, s.pops[:0]
	k := s.look
	k.fx.clear()
	k.fx.clearWreck()
	k.bolt.end()
	k.script = nil
	k.rain.release()
	k.sky.blendTo(st.region, 2*gp.FPS)
	k.sky.openStage(3 * gp.FPS / 2)
	k.sky.setDark(st.kind == stageBoss)
	if s.isEndless {
		s.game.save.reachEndless(s.number)
	} else {
		s.game.save.reachRegion(st.region)
	}
}

// track returns the music of the stage.
func (s *playScene) track() musicTrack {
	switch s.st.kind {
	case stageCalm:
		return trackCalm
	case stageBoss:
		return trackBoss
	}
	return regionTrack(s.st.region)
}

// OnActivate implements [gp.Scene]. A game that the player left comes back paused.
func (s *playScene) OnActivate() {
	s.game.keys.resetKeys(time.Now())
	s.keyWait, s.last = sceneQuiet, time.Time{}
	if s.waiting {
		s.waiting, s.paused = false, true
		s.game.snd.music(s.track())
		s.game.snd.setPaused(true)
		return
	}
	s.startMusic()
}

func (s *playScene) startMusic() {
	s.game.snd.setPaused(false)
	s.game.snd.music(jingleStart)
	s.game.snd.music(s.track())
}

// keep writes what the game has reached into the save file.
func (s *playScene) keep() { s.game.record(s.w.score) }

// update handles the keys of the frame and moves the game on.
func (s *playScene) update(ctx gp.SceneObjectContext) {
	if s.failed {
		ctx.SwitchScene(titleID)
		return
	}
	now := ctx.FrameStart()
	delta := gp.FrameTime
	if !s.last.IsZero() {
		delta = min(max(now.Sub(s.last), 0), 4*gp.FrameTime)
	}
	s.last = now
	c := ctx.Canvas()
	if s.keyWait > 0 {
		s.keyWait--
	}
	if ev, ok := ctx.KeyboardEvent(); ok && s.press(ctx, ev.Key, now) {
		return
	}
	s.game.keys.frame(now, readKeys(ctx))
	s.events = s.events[:0]
	view := newFieldView(c.Width(), c.Height())
	if !s.paused {
		if !s.advance(ctx, view, delta) {
			return
		}
	}
	s.weather(view, c.Width(), c.Height(), now)
	s.game.snd.play(s.w, s.events)
	s.game.snd.update(now)
}

// press handles a key, and reports whether the scene was left.
func (s *playScene) press(ctx gp.SceneObjectContext, key gp.KeyboardKey, now time.Time) bool {
	if s.game.commonKey(ctx, key) || s.keyWait > 0 {
		return false
	}
	switch key {
	case gp.KeyEsc:
		s.leave(ctx)
		return true
	case gp.KeyLoP, gp.KeyUpP:
		s.paused = !s.paused
		s.game.snd.setPaused(s.paused)
		if !s.paused {
			s.game.keys.resetKeys(now)
		}
	}
	return false
}

// leave goes to the title screen, where the player can continue.
func (s *playScene) leave(ctx gp.SceneObjectContext) {
	s.keep()
	s.waiting = true
	s.game.snd.setPaused(false)
	if s.w.phase == phOver {
		s.game.play = nil
		ctx.DeleteAndSwitchScene(titleID)
		return
	}
	ctx.SwitchScene(titleID)
}

// advance moves the stage on by one frame. It reports whether the scene goes on.
func (s *playScene) advance(ctx gp.SceneObjectContext, view fieldView, delta time.Duration) bool {
	if s.card {
		s.card = false
		s.writeCard(view)
	}
	if s.hold > 0 {
		s.hold--
		return true
	}
	s.age++
	if s.age == cardShown {
		s.look.rain.release()
	}
	if s.intro > 0 {
		if s.intro--; s.intro == 0 {
			s.look.script = nil
		}
	}
	n := 0
	for i := range s.pops {
		p := s.pops[i]
		if p.age++; p.age < popFrames {
			s.pops[n] = p
			n++
		}
	}
	s.pops = s.pops[:n]
	s.run(view, delta)
	switch s.w.phase {
	case phWon:
		return s.won(ctx, view)
	case phOver:
		s.overAge++
		if s.overAge >= overWait {
			s.end(ctx, newGameOverScene(s.game, s))
			return false
		}
	}
	return true
}

// run does the ticks for the time since the last frame, 2 at most. A bolt with
// many targets runs at a third of the speed.
func (s *playScene) run(view fieldView, delta time.Duration) {
	if s.slow() {
		delta /= slowdown
	}
	// A quarter of a tick more, because frames don't come at exactly the same distance.
	s.elapsed += delta
	for i := 0; i < ticksPerFrame && s.elapsed+tickTime/4 >= tickTime && s.hold == 0; i++ {
		if s.w.phase == phWon || s.w.phase == phOver {
			break
		}
		s.elapsed -= tickTime
		var events []event
		s.before = append(s.before[:0], s.w.shots...)
		if s.show != nil {
			events = s.show(s.w)
		} else {
			events = s.w.tick(s.game.input(s.w))
		}
		for _, e := range events {
			s.events = append(s.events, e)
			s.showEvent(view, e)
		}
		if s.w.boss != bossNone && s.show == nil {
			s.bounced(view, s.before)
		}
	}
	s.elapsed = min(s.elapsed, tickTime)
}

// slow reports whether a bolt runs in slow motion.
func (s *playScene) slow() bool {
	b := s.w.bolt
	return b != nil && !b.done && b.total >= slowFrom
}

// won waits for the effects of a won stage, and goes on to the next one.
func (s *playScene) won(ctx gp.SceneObjectContext, view fieldView) bool {
	s.wonAge++
	wait := wonWait
	if s.st.kind == stageBoss {
		wait = bossWait
		if s.wonAge == bossSkyAt && !s.isEndless && s.number < lastStage {
			s.look.sky.setDark(false)
			s.look.sky.blendTo(s.st.region+1, bossWait-bossSkyAt)
		}
	}
	if s.wonAge < wait {
		return true
	}
	carry := s.w.carry()
	s.keep()
	if !s.isEndless && s.number >= lastStage {
		s.game.save.reachRegion(saveRegions)
		_ = s.game.save.write()
		s.end(ctx, newWinScene(s.game, s))
		return false
	}
	s.number++
	st, err := s.read(s.number)
	if err != nil {
		s.game.log.Warnf("stage %d: %v", s.number, err)
		s.failed, s.game.play = true, nil
		return false
	}
	s.start(st, carry)
	_ = s.game.save.write()
	s.writeCard(view)
	s.card = false
	s.startMusic()
	return true
}

// end puts an end screen in the place of the game.
func (s *playScene) end(ctx gp.SceneObjectContext, next *endScene) {
	s.keep()
	s.game.play = nil
	ctx.AddScene(next)
	ctx.DeleteAndSwitchScene(next.ID())
}

// title returns the first line of the card.
func (s *playScene) title() string {
	if s.isEndless {
		return fmt.Sprintf("ENDLESS %d", s.number)
	}
	return fmt.Sprintf("STAGE %d", s.number)
}

// writeCard writes the card in rain. The name of a boss comes with its intro.
func (s *playScene) writeCard(view fieldView) {
	cx, y := view.x0+fieldCols/2, view.y0+24
	lines := []string{s.title(), s.st.name, s.st.hint}
	if s.st.kind == stageBoss {
		lines = []string{s.title(), s.st.hint}
		y += 5
	}
	s.look.rain.write(cx, y, lines...)
}

// weather moves the sky, the rain and the effects by one frame, and gives them
// what they need from the world.
func (s *playScene) weather(view fieldView, width, height int, now time.Time) {
	k, w := s.look, s.w
	still := s.paused || s.hold > 0
	k.paused = still
	if !still {
		mx, my := view.pos(vec{w.skiff.x, toFix(mastY)})
		k.fx.mast(mx, my, w.overloaded && w.skiff.alive)
		var gusts []skyPoint
		for i := range w.creatures {
			if c := &w.creatures[i]; c.state == stDiving && c.brain.gusting {
				gusts = append(gusts, view.point(c.pos))
			}
		}
		k.gusts(gusts)
		if b := w.bolt; b != nil && !b.done && w.phase != phWon {
			k.strike(boltPoints(view, b))
		} else {
			k.bolt.end()
		}
		// Lightning far away, in time with the drums.
		level := s.game.snd.drumLevel(now)
		if level-s.drum > drumStep {
			k.sky.glowAt(rand.Float32()*float32(width), 4+rand.Float32()*30, float32(level))
		}
		s.drum = level
	}
	k.update(width, height)
	worldLights(k, view, w)
}

// boltPoints returns the ring of the mast and the targets that were hit.
func boltPoints(view fieldView, b *boltRun) []skyPoint {
	points := []skyPoint{view.point(b.from)}
	for _, h := range b.hits {
		points = append(points, view.point(h))
	}
	return points
}

// worldLights lights the sky around the things of the world.
func worldLights(k *stormLook, view fieldView, w *world) {
	if w.skiff.alive && w.skiff.sparks > 0 {
		x, y := view.pos(vec{w.skiff.x, toFix(mastY)})
		power := float32(w.skiff.sparks) / maxSparks
		k.light(skyLight{x, y, 5 + 7*power, shaders.ToRGB(colSpark), 0.15 + 0.35*power})
	}
	for _, sh := range w.shots {
		x, y := view.pos(sh.pos)
		k.light(skyLight{x, y, 3, shaders.ToRGB(colSpark), 0.3})
	}
	for _, sp := range w.sparks {
		x, y := view.pos(sp.pos)
		k.light(skyLight{x, y, 4, shaders.ToRGB(colSparkEdge), 0.3})
	}
	if w.beamW > 0 { // A soft shaft of light from the top to the sea.
		for y := 0; y < fieldH; y += 6 {
			x, row := view.pos(vec{w.beamX, toFix(y)})
			k.light(skyLight{x, row, float32(w.beamW) * 0.75, shaders.ToRGB(colBrass), 0.28})
		}
	}
}

// draw draws the scene.
func (s *playScene) draw(ctx gp.SceneObjectContext) {
	c := ctx.Canvas()
	s.look.drawBack(c)
	x, y := fieldOrigin(c.Width(), c.Height())
	drawFieldEyes(c, s.w, x, y, s.intro > introFrames-introEyes)
	s.look.drawFront(c)
	for _, p := range s.pops {
		// With a blank at each side, and over the debris of the burst.
		text := []rune(" " + p.text + " ")
		px := min(max(p.x-len(text)/2, 0), c.Width()-len(text))
		for i, r := range text {
			putChar(c, px+i, 2*max(p.y-p.age/8, 0), zEffects+1, r, p.color) // p.y is a row.
		}
	}
	drawStatus(c, y+fieldRows, s.hudValues(), s.w)
	if s.paused {
		drawDialog(c, "PAUSED", []string{"P       continue", "Esc     title", "Ctrl-A  sound on/off", "Q       quit"})
	}
}

func (s *playScene) hudValues() hudValues {
	return hudValues{
		score: s.w.score, high: max(s.game.save.HighScore, s.w.score), stage: s.number, endless: s.isEndless,
		sparks: s.w.skiff.sparks, lives: s.w.lives, soundOff: !s.game.snd.isOn(),
	}
}
