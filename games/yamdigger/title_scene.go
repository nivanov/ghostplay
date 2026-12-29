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

const titleH = 29 // Rows of the title screen. It is as wide as the field.

// titleKeys are the lines with the keys on the title screen.
var titleKeys = [][2]string{
	{"Arrows, W A S D", "Run and climb"},
	{"Space", "Stop"},
	{"Z or ,", "Shoot left"},
	{"X or .", "Shoot right"},
	{"P", "Pause"},
	{"R", "Give up: lose a life"},
	{"+ and -", "Speed"},
	{"Ctrl-A", "Sound on and off"},
	{"Q", "Quit"},
}

// titleScene shows the title and the keys until the player presses Enter.
type titleScene struct {
	*ghostplay.BaseScene
	snd     *audio
	logo    *ghostplay.Image
	screen  *ghostplay.CanvasSprite
	effects *ghostplay.OffScreenSprite // Has the shaders.
	fadeIn  *shaders.FadeInShader
	fadeOut *ghostplay.FadeOutShader
}

// newTitleScene returns the title scene for games that start with the level that has the index first.
func newTitleScene(levels []*level, first int, snd *audio) *titleScene {
	s := &titleScene{snd: snd, logo: titleLogo()}
	s.fadeIn = shaders.NewFadeInShader(ghostplay.DurationShaderOptions{
		EntireFrame: true, Duration: time.Second, BgPx: bgPx,
	})
	s.fadeOut = ghostplay.NewFadeOutShader(ghostplay.DurationShaderOptions{
		EntireFrame: true, Duration: fadeTime, BgPx: bgPx,
		OnFinish: func(ctx ghostplay.SceneObjectContext) {
			play := newPlayScene(levels, first, snd)
			ctx.AddScene(play)
			ctx.SwitchScene(play.ID())
		},
	})
	s.screen = ghostplay.NewCanvasSprite("title", s.draw, nil)
	s.effects = ghostplay.NewOffScreenSprite("effects", []ghostplay.Shader{s.fadeIn, s.fadeOut})
	s.BaseScene = ghostplay.NewScene("title", ghostplay.Dim{}, bgPx,
		s.screen,
		s.effects,
		newQuitSprite(),
		ghostplay.NewKeySprite(func(ghostplay.SceneObjectContext) { s.toggleAudio() }, ghostplay.KeyCtrlA),
		ghostplay.NewKeySprite(func(ghostplay.SceneObjectContext) {
			if !s.fadeOut.IsActive() {
				s.fadeOut.Start()
			}
		}, ghostplay.KeyEnter, ghostplay.KeySpace),
	)
	return s
}

// titleLogo returns the name of the game in the colors of lava.
func titleLogo() *ghostplay.Image {
	img := fonts.ANSIShadow().Render("YAM DIGGER", yamPx.Fg).TrimBg()
	bottom, _ := lavaPx.Bg()
	return img.Skin(func(px ghostplay.Pixel, _, y int) ghostplay.Pixel {
		if px.IsXRay() {
			return px
		}
		return px.WithFg(ghostplay.MixColors(yamPx.Fg, bottom, float32(y)/float32(img.Height())))
	})
}

// OnActivate implements [ghostplay.Scene].
func (s *titleScene) OnActivate() {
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

func (s *titleScene) draw(ctx ghostplay.SceneObjectContext) {
	c := ctx.Canvas()
	x0, y0 := max(0, (c.Width()-fieldW)/2), max(0, (c.Height()-titleH)/2)
	text := func(str string, fg ghostplay.Color, x, y int) {
		c.DrawPixels(ghostplay.StyledString(str, fg), x0+x, y0+y, 0)
	}
	center := func(str string, fg ghostplay.Color, y int) { text(str, fg, (fieldW-len(str))/2, y) }

	c.DrawImage(s.logo, x0+(fieldW-s.logo.Width())/2, y0, 0)
	center("Take all yams, then climb out through the door in the top row.", textColor, 7)
	center("Shoot holes into bricks to get through. They close again after a while.", textColor, 8)

	const keysX, namesX, legendX, legend2X, topY = 6, 24, 54, 76, 11
	text("KEYS", keyColor, keysX, topY)
	for i, k := range titleKeys {
		text(k[0], playerPx.Fg, keysX, topY+2+i)
		text(k[1], textColor, namesX, topY+2+i)
	}

	text("MAP", keyColor, legendX, topY)
	item := func(name string, col, row int, draw func(x, y int)) {
		x, y := legendX, topY+2+row*3
		if col == 1 {
			x = legend2X
		}
		draw(x0+x, y0+y)
		text(name, textColor, x+actorW+2, y+1)
	}
	cells := func(left, right cell, doorOpen bool) func(x, y int) {
		return func(x, y int) {
			for i, cl := range []cell{left, right} {
				a, px := cellLook(cl, doorOpen)
				drawArt(c, a, px, x+i*cellW, y, 0)
			}
		}
	}
	item("You", 0, 0, func(x, y int) { drawArt(c, runRightArt[1], playerPx, x, y, 0) })
	item("Guard", 1, 0, func(x, y int) { drawGuard(c, runLeftArt[1], false, x, y, 0) })
	item("Yams", 0, 1, cells(cellYam, cellYam, false))
	item("Guard with a yam", 1, 1, func(x, y int) { drawGuard(c, runLeftArt[1], true, x, y, 0) })
	item("Bricks", 0, 2, cells(cellBrick, cellBrick, false))
	item("Solid wall", 1, 2, cells(cellSolid, cellSolid, false))
	item("Lava", 0, 3, cells(cellLava1, cellLava2, false))
	item("Open door", 1, 3, cells(cellDoorL, cellDoorR, true))

	center("Press ENTER to start", yamPx.Fg, 26)
	center("Maps from LAND, 1986", solidPx.Fg, 28)
	if !s.snd.on {
		center("Sound off", solidPx.Fg, 24)
	}
}
