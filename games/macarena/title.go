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
	dropTime  = 16 // Frames in which a letter falls down.
	dropDelay = 5  // Frames between two letters.
	hopTime   = 5  // Frames for which a letter is in the air on a beat.
)

// title is the name of the game. Its letters fall down, and then hop to the music.
type title struct {
	letters []*gp.Image
	w, h    int
}

func newTitle() *title {
	t := &title{}
	for _, ch := range "MACARENA" {
		img := fonts.BigMoneyNE().WithFullWidth().Render(string(ch), white).TrimBg().Copy()
		t.letters = append(t.letters, img)
		t.w += img.Width()
		t.h = max(t.h, img.Height())
	}
	return t
}

// rect returns where the title is, between the mirror ball and the dancers.
func (t *title) rect(l layout) gp.Rect {
	top := floor(l.ballY+l.ballR) + 1
	return gp.NewRect((l.w-t.w)/2, top+max((l.feetY-dancerH-1-top-t.h)/4, 0), gp.MustDim(t.w, t.h))
}

// update adds the effects of letters that land.
func (t *title) update(fx *particles.Effects, l layout, age int) {
	r := t.rect(l)
	x := r.X
	for i, img := range t.letters {
		if age == i*dropDelay+dropTime/2 {
			cx, cy := float32(x)+float32(img.Width())/2, float32(r.YMax())
			color := shaders.Gradient(logoColors, float32(i)/float32(len(t.letters)-1))
			fx.Flash(cx, cy, 20, shaders.ToRGB(color).Scale(0.8), 8)
			fx.Burst(12, 0.3, particles.Particle{
				X: cx, Y: cy, Gravity: 0.01, Drag: 0.05, Life: 20, Chars: "*+*+.",
				Colors: []gp.Color{white, color, shaders.Mix(color, nightColor, 0.7)}, Z: fxZ,
			})
		}
		x += img.Width()
	}
}

// draw draws the letters. Each one is brighter when its part of the tones is loud, and a glint runs over all
// of them now and then. Everything but the $ is the side of a letter, which is darker.
func (t *title) draw(c *gp.Canvas, cl *club, age int) {
	r := t.rect(cl.layout)
	darken(c, r, 0.6*min(float32(age)/float32(dropTime+dropDelay*len(t.letters)), 1))
	x0 := r.X
	for i, img := range t.letters {
		part := min(max(float32(age-i*dropDelay)/dropTime, 0), 1)
		dy := floor((1 - bounce(part)) * float32(r.YMax()+1))
		if part == 1 && cl.beatAge < hopTime && (i+cl.beats)%2 == 0 {
			dy = 1
		}
		level := cl.bars[i*numBands/len(t.letters)+1]
		for x, y := range img.Rect().Points() {
			px := img.Pixel(x, y)
			if px.IsXRay() || px.Char == ' ' || part == 0 {
				continue
			}
			pos := x0 + x - r.X
			fg := shaders.Gradient(logoColors, float32(pos)/float32(t.w))
			if px.Char == '$' {
				fg = shaders.Mix(fg, white, 0.1+0.5*level*level)
			} else {
				fg = shaders.Mix(fg, nightColor, 0.45)
			}
			if d := (age*3 - pos - 2*y) % 280; d >= 0 && d < 7 {
				fg = shaders.Mix(fg, white, 0.8)
			}
			c.DrawPixel(gp.NewPixel(px.Char, fg), x0+x, r.Y+y-dy, logoZ)
		}
		x0 += img.Width()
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
