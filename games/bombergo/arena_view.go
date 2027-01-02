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
	tickTime = time.Second / ticksPerSecond
	maxTicks = 4 // In one frame. The rest is dropped, so that the game doesn't jump after a slow frame.
)

// arenaView is a world that is shown on the screen, with its light and effects. The play scene, the title and
// the last screens have one.
type arenaView struct {
	world  *world
	look   *look
	sprite *arenaSprite
	fx     *particles.Effects
	sparks *gp.ParticleSprite // Shows fx.
	light  *arenaLight
	fire   *fire
	marks  marks
	frame  gp.Rect // The part of the scene that is visible.
	tick   int     // In frames.
	isCalm bool    // No shaking, white flashes or stops.

	elapsed time.Duration // Since the last tick.
	stop    int           // Frames for which the world stands still.
	slow    int           // Frames of slow motion that are left.
	extra   extraFx       // Of play_effects.go.
}

func newArenaView(w *world, isCalm bool) *arenaView {
	v := &arenaView{fx: particles.NewEffects(), isCalm: isCalm}
	v.sprite = &arenaSprite{CanvasSprite: gp.NewCanvasSprite("arena", nil, nil), view: v}
	v.fx.SetWall(v.isWall)
	v.sparks = v.fx.NewSprite("particles")
	v.setWorld(w)
	return v
}

// setWorld shows another world.
func (v *arenaView) setWorld(w *world) {
	v.world, v.look = w, looks[worldOf(w.stage)]
	v.elapsed, v.stop, v.slow = 0, 0, 0
	v.light = &arenaLight{view: v, tick: -lightTicks}
	v.fire = newFire(v)
	v.marks = newMarks(w)
	v.fx.Clear()
}

// update has to be called on each frame before the ticks.
func (v *arenaView) update() {
	v.tick++
	v.fx.Update()
	v.fire.update()
	v.animate()
}

// slowRate is the speed of the world in slow motion.
const slowRate = 0.35

// runTicks runs the ticks for the time since the last frame. show is called for the events of each tick.
func (v *arenaView) runTicks(delta time.Duration, input func() move, show func([]event)) {
	if v.stop > 0 {
		v.stop--
		return
	}
	if v.slow > 0 {
		v.slow--
		delta = time.Duration(float64(delta) * slowRate)
	}
	// A quarter of a tick more, because frames don't come at exactly the same distance.
	v.elapsed += delta
	for i := 0; i < maxTicks && v.elapsed+tickTime/4 >= tickTime && v.stop == 0; i++ {
		v.elapsed -= tickTime
		show(v.world.tick(input()))
	}
	v.elapsed = min(v.elapsed, tickTime)
}

// center returns the center of a tile in the scene.
func (v *arenaView) center(cell int) (x, y float32) {
	tx, ty := v.world.xy(cell)
	return float32(v.sprite.x0+tx*tileW) + tileW/2, float32(v.sprite.y0+ty*tileH) + tileH/2.0
}

// actorCenter returns the center of an actor in the scene.
func (v *arenaView) actorCenter(p place) (x, y float32) {
	px, py := v.sprite.actorPos(p)
	return float32(px) + tileW/2, float32(py) + tileH/2.0
}

// cellAt returns the tile at a position of the scene, or false if there is none.
func (v *arenaView) cellAt(x, y int) (int, bool) {
	tx, ty := floorDiv(x-v.sprite.x0, tileW), floorDiv(y-v.sprite.y0, tileH)
	if tx < 0 || ty < 0 || tx >= v.world.w || ty >= v.world.h {
		return 0, false
	}
	return v.world.cell(tx, ty), true
}

// isWall reports whether there is a wall at a position. Particles can't fly through it.
func (v *arenaView) isWall(x, y int) bool {
	i, ok := v.cellAt(x, y)
	if !ok {
		return true
	}
	t := v.world.tiles[i]
	return t == tileSolid || t == tileBrick || t == tileExitBrick || t == tilePowerBrick
}

// isNear reports whether a tile is so close to the visible part that its effects can be seen.
func (v *arenaView) isNear(cell int) bool {
	x, y := v.center(cell)
	f := v.frame
	return x > float32(f.X-3*tileW) && x < float32(f.XMax()+3*tileW) && y > float32(f.Y-3*tileH) && y < float32(f.YMax()+3*tileH)
}

// marks are the traces of explosions. They stay until the end of the stage.
type marks struct {
	w      int       // In characters.
	soot   []float32 // For each character of the arena, from 0 to 1.
	rubble [maxCells]uint8
	fresh  [maxCells]int // Frame in which the soot of a tile was made.
}

func newMarks(w *world) marks {
	return marks{w: w.w * tileW, soot: make([]float32, w.w*tileW*w.h*tileH)}
}

func (m *marks) at(x, y int) float32 {
	if i := y*m.w + x; i >= 0 && i < len(m.soot) {
		return m.soot[i]
	}
	return 0
}

// burn leaves soot around a position of the arena in characters.
func (m *marks) burn(x, y, radius, part float32) {
	for py := floor(y - radius/2); py <= floor(y+radius/2); py++ {
		for px := floor(x - radius); px <= floor(x+radius); px++ {
			i := py*m.w + px
			if px < 0 || px >= m.w || i < 0 || i >= len(m.soot) {
				continue
			}
			dx, dy := float32(px)+0.5-x, 2*(float32(py)+0.5-y)
			d := 1 - sqrt(dx*dx+dy*dy)/radius
			if d > 0 {
				m.soot[i] = min(max(m.soot[i], part*d*(0.5+0.9*shaders.Hash(px, py))), 0.85)
			}
		}
	}
}
