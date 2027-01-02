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
	"testing"

	gp "github.com/nivanov/ghostplay"
	"github.com/nivanov/ghostplay/internal/ansi"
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

// sceneBusy returns a game with all effects: 34 creatures, 300 drops, 6 divers,
// 10 shots and a bolt with 6 targets, which stays as it is.
func sceneBusy(t testing.TB, w, h int) (*sceneRun, *playScene) {
	g := newSceneGame(t)
	r := newSceneRun(t, g, w, h)
	r.press(gp.KeyEnter)
	p := r.play()
	r.wait(2)
	wd := p.w
	at := func(x, y int) vec { return vec{toFix(x), toFix(y)} }
	wd.creatures = wd.creatures[:0]
	for i := range 34 {
		c := creature{id: i, kind: creatureKind(i % 4), state: stSlot, health: 2, pos: at(8+i%9*10, 6+i/9*9)}
		if i < 6 {
			c.state, c.pos = stDiving, at(10+i*15, 45)
			if c.kind == gustling {
				c.brain.gusting = true
			}
		}
		wd.creatures = append(wd.creatures, c)
	}
	wd.shots = nil
	for i := range 10 {
		wd.shots = append(wd.shots, shot{pos: at(10+i*8, 55)})
	}
	wd.skiff.sparks, wd.overloaded = maxSparks, true
	wd.bolt = &boltRun{from: at(48, mastY), total: 6, targets: 6, timer: 1 << 30,
		hits: []vec{at(20, 45), at(30, 24), at(45, 12), at(60, 30), at(75, 15), at(85, 40)}}
	p.show = func(*world) []event { return nil }
	r.wait(20)
	return r, p
}

// sceneDrops fills the rain with all of its drops, also in a small scene.
func sceneDrops(p *playScene) {
	rain := p.look.rain
	for len(rain.drops) < maxDrops {
		var d rainDrop
		rain.spawn(&d, true)
		rain.drops = append(rain.drops, d)
	}
}

func BenchmarkSceneFrame(b *testing.B) {
	for _, size := range [][2]int{{96, 40}, {200, 60}} {
		b.Run(fmt.Sprintf("%dx%d", size[0], size[1]), func(b *testing.B) {
			r, p := sceneBusy(b, size[0], size[1])
			sceneDrops(p)
			view := newFieldView(size[0], size[1])
			frames := 0
			for b.Loop() {
				if frames%20 == 0 {
					p.look.fx.burst(stormcrown, float32(view.x0+30), 10)
					p.look.fx.burst(drizzlet, float32(view.x0+60), 14)
					p.look.bolt.live = false
				}
				frames++
				r.frame(gp.KeyUnknown)
			}
		})
	}
}

// sceneBytes returns what the engine writes on average for a frame: for each
// changed pixel, its position and the pixel. With skyOnly, only the sky is drawn.
func sceneBytes(t *testing.T, w, h int, skyOnly bool) int {
	r, p := sceneBusy(t, w, h)
	sceneDrops(p)
	var last []gp.Pixel
	total := 0
	const frames = 90
	for f := range frames + 1 {
		if skyOnly {
			p.look.sky.update(newFieldView(w, h))
			r.canvas = gp.NewCanvas(r.dim, gp.NewPixelBg(' ', gp.ColorBlack, gp.ColorBlack))
			p.look.sky.draw(r.canvas)
		} else {
			r.frame(gp.KeyUnknown)
		}
		for i := range w * h {
			px := r.canvas.ZPixel(i%w, i/w).Px
			if f == 0 {
				last = append(last, px)
			} else if px != last[i] {
				total += len(ansi.CursorPos(i%w, i/w)) + len(px.ANSI())
				last[i] = px
			}
		}
	}
	return total / frames
}

func TestSceneBytesPerFrame(t *testing.T) {
	for _, size := range [][2]int{{96, 40}, {200, 60}} {
		sky, all := sceneBytes(t, size[0], size[1], true), sceneBytes(t, size[0], size[1], false)
		t.Logf("%dx%d: %d bytes per frame, the clouds alone %d", size[0], size[1], all, sky)
		if 2*sky > all {
			t.Errorf("%dx%d: the clouds are more than half of all", size[0], size[1])
		}
		// 47 kB at 96x40 before the drawing was made calmer, which is a lot to
		// write 30 times a second.
		if size[0] == 96 && all > 30_000 {
			t.Errorf("%dx%d: %d bytes per frame", size[0], size[1], all)
		}
	}
}
