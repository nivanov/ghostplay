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
	"time"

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
	hardLanding = 4 // The picture shakes when a boulder fell this many cells.
	maxPuffs    = 40
)

// isNear reports whether a cell is so close to the camera frame that its effects can be seen.
func (v *caveView) isNear(cell int) bool {
	x, y := v.sprite.cellPos(cell)
	f := v.frame
	return x > f.X-3*cellW && x < f.X+f.Width()+2*cellW && y > f.Y-3*cellH && y < f.Y+f.Height()+2*cellH
}

// center returns the center of a cell in the scene.
func (v *caveView) center(cell int) (x, y float32) {
	px, py := v.sprite.cellPos(cell)
	return float32(px) + cellW/2, float32(py) + cellH/2
}

// isWall reports whether there is something at a position. Particles can't fly through it.
func (v *caveView) isWall(x, y int) bool {
	i, ok := v.sprite.cellAt(x, y)
	if !ok {
		return true
	}
	e := v.world.cells[i]
	return e != elSpace && e != elPlayer && !e.isExplosion() && !e.isDiamondBirth()
}

// showEffects adds the effects for an event.
func (v *caveView) showEffects(ctx gp.SceneObjectContext, e event) {
	fx, k := v.fx, v.skin
	x, y := v.center(e.cell)
	isNear := v.isNear(e.cell)
	switch e.kind { // These can be seen from everywhere.
	case evExitOpen:
		fx.flash(x, y, 220, flashLight.scale(0.8), 14)
		fx.wave(x, y, 170, exitLight, 2, 40)
		fx.burst(40, 0.6, particle{x: x, y: y, drag: 0.04, life: 40, chars: "*+*+.", colors: []gp.Color{white, exitColor, exitColor.Darker(0.6)}, z: fxZ})
		return
	case evTimeout:
		fx.flash(x, y, 220, bloodLight, 24)
		return
	case evAmoebaBig, evAmoebaEnclosed:
		v.showAmoebaEnd(e.kind == evAmoebaEnclosed)
		return
	}
	if !isNear {
		return
	}
	dust := func(n int, speed float32) {
		for range n {
			fx.add(particle{
				x: x + random(-2.5, 2.5), y: y + 0.8, vx: speed * random(-1, 1), vy: random(-0.1, 0), drag: 0.08,
				life: int(random(8, 18)), chars: ":..", colors: k.crumbs[1:], z: dustZ, hit: hitEnd,
			})
		}
	}
	switch e.kind {
	case evBorn:
		fx.flash(x, y, 40, lampLight.scale(2), 16)
		fx.wave(x, y, 34, lampLight.scale(1.6), 1.5, 18)
		fx.burst(40, 0.5, particle{x: x, y: y, drag: 0.05, life: 34, chars: "@*+*..", colors: []gp.Color{white, lampColor, minerColor, k.c1}, z: fxZ})
	case evDig:
		dx, dy := v.world.doing.dir.delta()
		fx.burst(7, 0.18, particle{
			x: x, y: y, vx: float32(-dx) * 0.2, vy: float32(-dy)*0.05 - 0.08, gravity: 0.03, life: 20,
			chars: "::,..", colors: k.crumbs, z: dustZ, hit: hitBounce,
		})
	case evDiamond:
		fx.flash(x, y, 24, toRGB(k.c3).scale(0.9), 12)
		fx.wave(x, y, 14, toRGB(k.c3).scale(0.8), 0, 12)
		fx.burst(22, 0.32, particle{x: x, y: y, vy: -0.05, gravity: 0.01, drag: 0.04, life: 28, chars: "*+*+.", colors: k.sparkles, z: fxZ})
		v.showPoints(ctx, e)
	case evPush:
		dust(8, 0.3)
	case evBoulderLand:
		dust(4+2*min(e.n, 6), 0.3+0.05*float32(min(e.n, 6)))
		if e.n >= hardLanding {
			fx.shake = max(fx.shake, min(e.n, 7))
		}
	case evDiamondLand:
		for range 2 {
			fx.sparkle(x+random(-2, 2), y+random(-1, 1), k.sparkles, fxZ)
		}
	case evExplosion, evDiamondExplosion, evPlayerDied:
		v.showExplosion(e, x, y)
	case evMagicStart:
		fx.flash(x, y, 50, toRGB(k.c3), 20)
		fx.wave(x, y, 60, toRGB(k.c3).scale(0.8), 2, 26)
	case evMagic:
		if e.n == 1 {
			fx.flash(x, y+cellH, 16, flashLight, 8)
			fx.burst(12, 0.2, particle{x: x, y: y + cellH, vy: 0.05, life: 16, chars: "*+'.", colors: k.sparkles, z: fxZ})
		} else {
			dust(8, 0.3)
		}
	case evAmoebaGrow:
		fx.burst(3, 0.08, particle{x: x, y: y, life: 14, chars: "o..", colors: []gp.Color{k.amoeba.Lighter(0.4), k.amoeba}, z: fxZ, hit: hitEnd})
	case evSlime:
		fx.burst(8, 0.12, particle{x: x, y: y + 1, vy: 0.1, gravity: 0.02, life: 20, chars: "o,..", colors: []gp.Color{k.slime.Lighter(0.4), k.slime}, z: fxZ, hit: hitEnd})
	case evWallGrow:
		dust(6, 0.2)
	case evWon:
		fx.flash(x, y, 120, exitLight.add(lampLight), 28)
		fx.wave(x, y, 130, exitLight.add(lampLight), 2, 32)
		for _, colors := range [][]gp.Color{k.sparkles, k.crumbs, {white, exitColor, exitColor.Darker(0.5)}, {white, lampColor, minerColor}} {
			fx.burst(24, 0.9, particle{x: x, y: y, vy: -0.1, gravity: 0.01, drag: 0.03, life: 40, chars: "@*o+*+.", colors: colors, z: fxZ})
		}
	}
}

// showPoints lets the points for a diamond move up.
func (v *caveView) showPoints(ctx gp.SceneObjectContext, e event) {
	x, y := v.sprite.cellPos(e.cell)
	img := gp.ImageFromPixels(gp.StyledString(fmt.Sprintf("+%d", e.n), readable(v.skin.c3.Lighter(0.3), v.skin.bg)))
	ctx.AddObject(gp.NewBubbleSprite(img, gp.BubbleOptions{
		DY:       func(gp.SceneObjectContext) float32 { return -0.1 },
		BgPx:     bgPx,
		Duration: time.Second,
	}, gp.SpriteOptions{X: x, Y: y - 1, Z: bubbleZ}))
}

// showExplosion lets the 9 cells around the center fly apart.
func (v *caveView) showExplosion(e event, x, y float32) {
	fx, colors, light := v.fx, fireColors, fireLight
	if e.kind == evDiamondExplosion {
		colors, light = v.skin.sparkles, toRGB(v.skin.c3).add(rgb{0.3, 0.3, 0.3})
	}
	fx.flash(x, y, 50, light.scale(1.3), 18)
	fx.wave(x, y, 40, light, 3, 20)
	fx.shake = max(fx.shake, 6)
	for dy := float32(-1); dy <= 1; dy++ {
		for dx := float32(-1); dx <= 1; dx++ {
			fx.burst(6, 0.35, particle{
				x: x + dx*cellW, y: y + dy*cellH, vx: dx * 0.35, vy: dy*0.2 - 0.05, gravity: 0.012, drag: 0.04, life: 34,
				chars: "#@*+..", colors: colors, z: fxZ,
			})
		}
	}
	if e.kind != evPlayerDied {
		return
	}
	fx.shake = 12
	fx.wave(x, y, 80, bloodLight, 4, 28)
	fx.burst(30, 0.6, particle{x: x, y: y, drag: 0.05, life: 40, chars: "@*o+..", colors: []gp.Color{white, minerColor, minerColor.Darker(0.7)}, z: fxZ})
	for dy, row := range soulArt { // The soul goes up.
		for dx, ch := range row {
			if ch != ' ' {
				fx.add(particle{
					x: x - cellW/2 + float32(dx) + 0.5, y: y - cellH/2 + float32(dy), vy: -0.12, life: 60,
					chars: string(ch), colors: []gp.Color{white, gp.ColorFromRGB(0xb0d8ff), gp.ColorFromRGB(0x203850)}, z: fxZ,
				})
			}
		}
	}
}

// showAmoebaEnd covers the amoeba with sparks when it turns into boulders or diamonds.
func (v *caveView) showAmoebaEnd(isEnclosed bool) {
	k, n := v.skin, 0
	colors := k.crumbs
	if isEnclosed {
		colors = k.sparkles
	}
	for i, e := range v.world.cells {
		if e != elAmoeba || !v.isNear(i) || n == maxPuffs && chance(0.8) {
			continue
		}
		if n++; n > 2*maxPuffs {
			return
		}
		x, y := v.center(i)
		v.fx.burst(4, 0.15, particle{x: x, y: y, life: 26, chars: "*o+.", colors: colors, z: fxZ})
		if n%8 == 1 {
			v.fx.flash(x, y, 24, toRGB(colors[0]).scale(0.5), 18)
		}
	}
}

// animate adds the effects that don't need an event. With hasStars, stars twinkle in the empty cells.
func (v *caveView) animate(hasStars bool) {
	fx, w, k := v.fx, v.world, v.skin
	for i, e := range w.cells {
		if e == elDirt || e == elWall || e == elSteel || e == elSpace && !hasStars || !v.isNear(i) || v.sprite.isCovered(i) {
			continue
		}
		x, y := v.center(i)
		x, y = x+random(-2, 2), y+random(-1, 1)
		switch {
		case e == elSpace && chance(0.02):
			fx.sparkle(x, y, []gp.Color{white, lampColor, k.c3}, fxZ)
		case e == elDiamond && chance(0.003):
			fx.sparkle(x, y, k.sparkles, fxZ)
		case e == elAmoeba && chance(0.002):
			fx.add(particle{x: x, y: y, vy: -0.05, life: 20, chars: ".oO*", colors: []gp.Color{k.amoeba.Lighter(0.3)}, z: fxZ})
		case e == elMagicWall && w.magic == magicActive && chance(0.06):
			fx.sparkle(x, y, k.sparkles, fxZ)
		case e == elExitOpen && chance(0.4):
			fx.sparkle(x+random(-2, 2), y-random(0, 1), []gp.Color{white, exitColor, exitColor.Darker(0.5)}, fxZ)
		case (e == elInbox && w.hasStarted || e.isBirth()) && chance(0.8):
			fx.gather(2, 5, particle{x: x, y: y, life: 12, chars: ".+*", colors: []gp.Color{minerColor, lampColor, white}, z: fxZ})
		}
	}
	if w.isOpen && w.state == stateAlive && fx.tick%75 == 0 {
		for i, e := range w.cells {
			if e == elExitOpen {
				x, y := v.center(i)
				fx.wave(x, y, 36, exitLight.scale(0.7), 0, 30)
			}
		}
	}
}

// showBonus lets sparks fly while the time runs down.
func (v *caveView) showBonus() {
	x, y := v.center(v.world.player)
	v.fx.burst(2, 0.4, particle{x: x, y: y, vy: -0.2, gravity: 0.015, life: 30, chars: "*+*.", colors: []gp.Color{white, lampColor, exitColor}, z: fxZ})
}

// exitArrow returns the position in the frame and the characters that show where the open exit is. It
// returns false if the exit is closed or visible.
func (v *caveView) exitArrow(frame gp.Rect) (x, y int, text string, ok bool) {
	if !v.world.isOpen || v.world.state != stateAlive {
		return 0, 0, "", false
	}
	area := caveRect(frame)
	for i, e := range v.world.cells {
		if e != elExitOpen && e != elExitClosed {
			continue
		}
		cx, cy := v.sprite.cellPos(i)
		if area.Overlaps(gp.NewRect(cx, cy, gp.MustDim(cellW, cellH))) {
			return 0, 0, "", false
		}
		text = "vv"
		switch {
		case cx+cellW <= area.X:
			text = "<<"
		case cx > area.XMax():
			text = ">>"
		case cy+cellH <= area.Y:
			text = "^^"
		}
		return min(max(cx+1, area.X), area.XMax()-1), min(max(cy, area.Y), area.YMax()), text, true
	}
	return 0, 0, "", false
}
