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
	"github.com/nivanov/ghostplay/prefabs/images/ani"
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
	numDancers = 5
	frameDur   = time.Second / 5 // Duration of one frame of a dance.
	idleID     = "idle"
	danceID    = "dance"

	helpText = "[1-5] Start and stop a dancer   [Ctrl+A] Sound on and off   [Ctrl+Q] FPS overlay   [Q] Quit"
)

// danceScene is the dance floor. Each dancer starts and stops with a key, and there is a party when all of
// them dance.
type danceScene struct {
	*gp.BaseScene
	objs     []gp.SceneObject
	music    *gp.Sound
	soundOn  bool
	spectrum *spectrum
	start    time.Time // When the music has started. It is zero before the first frame.
	frame    int       // Of the music.
	age      int       // Frames since the start.

	dancers   []*dancer
	isDancing [numDancers]bool
	club      *club
	title     *title
	fx        *particles.Effects
}

// newDanceScene returns the dance floor.
func newDanceScene(music *gp.Sound) (*danceScene, error) {
	s := &danceScene{
		music: music, soundOn: true, spectrum: newSpectrum(music),
		club: &club{}, title: newTitle(), fx: particles.NewEffects(),
	}
	s.objs = []gp.SceneObject{
		gp.NewUpdateSprite(s.update),
		gp.NewCanvasSprite("club", func(ctx gp.SceneObjectContext) { s.club.draw(ctx.Canvas()) }, nil),
	}
	for i, d := range []struct {
		img *gp.Image
		h   int // Height of a frame.
		key gp.KeyboardKey
	}{
		{ani.Macarena1, 3, gp.Key1},
		{ani.Macarena2, 3, gp.Key2},
		{ani.Macarena3, 4, gp.Key3},
		{ani.Macarena4, 3, gp.Key4},
		{ani.Macarena5, 3, gp.Key5},
	} {
		frames, err := d.img.TrimBg().Split(dancerW, d.h)
		if err != nil {
			return nil, err
		}
		dancer := newDancer(fmt.Sprint(i+1), frames, dancerColors[i], d.key)
		s.dancers = append(s.dancers, dancer)
		s.objs = append(s.objs, dancer)
	}
	fadeIn := shaders.NewFadeInShader(gp.DurationShaderOptions{
		EntireFrame: true,
		Duration:    time.Second,
		BgPx:        bgPx,
		AutoStart:   true,
	})
	s.objs = append(s.objs,
		gp.NewCanvasSprite("texts", s.draw, nil), // After the dancers, because it also draws their reflections.
		s.fx.NewSprite("particles"),
		gp.NewOffScreenSprite("", append(lookShaders(s.fx, s.club.addLights), fadeIn)),
		gp.NewKeySprite(func(gp.SceneObjectContext) { s.toggleSound() }, gp.KeyCtrlA),
		gp.NewKeySprite(gp.SceneObjectContext.ExitGame, gp.KeyLoQ, gp.KeyUpQ, gp.KeyCtrlC),
	)
	s.BaseScene = gp.NewScene("danceFloor", gp.Dim{}, bgPx, s.objs...)
	return s, nil
}

// OnActivate implements [gp.Scene].
func (s *danceScene) OnActivate() { s.music.Loop(1500 * time.Millisecond) }

// toggleSound only changes the volume, so that the lights stay in time with the music.
func (s *danceScene) toggleSound() {
	s.soundOn = !s.soundOn
	if s.soundOn {
		s.music.SetVolume(1)
	} else {
		s.music.SetVolume(0)
	}
}

func (s *danceScene) update(ctx gp.SceneObjectContext) {
	s.age++
	s.fx.Update()
	s.club.layout = newLayout(ctx.Canvas().Width(), ctx.Canvas().Height())
	s.title.update(s.fx, s.club.layout, s.age)

	if s.start.IsZero() {
		s.start = ctx.FrameStart()
	}
	// After a slow frame, the music can be more than one frame further.
	hasBeat := false
	for end := s.spectrum.frameAt(ctx.FrameStart().Sub(s.start)); s.frame != end; {
		s.frame = (s.frame + 1) % len(s.spectrum.levels)
		hasBeat = hasBeat || isBeat(s.frame)
	}

	wasParty := s.isParty()
	for i, d := range s.dancers {
		d.SetXY(s.club.dancerX(i)-dancerW/2, s.club.feetY+1-d.h)
		if on := d.isDancing(); on != s.isDancing[i] {
			s.isDancing[i] = on
			s.toggleEffects(i, on)
		}
	}
	s.club.update(&s.spectrum.levels[s.frame], hasBeat, s.isDancing)
	if s.isParty() && !wasParty {
		s.partyEffects()
	}
	if hasBeat {
		s.beatEffects()
	}
}

func (s *danceScene) isParty() bool { return s.numDancing() == numDancers }

func (s *danceScene) numDancing() int {
	n := 0
	for _, on := range s.isDancing {
		if on {
			n++
		}
	}
	return n
}

// toggleEffects are for a dancer who starts or stops.
func (s *danceScene) toggleEffects(i int, on bool) {
	x, y := float32(s.club.dancerX(i))+0.5, float32(s.club.feetY)
	color := dancerColors[i]
	if !on {
		s.fx.Burst(10, 0.12, particles.Particle{
			X: x, Y: y, VY: -0.04, Drag: 0.06, Life: 22, Chars: "oo°..",
			Colors: []gp.Color{idleColor, shaders.Mix(idleColor, nightColor, 0.8)}, Z: fxZ,
		})
		return
	}
	s.fx.Flash(x, y, 24, shaders.ToRGB(color), 12)
	s.fx.Wave(x, y, 26, shaders.ToRGB(color).Scale(0.6), 2, 14)
	s.fx.Burst(26, 0.4, particles.Particle{
		X: x, Y: y - 1, VY: -0.1, Gravity: 0.014, Drag: 0.05, Life: 30, Chars: "**++..",
		Colors: []gp.Color{white, color, shaders.Mix(color, nightColor, 0.7)}, Z: fxZ,
	})
}

// partyEffects are for the moment when everybody dances.
func (s *danceScene) partyEffects() {
	w, y := float32(s.club.w), float32(s.club.floorY)
	s.fx.Wave(w/2, y, w*0.6, shaders.RGB{R: 0.7, G: 0.6, B: 0.8}, 3, 24)
	confetti(s.fx, 70, 2, y, w/55, -1.1)
	confetti(s.fx, 70, w-3, y, -w/55, -1.1)
}

// beatEffects are notes from those who dance, and confetti from the ceiling if everybody does.
func (s *danceScene) beatEffects() {
	for i, on := range s.isDancing {
		if on && (i+s.club.beats)%2 == 0 {
			x := float32(s.club.dancerX(i)) + 0.5 + gp.Rand([]float32{-2.5, 2.5})
			note(s.fx, x, float32(s.club.feetY-dancerH+1), dancerColors[i])
		}
	}
	if s.isParty() {
		for range s.club.w / 14 {
			confetti(s.fx, 1, gp.RandFloat(0, float32(s.club.w)), 1, gp.RandFloat(-0.2, 0.2), 0.1)
		}
	}
}

// draw draws the title, the reflections and the texts.
func (s *danceScene) draw(ctx gp.SceneObjectContext) {
	c, cl := ctx.Canvas(), s.club
	cl.drawReflections(c)
	s.title.draw(c, cl, s.age)

	for i, d := range s.dancers {
		color := shaders.Mix(idleColor, shaders.Mix(d.color, white, 0.25), cl.spots[i])
		c.DrawPixels(gp.StyledString(fmt.Sprintf("[%d]", i+1), color), cl.dancerX(i)-1, cl.feetY+1+reflection, hudZ)
	}

	for y := cl.h - 2; y < cl.h; y++ { // The floor is dark behind the text.
		for x := range cl.w {
			bg := shaders.Mix(shaders.BgOf(c.ZPixel(x, y).Px).Color(), nightColor, 0.75)
			c.DrawPixel(gp.NewPixelBg(' ', bg, bg), x, y, hudZ)
		}
	}
	s.drawStatus(c, cl.h-2)
	drawCentered(c, helpText, cl.h-1, 0.6)
}

func (s *danceScene) drawStatus(c *gp.Canvas, y int) {
	text, brightness := "", float32(1)
	switch n := s.numDancing(); n {
	case 0:
		text = "Press [1] to [5] to get everybody dancing"
		brightness = 0.75 + 0.25*sin(float32(s.age)*0.18)
	case numDancers:
		text = "EVERYBODY DANCES!"
	default:
		text = fmt.Sprintf("%d of %d dance", n, numDancers)
	}
	if !s.soundOn {
		text += "  (sound off)"
	}
	if !s.isParty() {
		drawCentered(c, text, y, brightness)
		return
	}
	for i, ch := range text {
		color := shaders.Gradient(logoColors, 0.5+0.5*sin(float32(s.age/2)*0.2-float32(i)*0.3))
		c.DrawPixel(gp.NewPixel(ch, shaders.Mix(color, white, 0.3)), (c.Width()-len(text))/2+i, y, hudZ)
	}
}

// drawCentered draws a text in the middle of a row. Keys in [brackets] have another color.
func drawCentered(c *gp.Canvas, text string, y int, brightness float32) {
	x0 := (c.Width() - len(text)) / 2
	isKey := false
	for i, ch := range text {
		isKey = isKey || ch == '['
		fg := textColor
		if isKey {
			fg = lampColor
		}
		isKey = isKey && ch != ']'
		c.DrawPixel(gp.NewPixel(ch, shaders.ToRGB(fg).Scale(brightness).Color()), x0+i, y, hudZ)
	}
}

// dancer is a stick figure that starts and stops dancing when its key is pressed.
type dancer struct {
	*gp.AnimationSprite
	h     int // In rows.
	color gp.Color
	key   gp.KeyboardKey
}

func newDancer(id string, frames []*gp.Image, color gp.Color, key gp.KeyboardKey) *dancer {
	var dressed []*gp.Image
	for _, img := range frames {
		dressed = append(dressed, img.Skin(func(px gp.Pixel, _, _ int) gp.Pixel {
			switch {
			case px.IsXRay():
				return px
			case px.Char == 'o' || px.Char == 'O':
				px = px.WithFg(skinColor)
			case px.Fg == gp.ColorWhite: // The upper part of the body.
				px = px.WithFg(shaders.Mix(color, white, 0.55))
			default:
				px = px.WithFg(shaders.Mix(color, white, 0.15))
			}
			return px.WithTag(dancerTag)
		}).Copy())
	}
	idle := dressed[0].Skin(func(px gp.Pixel, _, _ int) gp.Pixel {
		if px.IsXRay() {
			return px
		}
		return px.WithFg(idleColor)
	}).Copy()
	return &dancer{
		AnimationSprite: gp.NewAnimationSprite(
			[]gp.Animation{
				gp.NewFilmStrip(idleID, frameDur, gp.LoopForward, idle),
				gp.NewFilmStrip(danceID, frameDur, gp.LoopForward, dressed...),
			},
			idleID,
			gp.SpriteOptions{ID: "spr-" + id, Z: clubZ},
		),
		h: frames[0].Height(), color: color, key: key,
	}
}

func (d *dancer) isDancing() bool { return d.Animation().ID() == danceID }

// Update toggles between dancing and idling.
func (d *dancer) Update(ctx gp.SceneObjectContext) {
	d.AnimationSprite.Update(ctx)
	if e, ok := ctx.KeyboardEvent(); ok && e.Key == d.key {
		if d.isDancing() {
			d.ChangeNow(idleID)
		} else {
			d.ChangeNow(danceID)
		}
	}
}
