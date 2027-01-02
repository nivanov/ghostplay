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
	"math"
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
	titleH      = 18 // Rows from the logo to the last line.
	titlePanelW = 58
	dropTime    = 16 // Frames in which a letter of the logo falls down.
	dropDelay   = 7  // Frames between two letters.
)

var titleLines = []string{
	"Get 10 points to win",
	"The ends of your paddle give the ball a boost",
	"",
	"[W S] or [Up Down]   Move the paddle",
	"[Ctrl+A]             Sound on and off",
	"[Ctrl+Q]             FPS overlay",
	"[Q]                  Quit",
	"",
	"A wide and low window makes the ball faster",
}

// demo is a game without an end on the title screen. Both paddles always reach the ball.
type demo struct {
	w, h    int
	x, y    float32 // Of the ball.
	dx, dy  float32
	paddles [2]float32
	aims    [2]float32 // Where on the paddles the ball arrives, in rows from their upper end.
	hits    [2]float32 // How much they shine, from 0 to 1.
	boosted bool
	trail   trail
}

func newDemo(w, h int) *demo {
	return &demo{
		w: w, h: h, x: float32(w) / 2, y: 2, dx: -1.6, dy: 0.45, aims: [2]float32{2, 1},
		paddles: [2]float32{float32(h) / 2, float32(h) / 2},
	}
}

func (d *demo) update(fx *particles.Effects) {
	speed := float32(1)
	if d.boosted {
		speed = boostFactor
		boostEffects(fx, floor(d.x), floor(d.y))
	}
	d.x += d.dx * speed
	d.y += d.dy * speed
	d.trail.add(d.x, d.y)
	yMax := float32(d.h - ballH)
	if d.y < 0 || d.y > yMax {
		d.y = min(max(d.y, 0), yMax)
		d.dy = -d.dy
		wallEffects(fx, d.x+1.5, d.y+float32(ballH)*d.y/yMax, float32(math.Copysign(1, float64(d.dy))))
	}
	xMax := float32(d.w - 1 - ballW)
	for i := range d.paddles {
		d.hits[i] = max(d.hits[i]-0.08, 0)
		target := float32(d.h-paddleH) / 2
		if (d.dx > 0) == (i == 1) { // The ball comes.
			target = d.y - d.aims[i]
		}
		step := min(max(target-d.paddles[i], -1.3), 1.3)
		d.paddles[i] = min(max(d.paddles[i]+step, 0), float32(d.h-paddleH))
	}
	if i := 0; d.x < 1 || d.x > xMax {
		dir, color := float32(1), playerColor
		if d.x > xMax {
			i, dir, color = 1, -1, npcColor
		}
		d.x = min(max(d.x, 1), xMax)
		d.dx = -d.dx
		d.dy = gp.RandFloat(0.25, 0.7) * float32(math.Copysign(1, float64(d.dy)))
		d.boosted = d.aims[i] < 0
		d.hits[i] = 1
		d.aims[i] = gp.RandFloat(0, 3)
		if gp.RandFloat(0, 1) < 0.3 {
			d.aims[i] = -0.8
		}
		hitEffects(fx, d.x+1.5, d.y+1, dir, color, d.boosted)
	}
}

func (d *demo) draw(c *gp.Canvas, tick int) {
	drawCourt(c, tick)
	d.trail.draw(c, d.boosted)
	drawPaddle(c, 0, floor(d.paddles[0]+0.5), playerColor, d.hits[0])
	drawPaddle(c, d.w-1, floor(d.paddles[1]+0.5), npcColor, d.hits[1])
	drawBall(c, floor(d.x+0.5), floor(d.y+0.5), d.boosted, tick)
}

func (d *demo) addLights(m *shaders.LightMap) {
	ballLight(m, floor(d.x), floor(d.y), d.boosted)
	paddleLight(m, 0, floor(d.paddles[0]), playerColor, d.hits[0])
	paddleLight(m, d.w-1, floor(d.paddles[1]), npcColor, d.hits[1])
}

// titleScene shows the logo until the player presses Enter. Two computers play behind it, and the ball
// lights it up.
type titleScene struct {
	*gp.BaseScene
	objs     []gp.SceneObject
	snd      *audio
	letters  []*gp.Image
	logoW    int
	fx       *particles.Effects
	demo     *demo // It is nil until the size of the screen is known.
	age      int   // Frames since the scene was shown.
	fadeIn   *shaders.FadeInShader
	slideOut *shaders.SlideOutShader
}

func newTitleScene(snd *audio) *titleScene {
	s := &titleScene{
		snd: snd,
		fx:  particles.NewEffects(),
		fadeIn: shaders.NewFadeInShader(gp.DurationShaderOptions{
			EntireFrame: true,
			Duration:    time.Second,
			BgPx:        bgPx.WithChar(' '),
		}),
		slideOut: shaders.NewSlideOutShader(shaders.SlideCentripetal, gp.DurationShaderOptions{
			EntireFrame: true,
			Duration:    500 * time.Millisecond,
			BgPx:        bgPx.WithChar(' '),
			OnFinish:    func(ctx gp.SceneObjectContext) { ctx.SwitchScene("play") },
		}),
	}
	for _, ch := range "PONG" {
		img := fonts.ANSIShadow().Render(string(ch), white).TrimBg()
		s.letters = append(s.letters, img)
		s.logoW += img.Width() + 1
	}
	s.logoW--
	look := lookShaders(s.fx, shaders.RGB{R: 0.7, G: 0.7, B: 0.76}, func(m *shaders.LightMap) { s.demo.addLights(m) })
	s.objs = []gp.SceneObject{
		gp.NewUpdateSprite(s.update),
		gp.NewCanvasSprite("screen", s.draw, nil),
		s.fx.NewSprite("particles"),
		gp.NewOffScreenSprite("", append(look, s.fadeIn, s.slideOut)),
		newQuitSprite(),
		gp.NewKeySprite(func(gp.SceneObjectContext) { s.toggleAudio() }, gp.KeyCtrlA),
		gp.NewKeySprite(func(ctx gp.SceneObjectContext) {
			if !s.slideOut.IsActive() {
				s.slideOut.Start()
				c := ctx.Canvas()
				s.fx.Wave(float32(c.Width())/2, float32(c.Height())/2, 90, shaders.ToRGB(lineColor), 3, 16)
			}
		}, gp.KeyEnter),
	}
	s.BaseScene = gp.NewScene("title", gp.Dim{}, bgPx, s.objs...)
	return s
}

func (s *titleScene) logoRect(c *gp.Canvas) gp.Rect {
	h := s.letters[0].Height()
	return gp.NewRect((c.Width()-s.logoW)/2, max((c.Height()-titleH)/2, 1), gp.MustDim(s.logoW, h))
}

func (s *titleScene) update(ctx gp.SceneObjectContext) {
	c := ctx.Canvas()
	s.age++
	s.fx.Update()
	if s.demo == nil || s.demo.w != c.Width() || s.demo.h != c.Height() {
		s.demo = newDemo(c.Width(), c.Height())
	}
	s.demo.update(s.fx)
	r := s.logoRect(c)
	x := r.X
	for i, img := range s.letters {
		if s.age == i*dropDelay+dropTime/2 { // The letter lands for the first time.
			cx, cy := float32(x)+float32(img.Width())/2, float32(r.YMax()+1)
			fx := s.fx
			fx.Shake(4)
			fx.Flash(cx, cy, 24, shaders.ToRGB(playerColor).Scale(0.8), 8)
			fx.Burst(16, 0.35, particles.Particle{
				X: cx, Y: cy, Gravity: 0.01, Drag: 0.05, Life: 20, Chars: "*+*+.",
				Colors: []gp.Color{white, playerColor, shaders.Mix(playerColor, nightColor, 0.7)}, Z: fxZ,
			})
		}
		x += img.Width() + 1
	}
}

func (s *titleScene) draw(ctx gp.SceneObjectContext) {
	c := ctx.Canvas()
	s.demo.draw(c, s.fx.Tick())
	r := s.logoRect(c)
	s.drawLogo(c, r)
	y0 := r.YMax() + 2
	panel := gp.NewRect((c.Width()-titlePanelW)/2, y0, gp.MustDim(titlePanelW, titleH-r.Height()-1))
	for x, y := range panel.Intersect(c.Rect()).Points() { // The game is dark behind the text.
		bg := shaders.Mix(shaders.BgOf(c.ZPixel(x, y).Px).Color(), dialogColor, 0.8)
		c.DrawPixel(gp.NewPixelBg(' ', bg, bg), x, y, hudZ)
	}
	for i, line := range titleLines {
		if line == "" {
			continue
		}
		brightness := min(max(float32(s.age-25-3*i)/12, 0), 1)
		if i == len(titleLines)-1 {
			brightness *= 0.6
		}
		if line[0] != '[' {
			drawCentered(c, line, y0+i, brightness)
			continue
		}
		drawKeys(line, func(j int, ch rune, fg gp.Color) {
			c.DrawPixel(gp.NewPixel(ch, shaders.ToRGB(fg).Scale(brightness).Color()), panel.X+10+j, y0+i, hudZ)
		})
	}
	prompt := "Press [ENTER] to start"
	if !s.snd.on {
		prompt += "  (sound off)"
	}
	drawCentered(c, prompt, panel.YMax(), 0.75+0.25*sin(float32(s.age)*0.18))
}

// drawLogo draws the letters, which fall down one after the other and bounce like a ball. Then a glint runs
// over them now and then. The shadows of the letters are the characters that aren't full blocks.
func (s *titleScene) drawLogo(c *gp.Canvas, r gp.Rect) {
	x0 := r.X
	for i, img := range s.letters {
		part := min(max(float32(s.age-i*dropDelay)/dropTime, 0), 1)
		dy := floor((1 - bounce(part)) * float32(r.YMax()+1))
		for x, y := range img.Rect().Points() {
			px := img.Pixel(x, y)
			if px.IsXRay() || px.Char == ' ' || part == 0 {
				continue
			}
			pos := float32(x0+x-r.X) / float32(s.logoW)
			fg := shaders.Mix(shaders.Gradient(logoColors, pos), white, 0.3*(1-float32(y)/float32(img.Height()-1)))
			if px.Char != '█' {
				fg = shaders.Mix(fg, nightColor, 0.55)
			}
			if pos := (s.age*3 - (x0 + x - r.X) - 2*y) % 260; pos >= 0 && pos < 7 {
				fg = shaders.Mix(fg, white, 0.8)
			}
			c.DrawPixel(gp.NewPixel(px.Char, fg), x0+x, r.Y+y-dy, logoZ)
		}
		x0 += img.Width() + 1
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

func (s *titleScene) OnActivate() {
	s.age = 0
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
