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

const (
	doorW       = 2 * cellW
	unlockTime  = 8         // Frames for which the lock flashes before the panels move.
	slideTime   = 22        // Frames in which the panels slide into the wall.
	signX       = doorW + 2 // Of the sign beside the open door.
	neonW       = 8         // Width of the sign in the place of the locked door.
	beamH       = 14        // Length of the light below the open door, in rows.
	beaconTicks = 90        // Frames between the waves of the open door.
)

var (
	neonSign = [cellH][neonW]rune{
		{'╭', ' ', 'E', 'X', 'I', 'T', ' ', '╮'},
		{'╰', 'L', 'O', 'C', 'K', 'E', 'D', '╯'},
	}
	openSign = [cellH]string{"  EXIT  ", " ◄◄◄◄◄◄ "}
)

var (
	portalColors = colorsOf(0x0c5028, 0x1c9848, 0x58e888)
	leftBlocks   = [...]rune{' ', '▏', '▎', '▍', '▌', '▋', '▊', '▉'} // By eighths of a column.

	panelFg   = shaders.RGB{R: 0.66, G: 0.70, B: 0.76}
	panelBg   = shaders.RGB{R: 0.27, G: 0.30, B: 0.35}
	frameBg   = shaders.RGB{R: 0.12, G: 0.13, B: 0.16}
	neonText  = shaders.RGB{R: 1.00, G: 0.42, B: 0.36}
	neonTube  = shaders.RGB{R: 0.95, G: 0.08, B: 0.10} // The frame.
	neonBg    = shaders.RGB{R: 0.20, G: 0.02, B: 0.03}
	exitColor = shaders.RGB{R: 0.35, G: 1.00, B: 0.50}
	glowColor = shaders.RGB{R: 0.92, G: 1.00, B: 0.94}
	neonLight = shaders.RGB{R: 1.10, G: 0.10, B: 0.09}
)

// doorGap returns how far the door is open, from 0 to 1. frames is the time since the last yam was taken,
// and 0 if the door is locked.
func doorGap(frames int) float32 {
	p := min(max(float32(frames-unlockTime)/slideTime, 0), 1)
	return p * p * (3 - 2*p)
}

// doorLook returns a character of the door after the last yam was taken: two steel panels with a lock,
// and a portal behind them. Before that, there is only the neon sign.
func doorLook(x, y, frames, tick int) (ch rune, fg, bg shaders.RGB) {
	t := tick / lightTicks
	// The portal, with an arrow that moves up.
	fx, fy, ft := float32(x), float32(y), float32(t)
	heat := 0.5 + 0.3*sin(fy*1.6+ft*0.5) + 0.2*sin(fx*1.3-ft*0.35)
	portal := shaders.ToRGB(shaders.Gradient(portalColors, heat))
	ch, fg, bg = []rune(" ▞▚ ")[x], portal.Mix(glowColor, 0.25), portal
	if t/2%3 == cellH-1-y {
		fg = glowColor
	}

	panel := (1 - doorGap(frames)) * doorW / 2 // Width of a panel.
	if x < doorW/2 {
		switch n := floor(min(max(panel-fx, 0), 1)*8 + 0.5); {
		case n == 0:
			return ch, fg, bg
		case n < 8:
			return leftBlocks[n], panelBg, portal
		}
	} else {
		switch n := floor(min(max(doorW-panel-fx, 0), 1)*8 + 0.5); {
		case n == 8:
			return ch, fg, bg
		case n > 0:
			return leftBlocks[n], portal, panelBg
		}
	}
	ch, fg = []rune("▏▐▌▕")[x], panelFg
	if x == 1 || x == 2 { // The lock.
		fg = lampColor(frames, 0, tick)
	}
	return ch, fg, panelBg.Scale(1.15 - 0.3*fy)
}

// lampColor returns the color of a lamp of the door. The lamps with a higher index are a bit later.
func lampColor(frames, i, tick int) shaders.RGB {
	t := tick / lightTicks
	switch {
	case frames <= unlockTime && frames/2%2 == 0:
		return glowColor
	case (t+i)%3 == 0:
		return glowColor
	default:
		return exitColor.Scale(0.7)
	}
}

// neonPower returns the brightness of the neon sign. It hums, and sometimes it stutters. t is in lightTicks.
func neonPower(t int) float32 {
	switch t % 90 {
	case 0, 1, 4:
		return 0.45
	default:
		return 0.94 + 0.06*sin(float32(t)*0.8)
	}
}

// drawDoor draws the neon sign while the door is locked. Then it draws the door, its lamps and the other
// sign. The lamps and that sign are only on solid walls.
func (s *fieldShader) drawDoor(c *gp.Canvas, dim float32) {
	w, tick := s.scene.world, s.scene.fx.Tick()
	if w.doorX < 0 {
		return
	}
	left := w.doorX * cellW
	draw := func(x, y int, ch rune, fg, bg shaders.RGB) {
		cx, cy := s.scene.fieldX+left+x, s.scene.fieldY+y
		if !c.Rect().Contains(cx, cy) {
			return
		}
		zpx := c.ZPixel(cx, cy)
		switch {
		case zpx.Z == dialogZ:
			return
		case zpx.Z > 0: // Something is in front of the door. It needs a dark background.
			zpx.Px = zpx.Px.WithBg(bg.Scale(0.55 * dim).Color())
		default:
			zpx.Px = shaders.Shade(zpx.Px.WithChar(ch), fg.Scale(dim), bg.Scale(dim))
		}
		c.DrawPixel(zpx.Px, cx, cy, zpx.Z)
	}
	if s.doorFrames == 0 {
		x0 := min(max((doorW-neonW)/2, -left), fieldW-neonW-left) // The door is in the center, if there is room.
		power := neonPower(tick / lightTicks)
		for y, line := range neonSign {
			for i, ch := range line {
				fg := neonText
				if i == 0 || i == neonW-1 {
					fg = neonTube
				}
				draw(x0+i, y, ch, fg.Scale(power), neonBg.Scale(power))
			}
		}
		return
	}
	isSolid := func(x int) bool {
		x += left
		return x >= 0 && x < fieldW && w.cells[x/cellW][0] == cellSolid
	}

	hasSign := isSolid(signX) && isSolid(signX+len(openSign[0])-1)
	for y := range cellH {
		for x := range doorW {
			ch, fg, bg := doorLook(x, y, s.doorFrames, tick)
			draw(x, y, ch, fg, bg)
		}
		for _, x := range []int{-1, doorW} {
			if isSolid(x) {
				draw(x, y, '●', lampColor(s.doorFrames, y, tick), frameBg)
			}
		}
		if !hasSign {
			continue
		}
		for i, ch := range []rune(openSign[y]) {
			fg := lampColor(s.doorFrames, i, tick)
			if y == 0 { // Only the arrows run.
				fg = exitColor
			}
			draw(signX+i, y, ch, fg, frameBg)
		}
	}
}

// addDoorLight adds the light of the neon sign or the door. When the door is open, a beam falls into the
// cave. tick is in lightTicks.
func (s *fieldShader) addDoorLight(tick int) {
	w, m := s.scene.world, &s.light
	if w.doorX < 0 {
		return
	}
	center := float32(w.doorX*cellW) + doorW/2
	if s.doorFrames == 0 {
		m.Add(center, 1, 16, neonLight.Scale(neonPower(tick)))
		return
	}
	gap := doorGap(s.doorFrames)
	m.Add(center, 1, 22, doorLight.Scale((0.3+0.7*gap)*(0.85+0.15*sin(float32(tick)*0.5))))
	for x := range m.Area().Width() {
		for y := cellH; y < cellH+beamH && !w.cells[x/cellW][y/cellH].is(isWall); y++ {
			depth := float32(y - cellH)
			pos := (float32(x) + 0.5 - center) / (doorW/2 + 0.6*depth) // From -1 to 1 in the beam.
			if edge := 1 - pos*pos; edge > 0 {
				rays := 0.8 + 0.2*sin(pos*7+float32(tick)*0.15)
				m.AddAt(x, y, doorLight.Scale(3*gap*edge*rays*(1-depth/beamH)))
			}
		}
	}
}
