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
	"time"

	gp "github.com/nivanov/ghostplay"
	"github.com/nivanov/ghostplay/prefabs/fonts"
	"github.com/nivanov/ghostplay/prefabs/particles"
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

// endScene is the last screen of a game. The game is over, or the player has got through all stages.
type endScene struct {
	*gp.BaseScene
	objs  []gp.SceneObject
	game  *game
	view  *arenaView
	title *gp.Image
	isWon bool

	age    int // In frames.
	world  int // That passes by now, in the ending.
	walked int // Frames in this world.
	isMenu bool
	isGone bool
	screen gp.Rect
	last   time.Time

	fadeOut *gp.FadeOutShader
}

type endSprite struct {
	*gp.CanvasSprite
	scene *endScene
}

// Update implements [gp.SceneObject].
func (s *endSprite) Update(ctx gp.SceneObjectContext) {
	s.CanvasSprite.Update(ctx)
	s.scene.step(ctx)
}

const (
	passTime  = 150 // For one of the worlds in the ending, in frames.
	sitTime   = 40  // Until the player sits, in the last one.
	lineTime  = 75  // From one line of the ending to the next.
	endRows   = 12  // Rows for the text.
	endIgnore = 20  // Frames for which keys from the game do nothing.
)

// endingText comes line by line. The first ones belong to the worlds.
var endingText = []string{
	"The eye closes, and the void breaks apart.",
	"The city turns its lights back on.",
	"In the lab, the ice begins to drip.",
	"The foundry cools down and rests.",
	"And in the garden it is evening.",
	"Fifty stages, five guardians, and a pocket full of fuses.",
	"The helmet comes off. There is nothing left to blow up today.",
	"Well, maybe one more.",
}

func newOverScene(g *game) gp.Scene {
	w := newWorld(classicRules, g.round.stage, startPowers(), 7)
	w.enemies = [maxEnemies]enemy{}
	s := newEndScene(g, "over", "GAME OVER", w)
	v := s.view
	for i := range w.w * w.h {
		if w.tiles[i] == tileBrick && shaders.Hash(i, 5) < 0.7 {
			w.tiles[i] = tileFloor
			v.marks.rubble[i] = 1
		}
	}
	w.player.place = placeAt(15, 7)
	w.tiles[w.cell(15, 7)] = tileFloor
	w.player.dir = dirDown
	for y := range w.h * tileH {
		for x := range w.w * tileW {
			v.marks.soot[y*v.marks.w+x] = 0.8 * shaders.Noise(float32(x)*0.09, float32(y)*0.2)
		}
	}
	return s
}

func newEndingScene(g *game) gp.Scene {
	s := newEndScene(g, "ending", "THE END", newPassWorld(numWorlds))
	s.isWon = true
	s.world = numWorlds
	return s
}

// newPassWorld returns a quiet part of a world through which the player walks at the end.
func newPassWorld(number int) *world {
	w := newWorld(classicRules, number*10-9, startPowers(), uint64(number))
	w.enemies = [maxEnemies]enemy{}
	for x := 1; x < w.w-1; x++ {
		w.tiles[w.cell(x, 7)] = tileFloor
	}
	w.player.place = placeAt(1, 7)
	return w
}

func newEndScene(g *game, id, title string, w *world) *endScene {
	s := &endScene{game: g, title: fonts.ANSIShadow().Render(title, white).TrimBg(), view: newArenaView(w, g.isCalm)}
	s.view.sprite.intro = 1000
	s.fadeOut = gp.NewFadeOutShader(gp.DurationShaderOptions{
		EntireFrame: true, Duration: fadeTime, BgPx: bgPx, OnFinish: s.open,
	})
	s.objs = []gp.SceneObject{
		&endSprite{gp.NewCanvasSprite("screen", s.draw, nil), s},
		s.view.sparks,
		gp.NewOffScreenSprite("shaders", []gp.Shader{&warpShader{view: s.view}, s.fadeOut}),
		newQuitSprite(),
	}
	s.BaseScene = gp.NewScene(fmt.Sprintf("%s-%d", id, g.count), gp.Dim{}, gp.NewPixelBg(' ', screenColor, screenColor), s.objs...)
	return s
}

// OnActivate implements [gp.Scene].
func (s *endScene) OnActivate() {
	if s.isWon {
		s.game.snd.playEnding()
	} else {
		s.game.snd.playJingle(s.game.snd.gameOver)
	}
}

// OnDeactivate implements [gp.Scene].
func (s *endScene) OnDeactivate() { s.game.snd.stop(fadeTime) }

// press handles a key.
func (s *endScene) press(key gp.KeyboardKey) {
	switch {
	case key == gp.KeyCtrlA:
		s.game.snd.toggle()
	case s.isGone || s.age < endIgnore:
	case key == gp.KeyEsc, key == gp.KeyEnter:
		s.isMenu = s.isMenu || s.isWon || key == gp.KeyEsc
		s.isGone = true
		s.game.snd.play(s.game.snd.menuChoose)
		s.fadeOut.Start()
	case !s.isWon && keyDirection(key).isHorizontal():
		s.isMenu = !s.isMenu
		s.game.snd.play(s.game.snd.menuMove)
	}
}

// open goes on after the fade: to the same stage again, or to the title screen.
func (s *endScene) open(ctx gp.SceneObjectContext) {
	if s.isMenu {
		ctx.DeleteAndSwitchScene(titleID)
		return
	}
	s.game.round.restart()
	next := s.game.next()
	ctx.AddScene(next)
	ctx.DeleteAndSwitchScene(next.ID())
}

func (s *endScene) step(ctx gp.SceneObjectContext) {
	v := s.view
	s.screen = ctx.Canvas().Rect()
	s.age++
	if ev, ok := ctx.KeyboardEvent(); ok {
		s.press(ev.Key)
	}
	s.place()
	v.update()
	v.fx.Waves().LimitShake(0) // It would also shake the text.
	if s.isWon {
		s.walk()
	} else if chance(0.12) { // Something still burns.
		v.fire.add(gp.RandFloat(0, float32(v.world.w*tileW)), gp.RandFloat(0, float32(v.world.h*tileH)), 0.33)
	}
}

// place puts the arena on the screen, with the player in the middle.
func (s *endScene) place() {
	v := s.view
	h := s.screen.Height() - endRows - 1
	px, py := v.sprite.x0, v.sprite.y0
	x, y := v.sprite.actorPos(v.world.player.place)
	v.sprite.x0 = s.screen.Width()/2 - tileW/2 - (x - px)
	v.sprite.y0 = h/2 - 1 - (y - py)
	v.sprite.clip = gp.NewRect(0, 0, gp.MustDim(s.screen.Width(), max(h, 1)))
	v.frame = v.sprite.clip
}

// isSitting reports whether the player has got home.
func (s *endScene) isSitting() bool { return s.isWon && s.world == 1 && s.walked > sitTime }

// walk moves the player through the worlds.
func (s *endScene) walk() {
	v := s.view
	p := &v.world.player
	s.walked++
	if s.isSitting() {
		p.isMoving = false
		p.dir = dirDown
		if s.age%16 == 0 {
			s.firework()
		}
		return
	}
	p.isMoving, p.dir = true, dirRight
	v.world.stepPlayer(&p.place, dirRight)
	v.world.stepPlayer(&p.place, dirRight)
	p.walked += 2
	if s.world > 1 && s.walked > passTime {
		s.world--
		s.walked = 0
		v.setWorld(newPassWorld(s.world))
		v.world.player.place = placeAt(9, 7)
		s.place()
		x, y := v.actorCenter(v.world.player.place)
		v.fx.Flash(x, y, 90, shaders.ToRGB(v.look.accent), 20)
		v.fx.Wave(x, y, 120, shaders.ToRGB(v.look.accent), 3, 30)
	}
}

func (s *endScene) firework() {
	v := s.view
	x, y := gp.RandFloat(8, float32(s.screen.Width()-8)), float32(v.frame.YMax())
	c := gp.ColorFromHSB(gp.RandFloat(0, 1), 0.75, 1)
	v.fx.Add(particles.Particle{
		X: x, Y: y, VY: gp.RandFloat(-1.0, -0.6), Drag: 0.02, Life: int(gp.RandFloat(12, 24)), Chars: "|", Colors: fireColors[1:4], Z: fxZ,
		OnEnd: func(x, y float32) {
			v.fx.Flash(x, y, 40, shaders.ToRGB(c).Scale(0.8), 14)
			v.fx.Burst(44, 0.55, particles.Particle{
				X: x, Y: y, Gravity: 0.01, Drag: 0.05, Life: 40, Chars: "@**++..", Colors: []gp.Color{white, c, c, c.Darker(0.7)}, Z: fxZ,
			})
		},
	})
}

// sitArt is the player at the end, with the helmet next to them.
var sitArt = art{[6]string{"......", ".nnnn.", ".nffn.", ".rffr.", ".ssss.", "bbssbb"}, [3]string{"", "  ..  "}}

func (s *endScene) draw(ctx gp.SceneObjectContext) {
	c, v := ctx.Canvas(), s.view
	v.sprite.hidden = s.isSitting()
	v.sprite.Render(ctx)
	if s.isSitting() {
		pal := playerPalette()
		pal['n'] = hex(0x8a4a2a) // Their hair.
		x, y := v.sprite.actorPos(v.world.player.place)
		sitArt.draw(c, v.sprite.clip, x, y, playerZ, pal, nil)
		helmet := art{dots: [6]string{"......", "......", "......", "..ll..", ".hhhh.", ".hhhh."}}
		helmet.draw(c, v.sprite.clip, x+tileW, y, playerZ, pal, nil)
	}
	md := mood{dim: 1}
	if !s.isWon { // Only the lamp of the helmet is left, and it flickers.
		md.dark, md.gray = 0.72, 0.4
		if shaders.Hash(s.age/4, 9) < 0.15 {
			md.dim = 0.6
		}
	}
	if s.isSitting() { // It gets dark, for the fireworks.
		md.dark = min(float32(s.walked-sitTime)/200, 0.45)
	}
	v.light.shade(c, v.frame, md)

	y := v.frame.YMax() + 1
	line := v.look.accent
	for x := range s.screen.Width() {
		c.DrawPixel(gp.NewPixelBg('─', line.Darker(0.4), screenColor), x, y, hudZ)
	}
	center := func(text string, fg gp.Color, y int) {
		c.DrawPixels(gp.StyledStringBg(text, fg, screenColor), (s.screen.Width()-len(text))/2, y, hudZ)
	}
	if s.isWon && !s.isSitting() { // The text comes with the worlds.
		center(endingText[numWorlds-s.world], textColor, y+5)
		return
	}
	x0 := (s.screen.Width() - s.title.Width()) / 2
	for x, dy := range gp.NewRect(0, 0, s.title.Dim()).Points() {
		if px := s.title.Pixel(x, dy); !px.IsXRay() && px.Char != ' ' {
			color := shaders.Gradient([]gp.Color{lampColor, scarfColor}, float32(dy)/logoH)
			if !s.isWon {
				color = shaders.Gradient([]gp.Color{hex(0xc8c0d0), hex(0x5a4a60)}, float32(dy)/logoH)
			}
			c.DrawPixel(px.WithFg(color), x0+x, y+1+dy, hudZ)
		}
	}
	r := &s.game.round
	score := fmt.Sprintf("Score %d     Best %d", r.score, s.game.save.mode(r.rules).Best)
	if !s.isWon {
		center(score, textColor, y+8)
		yes, no := "[ Continue ]", "  Menu  "
		if s.isMenu {
			yes, no = "  Continue  ", "[ Menu ]"
		}
		center(yes+"     "+no, lampColor, y+10)
		return
	}
	i := min(numWorlds-1+(s.walked-sitTime)/lineTime, len(endingText)-1)
	center(endingText[i], textColor, y+8)
	center(score, lampColor, y+9)
	center("Press ENTER for the menu", dimColor, y+10)
}
