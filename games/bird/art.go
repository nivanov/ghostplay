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

// birdDots has 2 dots for each character, one above the other: y body, l its light and d its dark parts,
// w eye, k pupil, b beak, a wing and s its shadow. A dot is transparent.
var birdDots = [2 * birdH]string{
	".....",
	".lww.",
	"yywkb",
	"yyybb",
	".ddd.",
	".....",
}

// wingDots are the 3 positions of the wing: up, in the middle and down. They are drawn over the bird.
var wingDots = [3][2 * birdH]string{
	{"aa...", "saa..", ".ss..", ".....", ".....", "....."},
	{".....", ".....", "aaa..", ".ss..", ".....", "....."},
	{".....", ".....", ".....", ".aa..", "aas..", "s...."},
}

var birdPalette = map[byte]gp.Color{
	'y': hex(0xffc933), 'l': hex(0xffe98a), 'd': hex(0xd98a1e), 'w': white, 'a': hex(0xf08a24), 's': hex(0xb05a18),
	'k': hex(0x181020), 'b': hex(0xff5a2e),
}

// drawBird draws a bird. tilt moves its head up or down by a dot if it is -1 or 1. A dead one is on its back.
func drawBird(c *gp.Canvas, x, y, wing, tilt int, isDead bool, flash float32) {
	dot := func(dx, dy int) (gp.Color, bool) {
		if isDead {
			dy = 2*birdH - 1 - dy
		}
		switch { // The ends of the bird move in opposite directions.
		case dx == birdW-1:
			dy -= tilt
		case dx == 0:
			dy += tilt
		}
		if dy < 0 || dy >= 2*birdH {
			return gp.Color{}, false
		}
		key := wingDots[wing][dy][dx]
		if key == '.' {
			key = birdDots[dy][dx]
		}
		color, ok := birdPalette[key]
		return shaders.Mix(color, white, flash), ok
	}
	for dy := range birdH {
		for dx := range birdW {
			top, hasTop := dot(dx, 2*dy)
			bottom, hasBottom := dot(dx, 2*dy+1)
			var px gp.Pixel
			switch {
			case hasTop && hasBottom:
				px = gp.NewPixelBg('▀', top, bottom)
			case hasTop:
				px = gp.NewPixel('▀', top)
			case hasBottom:
				px = gp.NewPixel('▄', bottom)
			default:
				continue
			}
			c.DrawPixel(px, x+dx, y+dy, birdZ)
		}
	}
}

// wingAt returns the position of the wing some frames after the last flap.
func wingAt(age int) int {
	switch {
	case age < 3:
		return 2
	case age < 6:
		return 1
	case age < 9:
		return 0
	default: // It glides.
		return []int{0, 1, 2, 1}[age/4%4]
	}
}

// flapEffects are the feathers that a bird at x, y loses when it flaps.
func flapEffects(fx *particles.Effects, x, y int) {
	for range 2 {
		fx.Add(particles.Particle{
			X: float32(x) + gp.RandFloat(0, 2), Y: float32(y) + 2, VX: gp.RandFloat(-0.9, -0.4), VY: gp.RandFloat(0, 0.25),
			Gravity: 0.006, Drag: 0.05, Sway: 0.15, Life: int(gp.RandFloat(14, 24)), Chars: "~-,.", Colors: featherColors, Z: fxZ,
		})
	}
}

// crashEffects shows that a bird at x, y has crashed.
func crashEffects(fx *particles.Effects, x, y float32) {
	fx.Shake(12)
	fx.Flash(x, y, 60, shaders.RGB{R: 1, G: 0.75, B: 0.5}, 14)
	fx.Wave(x, y, 60, shaders.RGB{R: 0.9, G: 0.5, B: 0.3}, 2.5, 18)
	fx.Burst(18, 0.5, particles.Particle{
		X: x, Y: y, Gravity: 0.02, Drag: 0.04, Life: 20, Chars: "*+*+.", Colors: fireColors, Z: fxZ,
	})
	fx.Burst(22, 0.45, particles.Particle{
		X: x, Y: y, Gravity: 0.008, Drag: 0.08, Sway: 0.25, Life: 60, Chars: "~-~,", Colors: featherColors, Z: fxZ,
	})
}

// dustEffects shows that something has fallen to the ground at x, y.
func dustEffects(fx *particles.Effects, x, y float32) {
	fx.Shake(4)
	fx.Burst(24, 0.35, particles.Particle{
		X: x, Y: y, VY: -0.2, Gravity: 0.02, Drag: 0.05, Life: 24, Chars: "@oo*..", Colors: dustColors, Z: fxZ,
	})
}

// passEffects shows that the bird is through a gap. Sparks fly from both ends of the pipes.
func passEffects(fx *particles.Effects, x, top, bottom int, color gp.Color) {
	colors := []gp.Color{white, lampColor, color, shaders.Mix(color, blueBlack, 0.6)}
	for i, y := range []int{top + 1, bottom} {
		fx.Flash(float32(x)+2, float32(y), 24, shaders.ToRGB(lampColor).Scale(0.35), 12)
		fx.Burst(16, 0.35, particles.Particle{
			X: float32(x) + 2, Y: float32(y), VX: -0.5, VY: 0.2 * float32(1-2*i), Gravity: 0.01, Drag: 0.04, Life: 26,
			Chars: "*+*+.", Colors: colors, Z: fxZ,
		})
	}
}
