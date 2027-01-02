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
	"slices"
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

const (
	titleH     = 30 // Rows of the title screen without the lava. It is as wide as the field.
	titleLavaH = 4  // Rows of the lava at the bottom.
	titleLogoY = 1
	ledgeY     = 9 // Row of the floor for the chase.
	textZ      = dialogZ

	maxBats = 3
)

// titleKeys are the lines with the keys on the title screen.
var titleKeys = [][2]string{
	{"Arrows, W A S D", "Run and climb"},
	{"C", "Stop running"},
	{"Z or ,", "Shoot left"},
	{"X or .", "Shoot right"},
	{"P", "Pause"},
	{"R", "Give up: lose a life"},
	{"N", "Skip level: lose points"},
	{"+ and -", "Speed"},
	{"Ctrl-A", "Sound on and off"},
	{"Space", "Back to this menu"},
	{"Q", "Quit"},
}

// titleScene shows the title and the keys until the player starts or continues a game.
type titleScene struct {
	*gp.BaseScene
	game    *playScene // The last game, or nil.
	snd     *audio
	logo    *gp.Image
	screen  *titleSprite
	fx      *effects
	sparks  *gp.ParticleSprite // Shows fx.
	chase   *chase
	bats    []bat
	lights  shaders.LightMap
	shaders *gp.OffScreenSprite
	fadeIn  *shaders.FadeInShader
	fadeOut *gp.FadeOutShader

	shownAt   int  // Tick when the scene was shown.
	isStarted bool // Whether the player has started or continued a game, and the logo is gone.
	isNewGame bool // Whether the player wants a new game although the last one can be continued.
}

// titleSprite draws the title screen and moves everything on it.
type titleSprite struct {
	*gp.CanvasSprite
	scene *titleScene
}

// Update implements [gp.SceneObject].
func (s *titleSprite) Update(ctx gp.SceneObjectContext) {
	s.CanvasSprite.Update(ctx)
	s.scene.update(ctx.Canvas())
}

// bat flies over the title screen.
type bat struct {
	x, y, vx float32
	phase    float32
}

// newTitleScene returns the title scene for games that start with the level that has the index first.
func newTitleScene(levels []*level, first int, snd *audio) *titleScene {
	s := &titleScene{snd: snd, logo: fonts.ANSIShadow().Render("YAM DIGGER", yamPx.Fg).TrimBg(), fx: newEffects()}
	s.sparks = s.fx.NewSprite("particles")
	s.chase = newChase(s.fx)
	s.fx.wall = func(_, y int) bool { return y == s.chase.y }
	s.fx.hides = s.fx.wall
	s.fadeIn = shaders.NewFadeInShader(gp.DurationShaderOptions{
		EntireFrame: true, Duration: time.Second, BgPx: bgPx,
	})
	s.fadeOut = gp.NewFadeOutShader(gp.DurationShaderOptions{
		EntireFrame: true, Duration: fadeTime, BgPx: bgPx,
		OnFinish: func(ctx gp.SceneObjectContext) {
			if !s.canContinue() || s.isNewGame {
				if s.canContinue() { // A finished game has deleted itself.
					ctx.DeleteScene(s.game.ID())
				}
				s.game = newPlayScene(levels, first, snd)
				ctx.AddScene(s.game)
			}
			ctx.SwitchScene(s.game.ID())
		},
	})
	s.screen = &titleSprite{gp.NewCanvasSprite("title", s.draw, nil), s}
	s.shaders = gp.NewOffScreenSprite("shaders", []gp.Shader{s.fx.newWaveShader(), s.fadeIn, s.fadeOut})
	s.BaseScene = gp.NewScene("title", gp.Dim{}, bgPx,
		s.screen,
		s.sparks,
		s.shaders,
		newQuitSprite(),
		gp.NewKeySprite(func(gp.SceneObjectContext) { s.toggleAudio() }, gp.KeyCtrlA),
		// Not Space: it leads here from the game, and would go right back when it is held down.
		gp.NewKeySprite(func(gp.SceneObjectContext) { s.start(false) }, gp.KeyEnter),
		gp.NewKeySprite(func(gp.SceneObjectContext) {
			if s.canContinue() {
				s.start(true)
			}
		}, gp.KeyLoN, gp.KeyUpN),
	)
	return s
}

// OnActivate implements [gp.Scene].
func (s *titleScene) OnActivate() {
	s.fx.clear()
	s.shownAt = s.fx.Tick()
	s.isStarted = false
	s.chase.start(0)
	s.bats = nil
	s.fadeIn.Start()
	s.startMusic()
}

// OnDeactivate implements [gp.Scene].
func (s *titleScene) OnDeactivate() { s.snd.intro.Stop(400 * time.Millisecond) }

func (s *titleScene) startMusic() {
	if s.snd.on {
		s.snd.intro.Loop(2 * time.Second)
	}
}

func (s *titleScene) toggleAudio() {
	s.snd.toggle()
	s.startMusic()
}

// canContinue reports whether the player has left a game that isn't finished.
func (s *titleScene) canContinue() bool { return s.game != nil && !s.game.isFinished() }

// start blows up the logo and continues the last game. It starts a new one if isNewGame is true or there
// is no game to continue.
func (s *titleScene) start(isNewGame bool) {
	if s.fadeOut.IsActive() {
		return
	}
	s.isStarted = true
	s.isNewGame = isNewGame
	s.fadeOut.Start()
	left, top := s.origin()
	left += (fieldW - s.logo.Width()) / 2
	top += titleLogoY
	cx, cy := float32(left)+float32(s.logo.Width())/2, float32(top)+3
	for x, y := range gp.NewRect(0, 0, s.logo.Dim()).Points() {
		if px := s.logo.Pixel(x, y); px.IsXRay() || px.Char == ' ' {
			continue
		}
		px, py := float32(left+x)+0.5, float32(top+y)+0.5
		s.fx.add(particles.Particle{
			X: px, Y: py, VX: (px-cx)*0.03 + gp.RandFloat(-0.4, 0.4), VY: (py-cy)*0.08 + gp.RandFloat(-0.4, 0.2), Gravity: 0.03,
			Life: int(gp.RandFloat(12, 26)), Chars: "■▪@*+·", Colors: emberColors, Z: fxZ,
		})
	}
	s.fx.flash(cx, cy, 80, shotLight, 14)
	s.fx.wave(cx, cy, 90, lavaLight, 3, 16)
}

// origin returns the position of the content. The lava is always at the bottom of the canvas.
func (s *titleScene) origin() (x, y int) {
	area := s.fx.area
	return max(0, (area.Width()-fieldW)/2), max(0, (area.Height()-titleH-titleLavaH)/2)
}

func (s *titleScene) lavaTop() int { return s.fx.area.Height() - titleLavaH + 1 }

// update moves everything and adds the particles of a frame.
func (s *titleScene) update(c *gp.Canvas) {
	fx := s.fx
	fx.area = c.Rect()
	fx.update()
	x0, y0 := s.origin()
	w, h := float32(c.Width()), float32(c.Height())
	s.chase.update(c.Width(), y0+ledgeY)

	for range 1 + c.Width()/120 {
		if chance(0.6) {
			fx.ember(gp.RandFloat(0, w), float32(s.lavaTop())-0.5)
		}
	}
	if chance(0.08) {
		fx.lavaBubble(gp.RandFloat(0, w), float32(s.lavaTop()))
	}
	if chance(0.03) { // Crystals in the wall.
		fx.add(particles.Particle{
			X: gp.RandFloat(0, w), Y: gp.RandFloat(0, h-titleLavaH), Life: 30, Chars: "·+*+·", Colors: soulColors[1:], Z: emberZ,
		})
	}
	if logoX := x0 + (fieldW-s.logo.Width())/2; !s.isStarted && chance(0.1) { // The logo melts.
		fx.add(particles.Particle{
			X: float32(logoX) + gp.RandFloat(0, float32(s.logo.Width())), Y: float32(y0 + titleLogoY + s.logo.Height()),
			Gravity: 0.012, Life: 60, Chars: "'│", Colors: emberColors[1:3], Z: emberZ, Wall: particles.EndAtWall,
			OnEnd: func(x, y float32) {
				fx.burst(4, 0.12, particles.Particle{X: x, Y: y - 0.3, VY: -0.12, Gravity: 0.03, Life: 12, Chars: "*·", Colors: emberColors[1:], Z: emberZ})
			},
		})
	}
	s.updateBats(w, h)
}

func (s *titleScene) updateBats(w, h float32) {
	if len(s.bats) < maxBats && chance(0.012) {
		b := bat{x: -4, y: gp.RandFloat(0.05, 0.75) * h, vx: gp.RandFloat(0.4, 0.8), phase: gp.RandFloat(0, 6)}
		if gp.CoinFlip() {
			b.x, b.vx = w+1, -b.vx
		}
		s.bats = append(s.bats, b)
	}
	for i := range s.bats {
		b := &s.bats[i]
		b.x += b.vx
		b.y += 0.22 * sin(float32(s.fx.Tick())*0.13+b.phase)
	}
	s.bats = slices.DeleteFunc(s.bats, func(b bat) bool { return b.x < -4 || b.x > w+1 })
}

// batArt are the frames of a bat.
var batArt = [...][]rune{[]rune("▚▄▞"), []rune("▀█▀"), []rune("▞▀▚"), []rune("▀█▀")}

func (s *titleScene) draw(ctx gp.SceneObjectContext) {
	c := ctx.Canvas()
	x0, y0 := s.origin()
	tick := s.fx.Tick()
	age := tick - s.shownAt

	m := &s.lights
	m.Reset(c.Rect(), shaders.RGB{R: 0.5, G: 0.5, B: 0.6})
	addGlow(m, s.lavaTop(), tick, 0.8)
	s.chase.addLights(m)
	s.fx.addFlashes(m)
	drawCave(c, m, shaders.RGB{R: 0.10, G: 0.09, B: 0.15})
	drawLavaSea(c, c.Width(), s.lavaTop(), c.Height(), tick)
	drawLedge(c, c.Width(), y0+ledgeY, m)
	s.chase.draw(c)
	for _, b := range s.bats {
		px := gp.NewPixel(' ', gp.ColorFromRGB(0x9080b0))
		for i, ch := range batArt[(tick/3+int(b.phase))%len(batArt)] {
			c.DrawPixel(px.WithChar(ch), floor(b.x)+i, floor(b.y), emberZ)
		}
	}
	if !s.isStarted {
		drawLogo(c, s.logo, x0+(fieldW-s.logo.Width())/2, y0+titleLogoY, age, func(x, y int) gp.Color {
			return shaders.ToRGB(yamPx.Fg).Mix(lavaColor(x, float32(y), tick, 0), 0.15+0.85*float32(y)/float32(s.logo.Height())).Add(shaders.RGB{R: 0.1, G: 0.05, B: 0}).Color()
		})
	}

	text := func(str string, fg gp.Color, x, y int) {
		c.DrawPixels(gp.StyledString(str, fg), x0+x, y0+y, textZ)
	}
	center := func(str string, fg gp.Color, y int) { text(str, fg, (fieldW-len(str))/2, y) }

	center("Take 3 of 4 yams, then climb out through the door in the top row.", textColor, 11)
	center("Shoot holes into bricks to get through. They close again after a while.", textColor, 12)

	const keysX, namesX, legendX, legend2X, topY = 6, 24, 54, 76, 14
	text("KEYS", keyColor, keysX, topY)
	for i, k := range titleKeys {
		// A glow runs through the keys.
		glow := max(0, 1-0.5*float32(abs(tick/4%(3*len(titleKeys))-i)))
		text(k[0], gp.MixColors(playerPx.Fg, keyColor, glow), keysX, topY+2+i)
		text(k[1], textColor, namesX, topY+2+i)
	}

	text("MAP", keyColor, legendX, topY)
	item := func(name string, col, row int, draw func(x, y int)) {
		x, y := legendX, topY+1+row*3
		if col == 1 {
			x = legend2X
		}
		draw(x0+x, y0+y)
		text(name, textColor, x+actorW+2, y+1)
	}
	wall := func(cl cell) func(x, y int) {
		return func(x, y int) {
			for i := range 2 {
				e := edges{top: true, bottom: true, left: i == 0, right: i == 1}
				drawWall(c, cl, i*cellW, 0, e, rimColor(1), x+i*cellW, y, textZ)
			}
		}
	}
	frame := tick / 6 % 2
	item("You", 0, 0, func(x, y int) { drawArt(c, runRightArt[frame], playerLook, x, y, textZ) })
	item("Guard", 1, 0, func(x, y int) { drawGuard(c, runLeftArt[frame], false, x, y, textZ) })
	item("Yams", 0, 1, func(x, y int) {
		glow := 0.15 + 0.15*sin(float32(tick/lightTicks)*0.5)
		colors := artColors{}
		for key, color := range yamLook {
			colors[key] = color.Lighter(glow)
		}
		for i := range 2 {
			drawArt(c, yamArt, colors, x+i*cellW, y, textZ)
		}
	})
	item("Guard with a yam", 1, 1, func(x, y int) { drawGuard(c, runLeftArt[frame], true, x, y, textZ) })
	item("Bricks", 0, 2, wall(cellBrick))
	item("Solid wall", 1, 2, wall(cellSolid))
	item("Lava", 0, 3, func(x, y int) {
		for dx, dy := range gp.NewRect(0, 0, gp.MustDim(2*cellW, cellH)).Points() {
			fill := poolHeight(x+dx, tick) - 8*(cellH-1-dy)
			px := lavaPixel(x+dx, y+dy, tick, max(float32(fill)/8-1, 0), lavaDeep)
			if fill < 8 { // The surface, with the cave above it.
				px = gp.NewPixel(lowerBlocks[fill-1], px.Fg)
			}
			c.DrawPixel(px, x+dx, y+dy, textZ)
		}
	})
	item("Open door", 1, 3, func(x, y int) {
		for dx, dy := range gp.NewRect(0, 0, gp.MustDim(doorW, cellH)).Points() {
			ch, fg, bg := doorLook(dx, dy, unlockTime+slideTime, tick)
			c.DrawPixel(gp.NewPixelBg(ch, fg.Color(), bg.Color()), x+dx, y+dy, textZ)
		}
	})

	if !s.snd.on {
		center("Sound off", labelPx.Fg, 27)
	}
	blink := 0.5 + 0.5*sin(float32(tick)*0.2)
	prompt := "Press ENTER to start"
	if s.canContinue() {
		prompt = "Press ENTER to continue the game or N to start a new one"
	}
	center(prompt, gp.MixColors(keyColor.Darker(0.4), yamPx.Fg, blink), 28)
	center("Maps from LAND, 1986", labelPx.Fg, 29)
}
