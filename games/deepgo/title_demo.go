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
	"math/rand/v2"

	gp "github.com/nivanov/ghostplay"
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

// This file plays a round by itself at the bottom of the title screen, in dim colors.

// demoBot plays the round of the title screen.
type demoBot interface{ next(w *world) action }

// newDemoBot returns the player of the demo.
var newDemoBot = func(seed uint64) demoBot { return newBot(seed) }

const (
	demoFrames = 45 * gp.FPS // For one round at most.
	demoRest   = 2 * gp.FPS  // After its end.
	demoDim    = 0.72        // The part of the light that the demo keeps.
)

// demo is the round that plays by itself.
type demo struct {
	rounds []*round
	index  int
	sprite *roundSprite
	clock  tickClock
	bot    demoBot
	canvas *gp.Canvas // The whole round, before the window is copied.
	age    int
	over   int     // Frames since its end.
	x, y   float32 // The corner of the window in the round.
	placed bool
}

// demoContext lets the sprite of a round draw on its own canvas.
type demoContext struct {
	gp.SceneObjectContext
	canvas *gp.Canvas
	frame  gp.Rect
}

func (c demoContext) Canvas() *gp.Canvas   { return c.canvas }
func (c demoContext) CameraFrame() gp.Rect { return c.frame }

func newDemo(rounds []*round) *demo {
	d := &demo{rounds: rounds, index: rand.IntN(min(len(rounds), 6))}
	d.restart()
	return d
}

// restart begins the next round.
func (d *demo) restart() {
	r := d.rounds[d.index%len(d.rounds)]
	d.index++
	d.clock = tickClock{}
	d.sprite = newRoundSprite(&d.clock)
	d.sprite.world = newWorld(r, uint64(d.index))
	d.sprite.colors = colorsOf(r.region)
	d.sprite.world.lives = 1
	d.sprite.startReveal()
	d.bot = newDemoBot(uint64(d.index))
	d.age, d.over, d.placed = 0, 0, false
}

// update moves the round on by one frame.
func (d *demo) update() {
	d.age++
	d.sprite.frames++
	w := d.sprite.world
	if w.phase == phaseLost || w.phase == phaseWon || d.age > demoFrames {
		if d.over++; d.over > demoRest {
			d.restart()
		}
		return
	}
	if d.clock.frame() {
		events := w.tick(d.bot.next(w))
		d.sprite.afterTick()
		d.sprite.react(events)
	}
}

// draw draws the part of the round around the lamplighter into the window.
func (d *demo) draw(ctx gp.SceneObjectContext, c *gp.Canvas, window gp.Rect) {
	if window.Width() < 1 || window.Height() < 1 {
		return
	}
	full := gp.NewRect(0, 0, gp.MustDim(sceneW, roundH*cellH))
	k := d.sprite.colors
	d.canvas = gp.NewCanvas(gp.MustDim(sceneW, roundH*cellH), gp.NewPixelBg(' ', k.air, k.air))
	d.sprite.Render(demoContext{ctx, d.canvas, full})

	// The window follows the lamplighter, one column or row at a time.
	px, py := d.sprite.playerPos()
	wantX := float32(min(max(px+cellW/2-window.Width()/2, 0), sceneW-window.Width()))
	wantY := float32(min(max(py+cellH/2-window.Height()/2, 0), roundH*cellH-window.Height()))
	if !d.placed {
		d.x, d.y, d.placed = wantX, wantY, true
	}
	d.x += min(max(wantX-d.x, -0.5), 0.5)
	d.y += min(max(wantY-d.y, -0.25), 0.25)
	// The terminal can have grown.
	d.x = min(d.x, float32(sceneW-window.Width()))
	d.y = min(d.y, float32(roundH*cellH-window.Height()))

	// It comes out of the dark and goes back into it.
	light := demoDim * min(float32(d.age-d.age%6)/gp.FPS, 1) * max(1-float32(d.over-d.over%6)/(demoRest/2), 0)
	for y := range window.Height() {
		for x := range window.Width() {
			px := d.canvas.ZPixel(int(d.x)+x, int(d.y)+y).Px
			// The corners are darker, so that the window has no hard edge.
			edge := min(float32(min(x, window.Width()-1-x)+2)/8, float32(min(y, window.Height()-1-y)+1)/3, 1)
			bg := shaders.BgOf(px).Scale(light * edge).Color()
			if uses8Bit() { // A dimmed background would only make spots. It stays, or is black.
				bg = gp.ColorBlack
				if light*edge > 0.4 {
					bg = shaders.BgOf(px).Color()
				}
			}
			ch, fg := px.Char, shaders.ToRGB(px.Fg).Scale(light*edge*1.15).Color()
			c.DrawPixel(gp.NewPixelBg(ch, fg, bg), window.X+x, window.Y+y, 0)
		}
	}
}
