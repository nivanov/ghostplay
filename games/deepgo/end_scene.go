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

	gp "github.com/nivanov/ghostplay"
	"github.com/nivanov/ghostplay/prefabs/fonts"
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

// This file has the screens after a game: the creatures at the lantern when the last life is lost, and the
// way out of the earth after the last made round.

// endScene is one of the two screens.
type endScene struct {
	*gp.BaseScene
	game    *game
	objs    []gp.SceneObject
	isWon   bool
	score   int
	round   string
	age     int // Frames.
	fx      *effects
	title   *gp.Image
	way     *burrow // The tunnels of the won screen, for the size wayDim.
	wayDim  gp.Dim
	wayPlan sunrise
}

// endSprite draws an end screen and moves everything on it.
type endSprite struct {
	*gp.CanvasSprite
	scene *endScene
}

// Update implements [gp.SceneObject].
func (s *endSprite) Update(ctx gp.SceneObjectContext) {
	s.CanvasSprite.Update(ctx)
	s.scene.update()
}

// newGameOverScene returns the screen for the game that has just lost its last life. The game can't be
// continued afterwards. The caller adds the scene and switches to it.
func newGameOverScene(g *game) *endScene {
	s := newEndScene(g, "over")
	s.title = fonts.ANSIShadow().Render("GAME OVER", hex(0xff8a50)).TrimBg()
	g.scene = nil
	return s
}

// newWinScene returns the screen for the game that has just won the last made round. The endless rounds
// follow it, with the same score and lives. The caller adds the scene and switches to it.
func newWinScene(g *game) *endScene {
	s := newEndScene(g, "win")
	s.isWon = true
	s.title = fonts.ANSIShadow().Render("THE DEEP IS QUIET", lanternColor).TrimBg()
	g.number++
	g.scene = nil
	return s
}

func newEndScene(g *game, kind string) *endScene {
	g.record()
	g.count++
	s := &endScene{game: g, score: g.scene.world().score, round: fmt.Sprint(g.shownNumber()), fx: newEffects()}
	if g.isEndless() {
		s.round = "E" + s.round
	}
	s.objs = []gp.SceneObject{
		&endSprite{gp.NewCanvasSprite("screen", s.draw, nil), s},
		newQuitSprite(g),
		gp.NewKeySprite(s.again, gp.KeyEnter),
		gp.NewKeySprite(s.leave, gp.KeySpace),
		gp.NewKeySprite(func(gp.SceneObjectContext) { g.snd.toggle() }, gp.KeyCtrlA),
	}
	s.BaseScene = gp.NewScene(fmt.Sprintf("%s-%d", kind, g.count), gp.Dim{},
		gp.NewPixelBg(' ', textColor, gp.ColorBlack), s.objs...)
	return s
}

// showEnd goes from the last round to an end screen, which takes its place.
func (s *playScene) showEnd(ctx gp.SceneObjectContext, next *endScene) {
	s.setPhase(phaseDone)
	ctx.AddScene(next)
	ctx.DeleteAndSwitchScene(next.ID())
}

// OnActivate implements [gp.Scene].
func (s *endScene) OnActivate() {
	s.game.snd.pause(false)
	s.game.snd.angry(false)
	track := musicLost
	if s.isWon {
		track = musicWin
	}
	s.game.snd.music(track)
}

// again starts a new game, or goes on with the endless rounds.
func (s *endScene) again(ctx gp.SceneObjectContext) {
	if s.age < endKeyDelay {
		return
	}
	var next *playScene
	if s.isWon {
		next = s.game.roundScene()
	} else {
		next = s.game.newScene()
	}
	ctx.AddScene(next)
	ctx.DeleteAndSwitchScene(next.ID())
}

// leave goes to the title screen. After a win, the player can continue there with the endless rounds.
func (s *endScene) leave(ctx gp.SceneObjectContext) {
	if s.age < endKeyDelay {
		return
	}
	if s.isWon {
		ctx.AddScene(s.game.roundScene())
	}
	ctx.DeleteAndSwitchScene(titleID)
}

func (s *endScene) update() {
	s.age++
	s.fx.update()
}

func (s *endScene) draw(ctx gp.SceneObjectContext) {
	if s.isWon {
		s.drawWin(ctx.Canvas())
	} else {
		s.drawOver(ctx.Canvas())
	}
}

// results returns the line with the score, the round and the high score.
func (s *endScene) results() []span {
	return []span{
		{"Score ", dimColor}, {fmt.Sprint(s.score), lanternColor},
		{"    Round ", dimColor}, {s.round, lanternColor},
		{"    High score ", dimColor}, {fmt.Sprint(max(s.score, s.game.progress.HighScore)), lanternColor},
	}
}
