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

	"github.com/nivanov/ghostplay"
	"github.com/nivanov/ghostplay/prefabs/fonts"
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
	*ghostplay.BaseScene
	game    *playScene // The last game, or nil.
	snd     *audio
	logo    *ghostplay.Image
	screen  *titleSprite
	fx      *effects
	sparks  *ghostplay.ParticleSprite // Shows fx.
	chase   *chase
	bats    []bat
	lights  lightMap
	shaders *ghostplay.OffScreenSprite
	fadeIn  *shaders.FadeInShader
	fadeOut *ghostplay.FadeOutShader

	shownAt   int  // Tick when the scene was shown.
	isStarted bool // Whether the player has started or continued a game, and the logo is gone.
	isNewGame bool // Whether the player wants a new game although the last one can be continued.
}

// titleSprite draws the title screen and moves everything on it.
type titleSprite struct {
	*ghostplay.CanvasSprite
	scene *titleScene
}

// Update implements [ghostplay.SceneObject].
func (s *titleSprite) Update(ctx ghostplay.SceneObjectContext) {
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
	s.sparks = s.fx.newSprite()
	s.chase = newChase(s.fx)
	s.fx.wall = func(_, y int) bool { return y == s.chase.y }
	s.fadeIn = shaders.NewFadeInShader(ghostplay.DurationShaderOptions{
		EntireFrame: true, Duration: time.Second, BgPx: bgPx,
	})
	s.fadeOut = ghostplay.NewFadeOutShader(ghostplay.DurationShaderOptions{
		EntireFrame: true, Duration: fadeTime, BgPx: bgPx,
		OnFinish: func(ctx ghostplay.SceneObjectContext) {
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
	s.screen = &titleSprite{ghostplay.NewCanvasSprite("title", s.draw, nil), s}
	s.shaders = ghostplay.NewOffScreenSprite("shaders", []ghostplay.Shader{&waveShader{fx: s.fx}, s.fadeIn, s.fadeOut})
	s.BaseScene = ghostplay.NewScene("title", ghostplay.Dim{}, bgPx,
		s.screen,
		s.sparks,
		s.shaders,
		newQuitSprite(),
		ghostplay.NewKeySprite(func(ghostplay.SceneObjectContext) { s.toggleAudio() }, ghostplay.KeyCtrlA),
		// Not Space: it leads here from the game, and would go right back when it is held down.
		ghostplay.NewKeySprite(func(ghostplay.SceneObjectContext) { s.start(false) }, ghostplay.KeyEnter),
		ghostplay.NewKeySprite(func(ghostplay.SceneObjectContext) {
			if s.canContinue() {
				s.start(true)
			}
		}, ghostplay.KeyLoN, ghostplay.KeyUpN),
	)
	return s
}

// OnActivate implements [ghostplay.Scene].
func (s *titleScene) OnActivate() {
	s.fx.clear()
	s.shownAt = s.fx.tick
	s.isStarted = false
	s.chase.start(0)
	s.bats = nil
	s.fadeIn.Start()
	s.startMusic()
}

// OnDeactivate implements [ghostplay.Scene].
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
	for x, y := range ghostplay.NewRect(0, 0, s.logo.Dim()).Points() {
		if px := s.logo.Pixel(x, y); px.IsXRay() || px.Char == ' ' {
			continue
		}
		px, py := float32(left+x)+0.5, float32(top+y)+0.5
		s.fx.add(particle{
			x: px, y: py, vx: (px-cx)*0.03 + random(-0.4, 0.4), vy: (py-cy)*0.08 + random(-0.4, 0.2), gravity: 0.03,
			life: int(random(12, 26)), chars: "#@*+.", colors: emberColors, z: fxZ,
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
func (s *titleScene) update(c *ghostplay.Canvas) {
	fx := s.fx
	fx.area = c.Rect()
	fx.update()
	x0, y0 := s.origin()
	w, h := float32(c.Width()), float32(c.Height())
	s.chase.update(c.Width(), y0+ledgeY)

	for range 1 + c.Width()/120 {
		if chance(0.6) {
			fx.ember(random(0, w), float32(s.lavaTop())-0.5)
		}
	}
	if chance(0.08) {
		fx.lavaBubble(random(0, w), float32(s.lavaTop()))
	}
	if chance(0.03) { // Crystals in the wall.
		fx.add(particle{
			x: random(0, w), y: random(0, h-titleLavaH), life: 30, chars: ".+*+.", colors: soulColors[1:], z: emberZ,
		})
	}
	if logoX := x0 + (fieldW-s.logo.Width())/2; !s.isStarted && chance(0.1) { // The logo melts.
		fx.add(particle{
			x: float32(logoX) + random(0, float32(s.logo.Width())), y: float32(y0 + titleLogoY + s.logo.Height()),
			gravity: 0.012, life: 60, chars: "'|", colors: emberColors[1:3], z: emberZ, hit: hitEnd,
			onEnd: func(x, y float32) {
				fx.burst(4, 0.12, particle{x: x, y: y - 0.3, vy: -0.12, gravity: 0.03, life: 12, chars: "+.", colors: emberColors[1:], z: emberZ})
			},
		})
	}
	s.updateBats(w, h)
}

func (s *titleScene) updateBats(w, h float32) {
	if len(s.bats) < maxBats && chance(0.012) {
		b := bat{x: -4, y: random(0.05, 0.75) * h, vx: random(0.4, 0.8), phase: random(0, 6)}
		if ghostplay.CoinFlip() {
			b.x, b.vx = w+1, -b.vx
		}
		s.bats = append(s.bats, b)
	}
	for i := range s.bats {
		b := &s.bats[i]
		b.x += b.vx
		b.y += 0.22 * sin(float32(s.fx.tick)*0.13+b.phase)
	}
	s.bats = slices.DeleteFunc(s.bats, func(b bat) bool { return b.x < -4 || b.x > w+1 })
}

// batArt are the frames of a bat.
var batArt = [...]string{`\v/`, "-v-", "/v\\", "-v-"}

func (s *titleScene) draw(ctx ghostplay.SceneObjectContext) {
	c := ctx.Canvas()
	x0, y0 := s.origin()
	tick := s.fx.tick
	age := tick - s.shownAt

	m := &s.lights
	m.reset(c.Width(), c.Height(), rgb{0.5, 0.5, 0.6})
	m.addGlow(s.lavaTop(), tick, 0.8)
	s.chase.addLights(m)
	s.fx.addFlashes(m)
	drawCave(c, m, rgb{0.10, 0.09, 0.15})
	drawLavaSea(c, c.Width(), s.lavaTop(), c.Height(), tick)
	drawLedge(c, c.Width(), y0+ledgeY, m)
	s.chase.draw(c)
	for _, b := range s.bats {
		px := ghostplay.NewPixel(' ', ghostplay.ColorFromRGB(0x9080b0))
		for i, ch := range batArt[(tick/3+int(b.phase))%len(batArt)] {
			c.DrawPixel(px.WithChar(ch), floor(b.x)+i, floor(b.y), emberZ)
		}
	}
	if !s.isStarted {
		drawLogo(c, s.logo, x0+(fieldW-s.logo.Width())/2, y0+titleLogoY, age, func(x, y int) ghostplay.Color {
			_, hot := lavaLook(x, y, tick, 0)
			return toRGB(yamPx.Fg).mix(hot, 0.15+0.85*float32(y)/float32(s.logo.Height())).add(rgb{0.1, 0.05, 0}).color()
		})
	}

	text := func(str string, fg ghostplay.Color, x, y int) {
		c.DrawPixels(ghostplay.StyledString(str, fg), x0+x, y0+y, textZ)
	}
	center := func(str string, fg ghostplay.Color, y int) { text(str, fg, (fieldW-len(str))/2, y) }

	center("Take all yams, then climb out through the door in the top row.", textColor, 11)
	center("Shoot holes into bricks to get through. They close again after a while.", textColor, 12)

	const keysX, namesX, legendX, legend2X, topY = 6, 24, 54, 76, 14
	text("KEYS", keyColor, keysX, topY)
	for i, k := range titleKeys {
		// A glow runs through the keys.
		glow := max(0, 1-0.5*float32(abs(tick/4%(3*len(titleKeys))-i)))
		text(k[0], ghostplay.MixColors(playerPx.Fg, keyColor, glow), keysX, topY+2+i)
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
	cells := func(left, right cell, change func(px ghostplay.Pixel) ghostplay.Pixel) func(x, y int) {
		return func(x, y int) {
			for i, cl := range []cell{left, right} {
				a, px := cellLook(cl)
				drawArt(c, a, change(px), x+i*cellW, y, textZ)
			}
		}
	}
	same := func(px ghostplay.Pixel) ghostplay.Pixel { return px }
	pulse := func(px ghostplay.Pixel) ghostplay.Pixel {
		return px.WithLighterFg(0.3 + 0.3*sin(float32(tick/lightTicks)*0.5))
	}
	frame := tick / 6 % 2
	item("You", 0, 0, func(x, y int) { drawArt(c, runRightArt[frame], playerPx, x, y, textZ) })
	item("Guard", 1, 0, func(x, y int) { drawGuard(c, runLeftArt[frame], false, x, y, textZ) })
	item("Yams", 0, 1, cells(cellYam, cellYam, pulse))
	item("Guard with a yam", 1, 1, func(x, y int) { drawGuard(c, runLeftArt[frame], true, x, y, textZ) })
	item("Bricks", 0, 2, cells(cellBrick, cellBrick, same))
	item("Solid wall", 1, 2, cells(cellSolid, cellSolid, same))
	item("Lava", 0, 3, func(x, y int) {
		for i := range 2 {
			a := cellArt[cellLava1+cell((tick/8+i)%4)]
			for dx, dy := range ghostplay.NewRect(0, 0, ghostplay.MustDim(cellW, cellH)).Points() {
				cx, cy := x+i*cellW+dx, y+dy
				fill := poolHeight(cx, tick) - 8*(cellH-1-dy)
				depth := max(float32(fill)/8-1, 0)
				fg, bg := lavaLook(cx, cy, tick, 0.2*depth)
				bg = bg.add(surfaceGlow(depth))
				px := ghostplay.NewPixelBg(rune(a[dy][dx]), fg.color(), bg.color())
				if fill < 8 { // The surface, with the cave above it.
					px = ghostplay.NewPixel(lowerBlocks[fill-1], bg.color())
				}
				c.DrawPixel(px, cx, cy, textZ)
			}
		}
	})
	item("Open door", 1, 3, func(x, y int) {
		for dx, dy := range ghostplay.NewRect(0, 0, ghostplay.MustDim(doorW, cellH)).Points() {
			ch, fg, bg := doorLook(dx, dy, unlockTime+slideTime, tick)
			c.DrawPixel(ghostplay.NewPixelBg(ch, fg.color(), bg.color()), x+dx, y+dy, textZ)
		}
	})

	if !s.snd.on {
		center("Sound off", solidPx.Fg, 27)
	}
	blink := 0.5 + 0.5*sin(float32(tick)*0.2)
	prompt := "Press ENTER to start"
	if s.canContinue() {
		prompt = "Press ENTER to continue the game or N to start a new one"
	}
	center(prompt, ghostplay.MixColors(keyColor.Darker(0.4), yamPx.Fg, blink), 28)
	center("Maps from LAND, 1986", solidPx.Fg, 29)
}
