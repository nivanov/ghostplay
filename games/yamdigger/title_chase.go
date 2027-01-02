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
	chaseSpeed  = 0.6 // Columns per frame.
	chaseGap    = 13  // Columns between the runners.
	chaseYamGap = 14  // Columns between the yams.
	chaseStart  = -6  // Where the runners appear, left of the screen.

	chaseBricks  = 3  // Cells of the wall in the last act.
	chaseShotGap = 26 // Columns from the player to the wall.
	chaseReload  = 22 // Frames between two shots.
	chaseBullet  = 1.6
)

// runner is an actor on the title screen. The position is its left column.
type runner struct {
	x      float32
	dir    direction // dirNone if it stands.
	hasYam bool
	isGone bool
}

func (r *runner) move() {
	dx, _ := r.dir.delta()
	r.x += float32(dx) * chaseSpeed
}

// chase is the play on the ledge of the title screen. It has three acts, which are repeated: the guards
// chase the player, the player chases the guards, and the player shoots a way through a wall that closes
// again behind them.
type chase struct {
	fx     *effects
	w, y   int // Width of the screen, and the row of the ledge.
	act    int
	player runner
	guards [2]runner

	yams      []int // Columns of the yams that are left.
	bricks    [chaseBricks]bool
	wallX     int
	shots     int
	wait      int // Frames until the next shot.
	bullet    float32
	hasBullet bool
}

func newChase(fx *effects) *chase { return &chase{fx: fx} }

// start starts an act, from 0 to 2.
func (c *chase) start(act int) {
	*c = chase{fx: c.fx, w: c.w, y: c.y, act: act, wallX: c.w/2 - chaseBricks}
	c.player = runner{x: chaseStart, dir: dirRight}
	for i := range c.guards {
		c.guards[i] = runner{x: chaseStart - float32((i+1)*chaseGap), dir: dirRight}
	}
	switch act {
	case 0:
		for x := chaseYamGap; x < c.w-4; x += chaseYamGap {
			c.yams = append(c.yams, x)
		}
	case 1:
		right := float32(c.w)
		c.guards[0] = runner{x: right, dir: dirLeft, hasYam: true}
		c.guards[1] = runner{x: right + chaseGap*0.7, dir: dirLeft, hasYam: true}
		c.player = runner{x: right + chaseGap*2, dir: dirLeft}
	case 2:
		c.bricks = [...]bool{true, true, true}
		for i := range c.guards { // They come when the way is free.
			c.guards[i].x -= chaseBricks * chaseReload * chaseSpeed
		}
	}
}

// update plays one frame on a screen with the given width.
func (c *chase) update(w, y int) {
	if w != c.w {
		c.w, c.y = w, y
		c.start(0)
	}
	c.y = y
	p := &c.player
	if c.act == 2 {
		c.updateWall()
	}
	p.move()
	isOver := c.isOut(p)
	for i := range c.guards {
		g := &c.guards[i]
		g.move()
		isOver = isOver && (g.isGone || c.isOut(g))
		if g.hasYam && !g.isGone && chance(0.15) {
			c.fx.sparkle(g.x+gp.RandFloat(0, actorW), float32(c.y)-gp.RandFloat(1, 3), goldColors, bulletZ)
		}
	}
	if p.dir != dirNone && chance(0.25) {
		c.fx.add(particles.Particle{
			X: p.x + 1, Y: float32(c.y) - 0.5, VY: gp.RandFloat(-0.06, 0), Life: 14, Chars: ",.·", Colors: dustColors, Z: emberZ,
		})
	}
	if len(c.yams) > 0 && p.x+actorW/2 >= float32(c.yams[0]) {
		x := float32(c.yams[0]) + 1
		c.yams = c.yams[1:]
		c.fx.flash(x, float32(c.y)-1, 16, yamLight.Scale(2), 12)
		c.fx.burst(18, 0.25, particles.Particle{
			X: x, Y: float32(c.y) - 1, VY: -0.08, Gravity: 0.01, Life: 24, Chars: "▪*+*+·", Colors: goldColors, Z: bulletZ,
		})
	}
	if isOver {
		c.start((c.act + 1) % 3)
	}
}

// isOut reports whether a runner has left the screen on the side where it runs to.
func (c *chase) isOut(r *runner) bool {
	return r.dir == dirRight && r.x > float32(c.w) || r.dir == dirLeft && r.x < -actorW
}

// updateWall plays the shooting in the last act.
func (c *chase) updateWall() {
	p, g := &c.player, &c.guards[0]
	wallX, floorY := float32(c.wallX), float32(c.y)
	if c.hasBullet {
		c.bullet += chaseBullet
		if x := wallX + float32((c.shots-1)*cellW); c.bullet >= x {
			c.hasBullet = false
			c.bricks[c.shots-1] = false
			c.fx.flash(x+1, floorY-1, 24, shotLight, 9)
			c.fx.burst(20, 0.4, particles.Particle{
				X: x + 1, Y: floorY - 1, VY: -0.2, Gravity: 0.035, Life: 36, Chars: "■▪%;,.", Colors: debrisColors, Z: bulletZ, Wall: particles.BounceOffWall,
			})
		}
	}
	c.wait--
	switch {
	case c.shots < chaseBricks && p.x >= wallX-chaseShotGap:
		p.dir = dirNone
		if c.wait <= 0 && !c.hasBullet {
			c.shots++
			c.wait = chaseReload
			c.bullet, c.hasBullet = p.x+actorW, true
			c.fx.flash(c.bullet, floorY-2, 14, shotLight, 6)
			c.fx.burst(7, 0.12, particles.Particle{X: c.bullet, Y: floorY - 1.5, VX: 0.6, Life: 8, Chars: "▪*·", Colors: shotColors, Z: bulletZ})
		}
	case c.shots == chaseBricks && !c.hasBullet:
		p.dir = dirRight
	}
	if !g.isGone && g.x >= wallX+1 { // The wall closes, and the other guard runs home.
		g.isGone = true
		c.bricks = [...]bool{true, true, true}
		c.guards[1].dir = dirLeft
		x := wallX + chaseBricks
		c.fx.flash(x, floorY-1, 26, guardLight.Scale(3), 14)
		c.fx.breakArt(runRightArt[0], floor(g.x), c.y-actorH-1, guardColors, 0.3)
		c.fx.burst(26, 0.4, particles.Particle{X: x, Y: floorY - 2, VY: -0.1, Drag: 0.04, Life: 34, Chars: "■▪*+·", Colors: guardColors, Z: bulletZ})
	}
}

// addLights adds the light of everything on the ledge.
func (c *chase) addLights(m *shaders.LightMap) {
	y := float32(c.y) - 1
	m.Add(c.player.x+2, y, 26, lampLight.Scale(1.6))
	for i := range c.guards {
		if g := &c.guards[i]; !g.isGone {
			m.Add(g.x+2, y, 14, lightOfGuard(g.hasYam).Scale(1.6))
		}
	}
	for _, x := range c.yams {
		m.Add(float32(x)+1, y, 8, yamLight)
	}
	if c.hasBullet {
		m.Add(c.bullet, y, 12, shotLight.Scale(0.6))
	}
}

func (c *chase) draw(canv *gp.Canvas) {
	y := c.y - actorH
	for _, x := range c.yams {
		drawArt(canv, yamArt, yamLook, x, y, 0)
	}
	for i, ok := range c.bricks {
		if ok {
			e := edges{top: true, left: i == 0 || !c.bricks[i-1], right: i == chaseBricks-1 || !c.bricks[i+1]}
			drawWall(canv, cellBrick, i*cellW, 0, e, shaders.RGB{}, c.wallX+i*cellW, y, 0)
		}
	}
	for i := range c.guards {
		if g := &c.guards[i]; !g.isGone {
			drawGuard(canv, runnerArt(g), g.hasYam, floor(g.x), y, guardZ)
		}
	}
	drawArt(canv, runnerArt(&c.player), playerLook, floor(c.player.x), y, playerZ)
	if c.hasBullet {
		canv.DrawPixel(bulletPx, floor(c.bullet), y, bulletZ)
	}
}

func runnerArt(r *runner) art {
	if r.dir == dirNone {
		return shootRightArt
	}
	a := actor{px: floor(r.x) + 100, dir: r.dir} // The frame depends on the position, which can be negative.
	return actorArt(&a, poseRun)
}
