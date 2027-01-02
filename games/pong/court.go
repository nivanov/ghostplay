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
	ballW, ballH = 3, 2
	paddleH      = 5
)

var (
	floorColor = shaders.Mix(nightColor, npcColor, 0.045)
	gridColor  = shaders.Mix(hex(0x181c34), lineColor, 0.12)
	courtLine  = shaders.Mix(hex(0x1c2040), lineColor, 0.45)
)

// drawCourt draws the floor, the walls at the top and at the bottom, and the net.
func drawCourt(c *gp.Canvas, tick int) {
	w, h := c.Width(), c.Height()
	circle := float32(min(w/2, h)) * 0.55 // The radius of the circle in the middle, in columns.
	for x, y := range c.Rect().Points() {
		side := shaders.Mix(playerColor, npcColor, float32(x)/float32(w-1))
		edge := max(float32(w/2-x), float32(x-w/2)) / float32(w/2)
		bg := shaders.Mix(floorColor, side, 0.11*edge*edge)
		px := gp.NewPixelBg(' ', gridColor, bg)
		dx, dy := float32(x-w/2), (float32(y)+0.5-float32(h)/2)*2
		if d := sqrt(dx*dx+dy*dy) - circle; d > -0.7 && d < 0.7 {
			px = gp.NewPixelBg('.', courtLine, shaders.Mix(bg, courtLine, 0.16))
		} else if x%6 == 3 && y%3 == 1 {
			px = gp.NewPixelBg('.', gridColor, bg)
		}
		switch y {
		case 0:
			px = gp.NewPixelBg('▀', shaders.Mix(courtLine, side, 0.6), bg)
		case h - 1:
			px = gp.NewPixelBg('▄', shaders.Mix(courtLine, side, 0.6), bg)
		}
		c.DrawPixel(px, x, y, courtZ)
	}
	for y := 1; y < h-1; y++ { // The dashes of the net move slowly.
		if (y+tick/6)%4 < 2 {
			c.DrawPixel(gp.NewPixel('█', shaders.Mix(courtLine, lineColor, 0.35)), w/2, y, courtZ)
		}
	}
}

// drawPaddle draws a paddle. The ends, which give the ball a boost, have the color of the fire. hit is how
// much it still shines from the last hit, from 0 to 1.
func drawPaddle(c *gp.Canvas, x, y int, color gp.Color, hit float32) {
	for dy := range paddleH {
		cl := shaders.Mix(color, white, 0.25-0.1*float32(dy))
		if dy == 0 || dy == paddleH-1 {
			cl = shaders.Mix(color, fireColors[2], 0.65)
		}
		cl = shaders.Mix(cl, white, hit)
		c.DrawPixel(gp.NewPixelBg(' ', cl, cl), x, y+dy, paddleZ)
	}
}

// point is an exact position on the court.
type point struct{ x, y float32 }

// trail has the last positions of the ball, the newest one last.
type trail struct {
	points []point
	tick   int
}

const trailSize = 9

// add adds the position of the ball on this frame.
func (t *trail) add(x, y float32) {
	t.tick++
	if len(t.points) == trailSize {
		t.points = append(t.points[:0], t.points[1:]...)
	}
	t.points = append(t.points, point{x, y})
}

func (t *trail) clear() { t.points = t.points[:0] }

// draw draws a tail behind the ball. It gets narrower and darker to its end.
func (t *trail) draw(c *gp.Canvas, isBoosted bool) {
	const steps = 4 // Between two positions, because the ball moves a few columns in each frame.
	n := len(t.points)
	for i := 1; i < n; i++ {
		a, b := t.points[i-1], t.points[i]
		for j := range steps {
			part := (float32(i) + float32(j)/steps) / float32(n) // 1 is at the ball.
			x, y := a.x+(b.x-a.x)*float32(j)/steps, a.y+(b.y-a.y)*float32(j)/steps
			color := ballColor
			if isBoosted {
				color = shaders.Gradient(fireColors[1:], 1.1*(1-part))
			}
			half := part * 1.1          // In rows.
			for dy := range ballH * 2 { // Half rows.
				if d := float32(dy)/2 + 0.25 - ballH/2.0; max(d, -d) < half {
					drawHalf(c, floor(x+ballW/2.0), floor(y*2+0.5)+dy, color, 0.65*part*part)
				}
			}
		}
	}
}

// drawHalf mixes a color into the upper or lower half of a character. y is in half rows.
func drawHalf(c *gp.Canvas, x, y int, color gp.Color, part float32) {
	if y < 0 || !c.Rect().Contains(x, y/2) {
		return
	}
	zpx := c.ZPixel(x, y/2)
	if zpx.Z > trailZ {
		return
	}
	bg, _ := zpx.Px.Bg()
	top, bottom := bg, bg
	if zpx.Z == trailZ {
		top = zpx.Px.Fg
	}
	if y%2 == 0 {
		top = shaders.Mix(top, color, part)
	} else {
		bottom = shaders.Mix(bottom, color, part)
	}
	c.DrawPixel(gp.NewPixelBg('▀', top, bottom), x, y/2, trailZ)
}

// drawBall draws a round ball with a light spot.
func drawBall(c *gp.Canvas, x, y int, isBoosted bool, tick int) {
	color := ballColor
	if isBoosted {
		color = fireColors[1+tick/2%2]
	}
	light, dark := shaders.Mix(color, white, 0.6), shaders.Mix(color, gp.ColorBlack, 0.25)
	for i, px := range []gp.Pixel{
		gp.NewPixel('▄', light), gp.NewPixelBg('▀', light, color), gp.NewPixel('▄', color),
		gp.NewPixel('▀', color), gp.NewPixelBg('▀', color, dark), gp.NewPixel('▀', dark),
	} {
		c.DrawPixel(px, x+i%ballW, y+i/ballW, ballZ)
	}
}

// ballLight adds the light of the ball at x, y.
func ballLight(m *shaders.LightMap, x, y int, isBoosted bool) {
	light, radius := shaders.ToRGB(ballColor).Scale(0.9), float32(22)
	if isBoosted {
		light, radius = shaders.ToRGB(fireColors[2]).Scale(1.3), 32
	}
	m.Add(float32(x)+ballW/2.0, float32(y)+ballH/2.0, radius, light)
}

// paddleLight adds the light of a paddle.
func paddleLight(m *shaders.LightMap, x, y int, color gp.Color, hit float32) {
	m.Add(float32(x)+0.5, float32(y)+paddleH/2.0, 16+10*hit, shaders.ToRGB(color).Scale(0.5+1.2*hit))
}

// boostEffects are the flames that a boosted ball loses.
func boostEffects(fx *particles.Effects, x, y int) {
	for range 2 {
		fx.Add(particles.Particle{
			X: float32(x) + gp.RandFloat(0, ballW), Y: float32(y) + gp.RandFloat(0, ballH), VX: gp.RandFloat(-0.2, 0.2), VY: gp.RandFloat(-0.15, 0.05),
			Gravity: -0.008, Life: int(gp.RandFloat(8, 18)), Chars: "@*+.", Colors: fireColors[1:], Z: fxZ,
		})
	}
}

// hitEffects shows that the ball at x, y bounces off a paddle. dir is 1 if it flies to the right then.
func hitEffects(fx *particles.Effects, x, y, dir float32, color gp.Color, isBoosted bool) {
	colors := []gp.Color{white, color, color, shaders.Mix(color, nightColor, 0.7)}
	n, push, radius := 14, float32(0.8), float32(20)
	if isBoosted {
		colors, n, push, radius = fireColors, 34, 2, 38
		fx.Shake(6)
	}
	light := shaders.ToRGB(colors[2])
	fx.Flash(x, y, radius*1.2, light, 10)
	fx.Wave(x, y, radius, light.Scale(0.8), push, 14)
	fx.Burst(n, 0.35, particles.Particle{
		X: x, Y: y, VX: 0.5 * dir, Gravity: 0.015, Drag: 0.05, Life: 22, Chars: "*+*+.", Colors: colors, Z: fxZ,
	})
}

// wallEffects shows that the ball at x, y bounces off a wall. dir is 1 if it flies down then.
func wallEffects(fx *particles.Effects, x, y, dir float32) {
	fx.Flash(x, y, 16, shaders.ToRGB(lineColor).Scale(0.7), 8)
	fx.Burst(8, 0.25, particles.Particle{
		X: x, Y: y, VY: 0.2 * dir, Drag: 0.05, Life: 16, Chars: "+*+.",
		Colors: []gp.Color{white, lineColor, shaders.Mix(lineColor, nightColor, 0.7)}, Z: fxZ,
	})
}

// missEffects shows that the ball is out at x, y. color is the one of the player who gets the point.
func missEffects(fx *particles.Effects, x, y float32, color gp.Color) {
	fx.Shake(10)
	fx.Flash(x, y, 60, shaders.ToRGB(color).Scale(1.5), 18)
	fx.Wave(x, y, 70, shaders.ToRGB(color), 2.5, 22)
	fx.Burst(60, 0.9, particles.Particle{
		X: x, Y: y, Gravity: 0.02, Drag: 0.04, Life: 36, Chars: "#@**++..",
		Colors: []gp.Color{white, ballColor, color, shaders.Mix(color, nightColor, 0.7)}, Z: fxZ,
	})
}
