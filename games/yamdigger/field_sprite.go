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

import gp "github.com/nivanov/ghostplay"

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

// Size of the field in characters.
const (
	fieldW = mapW * cellW
	fieldH = mapH * cellH
	hudH   = 2 // Rows below the field.
)

// Z-indexes. The cells and the HUD have 0. [fieldShader] darkens only them.
const (
	emberZ = iota + 1 // Particles behind the actors.
	guardZ
	playerZ
	trailZ // The trail of a bullet, behind its red tip.
	bulletZ
	fxZ // Particles in front of the actors.
	bubbleZ
	dialogZ
)

var bgPx = gp.NewPixelBg(' ', gp.ColorBlack, gp.ColorBlack)

// fieldSprite draws the world in the center of the canvas, except for the door. [fieldShader] draws it.
type fieldSprite struct {
	*gp.CanvasSprite
	world      *world
	hidePlayer bool // After a death.
}

func newFieldSprite() *fieldSprite {
	return &fieldSprite{CanvasSprite: gp.NewCanvasSprite("field", nil, nil)}
}

// Render implements [gp.SceneObject].
func (s *fieldSprite) Render(ctx gp.SceneObjectContext) {
	c, w := ctx.Canvas(), s.world
	x0, y0 := fieldOrigin(c)
	for x := range mapW {
		for y := range mapH {
			cl, cx, cy := w.cells[x][y], x0+x*cellW, y0+y*cellH
			if cl.is(isLadder) {
				drawLadder(c, cl, cx, cy, 0)
				continue
			}
			a, px := cellLook(cl)
			drawArt(c, a, px, cx, cy, 0)
		}
	}
	for _, h := range w.openHoles() {
		a, px := holeLook(h)
		drawArt(c, a, px, x0+int(h.x)*cellW, y0+int(h.y)*cellH, 0)
	}
	for i := range w.guards {
		g := &w.guards[i]
		x, y := x0+g.px, y0+g.py
		switch {
		case g.reborn > rebornLast:
			drawArt(c, rebornArt[0], guardPx, x, y, guardZ)
		case g.reborn > 0:
			drawArt(c, rebornArt[1], guardPx, x, y, guardZ)
		default:
			drawGuard(c, actorArt(&g.actor, g.pose()), g.hasYam, x, y, guardZ)
		}
	}
	if p := &w.player; !s.hidePlayer {
		drawArt(c, actorArt(&p.actor, p.pose()), playerPx, x0+p.px, y0+p.py, playerZ)
	}
	for _, b := range w.bullets {
		if b.dir == dirNone {
			continue
		}
		x := x0 + b.x*cellW
		if b.dir == dirRight { // The front half of the cell.
			x++
		}
		c.DrawPixel(bulletPx, x, y0+b.y*cellH, bulletZ)
	}
}

// fieldOrigin returns the position of the field on the canvas. The field and the HUD are in the center.
func fieldOrigin(c *gp.Canvas) (x, y int) {
	return max(0, (c.Width()-fieldW)/2), max(0, (c.Height()-fieldH-hudH)/2)
}
