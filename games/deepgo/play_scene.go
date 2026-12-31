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

// The lengths of the phases in frames.
const (
	cardFrames  = 3 * gp.FPS / 2 // The round card. A key ends it.
	deathFrames = 45
	wonFrames   = 2 * gp.FPS
	endKeyDelay = gp.FPS / 2 // Before a key ends the last screen, so that a held key doesn't.
)

// phase of the play scene. The world has its own one.
type scenePhase uint8

const (
	phaseCard    scenePhase = iota // The round card. The world waits.
	phasePlaying                   // The world moves.
	phaseDying                     // A life was lost. The world waits until the scene has shown it.
	phaseRoundWon
	phaseGameOver
	phaseGameWon // The last made round was won.
	phaseDone    // The game has switched to another scene.
)

// tickClock says in which frames the world moves. It can hold time still or slow it down, which doesn't change
// the rules.
type tickClock struct {
	part float32 // How much of the current tick is over, from 0 to 1.
	hold int     // Frames for which time stands still.
	slow bool    // Time runs at half speed.
}

// frame goes on by one frame, and reports whether a tick is due. It is at most one in each frame.
func (c *tickClock) frame() bool {
	if c.hold > 0 {
		c.hold--
		return false
	}
	rate := float32(ticksPerSecond) / gp.FPS
	if c.slow {
		rate /= 2
	}
	if c.part += rate; c.part < 1 {
		return false
	}
	c.part--
	return true
}

// makeEndless returns the endless round with the given depth. Tests replace it, because the trial of the bot
// takes time.
var makeEndless = generateRound

// game is what stays from one round to the next, because each start of a round has its own scene.
type game struct {
	rounds   []*round
	isCustom bool // The rounds are from a folder, so they don't count for the progress.
	first    int  // The number of the round of a new game, starting with 1.
	seed     uint64
	snd      sounds
	progress *progress
	keys     control

	number       int // Of the round. Numbers after the made rounds are endless ones.
	score, lives int // At the start of the round.
	scene        *playScene
	count        int // Of the scenes.
}

func newGame(rounds []*round, first int, seed uint64, snd sounds, p *progress) *game {
	return &game{rounds: rounds, first: first, seed: seed, snd: snd, progress: p}
}

// newScene starts a new game and returns the scene for its first round.
func (g *game) newScene() *playScene {
	g.number, g.score, g.lives = g.first, 0, 0
	return g.roundScene()
}

// roundScene returns the scene for the current round.
func (g *game) roundScene() *playScene {
	g.count++
	g.keys.reset()
	var r *round
	var pending chan *round
	if g.number <= len(g.rounds) {
		r = g.rounds[g.number-1]
	} else {
		// The generator runs the bot, so it takes a while. The round card waits for it.
		depth := g.number - len(g.rounds)
		r = &round{number: depth, isEndless: true, region: (depth-1)/4%4 + 1}
		pending = make(chan *round, 1)
		go func(make func(uint64, int) *round, seed uint64) { pending <- make(seed, depth) }(makeEndless, g.seed)
	}
	g.scene = newPlayScene(g, r)
	g.scene.pending = pending
	return g.scene
}

// isEndless reports whether the current round is an endless one.
func (g *game) isEndless() bool { return g.number > len(g.rounds) }

// shownNumber returns the number of the round, or the depth of an endless one.
func (g *game) shownNumber() int {
	if g.isEndless() {
		return g.number - len(g.rounds)
	}
	return g.number
}

// record keeps the high score.
func (g *game) record() {
	if g.scene == nil || g.isCustom {
		return
	}
	if score := g.scene.round.world.score; score > g.progress.HighScore {
		g.progress.HighScore = score
		g.progress.save()
	}
}

// playScene is one round.
type playScene struct {
	*gp.BaseScene
	game    *game
	round   *roundSprite // It has the world.
	pending chan *round  // The endless round that is being made, or nil.

	// input returns what the player does in the next tick.
	input func(w *world) action

	control *controlSprite
	focus   *focusSprite
	hud     *hudSprite
	dialog  *dialogSprite
	quit    gp.SceneObject

	clock     tickClock
	phase     scenePhase
	age       int // Frames since the start of the phase.
	paused    bool
	isWaiting bool // The game was continued and waits for a key.
	isLeft    bool // The player went to the title screen.
	now       time.Time
}

// controlSprite calls the scene on each frame.
type controlSprite struct {
	*gp.CanvasSprite
	scene *playScene
}

// Update implements [gp.SceneObject].
func (s *controlSprite) Update(ctx gp.SceneObjectContext) {
	s.CanvasSprite.Update(ctx)
	s.scene.update(ctx)
}

func newPlayScene(g *game, r *round) *playScene {
	s := &playScene{game: g, input: g.keys.action, focus: newFocusSprite()}
	s.round = newRoundSprite(&s.clock)
	s.setRound(r)
	s.control = &controlSprite{gp.NewCanvasSprite("control", nil, nil), s}
	s.hud = &hudSprite{gp.NewCanvasSprite("hud", nil, nil), s}
	s.dialog = newDialog("dialog", s.dialogContent)
	s.quit = newQuitSprite(g)
	// The control sprite is before those that draw the world, so that they see it after the update.
	s.BaseScene = gp.NewScene(fmt.Sprintf("round-%d", g.count), gp.MustDim(sceneW, sceneH),
		gp.NewPixelBg(' ', s.round.colors.air, s.round.colors.air), s.objects()...)
	setUpCamera(s.Camera())
	return s
}

func (s *playScene) objects() []gp.SceneObject {
	return []gp.SceneObject{s.quit, s.control, s.focus, s.round, s.hud, s.dialog}
}

// setRound puts the player at the start of a round, with the score and lives of the game.
func (s *playScene) setRound(r *round) {
	w := newWorld(r, rand.Uint64())
	if s.game.lives > 0 {
		w.score, w.lives = s.game.score, s.game.lives
	}
	s.round.world, s.round.colors = w, colorsOf(r.region)
	s.round.trail = nil
	s.round.startReveal()
	s.focus.moveTo(s.round.playerPos())
}

func (s *playScene) world() *world { return s.round.world }

// OnActivate implements [gp.Scene].
func (s *playScene) OnActivate() {
	if s.isLeft {
		s.isLeft, s.isWaiting, s.paused = false, s.phase == phasePlaying, false
	}
	s.playMusic()
}

func (s *playScene) playMusic() {
	switch s.phase {
	case phaseGameOver:
		s.game.snd.music(musicLost)
	case phaseGameWon:
		s.game.snd.music(musicWin)
	default:
		s.game.snd.music(s.world().round.region)
		s.game.snd.angry(s.world().anger > 0)
	}
}

func (s *playScene) setPhase(p scenePhase) { s.phase, s.age = p, 0 }

// update handles the key of the frame and moves the game on.
func (s *playScene) update(ctx gp.SceneObjectContext) {
	s.now = ctx.FrameStart()
	s.Camera().SetFocusFrameInsets(focusInsets(ctx.CameraFrame()))
	if s.pending != nil {
		select {
		case r := <-s.pending:
			s.pending = nil
			s.setRound(r)
			if s.phase == phaseCard {
				s.age = 0 // The card with the name and the hint is shown from now on.
			}
		default:
		}
	}
	s.round.hidden = s.pending != nil
	if ev, ok := ctx.KeyboardEvent(); ok {
		s.press(ctx, ev.Key)
	}
	isStill := s.paused || s.isWaiting || s.isLeft
	s.game.snd.pause(s.paused || s.isWaiting)
	if s.round.paused = s.paused; s.paused {
		s.round.pauseAge++
	} else {
		s.round.pauseAge = 0
	}
	if !isStill {
		s.round.frames++
		s.advance(ctx)
	}
	s.focus.moveTo(s.round.playerPos())
}

func (s *playScene) advance(ctx gp.SceneObjectContext) {
	s.age++
	switch s.phase {
	case phaseCard:
		if s.age >= cardFrames {
			s.startPlay()
		}
	case phasePlaying:
		if !s.clock.frame() {
			return
		}
		s.tick()
		s.clock.slow = s.round.isSlow()
		switch s.world().phase {
		case phaseDead:
			s.round.dead = 1
			s.setPhase(phaseDying)
		case phaseLost:
			s.round.dead = 1
			s.end(phaseGameOver)
		case phaseWon:
			s.win()
		}
	case phaseDying:
		s.round.dead++
		if s.age >= deathFrames {
			s.game.keys.reset()
			s.round.dead, s.round.trail = 0, nil
			s.clock = tickClock{}
			s.tick() // The new start.
			s.setPhase(phasePlaying)
		}
	case phaseRoundWon:
		s.round.won++
		if s.age >= wonFrames {
			s.setPhase(phaseDone)
			s.game.number++
			s.switchTo(ctx, s.game.roundScene())
		}
	case phaseGameOver:
		s.round.dead++
		if s.age >= deathFrames {
			s.showEnd(ctx, newGameOverScene(s.game))
		}
	case phaseGameWon:
		s.round.won++
		if s.age >= wonFrames {
			s.showEnd(ctx, newWinScene(s.game))
		}
	}
}

// startPlay ends the round card, if the round is there.
func (s *playScene) startPlay() {
	if s.phase == phaseCard && s.pending == nil {
		s.round.hurryReveal()
		s.setPhase(phasePlaying)
		s.playMusic()
	}
}

func (s *playScene) tick() {
	events := s.world().tick(s.input(s.world()))
	s.round.afterTick()
	s.showEvents(events)
}

// win keeps what was reached in a round.
func (s *playScene) win() {
	g, w := s.game, s.world()
	g.score, g.lives = w.score, w.lives
	if !g.isEndless() && !g.isCustom {
		g.progress.BestRound = max(g.progress.BestRound, g.number)
		g.progress.save()
	}
	g.record()
	if g.number == len(g.rounds) {
		s.end(phaseGameWon)
		return
	}
	s.setPhase(phaseRoundWon)
}

// end shows the last screen.
func (s *playScene) end(p scenePhase) {
	s.game.record()
	s.setPhase(p)
	s.playMusic()
}

func (s *playScene) switchTo(ctx gp.SceneObjectContext, next *playScene) {
	ctx.AddScene(next)
	ctx.DeleteAndSwitchScene(next.ID())
}

// leave goes to the title screen. The player can continue there, except after the last life.
func (s *playScene) leave(ctx gp.SceneObjectContext) {
	if s.isLeft {
		return
	}
	s.isLeft = true
	s.game.keys.reset()
	s.game.record()
	if s.phase == phaseGameOver {
		s.game.scene = nil
		ctx.DeleteAndSwitchScene(titleID)
		return
	}
	ctx.SwitchScene(titleID)
}

func (s *playScene) press(ctx gp.SceneObjectContext, key gp.KeyboardKey) {
	switch key {
	case gp.KeyCtrlA:
		s.game.snd.toggle()
		return
	case gp.KeySpace:
		s.leave(ctx)
		return
	}
	if s.isLeft {
		return
	}
	if s.phase == phaseGameOver || s.phase == phaseGameWon {
		return // The end screen comes by itself.
	}
	if s.isWaiting {
		s.isWaiting = false
		if key == gp.KeyLoP || key == gp.KeyUpP {
			return
		}
	}
	keys := &s.game.keys
	if key == gp.KeyLoP || key == gp.KeyUpP {
		s.paused = !s.paused
		keys.reset()
		return
	}
	if s.paused {
		return
	}
	s.startPlay()
	if s.phase != phasePlaying {
		return
	}
	switch key {
	case gp.KeyLoZ, gp.KeyUpZ, gp.KeyLoX, gp.KeyUpX, gp.KeySlash:
		keys.throw()
	case gp.KeyLoC, gp.KeyUpC:
		keys.stop()
	case gp.KeyLoR, gp.KeyUpR:
		keys.surrender()
	default:
		if d := keyDir(key); d != dirNone {
			keys.press(d, s.now)
		}
	}
}

// keyDir returns the direction of a key, or dirNone.
func keyDir(key gp.KeyboardKey) dir {
	switch key {
	case gp.KeyUp, gp.KeyLoW, gp.KeyUpW:
		return dirUp
	case gp.KeyLeft, gp.KeyLoA, gp.KeyUpA:
		return dirLeft
	case gp.KeyDown, gp.KeyLoS, gp.KeyUpS:
		return dirDown
	case gp.KeyRight, gp.KeyLoD, gp.KeyUpD:
		return dirRight
	}
	return dirNone
}

// balance returns where a cell is in the camera frame, from -0.7 on the left to 0.7 on the right.
func (s *playScene) balance(p pos) float32 {
	view := s.round.view
	half := max(float32(view.Width())/2, 1)
	return min(max((float32(p.x*cellW+cellW/2-view.X)-half)/half, -maxBalance), maxBalance)
}

func (s *playScene) hudValues() hudValues {
	w := s.world()
	name := fmt.Sprint(s.game.shownNumber())
	if w.round.isEndless {
		name = "E" + name
	}
	return hudValues{
		round:      name,
		score:      w.score,
		high:       max(w.score, s.game.progress.HighScore),
		lives:      w.lives,
		left:       w.creaturesLeft(),
		angerIn:    w.angerIn(),
		angerTicks: w.round.angerSecs * ticksPerSecond,
		isAngry:    w.anger > 0,
		isSoundOff: !s.game.snd.isOn(),
		isDigging:  s.pending != nil,
	}
}

// message returns a text for the line above the status line. It can be empty.
func (s *playScene) message() string {
	switch {
	case s.isWaiting:
		return "Press a key to continue"
	case s.phase == phaseRoundWon, s.phase == phaseGameWon:
		return "Round won!"
	}
	return ""
}

// dialogContent returns what the dialog shows now.
func (s *playScene) dialogContent() (string, []string) {
	r := s.world().round
	name := fmt.Sprintf("Round %d", s.game.shownNumber())
	if r.isEndless {
		name = fmt.Sprintf("Endless round %d", s.game.shownNumber())
	}
	switch {
	case s.paused:
		return "PAUSE", []string{
			"[P]              Continue",
			"[Arrows] [WASD]  Move and dig",
			"[Z] [X] [/]      Throw the lantern",
			"[C]              Stop",
			"[R]              Give up: lose a life",
			"[Ctrl-A]         Sound on and off",
			"[Space]          Title",
			"[Q]              Quit",
		}
	case s.phase == phaseCard && s.pending != nil:
		return name, []string{"Digging..."}
	case s.phase == phaseCard && r.hint == "":
		return name, []string{r.name}
	case s.phase == phaseCard:
		return name, []string{r.name, "", r.hint}
	}
	return "", nil
}
