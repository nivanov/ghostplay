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

// The light of the things in the cave.
var (
	ambientLight = shaders.RGB{R: 0.60, G: 0.60, B: 0.68}
	lampLight    = shaders.RGB{R: 0.50, G: 0.44, B: 0.32} // Of the player.
	lavaLight    = shaders.RGB{R: 1.00, G: 0.36, B: 0.06}
	yamLight     = shaders.RGB{R: 0.42, G: 0.34, B: 0.06}
	guardLight   = shaders.RGB{R: 0.34, G: 0.10, B: 0.34}
	thiefLight   = shaders.RGB{R: 0.20, G: 0.14, B: 0.44} // Of a guard with a yam.
	doorLight    = shaders.RGB{R: 0.12, G: 0.80, B: 0.24}
	shotLight    = shaders.RGB{R: 0.90, G: 0.75, B: 0.40}
	bloodLight   = shaders.RGB{R: 1.10, G: 0.20, B: 0.12}
)

const maxLight = 1.35

// lightOfGuard returns the light of a guard, which has the color of the guard.
func lightOfGuard(hasYam bool) shaders.RGB {
	if hasYam {
		return thiefLight
	}
	return guardLight
}

// lightTicks is how often lights flicker, in frames.
const lightTicks = 3

// caveColor returns the color of the wall behind everything. It is so dark that the game stays easy to
// read. Lights in front of it make it brighter, but warm ones don't change its color, see [wallLight].
// glow is how much of the light is added to the wall in the color of the light. y is in half rows, because
// a character shows 2 dots of the wall.
func caveColor(x, y int, tint, ambient, light shaders.RGB, glow float32) shaders.RGB {
	if gp.Uses8BitColors() { // They have no such dark colors.
		return shaders.RGB{}
	}
	n := 0.35 + 0.95*shaders.Noise(float32(x)*0.13, float32(y)*0.15) + 0.35*shaders.Noise(float32(x)*0.45, float32(y)*0.6) + 0.15*shaders.Hash(x, y)
	extra := wallLight(shaders.RGB{R: max(light.R-ambient.R, 0), G: max(light.G-ambient.G, 0), B: max(light.B-ambient.B, 0)})
	light = ambient.Add(extra)
	light = shaders.RGB{R: min(light.R, maxLight), G: min(light.G, maxLight), B: min(light.B, maxLight)}
	return tint.Mul(light).Add(extra.Scale(glow)).Scale(n)
}

// wallLight returns the light that the wall of the cave gets from light. The warmer it is, the closer it
// gets to gray. Otherwise the wall around lava would be orange too, and hard to tell from the lava.
func wallLight(light shaders.RGB) shaders.RGB {
	if light.R <= light.B {
		return light
	}
	gray := (light.R + light.G + light.B) / 3
	return light.Mix(shaders.RGB{R: gray, G: gray, B: gray}, 1-light.B/light.R)
}

// caveTints are the colors of the caves. None is close to the orange and red of lava.
var caveTints = []gp.Color{
	gp.ColorFromRGB(0x101a34), // Blue.
	gp.ColorFromRGB(0x340c20), // Bordeaux.
	gp.ColorFromRGB(0x0c2814), // Green.
	gp.ColorFromRGB(0x1c1238), // Indigo.
	gp.ColorFromRGB(0x0a282c), // Teal.
}

// caveTint returns the color of the cave in a level. The level is from 1.
func caveTint(level int) shaders.RGB { return shaders.ToRGB(caveTints[(level-1)%len(caveTints)]) }

// rimColors are the colors of the upper edges of stones in the caves of caveTints.
var rimColors = []gp.Color{
	gp.ColorFromRGB(0x88a4d0), // Frost.
	gp.ColorFromRGB(0xc88ca4), // Rose quartz.
	gp.ColorFromRGB(0x74a850), // Moss.
	gp.ColorFromRGB(0xa08cd0), // Amethyst.
	gp.ColorFromRGB(0x64b0a4), // Verdigris.
}

// rimColor returns the color of the upper edge of stones in a level. The level is from 1.
func rimColor(level int) shaders.RGB { return shaders.ToRGB(rimColors[(level-1)%len(rimColors)]) }

var lavaColors = []gp.Color{
	gp.ColorFromRGB(0x5a0c00),
	gp.ColorFromRGB(0xb82800),
	gp.ColorFromRGB(0xe85800),
	gp.ColorFromRGB(0xffa010),
}

// lavaColor returns the color of a dot of lava. y is in rows. depth is 0 at the surface and 1 deep down.
func lavaColor(x int, y float32, tick int, depth float32) shaders.RGB {
	fx, t := float32(x), float32(tick/lightTicks*lightTicks)
	heat := 0.52 + 0.2*sin(fx*0.21+t*0.05+2*sin(y*0.6-t*0.03)) + 0.16*sin(fx*0.47-t*0.08+y) + 0.12*sin(t*0.1+fx*0.09)
	// Crusts that drift to the right.
	heat += 0.5 * (shaders.Noise(fx*0.3-t*0.035, y*0.9+t*0.01) - 0.5)
	return shaders.ToRGB(shaders.Gradient(lavaColors, heat-0.5*depth))
}

// hotColor returns the color of something that glows like lava.
func hotColor(x, y, tick int, depth float32) shaders.RGB {
	return lavaColor(x, float32(y), tick, depth).Mix(shaders.RGB{R: 1, G: 0.95, B: 0.35}, 0.5)
}

// lavaPixel returns a character that is full of lava, with 2 dots. depth is the one at its top, in rows,
// and deep is the depth at which the lava is the darkest.
func lavaPixel(x, y, tick int, depth, deep float32) gp.Pixel {
	dot := func(part float32) gp.Color {
		d := depth + part
		return lavaColor(x, float32(y)+part, tick, min(d/deep, 1)).Add(surfaceGlow(d)).Color()
	}
	return gp.NewPixelBg('▀', dot(0), dot(0.5))
}

// addGlow adds the light of a sea of lava that starts in row top.
func addGlow(m *shaders.LightMap, top, tick int, power float32) {
	t := float32(tick / lightTicks * lightTicks)
	for x := range m.Area().Width() {
		wobble := 1 + 0.15*sin(float32(x)*0.13+t*0.07) + 0.1*sin(float32(x)*0.31-t*0.05)
		for y := range min(m.Area().Height(), top+1) {
			d := float32(top-y) / 14
			m.AddAt(x, y, lavaLight.Scale(power*wobble/(1+6*d*d)))
		}
	}
}

// fieldShader lights the field: the lava, the yams, the actors and the door shine on the walls
// around them. It also draws the door.
type fieldShader struct {
	scene *playScene
	light shaders.LightMap
	dark  float32 // From 0 to 1 while the game is paused.

	doorFrames int // Frames since the door started to open, or 0.
}

// Render implements [gp.Shader].
func (s *fieldShader) Render(ctx gp.SceneObjectContext, _ gp.Rect, _ bool) {
	sc := s.scene
	if !sc.field.IsVisible() {
		return
	}
	if sc.paused {
		s.dark = min(s.dark+0.15, 1)
	} else {
		s.dark = max(s.dark-0.15, 0)
	}
	if sc.world.doorOpen {
		s.doorFrames++
	} else {
		s.doorFrames = 0
	}
	s.addLights()
	c, w, tick := ctx.Canvas(), sc.world, sc.fx.Tick()
	tint, dim := caveTint(sc.number), 1-0.65*s.dark
	area := gp.NewRect(sc.fieldX, sc.fieldY, gp.MustDim(fieldW, fieldH))
	for cx, cy := range area.Intersect(c.Rect()).Points() {
		zpx := c.ZPixel(cx, cy)
		if zpx.Z == dialogZ {
			continue
		}
		x, y := cx-area.X, cy-area.Y
		mapX, mapY := x/cellW, y/cellH
		cl := w.cells[mapX][mapY]
		light := s.light.At(x, y)
		cave := func(half int) shaders.RGB {
			bg := caveColor(x, 2*y+half, tint, ambientLight, s.light.At(x, y), 0.10)
			return bg.Scale(caveShade(w, x, 2*y+half))
		}
		light = shaders.RGB{R: min(light.R, maxLight), G: min(light.G, maxLight), B: min(light.B, maxLight)}
		fg, bg := shaders.ToRGB(zpx.Px.Fg), shaders.BgOf(zpx.Px)
		lit := fg.Mul(light)
		isActor := zpx.Z == guardZ || zpx.Z == playerZ
		isFront := zpx.Z > 0 // The z-index is below 0 where nothing was drawn.
		switch {
		case cl.is(isWall):
			lit, bg = lit.Scale(wallGain), bg.Mul(light).Scale(wallGain)
		case isActor && bg != (shaders.RGB{}): // A part of the actor.
		case cl.is(isLava):
			fill, depth := lavaFill(w, x, y, tick), float32(0)
			if mapY > 0 && w.cells[mapX][mapY-1].is(isLava) {
				depth = 1.5 + float32(y%cellH)
			} else {
				depth = max(float32(fill)/8-1, 0)
			}
			lava := lavaPixel(x, y, tick, depth, lavaDeep)
			switch {
			case fill >= 8:
				lit, bg = shaders.ToRGB(lava.Fg), shaders.BgOf(lava)
				if !isFront {
					zpx.Px = lava
				}
			case isFront: // Something is in front of the surface, so there is only one color for the row.
				if bg = shaders.BgOf(lava); fill < 4 {
					bg = cave(1)
				}
			case fill > 0:
				zpx.Px = zpx.Px.WithChar(lowerBlocks[fill-1])
				lit, bg = shaders.ToRGB(lava.Fg), cave(0)
			default:
				zpx.Px = zpx.Px.WithChar('▀')
				lit, bg = cave(0), cave(1)
			}
		default:
			bg = cave(1)
			switch {
			case !isFront && zpx.Px.Char == ' ' && !gp.Uses8BitColors():
				zpx.Px = zpx.Px.WithChar('▀')
				lit = cave(0)
			case cl == cellYam:
				lit = lit.Scale(1.05 + 0.1*sin(float32(tick/lightTicks)*0.4+6*shaders.Hash(mapX, mapY)))
				if (tick+int(100*shaders.Hash(mapX, mapY))+x%cellW*3)%100 < 5 { // A glint from left to right.
					lit = shaders.RGB{R: 1, G: 1, B: 1}
				}
			}
		}
		if !isFront {
			fg = lit
		} // Everything above the cells shines by itself.
		c.DrawPixel(shaders.Shade(zpx.Px, fg.Scale(dim), bg.Scale(dim)), cx, cy, zpx.Z)
	}
	s.drawDoor(c, dim)
	s.drawLabels(c, dim)
}

// drawLabels draws the labels of the effects. They fade into what is behind them, so they are drawn when
// that has its light.
func (s *fieldShader) drawLabels(c *gp.Canvas, dim float32) {
	area := s.scene.fx.area.Intersect(c.Rect())
	for _, l := range s.scene.fx.labels {
		part := float32(l.age) / labelTime
		y := s.scene.fieldY + l.y - l.age/10
		for i, ch := range l.text {
			x := s.scene.fieldX + l.x + i
			if !area.Contains(x, y) {
				continue
			}
			zpx := c.ZPixel(x, y)
			if zpx.Z == dialogZ {
				continue
			}
			bg := shaders.BgOf(zpx.Px)
			if zpx.Px.Char == '▀' { // Both dots.
				bg = bg.Mix(shaders.ToRGB(zpx.Px.Fg), 0.5)
			}
			fg := shaders.ToRGB(yamPx.Fg).Scale(dim).Mix(bg, part*part)
			c.DrawPixel(gp.NewPixelBg(ch, fg.Color(), bg.Color()), x, y, bubbleZ)
		}
	}
}

// The height of lava in the columns at an open side, in eighths of a row, from the side inwards.
var lavaSlope = [cellW]int{6, 12}

// poolHeight returns the height of the lava in a cell without open sides, in eighths of a row. The
// surface is in the upper row.
func poolHeight(x, tick int) int {
	return 8*(cellH-1) + floor(8*(0.55+0.26*lavaWave(x, tick))+0.5) // The last part is from 1 to 8.
}

// lavaFill returns how much lava is in and below a character of a lava cell, in eighths of a row from
// the bottom of the character. From 8 on, the character is full. The surface has waves in the upper row
// of the cell and slopes down to open sides.
func lavaFill(w *world, x, y, tick int) int {
	mapX, mapY, below := x/cellW, y/cellH, 8*(cellH-1-y%cellH)
	if mapY > 0 && w.cells[mapX][mapY-1].is(isLava) {
		return 8*cellH - below
	}
	height := poolHeight(x, tick)
	isOpen := func(x int) bool {
		return x >= 0 && x < mapW && !w.cells[x][mapY].is(isLava|holdsActor)
	}
	if isOpen(mapX - 1) {
		height = min(height, lavaSlope[x%cellW])
	}
	if isOpen(mapX + 1) {
		height = min(height, lavaSlope[cellW-1-x%cellW])
	}
	return max(height-below, 0)
}

const (
	wallGain = 1.05 // Walls are a bit brighter than their light, so that they stand out from the cave.
	lavaDeep = 5    // Depth in rows at which lava is the darkest.
)

// caveShade returns the brightness of a dot of the cave. Walls and floors throw a shadow on it. y is in
// half rows.
func caveShade(w *world, x, y int) float32 {
	const dots = 2 * cellH // Of a cell.
	mapX, mapY, row := x/cellW, y/dots, y%dots
	isWallAt := func(x, y int) bool { return x >= 0 && x < mapW && y >= 0 && w.cells[x][y].is(isWall) }
	shade, below := float32(1), dots // Dots below a wall or a floor.
	switch {
	case w.cells[mapX][mapY] == cellFloor:
		below = row - 1
	case isWallAt(mapX, mapY-1):
		below = row
	}
	switch below {
	case 0:
		shade = 0.4
	case 1:
		shade = 0.65
	case 2:
		shade = 0.85
	}
	if x%cellW == 0 && isWallAt(mapX-1, mapY) || x%cellW == cellW-1 && isWallAt(mapX+1, mapY) {
		shade *= 0.7
	}
	return shade
}

// addLights calculates the light in the field.
func (s *fieldShader) addLights() {
	sc := s.scene
	w, m, tick := sc.world, &s.light, sc.fx.Tick()/lightTicks
	m.Reset(gp.NewRect(0, 0, gp.MustDim(fieldW, fieldH)), ambientLight)
	center := func(x, y int) (float32, float32) { return float32(x*cellW) + 1, float32(y*cellH) + 1 }
	for x := range mapW {
		for y := range mapH {
			switch cl := w.cells[x][y]; {
			case cl.is(isLava) && y > 0 && !w.cells[x][y-1].is(isLava):
				cx, cy := center(x, y)
				m.Add(cx, cy, 13, lavaLight.Scale(0.17*(0.75+0.5*shaders.Noise(float32(x)*0.4, float32(tick)*0.25))))
			case cl == cellYam:
				cx, cy := center(x, y)
				m.Add(cx, cy+0.5, 6, yamLight)
			}
		}
	}
	s.addDoorLight(tick)
	for i := range w.guards {
		if g := &w.guards[i]; g.reborn == 0 {
			m.Add(float32(g.px)+2, float32(g.py)+1, 9, lightOfGuard(g.hasYam))
		}
	}
	if p := &w.player; !sc.field.hidePlayer {
		m.Add(float32(p.px)+2, float32(p.py)+1, 24, lampLight)
	}
	for _, b := range w.bullets {
		if b.dir != dirNone {
			cx, cy := center(b.x, b.y)
			m.Add(cx, cy, 9, shotLight.Scale(0.6))
		}
	}
	sc.fx.addFlashes(m)
}
