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
		fx.Flash(x, y, 220, flashLight.Scale(0.8), 14)
		fx.Wave(x, y, 170, exitLight, 2, 40)
		fx.Burst(40, 0.6, particles.Particle{X: x, Y: y, Drag: 0.04, Life: 40, Chars: "*+*+.", Colors: []gp.Color{white, exitColor, exitColor.Darker(0.6)}, Z: fxZ})
		return
	case evTimeout:
		fx.Flash(x, y, 220, bloodLight, 24)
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
			fx.Add(particles.Particle{
				X: x + gp.RandFloat(-2.5, 2.5), Y: y + 0.8, VX: speed * gp.RandFloat(-1, 1), VY: gp.RandFloat(-0.1, 0), Drag: 0.08,
				Life: int(gp.RandFloat(8, 18)), Chars: ":..", Colors: k.crumbs[1:], Z: dustZ, Wall: particles.EndAtWall,
			})
		}
	}
	switch e.kind {
	case evBorn:
		fx.Flash(x, y, 40, lampLight.Scale(2), 16)
		fx.Wave(x, y, 34, lampLight.Scale(1.6), 1.5, 18)
		fx.Burst(40, 0.5, particles.Particle{X: x, Y: y, Drag: 0.05, Life: 34, Chars: "@*+*..", Colors: []gp.Color{white, lampColor, minerColor, k.c1}, Z: fxZ})
	case evDig:
		dx, dy := v.world.doing.dir.delta()
		fx.Burst(7, 0.18, particles.Particle{
			X: x, Y: y, VX: float32(-dx) * 0.2, VY: float32(-dy)*0.05 - 0.08, Gravity: 0.03, Life: 20,
			Chars: "::,..", Colors: k.crumbs, Z: dustZ, Wall: particles.BounceOffWall,
		})
	case evDiamond:
		fx.Flash(x, y, 24, shaders.ToRGB(k.c3).Scale(0.9), 12)
		fx.Wave(x, y, 14, shaders.ToRGB(k.c3).Scale(0.8), 0, 12)
		fx.Burst(22, 0.32, particles.Particle{X: x, Y: y, VY: -0.05, Gravity: 0.01, Drag: 0.04, Life: 28, Chars: "*+*+.", Colors: k.sparkles, Z: fxZ})
		v.showPoints(ctx, e)
	case evPush:
		dust(8, 0.3)
	case evBoulderLand:
		dust(4+2*min(e.n, 6), 0.3+0.05*float32(min(e.n, 6)))
		if e.n >= hardLanding {
			fx.Shake(min(e.n, 7))
		}
	case evDiamondLand:
		for range 2 {
			fx.Sparkle(x+gp.RandFloat(-2, 2), y+gp.RandFloat(-1, 1), k.sparkles, fxZ)
		}
	case evExplosion, evDiamondExplosion, evPlayerDied:
		v.showExplosion(e, x, y)
	case evMagicStart:
		fx.Flash(x, y, 50, shaders.ToRGB(k.c3), 20)
		fx.Wave(x, y, 60, shaders.ToRGB(k.c3).Scale(0.8), 2, 26)
	case evMagic:
		if e.n == 1 {
			fx.Flash(x, y+cellH, 16, flashLight, 8)
			fx.Burst(12, 0.2, particles.Particle{X: x, Y: y + cellH, VY: 0.05, Life: 16, Chars: "*+'.", Colors: k.sparkles, Z: fxZ})
		} else {
			dust(8, 0.3)
		}
	case evAmoebaGrow:
		fx.Burst(3, 0.08, particles.Particle{X: x, Y: y, Life: 14, Chars: "o..", Colors: []gp.Color{k.amoeba.Lighter(0.4), k.amoeba}, Z: fxZ, Wall: particles.EndAtWall})
	case evSlime:
		fx.Burst(8, 0.12, particles.Particle{X: x, Y: y + 1, VY: 0.1, Gravity: 0.02, Life: 20, Chars: "o,..", Colors: []gp.Color{k.slime.Lighter(0.4), k.slime}, Z: fxZ, Wall: particles.EndAtWall})
	case evWallGrow:
		dust(6, 0.2)
	case evWon:
		fx.Flash(x, y, 120, exitLight.Add(lampLight), 28)
		fx.Wave(x, y, 130, exitLight.Add(lampLight), 2, 32)
		for _, colors := range [][]gp.Color{k.sparkles, k.crumbs, {white, exitColor, exitColor.Darker(0.5)}, {white, lampColor, minerColor}} {
			fx.Burst(24, 0.9, particles.Particle{X: x, Y: y, VY: -0.1, Gravity: 0.01, Drag: 0.03, Life: 40, Chars: "@*o+*+.", Colors: colors, Z: fxZ})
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
		colors, light = v.skin.sparkles, shaders.ToRGB(v.skin.c3).Add(shaders.RGB{R: 0.3, G: 0.3, B: 0.3})
	}
	fx.Flash(x, y, 50, light.Scale(1.3), 18)
	fx.Wave(x, y, 40, light, 3, 20)
	fx.Shake(6)
	for dy := float32(-1); dy <= 1; dy++ {
		for dx := float32(-1); dx <= 1; dx++ {
			fx.Burst(6, 0.35, particles.Particle{
				X: x + dx*cellW, Y: y + dy*cellH, VX: dx * 0.35, VY: dy*0.2 - 0.05, Gravity: 0.012, Drag: 0.04, Life: 34,
				Chars: "#@*+..", Colors: colors, Z: fxZ,
			})
		}
	}
	if e.kind != evPlayerDied {
		return
	}
	fx.Shake(12)
	fx.Wave(x, y, 80, bloodLight, 4, 28)
	fx.Burst(30, 0.6, particles.Particle{X: x, Y: y, Drag: 0.05, Life: 40, Chars: "@*o+..", Colors: []gp.Color{white, minerColor, minerColor.Darker(0.7)}, Z: fxZ})
	for dy, row := range soulArt { // The soul goes up.
		for dx, ch := range row {
			if ch != ' ' {
				fx.Add(particles.Particle{
					X: x - cellW/2 + float32(dx) + 0.5, Y: y - cellH/2 + float32(dy), VY: -0.12, Life: 60,
					Chars: string(ch), Colors: []gp.Color{white, gp.ColorFromRGB(0xb0d8ff), gp.ColorFromRGB(0x203850)}, Z: fxZ,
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
		v.fx.Burst(4, 0.15, particles.Particle{X: x, Y: y, Life: 26, Chars: "*o+.", Colors: colors, Z: fxZ})
		if n%8 == 1 {
			v.fx.Flash(x, y, 24, shaders.ToRGB(colors[0]).Scale(0.5), 18)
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
		x, y = x+gp.RandFloat(-2, 2), y+gp.RandFloat(-1, 1)
		switch {
		case e == elSpace && chance(0.02):
			fx.Sparkle(x, y, []gp.Color{white, lampColor, k.c3}, fxZ)
		case e == elDiamond && chance(0.003):
			fx.Sparkle(x, y, k.sparkles, fxZ)
		case e == elAmoeba && chance(0.002):
			fx.Add(particles.Particle{X: x, Y: y, VY: -0.05, Life: 20, Chars: ".oO*", Colors: []gp.Color{k.amoeba.Lighter(0.3)}, Z: fxZ})
		case e == elMagicWall && w.magic == magicActive && chance(0.06):
			fx.Sparkle(x, y, k.sparkles, fxZ)
		case e == elExitOpen && chance(0.4):
			fx.Sparkle(x+gp.RandFloat(-2, 2), y-gp.RandFloat(0, 1), []gp.Color{white, exitColor, exitColor.Darker(0.5)}, fxZ)
		case (e == elInbox && w.hasStarted || e.isBirth()) && chance(0.8):
			fx.Gather(2, 5, particles.Particle{X: x, Y: y, Life: 12, Chars: ".+*", Colors: []gp.Color{minerColor, lampColor, white}, Z: fxZ})
		}
	}
	if w.isOpen && w.state == stateAlive && fx.Tick()%75 == 0 {
		for i, e := range w.cells {
			if e == elExitOpen {
				x, y := v.center(i)
				fx.Wave(x, y, 36, exitLight.Scale(0.7), 0, 30)
			}
		}
	}
}

// showBonus lets sparks fly while the time runs down.
func (v *caveView) showBonus() {
	x, y := v.center(v.world.player)
	v.fx.Burst(2, 0.4, particles.Particle{X: x, Y: y, VY: -0.2, Gravity: 0.015, Life: 30, Chars: "*+*.", Colors: []gp.Color{white, lampColor, exitColor}, Z: fxZ})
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
