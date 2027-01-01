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
	floorColor = mix(nightColor, npcColor, 0.045)
	gridColor  = mix(hex(0x181c34), lineColor, 0.12)
	courtLine  = mix(hex(0x1c2040), lineColor, 0.45)
)

// drawCourt draws the floor, the walls at the top and at the bottom, and the net.
func drawCourt(c *gp.Canvas, tick int) {
	w, h := c.Width(), c.Height()
	circle := float32(min(w/2, h)) * 0.55 // The radius of the circle in the middle, in columns.
	for x, y := range c.Rect().Points() {
		side := mix(playerColor, npcColor, float32(x)/float32(w-1))
		edge := max(float32(w/2-x), float32(x-w/2)) / float32(w/2)
		bg := mix(floorColor, side, 0.11*edge*edge)
		px := gp.NewPixelBg(' ', gridColor, bg)
		dx, dy := float32(x-w/2), (float32(y)+0.5-float32(h)/2)*2
		if d := sqrt(dx*dx+dy*dy) - circle; d > -0.7 && d < 0.7 {
			px = gp.NewPixelBg('.', courtLine, mix(bg, courtLine, 0.16))
		} else if x%6 == 3 && y%3 == 1 {
			px = gp.NewPixelBg('.', gridColor, bg)
		}
		switch y {
		case 0:
			px = gp.NewPixelBg('▀', mix(courtLine, side, 0.6), bg)
		case h - 1:
			px = gp.NewPixelBg('▄', mix(courtLine, side, 0.6), bg)
		}
		c.DrawPixel(px, x, y, courtZ)
	}
	for y := 1; y < h-1; y++ { // The dashes of the net move slowly.
		if (y+tick/6)%4 < 2 {
			c.DrawPixel(gp.NewPixel('█', mix(courtLine, lineColor, 0.35)), w/2, y, courtZ)
		}
	}
}

// drawPaddle draws a paddle. The ends, which give the ball a boost, have the color of the fire. hit is how
// much it still shines from the last hit, from 0 to 1.
func drawPaddle(c *gp.Canvas, x, y int, color gp.Color, hit float32) {
	for dy := range paddleH {
		cl := mix(color, white, 0.25-0.1*float32(dy))
		if dy == 0 || dy == paddleH-1 {
			cl = mix(color, fireColors[2], 0.65)
		}
		cl = mix(cl, white, hit)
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
				color = gradient(fireColors[1:], 1.1*(1-part))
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
		top = mix(top, color, part)
	} else {
		bottom = mix(bottom, color, part)
	}
	c.DrawPixel(gp.NewPixelBg('▀', top, bottom), x, y/2, trailZ)
}

// drawBall draws a round ball with a light spot.
func drawBall(c *gp.Canvas, x, y int, isBoosted bool, tick int) {
	color := ballColor
	if isBoosted {
		color = fireColors[1+tick/2%2]
	}
	light, dark := mix(color, white, 0.6), mix(color, gp.ColorBlack, 0.25)
	for i, px := range []gp.Pixel{
		gp.NewPixel('▄', light), gp.NewPixelBg('▀', light, color), gp.NewPixel('▄', color),
		gp.NewPixel('▀', color), gp.NewPixelBg('▀', color, dark), gp.NewPixel('▀', dark),
	} {
		c.DrawPixel(px, x+i%ballW, y+i/ballW, ballZ)
	}
}

// ballLight adds the light of the ball at x, y.
func ballLight(m *lightMap, x, y int, isBoosted bool) {
	light, radius := toRGB(ballColor).scale(0.9), float32(22)
	if isBoosted {
		light, radius = toRGB(fireColors[2]).scale(1.3), 32
	}
	m.add(float32(x)+ballW/2.0, float32(y)+ballH/2.0, radius, light)
}

// paddleLight adds the light of a paddle.
func paddleLight(m *lightMap, x, y int, color gp.Color, hit float32) {
	m.add(float32(x)+0.5, float32(y)+paddleH/2.0, 16+10*hit, toRGB(color).scale(0.5+1.2*hit))
}

// boostEffects are the flames that a boosted ball loses.
func boostEffects(fx *effects, x, y int) {
	for range 2 {
		fx.add(particle{
			x: float32(x) + random(0, ballW), y: float32(y) + random(0, ballH), vx: random(-0.2, 0.2), vy: random(-0.15, 0.05),
			gravity: -0.008, life: int(random(8, 18)), chars: "@*+.", colors: fireColors[1:], z: fxZ,
		})
	}
}

// hitEffects shows that the ball at x, y bounces off a paddle. dir is 1 if it flies to the right then.
func hitEffects(fx *effects, x, y, dir float32, color gp.Color, isBoosted bool) {
	colors := []gp.Color{white, color, color, mix(color, nightColor, 0.7)}
	n, push, radius := 14, float32(0.8), float32(20)
	if isBoosted {
		colors, n, push, radius = fireColors, 34, 2, 38
		fx.shake = max(fx.shake, 6)
	}
	light := toRGB(colors[2])
	fx.flash(x, y, radius*1.2, light, 10)
	fx.wave(x, y, radius, light.scale(0.8), push, 14)
	fx.burst(n, 0.35, particle{
		x: x, y: y, vx: 0.5 * dir, gravity: 0.015, drag: 0.05, life: 22, chars: "*+*+.", colors: colors, z: fxZ,
	})
}

// wallEffects shows that the ball at x, y bounces off a wall. dir is 1 if it flies down then.
func wallEffects(fx *effects, x, y, dir float32) {
	fx.flash(x, y, 16, toRGB(lineColor).scale(0.7), 8)
	fx.burst(8, 0.25, particle{
		x: x, y: y, vy: 0.2 * dir, drag: 0.05, life: 16, chars: "+*+.",
		colors: []gp.Color{white, lineColor, mix(lineColor, nightColor, 0.7)}, z: fxZ,
	})
}

// missEffects shows that the ball is out at x, y. color is the one of the player who gets the point.
func missEffects(fx *effects, x, y float32, color gp.Color) {
	fx.shake = 10
	fx.flash(x, y, 60, toRGB(color).scale(1.5), 18)
	fx.wave(x, y, 70, toRGB(color), 2.5, 22)
	fx.burst(60, 0.9, particle{
		x: x, y: y, gravity: 0.02, drag: 0.04, life: 36, chars: "#@**++..",
		colors: []gp.Color{white, ballColor, color, mix(color, nightColor, 0.7)}, z: fxZ,
	})
}
