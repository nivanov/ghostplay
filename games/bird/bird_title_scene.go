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
	titleH      = 23 // Rows from the logo to the last line.
	titlePanelW = 46
	letterTime  = 24 // Frames in which a letter flies to its place.
	letterDelay = 4  // Frames between two letters.
	demoGap     = 15 // Height of the gap between the pipes, in rows.
)

var titleLines = []string{
	"Get as far as you can",
	"",
	"[Space] [W] [Up]   Flap your wings",
	"[Ctrl+A]           Sound on and off",
	"[Ctrl+Q]           FPS overlay",
	"[Q]                Quit",
}

// demoPipes is a pair of pipes on the title screen.
type demoPipes struct {
	x, bottom int
	color     gp.Color
}

// titleScene shows the logo until the player presses Space. A bird flies by itself through pipes behind it.
type titleScene struct {
	*gp.BaseScene
	objs    []gp.SceneObject
	snd     *audio
	letters []*gp.Image // A space is nil.
	logoW   int
	world   *world
	fx      *particles.Effects
	age     int // Frames since the start.
	fadeOut *gp.FadeOutShader

	pipes   []demoPipes
	y, vel  float32 // Of the bird.
	flapAge int     // Frames since it has flapped.
}

func newTitleScene(snd *audio) *titleScene {
	s := &titleScene{snd: snd, world: newWorld(), fx: particles.NewEffects(), y: 14}
	for _, ch := range "ASCII BIRD" {
		var img *gp.Image
		w := 4
		if ch != ' ' {
			img = fonts.ANSIShadow().Render(string(ch), white).TrimBg()
			w = img.Width() + 1
		}
		s.letters = append(s.letters, img)
		s.logoW += w
	}
	s.logoW--
	fadeIn := shaders.NewFadeInShader(gp.DurationShaderOptions{
		EntireFrame: true,
		Duration:    time.Second,
		BgPx:        gameBgPx,
		AutoStart:   true,
	})
	s.fadeOut = gp.NewFadeOutShader(gp.DurationShaderOptions{
		EntireFrame: true,
		Duration:    400 * time.Millisecond,
		BgPx:        gameBgPx,
		OnFinish:    func(ctx gp.SceneObjectContext) { ctx.SwitchScene("play") },
	})
	s.objs = []gp.SceneObject{
		gp.NewUpdateSprite(s.update),
		gp.NewCanvasSprite("screen", s.draw, nil),
		s.fx.NewSprite("particles"),
		gp.NewOffScreenSprite("", append(lookShaders(s.fx), newBorder(), fadeIn, s.fadeOut)),
		newQuitSprite(),
		gp.NewKeySprite(func(gp.SceneObjectContext) { s.toggleAudio() }, gp.KeyCtrlA),
		gp.NewKeySprite(func(ctx gp.SceneObjectContext) {
			if !s.fadeOut.IsActive() {
				s.fadeOut.Start()
				c := ctx.Canvas()
				s.fx.Wave(float32(c.Width())/2, float32(c.Height())/3, 120, shaders.ToRGB(lampColor), 3, 16)
			}
		}, gp.KeySpace),
	}
	s.BaseScene = gp.NewScene("title", gp.Dim{}, gameBgPx, s.objs...)
	return s
}

// newBorder returns a shader that darkens the edges of the screen.
func newBorder() *shaders.BorderShader {
	return shaders.NewBorderShader(shaders.BorderOptions{
		EntireFrame: true,
		Width:       5,
		MixPerStep:  -0.03,
		AutoStart:   true,
	})
}

func (s *titleScene) update(ctx gp.SceneObjectContext) {
	w, h := ctx.Canvas().Width(), ctx.Canvas().Height()
	s.age++
	s.fx.Update()
	s.world.update(true)
	s.world.timeEnd = float32(s.age / (20 * gp.FPS)) // A day passes in 80 seconds.

	for i := range s.pipes {
		s.pipes[i].x--
	}
	if len(s.pipes) > 0 && s.pipes[0].x < -pipeW {
		s.pipes = s.pipes[1:]
	}
	if n := len(s.pipes); n == 0 || s.pipes[n-1].x < w-w/2 {
		s.pipes = append(s.pipes, demoPipes{w + 2, gp.RandIntIncl(demoGap+4, h-groundH-5), gp.Rand(pipeColors)})
	}

	// The bird flaps when it gets lower than the middle of the next gap.
	target := float32(h) / 2
	for _, p := range s.pipes {
		if p.x+pipeW >= birdX {
			target = float32(p.bottom) - 5
			break
		}
	}
	s.flapAge++
	s.vel = min(s.vel+0.045, 0.6)
	if s.y > target && s.vel > 0 {
		s.vel, s.flapAge = -0.5-min((s.y-target)*0.05, 0.5), 0
		flapEffects(s.fx, birdX, floor(s.y))
	}
	s.y += s.vel
}

func (s *titleScene) draw(ctx gp.SceneObjectContext) {
	c := ctx.Canvas()
	w := s.world
	w.draw(c)
	for _, p := range s.pipes {
		w.drawPipes(c, p.x, p.bottom-demoGap, p.bottom, p.color)
	}
	w.drawGround(c)
	drawBird(c, birdX, floor(s.y), wingAt(s.flapAge), tiltOf(s.vel), false, 0)

	y0 := max((c.Height()-groundH-titleH)/2, 1)
	s.drawLogo(c, (c.Width()-s.logoW)/2, y0)

	panelH := len(titleLines) + 4
	panel := gp.NewRect((c.Width()-titlePanelW)/2, y0+titleH-panelH, gp.MustDim(titlePanelW, panelH))
	for x, y := range panel.Points() { // The world is dark behind the text.
		bg := shaders.Mix(shaders.BgOf(c.ZPixel(x, y).Px).Color(), dialogColor, 0.8)
		c.DrawPixel(gp.NewPixelBg(' ', bg, bg), x, y, hudZ)
	}
	for i, line := range titleLines {
		brightness := min(max(float32(s.age-40-4*i)/12, 0), 1)
		if i == 0 {
			drawCentered(c, line, panel.Y+1, brightness)
			continue
		}
		drawKeys(line, func(j int, ch rune, fg gp.Color) {
			c.DrawPixel(gp.NewPixel(ch, shaders.ToRGB(fg).Scale(brightness).Color()), panel.X+6+j, panel.Y+1+i, hudZ)
		})
	}
	prompt := "Press [SPACE] to start"
	if !s.snd.on {
		prompt += "  (sound off)"
	}
	drawCentered(c, prompt, panel.YMax()-1, 0.75+0.25*sin(float32(s.age)*0.18))
}

// drawLogo draws the letters, which fly in from the right and then float in the wind. Now and then a glint
// runs over them. The shadows of the letters are the characters that aren't full blocks.
func (s *titleScene) drawLogo(c *gp.Canvas, x0, y0 int) {
	left := x0
	for i, img := range s.letters {
		if img == nil {
			x0 += 4
			continue
		}
		rest := 1 - min(max(float32(s.age-15-i*letterDelay)/letterTime, 0), 1) // Of the way, from 1 to 0.
		dx := floor(rest * rest * float32(c.Width()))
		dy := floor(0.5 + 0.9*sin(float32(s.age)*0.08-float32(i)*0.55) - 7*rest*sin(rest*6))
		for x, y := range img.Rect().Points() {
			px := img.Pixel(x, y)
			if px.IsXRay() || px.Char == ' ' {
				continue
			}
			fg := shaders.Gradient(logoColors, float32(y)/float32(img.Height()-1))
			if px.Char != '█' {
				fg = shaders.Mix(fg, blueBlack, 0.6)
			}
			if pos := (s.age*3 - (x0 + x - left) - 2*y) % 300; pos >= 0 && pos < 8 {
				fg = shaders.Mix(fg, white, 0.8)
			}
			c.DrawPixel(gp.NewPixel(px.Char, fg), x0+x+dx, y0+y+dy, logoZ)
		}
		x0 += img.Width() + 1
	}
}

// tiltOf returns how a bird with a vertical speed is tilted.
func tiltOf(vel float32) int {
	switch {
	case vel < -0.15:
		return -1
	case vel > 0.35:
		return 1
	default:
		return 0
	}
}

func (s *titleScene) OnActivate() {
	if s.snd.on {
		s.startMusic()
	}
}

func (s *titleScene) OnDeactivate() {
	if s.snd.on {
		s.stopMusic()
	}
}

func (s *titleScene) startMusic() { s.snd.titleBg.Loop(2 * time.Second) }
func (s *titleScene) stopMusic()  { s.snd.titleBg.Stop(2 * time.Second) }

func (s *titleScene) toggleAudio() {
	s.snd.on = !s.snd.on
	if s.snd.on {
		s.startMusic()
	} else {
		s.stopMusic()
	}
}
