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

const titleID = "title"

// choice is the start of a game that the player chooses on the title screen.
type choice struct {
	sets   []*caveSet
	set    int // Index in sets.
	cave   int // Index in the caves of the set where a game can start, see [caveSet.starts].
	level  int // From 0.
	column int // What the player changes now, see change.
}

const numColumns = 3

// move goes to the next or the last of the 3 things that can be chosen.
func (c *choice) move(by int) { c.column = (c.column + by + numColumns) % numColumns }

// change changes the current one.
func (c *choice) change(by int) {
	next := func(v, n int) int { return (v + by + n) % n }
	switch c.column {
	case 0:
		c.set = next(c.set, len(c.sets))
		c.cave = min(c.cave, len(c.caveSet().starts())-1)
	case 1:
		c.cave = next(c.cave, len(c.caveSet().starts()))
	case 2:
		c.level = next(c.level, numLevels)
	}
}

func (c *choice) caveSet() *caveSet { return c.sets[c.set] }

// caveIndex returns the index of the cave in the set.
func (c *choice) caveIndex() int { return c.caveSet().starts()[c.cave] }

// titleScene shows the title until the player starts or continues a game.
type titleScene struct {
	*gp.BaseScene
	choice choice
	snd    *audio
	game   *game // The last one, or nil.
}

func newTitleScene(ch choice, snd *audio) *titleScene {
	s := &titleScene{choice: ch, snd: snd}
	s.BaseScene = gp.NewScene(titleID, gp.Dim{}, gp.NewPixelBg(' ', textColor, screenColor),
		gp.NewCanvasSprite("screen", s.draw, nil),
		newQuitSprite(),
		gp.NewKeySprite(func(gp.SceneObjectContext) { snd.toggle() }, gp.KeyCtrlA),
		gp.NewKeySprite(func(gp.SceneObjectContext) { s.choice.move(-1) }, gp.KeyUp, gp.KeyLoW, gp.KeyUpW),
		gp.NewKeySprite(func(gp.SceneObjectContext) { s.choice.move(1) }, gp.KeyDown, gp.KeyLoS, gp.KeyUpS),
		gp.NewKeySprite(func(gp.SceneObjectContext) { s.choice.change(-1) }, gp.KeyLeft, gp.KeyLoA, gp.KeyUpA),
		gp.NewKeySprite(func(gp.SceneObjectContext) { s.choice.change(1) }, gp.KeyRight, gp.KeyLoD, gp.KeyUpD),
		// Not Space: it leads here from the game, and would go right back when it is held down.
		gp.NewKeySprite(func(ctx gp.SceneObjectContext) { s.start(ctx, !s.canContinue()) }, gp.KeyEnter),
		gp.NewKeySprite(func(ctx gp.SceneObjectContext) {
			if s.canContinue() {
				s.start(ctx, true)
			}
		}, gp.KeyLoN, gp.KeyUpN),
	)
	return s
}

// canContinue reports whether the player has left a game that isn't over.
func (s *titleScene) canContinue() bool { return s.game != nil && !s.game.round.isOver() }

// start starts a new game or continues the last one.
func (s *titleScene) start(ctx gp.SceneObjectContext, isNew bool) {
	if isNew {
		if s.game != nil && s.game.scene != nil {
			ctx.DeleteScene(s.game.scene.ID())
		}
		s.game = newGame(s.choice.caveSet(), s.choice.caveIndex(), s.choice.level, s.snd)
	}
	if s.game.scene == nil {
		ctx.AddScene(s.game.newScene())
	}
	ctx.SwitchScene(s.game.scene.ID())
}

func (s *titleScene) draw(ctx gp.SceneObjectContext) {
	c, set := ctx.Canvas(), s.choice.caveSet()
	c.DrawPixels(gp.StyledString("GODASH", logoColor), 4, 2, 0)
	c.DrawPixels(gp.StyledString(set.name, textColor), 4, 4, 0)
	c.DrawPixels(gp.StyledString("Cave "+set.label(s.choice.caveIndex()), textColor), 4, 5, 0)
	c.DrawPixels(gp.StyledString(fmt.Sprintf("Level %d", s.choice.level+1), textColor), 4, 6, 0)
	c.DrawPixels(gp.StyledString("Press ENTER to start or continue, N for a new game", textColor), 4, 8, 0)
}
