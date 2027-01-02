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

var screenPx = gp.NewPixelBg(' ', textColor, screenColor)

// endScene is the last screen of a game. After a win it rains diamonds, and there are fireworks. After a loss
// boulders bury the screen. They fall and roll with the rules of the game.
type endScene struct {
	*gp.BaseScene
	objs   []gp.SceneObject
	isWon  bool
	view   *caveView // It is nil until the size of the screen is known.
	fx     *particles.Effects
	snd    *audio
	logo   *gp.Image
	dialog *dialogSprite
	age    int
	last   time.Time
	screen gp.Rect
}

// endSprite draws everything behind the dialog.
type endSprite struct {
	*gp.CanvasSprite
	scene *endScene
}

// Update implements [gp.SceneObject].
func (s *endSprite) Update(ctx gp.SceneObjectContext) {
	s.CanvasSprite.Update(ctx)
	s.scene.update(ctx)
}

// newEndScene returns the last screen of a game that is won or lost.
func newEndScene(g *game) *endScene {
	s := &endScene{isWon: g.round.isWon(), fx: particles.NewEffects(), snd: g.snd}
	title, last := "GAME OVER", fmt.Sprintf("Cave    %s at level %d", g.round.set.label(g.round.cave), g.round.level+1)
	if s.isWon {
		title, last = "YOU WIN", fmt.Sprintf("Caves   all %d at level %d", len(g.round.set.caves), numLevels)
	}
	s.logo = fonts.ANSIShadow().Render(title, logoColor).TrimBg()
	s.dialog = newDialog("dialog", dialogImage("", textColor,
		fmt.Sprintf("Score   %06d", g.round.score),
		last,
		"",
		"[Space] [Enter]  Menu",
		"[Ctrl+A]         Sound on and off",
		"[Q]              Quit",
	))
	s.dialog.SetVisible(true)
	toTitle := func(ctx gp.SceneObjectContext) {
		if s.age > gp.FPS { // Not with a key that was still held down in the cave.
			ctx.DeleteAndSwitchScene(titleID)
		}
	}
	s.objs = []gp.SceneObject{
		&endSprite{gp.NewCanvasSprite("screen", s.draw, nil), s},
		s.fx.NewSprite("particles"),
		gp.NewOffScreenSprite("shaders", []gp.Shader{newWaveShader(s.fx)}),
		s.dialog,
		newQuitSprite(),
		gp.NewKeySprite(func(gp.SceneObjectContext) { g.snd.toggle() }, gp.KeyCtrlA),
		gp.NewKeySprite(toTitle, gp.KeyEnter, gp.KeySpace),
	}
	s.BaseScene = gp.NewScene(fmt.Sprintf("end-%d", g.count), gp.Dim{}, screenPx, s.objs...)
	return s
}

// OnActivate implements [gp.Scene].
func (s *endScene) OnActivate() {
	if s.isWon {
		s.snd.play(s.snd.won)
	} else {
		s.snd.play(s.snd.lost)
	}
}

// OnDeactivate implements [gp.Scene].
func (s *endScene) OnDeactivate() { s.snd.stop(fadeTime) }

// fill makes an empty cave that is as large as the screen.
func (s *endScene) fill() {
	w, h := min(s.screen.Width()/cellW, mapW-2), min(s.screen.Height()/cellH, mapH-2)
	cv := newCave(1)
	cv.objects = []object{
		{kind: objFillRect, args: [6]int{0, 0, mapW - 1, mapH - 1}, el: elSteel, fill: elSteel},
		{kind: objFillRect, args: [6]int{1, 1, w, h - 1}, el: elSpace, fill: elSpace},
	}
	cv.frameTime = perLevel{110, 110, 110, 110, 110}
	cv.visible = [4]int{1, 1, w, h}
	names := []string{"00", "26", "06", "0c", "d4", "d4"}
	if s.isWon {
		names = []string{"00", "44", "76", "7c", "04", "04"}
	}
	colors, _ := parseScheme(names)
	colors.bg = screenColor
	s.view = newCaveView(newWorld(cv, 0, rand.Uint32()), newSkin(colors))
	s.view.world.timeLeft = 0
	s.view.world.state = stateTimeout // Nobody plays, and the time doesn't matter.
	s.view.sprite.x0 = (s.screen.Width() - w*cellW) / 2
	s.view.sprite.y0 = s.screen.Height() - h*cellH
	s.view.sprite.clip = s.screen
	s.view.frame = s.screen
	s.view.fx = s.fx
}

func (s *endScene) update(ctx gp.SceneObjectContext) {
	if screen := ctx.Canvas().Rect(); screen != s.screen {
		s.screen = screen
		s.fill()
	}
	s.age++
	s.fx.Update()
	s.snd.loopMusic()
	v := s.view
	v.sprite.tick++
	now := ctx.FrameStart()
	delta := now.Sub(s.last)
	s.last = now
	if v.runTick(delta, func() action { return action{} }) {
		for _, e := range v.world.events {
			v.showEffects(ctx, e)
		}
		s.fx.Waves().LimitShake(3)
		s.spawn()
	}
	v.animate(false)
	if !s.isWon {
		return
	}
	if s.age%24 == 1 {
		s.fx.Firework(gp.RandFloat(0.08, 0.92)*float32(s.screen.Width()), float32(s.screen.Height())-2, fireColors[1:4], fxZ)
	}
	if x, y := s.logoPos(); chance(0.3) {
		s.fx.Sparkle(float32(x)+gp.RandFloat(0, float32(s.logo.Width())), float32(y)+gp.RandFloat(0, logoH), v.skin.sparkles, fxZ)
	}
}

// spawn lets something new fall from the top until the screen is half full.
func (s *endScene) spawn() {
	w := s.view.world
	v := w.cave.visible
	n := 0
	for _, e := range w.cells {
		if e.isBoulder() || e.isDiamond() {
			n++
		}
	}
	width, height := w.cave.visibleDim()
	if n > width*height/2 || !chance(float32(width)/30) {
		return
	}
	e := elBoulderFalling
	if s.isWon || chance(0.08) {
		e = elDiamondFalling
	}
	if i := v[1]*mapW + gp.RandIntIncl(v[0], v[2]); w.cells[i] == elSpace {
		w.cells[i] = e
		w.fallen[i] = 0
	}
}

func (s *endScene) logoPos() (x, y int) {
	return (s.screen.Width() - s.logo.Width()) / 2, max((s.screen.Height()-s.dialog.img.Height())/2-logoH-1, 0)
}

func (s *endScene) draw(ctx gp.SceneObjectContext) {
	c, v := ctx.Canvas(), s.view
	v.sprite.Render(ctx)
	v.light.shade(c, s.screen, 1, 0, 0)
	x, y := s.logoPos()
	drawLogo(c, s.logo, x, y, s.age)
	if !s.isWon {
		return
	}
	// The miners jump for joy on both sides of the dialog.
	w := s.dialog.img.Width()
	left := (s.screen.Width()-w)/2 - cellW - 2
	bottom := (s.screen.Height() + s.dialog.img.Height()) / 2
	for i, x := range []int{left, left + w + cellW + 4} {
		a, jump := standArt, sin(float32(s.age)*0.25+float32(i)*1.5)
		dy := 0
		if jump > 0 {
			a, dy = climbArt[s.age/4%2], floor(jump*2.9)
		}
		if i == 1 {
			a = a.mirrored()
		}
		v.skin.playerTile(a).draw(c, s.screen, x, bottom-cellH-dy, dialogZ)
		for dx := range cellW + 2 {
			c.DrawPixel(gp.NewPixelBg('=', dimColor, dialogColor), x-1+dx, bottom, dialogZ)
		}
	}
}

const logoTime = 18 // Frames in which a column of a logo falls down.

// drawLogo draws a title whose columns fall down from the left to the right and bounce, as boulders and
// diamonds. Then a glint runs over it now and then. age is the number of frames since the start. The shadows
// of the letters are the characters of the font that aren't full blocks.
func drawLogo(c *gp.Canvas, img *gp.Image, x0, y0, age int) {
	for x, y := range gp.NewRect(0, 0, img.Dim()).Points() {
		px := img.Pixel(x, y)
		if px.IsXRay() || px.Char == ' ' {
			continue
		}
		part := min(max((float32(age)-float32(x)*0.3)/logoTime, 0), 1)
		if part == 0 {
			continue
		}
		dy := floor((1 - bounce(part)) * float32(y0+img.Height()))
		fg := logoColor.Lighter(0.25 * (1 - float32(y)/float32(img.Height())))
		switch {
		case part < 1 && shaders.Hash(x/2, y) < 0.3:
			px.Char, fg = []rune("<>")[x%2], white
		case part < 1:
			px.Char, fg = []rune("()")[x%2], dimColor
		case px.Char != '█':
			fg = fg.Darker(0.55)
		}
		if pos := (age*3 - x - 2*y) % 330; pos >= 0 && pos < 7 && part == 1 {
			fg = fg.Lighter(0.8)
		}
		c.DrawPixel(gp.NewPixel(px.Char, fg), x0+x, y0+y-dy, hudZ)
	}
}

// bounce returns the position from 0 to 1 of something that falls to 1 and bounces twice.
func bounce(t float32) float32 {
	switch {
	case t < 0.5:
		return 4 * t * t
	case t < 0.8:
		return 1 - 0.25*(1-(t-0.65)*(t-0.65)/0.0225)
	default:
		return 1 - 0.06*(1-(t-0.9)*(t-0.9)/0.01)
	}
}
