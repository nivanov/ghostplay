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
	logoH      = 6
	letterTime = 9 // Frames in which the fuse burns along one letter.
	logoDelay  = 10
)

// logo is the name of the game. A fuse burns along the letters, and each one explodes into its color.
type logo struct {
	letters []*gp.Image
	w       int
	age     int // In frames.
}

func newLogo(text string) *logo {
	l := &logo{}
	for _, ch := range text {
		img := fonts.ANSIShadow().Render(string(ch), white).TrimBg()
		l.letters = append(l.letters, img)
		l.w += img.Width()
	}
	return l
}

// update moves the fuse on, and shows an explosion at each letter that it has passed. The logo is at x0, y0.
func (l *logo) update(fx *particles.Effects, x0, y0 int) {
	l.age++
	t := l.age - logoDelay
	x := x0
	for i, img := range l.letters {
		cx, cy := float32(x)+float32(img.Width())/2, float32(y0)+logoH/2.0
		if t == (i+1)*letterTime {
			fx.Flash(cx, cy, 30, flashLight, 8)
			fx.Wave(cx, cy, 26, fireLight, 1.5, 14)
			fx.Burst(14, 0.6, particles.Particle{X: cx, Y: cy, Gravity: 0.025, Drag: 0.03, Life: 24, Chars: "*+*+.", Colors: fireColors, Z: fxZ})
		}
		if t >= i*letterTime && t < (i+1)*letterTime {
			part := float32(t-i*letterTime) / letterTime
			fx.Burst(3, 0.22, particles.Particle{
				X: float32(x) + part*float32(img.Width()), Y: cy + 2*sin(part*6), Gravity: 0.02, Life: 10,
				Chars: "*+.", Colors: fireColors[:4], Z: fxZ,
			})
		}
		x += img.Width()
	}
}

func (l *logo) isDone() bool { return l.age > logoDelay+letterTime*len(l.letters) }

// draw draws the letters. Those that the fuse hasn't passed yet are dark.
func (l *logo) draw(c *gp.Canvas, x0, y0 int) {
	x, t := x0, l.age-logoDelay
	for i, img := range l.letters {
		done := t - (i+1)*letterTime // Frames since the explosion.
		for dx, dy := range gp.NewRect(0, 0, img.Dim()).Points() {
			px := img.Pixel(dx, dy)
			if px.IsXRay() || px.Char == ' ' {
				continue
			}
			color := mix(dimColor, screenColor, 0.6)
			switch {
			case done >= 0:
				color = shaders.Gradient([]gp.Color{lampColor, hex(0xff9a2e), scarfColor, hex(0xa81e5a)}, float32(dy)/(logoH-1))
				shine := float32((x + dx - x0 + 2*dy - l.age*2) % 160)
				if shine > -8 && shine < 0 {
					color = mix(color, white, 0.7)
				}
				color = mix(white, color, min(float32(done)/8, 1))
			case done >= -letterTime && dx*letterTime < (done+letterTime)*img.Width():
				color = shaders.Gradient(fireColors, float32((done+letterTime)*img.Width()/letterTime-dx)/6)
			}
			c.DrawPixel(px.WithFg(color), x+dx, y0+dy, dialogZ)
		}
		x += img.Width()
	}
}
