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

// The colors are fixed, so that the player always recognizes a brick.
var (
	brickPx    = gp.NewPixelBg('▁', gp.ColorFromRGB(0x3c100e), gp.ColorFromRGB(0xa83e30)) // The mortar and the brick.
	dimBrickPx = gp.NewPixelBg('▁', gp.ColorFromRGB(0x200808), gp.ColorFromRGB(0x5a221a))
	risingPx   = gp.NewPixel(' ', gp.ColorFromRGB(0x8a3428)) // A brick that grows in a hole.
	hitPx      = gp.NewPixel(' ', gp.ColorFromRGB(0xffc890)) // A brick that was just hit.
	stonePx    = gp.NewPixelBg('▀', gp.ColorFromRGB(0x747a8c), gp.ColorFromRGB(0x747a8c))
	floorPx    = gp.NewPixel('▀', gp.ColorFromRGB(0xd8975a))
	ladderPx   = gp.NewPixel(' ', gp.ColorFromRGB(0xf4f4f8))
	rungPx     = gp.NewPixel(' ', gp.ColorFromRGB(0x8c90a0))
	ladderRPx  = gp.NewPixel(' ', gp.ColorFromRGB(0xa8acb8)) // The right rail, away from the light.
	yamPx      = gp.NewPixel(' ', gp.ColorFromRGB(0xffff40))
	yamCountPx = gp.NewPixel(' ', gp.ColorFromRGB(0x60b0ff)) // The number of yams on the status line.
	openDoorPx = gp.NewPixel(' ', gp.ColorFromRGB(0x40ff60))
	playerPx   = gp.NewPixel(' ', gp.ColorFromRGB(0xffffff))
	labelPx    = gp.NewPixel(' ', gp.ColorFromRGB(0xa8a8a8))
	bulletPx   = gp.NewPixel('▂', gp.ColorFromRGB(0xff4030)) // The red tip. The trail behind it is made of particles.
)

// The colors of particles, from the first to the last one in their life.
var (
	emberColors  = colorsOf(0xfff8a0, 0xffb020, 0xf05000, 0x601000)
	goldColors   = colorsOf(0xffffff, 0xffff40, 0xe0a000, 0x403000)
	dustColors   = colorsOf(0xb0a090, 0x706050, 0x201c18)
	debrisColors = colorsOf(0xffc090, 0xe8806a, 0x8a3020, 0x2c0a08)
	shotColors   = colorsOf(0xffffff, 0xffd060, 0x603000)
	guardColors  = colorsOf(0xffffff, 0xff80ff, 0xa030c0, 0x200828)
	playerColors = colorsOf(0xffffff, 0xff6050, 0x900000, 0x200000)
	soulColors   = colorsOf(0xffffff, 0xa0d8ff, 0x4070b0, 0x081020)
	doorColors   = colorsOf(0xe0ffe0, 0x40ff60, 0x108030, 0x001808)
	windColors   = colorsOf(0x90a0b0, 0x303840)
)

func colorsOf(rgbs ...int) []gp.Color {
	colors := make([]gp.Color, len(rgbs))
	for i, c := range rgbs {
		colors[i] = gp.ColorFromRGB(c)
	}
	return colors
}

// art is a picture of an actor or a yam, 2 rows high. All glyphs are parts of a block, so a character has
// 2 colors: that of the glyph and that behind it. fg and bg have a key of [artColors] for each character.
// Spaces in glyphs are transparent, and so is a '.' in bg.
type art struct {
	glyphs, fg, bg [cellH]string
	look           direction // Where the actor looks.
}

// artColors are the colors for the keys of an [art].
type artColors map[byte]gp.Color

// Keys: h helmet, l lamp on it, d hair, f face, s arms or the head of a guard, b body, g gun, e eyes, v leaf,
// y and o yam.
var (
	playerLook = artColors{
		'h': gp.ColorFromRGB(0xffc828), 'l': gp.ColorFromRGB(0xfffbe0), 'd': gp.ColorFromRGB(0x9a5c34),
		'f': gp.ColorFromRGB(0xffdcb8), 's': gp.ColorFromRGB(0x5cc8ff), 'b': gp.ColorFromRGB(0x5cc8ff), 'g': gp.ColorFromRGB(0xe0e4ec),
	}
	guardLook = artColors{'s': gp.ColorFromRGB(0xff80f4), 'b': gp.ColorFromRGB(0xd048cc), 'e': gp.ColorFromRGB(0xffffff)}
	thiefLook = artColors{'s': gp.ColorFromRGB(0xa488ff), 'b': gp.ColorFromRGB(0x7450e8), 'e': gp.ColorFromRGB(0xffffff)} // A guard with a yam.
	yamLook   = artColors{
		'v': gp.ColorFromRGB(0x58d848), 'y': gp.ColorFromRGB(0xfff060), 'o': gp.ColorFromRGB(0xf8b428),
	}
)

// soulLook returns the colors of a ghost.
func soulLook(c gp.Color) artColors {
	dark := c.Darker(0.35)
	return artColors{'h': c, 'l': c, 'd': dark, 'f': dark, 's': c, 'b': c, 'g': c}
}

var yamArt = art{glyphs: [cellH]string{" ▖", "▟▛"}, fg: [cellH]string{"vv", "yo"}, bg: [cellH]string{"..", ".."}}

const (
	hitTicks   = 2 // For each of the 2 pictures of a brick that was just hit.
	rebornLast = 2 // For this long at the end, a guard that is reborn has a body.
	dimTicks   = closingTicks / 3
)

// actorArtOf returns a picture of the player. The head is always in the 2 columns in the center. arms is
// what is beside it, and body is the lower row.
func actorArtOf(look direction, arms [2]string, body string) art {
	a := art{look: look}
	a.glyphs = [cellH]string{arms[0] + "▀▀" + arms[1], body}
	a.fg, a.bg = [cellH]string{"shhs", "bbbb"}, [cellH]string{".df.", "...."}
	switch look {
	case dirRight: // The lamp is where an arm would be.
		if arms[1] == " " {
			a.glyphs[0], a.fg[0] = arms[0]+"▀▀▘", "shhl"
		}
	case dirLeft:
		a.bg[0] = ".fd."
		if arms[0] == " " {
			a.glyphs[0], a.fg[0] = "▝▀▀"+arms[1], "lhhs"
		}
	case dirUp: // From behind.
		a.bg[0] = ".dd."
	case dirDown:
		a.bg[0] = ".ff."
	}
	return a
}

// withGun returns the picture with a gun in place of the arms.
func (a art) withGun() art {
	a.fg[0] = "g" + a.fg[0][1:3] + "g"
	return a
}

// The shapes of the actors have two frames.
var (
	noArms        = [2]string{" ", " "}
	runRightArt   = [2]art{actorArtOf(dirRight, noArms, "▗▛▜▖"), actorArtOf(dirRight, noArms, " ▜▛▘")}
	runLeftArt    = [2]art{actorArtOf(dirLeft, noArms, "▗▛▜▖"), actorArtOf(dirLeft, noArms, "▝▜▛ ")}
	standRightArt = actorArtOf(dirRight, noArms, " ▛▜ ")
	standLeftArt  = actorArtOf(dirLeft, noArms, " ▛▜ ")
	climbArt      = [2]art{
		actorArtOf(dirUp, [2]string{"▐", " "}, " ▛▀▘"), actorArtOf(dirUp, [2]string{" ", "▌"}, "▝▀▜ "),
	}
	fallArt       = actorArtOf(dirDown, [2]string{"▐", "▌"}, " ▛▜ ")
	shootRightArt = actorArtOf(dirRight, [2]string{" ", "▂"}, " ▛▜▘").withGun()
	shootLeftArt  = actorArtOf(dirLeft, [2]string{"▂", " "}, "▝▛▜ ").withGun()
	rebornArt     = [...]art{
		{glyphs: [cellH]string{"    ", " ▄▄ "}, fg: [cellH]string{"ssss", "bbbb"}, bg: [cellH]string{"....", "...."}},
		{glyphs: [cellH]string{" ▄▄ ", " ██ "}, fg: [cellH]string{"ssss", "bbbb"}, bg: [cellH]string{"....", "...."}},
	}
)

// actorArt returns the shape of an actor in the given pose. The frame depends on the position, so that
// an actor that stands still doesn't animate.
func actorArt(a *actor, p pose) art {
	frame := (a.px/2 + a.py/2) % 2
	dir := a.dir
	if p == poseStand {
		frame, dir = 1, a.last
	}
	switch {
	case p == poseFall:
		return fallArt
	case p == poseShoot && a.last == dirLeft:
		return shootLeftArt
	case p == poseShoot:
		return shootRightArt
	case dir == dirUp || dir == dirDown:
		return climbArt[frame]
	case p == poseStand && dir == dirLeft:
		return standLeftArt
	case p == poseStand:
		return standRightArt
	case dir == dirLeft:
		return runLeftArt[frame]
	default:
		return runRightArt[frame]
	}
}

// drawArt draws a with the given colors.
func drawArt(c *gp.Canvas, a art, colors artColors, x, y, z int) {
	for dy, row := range a.glyphs {
		for dx, ch := range []rune(row) {
			if ch == ' ' {
				continue
			}
			px := gp.NewPixel(ch, colors[a.fg[dy][dx]])
			if key := a.bg[dy][dx]; key != '.' {
				px = px.WithBg(colors[key])
			}
			c.DrawPixel(px, x+dx, y+dy, z)
		}
	}
}

// drawGuard draws a guard, which has the shapes of the player with another head: two eyes that look to
// where it goes. A guard with a yam has another color and the yam on its back.
func drawGuard(c *gp.Canvas, a art, hasYam bool, x, y, z int) {
	colors := guardLook
	if hasYam {
		colors = thiefLook
	}
	eyes, yamX := "▖▗", actorW-1
	switch a.look {
	case dirLeft:
		eyes = "▖▖"
	case dirRight:
		eyes, yamX = "▗▗", 0
	}
	row := " " + eyes + " "                   // Without the lamp and the gun of the player.
	if a.look == dirUp || a.look == dirDown { // With the arms.
		runes := []rune(a.glyphs[0])
		row = string(runes[0]) + eyes + string(runes[actorW-1])
	}
	a.glyphs[0] = row
	a.fg[0], a.bg[0] = "sees", ".ss."
	drawArt(c, a, colors, x, y, z)
	if hasYam {
		c.DrawPixel(yamPx.WithChar('▄'), x+yamX, y, z)
	}
}

// drawLadder draws one half of a ladder. It looks three-dimensional, because the left rail, the right rail
// and the rungs have different shades.
func drawLadder(c *gp.Canvas, half cell, x, y, z int) {
	px := [cellW]gp.Pixel{ladderPx.WithChar('▐'), rungPx.WithChar('▂')}
	if half == cellLadderR {
		px = [cellW]gp.Pixel{rungPx.WithChar('▂'), ladderRPx.WithChar('▌')}
	}
	for dy := range cellH {
		for dx := range cellW {
			c.DrawPixel(px[dx], x+dx, y+dy, z)
		}
	}
}

// edges are the sides on which a wall ends.
type edges struct{ top, bottom, left, right bool }

// drawWall draws a brick or a solid cell. (x0, y0) is its position in the field, on which the pattern
// depends. rim is the color of the upper edge of stones.
func drawWall(c *gp.Canvas, cl cell, x0, y0 int, e edges, rim shaders.RGB, x, y, z int) {
	for dy := range cellH {
		for dx := range cellW {
			px := stonePixel(x0+dx, y0+dy, dy, e.top, e.bottom, rim)
			if cl == cellBrick {
				px = brickPixel(brickPx, x0+dx, y0+dy)
				if e.top && dy == 0 {
					px = px.WithLighterBg(0.18)
				}
			}
			switch {
			case e.left && dx == 0:
				px = px.WithLighterBg(0.08).WithLighterFg(0.08)
			case e.right && dx == cellW-1:
				px = px.WithDarkerBg(0.22).WithDarkerFg(0.22)
			}
			c.DrawPixel(px, x+dx, y+dy, z)
		}
	}
}

// brickPixel returns a character of a brick wall. Each row is a course of bricks that are 2 characters
// wide, and no two bricks look the same.
func brickPixel(px gp.Pixel, x, y int) gp.Pixel {
	pos := x + y%2
	shade := 0.82 + 0.26*shaders.Hash(pos/2, y)
	if pos%2 == 1 { // The joint to the next brick.
		shade *= 0.8
	}
	return px.WithBg(shaders.BgOf(px).Scale(shade).Color())
}

// Size of the blocks of a solid wall in dots. Each row of them is moved by half a block.
const (
	blockW = 6
	blockH = 2 * cellH
)

// stonePixel returns a character of a solid wall: 2 dots of rough stone blocks. row is the row in the cell.
func stonePixel(x, y, row int, hasTop, hasBottom bool, rim shaders.RGB) gp.Pixel {
	dot := func(dotY int) shaders.RGB {
		if gp.Uses8BitColors() {
			return shaders.ToRGB(stonePx.Fg)
		}
		blockY := dotY / blockH
		pos := x + blockY%2*blockW/2
		n := 0.74 + 0.22*shaders.Hash(pos/blockW, blockY) + 0.14*shaders.Hash(x, dotY)
		switch {
		case dotY%blockH == blockH-1 || pos%blockW == blockW-1: // The joints.
			n *= 0.66
		case dotY%blockH == 0: // The light comes from above.
			n *= 1.18
		}
		return shaders.ToRGB(stonePx.Fg).Scale(n)
	}
	top, bottom := dot(2*y), dot(2*y+1)
	if hasTop && row == 0 {
		top = rim.Scale(0.85 + 0.15*shaders.Hash(x, y))
		if shaders.Hash(x+7, y) > 0.65 { // It hangs over the edge here and there.
			bottom = bottom.Mix(rim, 0.45)
		}
	}
	if hasBottom && row == cellH-1 {
		bottom = bottom.Scale(0.6)
	}
	return gp.NewPixelBg('▀', top.Color(), bottom.Color())
}

// floorPixel returns a character of a floor. It is made of planks that are 6 characters long.
func floorPixel(x, y int) gp.Pixel {
	const plank = 6
	shade := 0.85 + 0.25*shaders.Hash(x/plank, y)
	if x%plank == plank-1 {
		shade *= 0.7
	}
	return floorPx.WithFg(shaders.ToRGB(floorPx.Fg).Scale(shade).Color())
}

// drawHole draws a hole: a flash after the hit, and a brick that grows from the bottom when it closes.
func drawHole(c *gp.Canvas, h hole, x0, y0, x, y, z int) {
	closing, isClosing := h.closing()
	for dy := range cellH {
		for dx := range cellW {
			var px gp.Pixel
			switch age := h.age(); {
			case age < hitTicks:
				px = hitPx.WithChar('█')
			case age < 2*hitTicks:
				px = hitPx.WithChar([]rune("▚▞")[(dx+dy)%2])
			case !isClosing:
				return
			case closing >= closingTicks-dimTicks:
				px = brickPixel(dimBrickPx, x0+dx, y0+dy)
			default:
				height := 1 + closing*(8*cellH-1)/(closingTicks-dimTicks) // In eighths of a row.
				switch fill := height - 8*(cellH-1-dy); {
				case fill <= 0:
					continue
				case fill >= 8:
					px = risingPx.WithChar('█')
				default:
					px = risingPx.WithChar(lowerBlocks[fill-1])
				}
			}
			c.DrawPixel(px, x+dx, y+dy, z)
		}
	}
}
