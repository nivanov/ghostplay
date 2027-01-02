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

const (
	lastStage       = 30
	stagesPerRegion = 6
	// sceneQuiet is the time in frames in which a new screen ignores keys, so that
	// a key from the screen before does nothing.
	sceneQuiet = gp.FPS / 2
)

// titleID is the ID of the title scene.
const titleID = "title"

var regionNames = [5]string{"Harbor Lights", "Glass Shoals", "The Long Grey", "Copper Reach", "The Eyewall"}

// game is what the scenes share.
type game struct {
	save *saveFile
	snd  *audio
	keys *control
	seed uint64
	log  warner

	first int        // The stage of -stage, or 0.
	play  *playScene // The game that waits for the player, or nil.
	count int        // Of the scenes that were made, for their IDs.

	// The stages and the keys. Tests replace them.
	load    func(n int) (*stage, error)
	endless func(seed uint64, d int) (*stage, error)
	input   func(w *world) action
}

func newGame(save *saveFile, snd *audio, seed uint64, log warner) *game {
	g := &game{save: save, snd: snd, seed: seed, log: log, keys: &control{}, load: loadStage, endless: endlessStage}
	g.input = func(w *world) action { return g.keys.action(w.time) }
	return g
}

// startAt makes Enter on the title start with stage n. Such a game is never saved.
func (g *game) startAt(n int) {
	g.first = n
	g.save.neverWrite()
}

func (g *game) sceneID(kind string) string {
	g.count++
	return fmt.Sprintf("%s-%d", kind, g.count)
}

// record keeps a score and writes the save file. The file logs its own errors.
func (g *game) record(score int) {
	g.save.addScore(score)
	_ = g.save.write()
}

// quit keeps what a running game has reached.
func (g *game) quit() {
	if g.play != nil {
		g.play.keep()
	}
}

func (g *game) toggleSound() {
	g.save.Sound = g.snd.toggle()
	_ = g.save.write()
}

// stageSeed returns the seed of one try of a stage.
func (g *game) stageSeed(n int, endless bool) uint64 {
	s := g.seed + uint64(n)*0x9E3779B97F4A7C15
	if endless {
		s ^= 0xE1D1E55
	}
	return s
}

// commonKey handles the keys that work on every screen, and reports whether it did.
func (g *game) commonKey(ctx gp.SceneObjectContext, key gp.KeyboardKey) bool {
	switch key {
	case gp.KeyLoQ, gp.KeyUpQ, gp.KeyCtrlC:
		g.quit()
		ctx.ExitGame()
	case gp.KeyCtrlA:
		g.toggleSound()
	default:
		return false
	}
	return true
}

// sceneSprite draws a whole scene, and calls it on each frame.
type sceneSprite struct {
	*gp.CanvasSprite
	update func(ctx gp.SceneObjectContext)
}

// Update implements [gp.SceneObject].
func (s *sceneSprite) Update(ctx gp.SceneObjectContext) {
	s.CanvasSprite.Update(ctx)
	s.update(ctx)
}

// newSceneObjects returns the objects of a scene: one sprite that draws everything,
// and one that has the shaders.
func newSceneObjects(update, draw func(ctx gp.SceneObjectContext), shaders []gp.Shader) []gp.SceneObject {
	return []gp.SceneObject{
		&sceneSprite{gp.NewCanvasSprite("screen", draw, nil), update},
		gp.NewOffScreenSprite("shaders", shaders),
	}
}

func newBaseScene(id string, objs []gp.SceneObject) *gp.BaseScene {
	return gp.NewScene(id, gp.Dim{}, gp.NewPixelBg(' ', gp.ColorBlack, gp.ColorBlack), objs...)
}
