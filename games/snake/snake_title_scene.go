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
	titleH      = 17 // Rows from the logo to the last line.
	titlePanelW = 62
	logoSpeed   = 9 // In characters per frame.
)

var titleLines = []string{
	"Eat 100 yams. Don't bite yourself or the border.",
	"",
	"[W A S D] or [arrows]   Turn the snake",
	"[Ctrl+A]                Sound on and off",
	"[Ctrl+Q]                FPS overlay",
	"[Q]                     Quit",
	"",
	"A smaller window makes the game harder",
}

// titleScene shows the logo until the player presses Enter. A snake that plays by itself crawls around it.
type titleScene struct {
	*gp.BaseScene
	objs    []gp.SceneObject
	snd     *audio
	logo    *gp.Image
	fx      *particles.Effects
	demo    *demo // It is nil until the size of the screen is known.
	age     int   // Frames since the scene was shown.
	isGone  bool  // Whether the logo is gone, because a round starts.
	fadeIn  *shaders.FadeInShader
	fadeOut *gp.FadeOutShader
}

func newTitleScene(snd *audio) *titleScene {
	s := &titleScene{snd: snd, fx: particles.NewEffects(), logo: fonts.ANSIShadow().Render("SNAKE", white).TrimBg()}
	look := lookShaders(s.fx, shaders.RGB{R: 0.72, G: 0.72, B: 0.78}, func(m *shaders.LightMap) {
		if s.demo != nil {
			s.demo.addLights(m)
		}
	})
	s.fadeIn = shaders.NewFadeInShader(gp.DurationShaderOptions{
		EntireFrame: true,
		Duration:    time.Second,
		BgPx:        bgPx,
	})
	s.fadeOut = gp.NewFadeOutShader(gp.DurationShaderOptions{
		EntireFrame: true,
		Duration:    700 * time.Millisecond,
		BgPx:        bgPx,
		OnFinish: func(ctx gp.SceneObjectContext) {
			// The size of the play scene stays the same, also if the size of the terminal changes.
			play := newPlayScene(ctx.Canvas().Dim(), snd)
			ctx.AddScene(play)
			ctx.SwitchScene(play.ID())
		},
	})
	s.objs = []gp.SceneObject{
		gp.NewUpdateSprite(s.update),
		gp.NewCanvasSprite("screen", s.draw, nil),
		s.fx.NewSprite("particles"),
		gp.NewOffScreenSprite("", append(look, s.fadeIn, s.fadeOut)),
		newQuitSprite(),
		gp.NewKeySprite(func(gp.SceneObjectContext) { s.toggleAudio() }, gp.KeyCtrlA),
		gp.NewKeySprite(func(ctx gp.SceneObjectContext) { s.start(ctx.Canvas()) }, gp.KeyEnter),
	}
	s.BaseScene = gp.NewScene("title", gp.Dim{}, bgPx, s.objs...)
	return s
}

// start blows up the logo and starts a round.
func (s *titleScene) start(c *gp.Canvas) {
	if s.isGone {
		return
	}
	s.isGone = true
	s.fadeOut.Start()
	r := s.logoRect(c)
	cx, cy := float32(r.X)+float32(r.Width())/2, float32(r.Y)+float32(r.Height())/2
	for x, y := range s.logo.Rect().Points() {
		if px := s.logo.Pixel(x, y); px.IsXRay() || px.Char == ' ' {
			continue
		}
		px, py := float32(r.X+x)+0.5, float32(r.Y+y)+0.5
		s.fx.Add(particles.Particle{
			X: px, Y: py, VX: (px-cx)*0.03 + gp.RandFloat(-0.4, 0.4), VY: (py-cy)*0.08 + gp.RandFloat(-0.4, 0.2), Gravity: 0.03,
			Life: int(gp.RandFloat(12, 26)), Chars: "#@*+.", Colors: logoColors, Z: fxZ,
		})
	}
	s.fx.Flash(cx, cy, 70, shaders.ToRGB(yamColor), 14)
	s.fx.Wave(cx, cy, 90, shaders.ToRGB(yamColor), 3, 18)
}

func (s *titleScene) logoRect(c *gp.Canvas) gp.Rect {
	return gp.NewRect((c.Width()-s.logo.Width())/2, max((c.Height()-titleH)/2, 1), s.logo.Dim())
}

// panelRect returns the area of the text below the logo.
func (s *titleScene) panelRect(c *gp.Canvas) gp.Rect {
	y := s.logoRect(c).YMax() + 2
	return gp.NewRect((c.Width()-titlePanelW)/2, y, gp.MustDim(titlePanelW, titleH-s.logo.Height()-1))
}

func (s *titleScene) update(ctx gp.SceneObjectContext) {
	c := ctx.Canvas()
	s.age++
	s.fx.Update()
	if s.demo == nil || s.demo.field != c.Rect() {
		s.demo = newDemo(c.Rect(), []gp.Rect{s.logoRect(c), s.panelRect(c)}, s.fx)
	}
	s.demo.update()
	if r := s.logoRect(c); !s.isGone && s.age > 40 && gp.RandFloat(0, 1) < 0.12 {
		s.fx.Sparkle(float32(r.X)+gp.RandFloat(0, float32(r.Width())), float32(r.Y)+gp.RandFloat(0, float32(r.Height())),
			[]gp.Color{white, lampColor, yamColor}, fxZ)
	}
}

func (s *titleScene) draw(ctx gp.SceneObjectContext) {
	c := ctx.Canvas()
	s.demo.draw(c)
	panel := s.panelRect(c)
	for x, y := range panel.Points() {
		if c.Rect().Contains(x, y) {
			c.DrawPixel(gp.NewPixelBg(' ', dialogColor, dialogColor), x, y, hudZ)
		}
	}
	if !s.isGone {
		drawLogo(c, s.logo, s.logoRect(c), s.age)
	}
	for i, line := range titleLines {
		brightness := min(max(float32(s.age-25-3*i)/12, 0), 1)
		if i == len(titleLines)-1 {
			brightness *= 0.6
		}
		y := panel.Y + i
		if line == "" {
			continue
		}
		x0 := panel.X + 7
		if line[0] != '[' {
			drawCentered(c, line, y, brightness)
			continue
		}
		drawKeys(line, func(i int, ch rune, fg gp.Color) {
			c.DrawPixel(gp.NewPixel(ch, shaders.ToRGB(fg).Scale(brightness).Color()), x0+i, y, hudZ)
		})
	}
	prompt := "Press [ENTER] to start"
	if !s.snd.on {
		prompt += "  (sound off)"
	}
	drawCentered(c, prompt, panel.YMax(), 0.75+0.25*sin(float32(s.age)*0.18))
}

// drawLogo draws a title that appears as if a snake crawls through its rows. Then a glint runs over it now
// and then. The shadows of the letters are the characters of the font that aren't full blocks.
func drawLogo(c *gp.Canvas, img *gp.Image, r gp.Rect, age int) {
	w := img.Width()
	for x, y := range img.Rect().Points() {
		px := img.Pixel(x, y)
		pos := y*w + x
		if y%2 == 1 {
			pos = y*w + w - 1 - x
		}
		behind := age*logoSpeed - pos // How far the head of the snake is away.
		if behind < 0 {
			continue
		}
		if behind < 14 && age*logoSpeed < w*img.Height()+14 {
			color := shaders.Mix(headColor, bodyColors[1], float32(behind)/14)
			c.DrawPixel(gp.NewPixelBg('▀', shaders.Mix(color, white, 0.2), color), r.X+x, r.Y+y, logoZ)
			continue
		}
		if px.IsXRay() || px.Char == ' ' {
			continue
		}
		fg := shaders.Gradient(logoColors, float32(y)/float32(img.Height()-1))
		if px.Char != '█' {
			fg = shaders.Mix(fg, blueBlack, 0.55)
		}
		if pos := (age*3 - x - 2*y) % 260; pos >= 0 && pos < 7 {
			fg = shaders.Mix(fg, white, 0.8)
		}
		c.DrawPixel(gp.NewPixel(px.Char, shaders.Mix(white, fg, float32(behind-14)/120)), r.X+x, r.Y+y, logoZ)
	}
}

func (s *titleScene) OnActivate() {
	s.age, s.isGone = 0, false
	s.fx.Clear()
	s.fadeIn.Start()
	if s.snd.on {
		s.startMusic()
	}
}

func (s *titleScene) OnDeactivate() { s.stopMusic() }

func (s *titleScene) startMusic() { s.snd.intro.Loop(2 * time.Second) }
func (s *titleScene) stopMusic()  { s.snd.intro.Stop(400 * time.Millisecond) }

func (s *titleScene) toggleAudio() {
	s.snd.on = !s.snd.on
	if s.snd.on {
		s.startMusic()
	} else {
		s.stopMusic()
	}
}
