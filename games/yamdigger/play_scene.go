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

// speeds are the speeds that the player can choose, in ticks per second.
var speeds = []int{11, 14, 18, 23}

const normalSpeed = 2 // Index in speeds.

// playScene is the game itself.
type playScene struct {
	*ghostplay.BaseScene
	levels []*level
	rng    *rand.Rand
	round  round
	world  *world
	field  *fieldSprite

	speed   int  // Index in speeds.
	started bool // Whether the player has pressed a key in this level.
	paused  bool
	next    action    // The last key since the last tick.
	last    time.Time // Start of the last frame.
	elapsed time.Duration
}

func newPlayScene(levels []*level, first int) *playScene {
	s := &playScene{
		levels: levels,
		rng:    rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64())),
		round:  newRound(first),
		speed:  normalSpeed,
	}
	s.field = newFieldSprite(nil)
	s.startLevel()
	s.BaseScene = ghostplay.NewScene("play", ghostplay.Dim{}, bgPx,
		newQuitSprite(),
		&controlSprite{ghostplay.NewCanvasSprite("hud", s.drawHUD, nil), s},
		s.field,
	)
	return s
}

// controlSprite calls the scene on each frame.
type controlSprite struct {
	*ghostplay.CanvasSprite
	scene *playScene
}

// Update implements [ghostplay.SceneObject].
func (s *controlSprite) Update(ctx ghostplay.SceneObjectContext) {
	s.CanvasSprite.Update(ctx)
	s.scene.update(ctx)
}

func (s *playScene) startLevel() {
	s.world = newWorld(s.levels[s.round.level], s.rng)
	s.field.world = s.world
	s.started = false
	s.next = actNone
}

// update handles the key of the frame and runs a tick when it is time for one. It never runs more than
// one, so that the game doesn't jump after a slow frame.
func (s *playScene) update(ctx ghostplay.SceneObjectContext) {
	if ev, ok := ctx.KeyboardEvent(); ok {
		s.press(ev.Key)
	}
	now := ctx.FrameStart()
	delta := now.Sub(s.last)
	s.last = now
	if !s.started || s.paused {
		s.elapsed = 0
		return
	}
	period := time.Second / time.Duration(speeds[s.speed])
	s.elapsed = min(s.elapsed+delta, 2*period)
	if s.elapsed < period {
		return
	}
	s.elapsed -= period
	s.tick()
}

func (s *playScene) press(key ghostplay.KeyboardKey) {
	switch key {
	case ghostplay.KeyLoP, ghostplay.KeyUpP:
		s.paused = !s.paused
		return
	case ghostplay.KeyLoR, ghostplay.KeyUpR:
		s.loseLife()
		return
	case ghostplay.KeyPlus, ghostplay.KeyEqual:
		s.speed = min(s.speed+1, len(speeds)-1)
		return
	case ghostplay.KeyMinus:
		s.speed = max(s.speed-1, 0)
		return
	}
	in := keyAction(key)
	if in == actNone || s.paused {
		return
	}
	if in != actStop {
		s.started = true
	}
	s.next = in
}

// keyAction returns the action for a key, or actNone.
func keyAction(key ghostplay.KeyboardKey) action {
	switch key {
	case ghostplay.KeyLeft, ghostplay.KeyLoA, ghostplay.KeyUpA:
		return actLeft
	case ghostplay.KeyRight, ghostplay.KeyLoD, ghostplay.KeyUpD:
		return actRight
	case ghostplay.KeyUp, ghostplay.KeyLoW, ghostplay.KeyUpW:
		return actUp
	case ghostplay.KeyDown, ghostplay.KeyLoS, ghostplay.KeyUpS:
		return actDown
	case ghostplay.KeyLoZ, ghostplay.KeyUpZ, ghostplay.KeyComma:
		return actShootLeft
	case ghostplay.KeyLoX, ghostplay.KeyUpX, ghostplay.KeyPeriod:
		return actShootRight
	case ghostplay.KeySpace:
		return actStop
	default:
		return actNone
	}
}

func (s *playScene) tick() {
	s.round.add(s.world.tick(s.next))
	s.next = actNone
	switch s.world.state {
	case stateWon:
		if s.round.level == len(s.levels) {
			s.round = newRound(0)
		}
		s.startLevel()
	case stateDied:
		s.loseLife()
	}
}

// loseLife restarts the level, or the game if this was the last life.
func (s *playScene) loseLife() {
	if !s.round.loseLife() {
		s.round = newRound(0)
	}
	s.startLevel()
}

func (s *playScene) drawHUD(ctx ghostplay.SceneObjectContext) {
	c := ctx.Canvas()
	x, y := fieldOrigin(c)
	text := fmt.Sprintf("Score %06d   Yams %3d   Lives %3d   Level %2d   Speed %d",
		s.round.score, s.world.yamsLeft, s.round.lives, s.round.level+1, s.speed+1)
	c.DrawPixels(ghostplay.StyledString(text, ghostplay.ColorWhite), x, y+fieldH+1, 0)
}
