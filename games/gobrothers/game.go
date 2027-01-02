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
	"math/rand/v2"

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

// What the scenes share.

type game struct {
	save   *saveFile
	audio  audio
	load   func(stage) (*level, error)
	exists func(stage) bool
	seed   func() uint64

	c     *campaign // The game that is played, nil if there is none.
	quest int       // Chosen on the title.
	// second allows the second quest before the first win (-quest 2).
	second bool
	world  int // Chosen on the title.

	title  *titleScene
	play   *playScene
	over   *overScene
	ending *endScene
}

func newGame(save *saveFile, snd audio) *game {
	g := &game{
		save: save, audio: snd, quest: 1, world: 1,
		load:   func(s stage) (*level, error) { return loadLevel(s.id()) },
		exists: levelExists,
		seed:   rand.Uint64,
	}
	snd.setOn(save.Sound)
	g.title = newTitleScene(g)
	g.play = newPlayScene(g)
	g.over = newOverScene(g)
	g.ending = newEndScene(g)
	return g
}

// begin starts a new game at a level. It is false if there is no level from
// there on.
func (g *game) begin(quest int, at stage) bool {
	c, ok := newCampaign(quest, at, g.exists)
	if !ok {
		return false
	}
	g.c = c
	g.play.start()
	return true
}

// record keeps the high score and what was reached, and writes the save file.
func (g *game) record() {
	if c := g.c; c != nil {
		g.save.score(c.ps.points)
		if w := g.play.w; w != nil {
			g.save.score(w.ps.points)
		}
		g.save.reach(c.quest, c.at.world)
	}
	g.save.write()
}

// quiet stops the loop and the jingle.
func (g *game) quiet() {
	g.audio.pause(false)
	g.audio.music("", false)
	g.audio.jingle("")
}

// toggleSound turns the sound on or off, and saves the choice.
func (g *game) toggleSound() {
	g.save.Sound = !g.save.Sound
	g.audio.setOn(g.save.Sound)
	g.save.write()
}

// screen is what all scenes of the game have: the keys that work everywhere,
// an update and a picture of the size of the terminal.
type screen struct {
	*gp.BaseScene
	g    *game
	p    painter
	objs []gp.SceneObject
	age  int // Frames since the screen was entered.
}

// newScreen returns a scene. update gets the key press of the frame, and draw
// paints the picture.
func newScreen(g *game, id string, update func(gp.SceneObjectContext, gp.KeyboardKey), draw func(gp.SceneObjectContext, *painter)) *screen {
	s := &screen{g: g}
	s.objs = []gp.SceneObject{
		gp.NewUpdateSprite(func(ctx gp.SceneObjectContext) {
			key := gp.KeyUnknown
			if ev, ok := ctx.KeyboardEvent(); ok {
				key = ev.Key
			}
			switch key {
			case gp.KeyLoQ, gp.KeyUpQ, gp.KeyCtrlC:
				g.record()
				g.quiet()
				ctx.ExitGame()
				return
			case gp.KeyCtrlA:
				g.toggleSound()
			}
			update(ctx, key)
			g.audio.frame()
			s.age++
		}),
		gp.NewCanvasSprite(id+"-picture", func(ctx gp.SceneObjectContext) {
			frame := ctx.CameraFrame()
			s.p.reset(frame.Width(), frame.Height(), colorDark)
			draw(ctx, &s.p)
			s.p.flush(ctx.Canvas(), frame.X, frame.Y)
		}, nil),
	}
	s.BaseScene = gp.NewScene(id, gp.Dim{}, gp.NewPixelBg(' ', colorDark, colorDark), s.objs...)
	return s
}

// objects returns the objects of the scene, for tests.
func (s *screen) objects() []gp.SceneObject { return s.objs }

// switchTo leaves for another screen.
func switchTo(ctx gp.SceneObjectContext, to *screen) {
	to.g.audio.pause(false)
	to.g.audio.music("", false) // Loops stop when the scene changes.
	to.age = 0
	ctx.SwitchScene(to.ID())
}

// menuKeys reports whether keys may end a screen: a key that is held down goes
// on into the next one, so it waits for half a second.
func (s *screen) menuKeys() bool { return s.age >= gp.FPS/2 }
