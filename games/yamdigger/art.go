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

import "github.com/nivanov/ghostplay"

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
	brickPx      = ghostplay.NewPixelBg(' ', ghostplay.ColorFromRGB(0xe8806a), ghostplay.ColorFromRGB(0x5c1610))
	dimBrickPx   = ghostplay.NewPixelBg(' ', ghostplay.ColorFromRGB(0x8a4a3e), ghostplay.ColorFromRGB(0x2c0a08))
	holePx       = ghostplay.NewPixel(' ', ghostplay.ColorFromRGB(0xe8806a))
	solidPx      = ghostplay.NewPixelBg(' ', ghostplay.ColorFromRGB(0xa8a8a8), ghostplay.ColorFromRGB(0x3c3c3c))
	floorPx      = ghostplay.NewPixel(' ', ghostplay.ColorFromRGB(0xd2a06a))
	ladderPx     = ghostplay.NewPixel(' ', ghostplay.ColorFromRGB(0xd0d0d0))
	lavaPx       = ghostplay.NewPixelBg(' ', ghostplay.ColorFromRGB(0xffe600), ghostplay.ColorFromRGB(0xd83c00))
	yamPx        = ghostplay.NewPixel(' ', ghostplay.ColorFromRGB(0xffff40))
	doorPx       = ghostplay.NewPixel(' ', ghostplay.ColorFromRGB(0x909090))
	openDoorPx   = ghostplay.NewPixel(' ', ghostplay.ColorFromRGB(0x40ff60))
	playerPx     = ghostplay.NewPixel(' ', ghostplay.ColorFromRGB(0xffffff))
	guardPx      = ghostplay.NewPixel(' ', ghostplay.ColorFromRGB(0xff80ff))
	bulletPx     = ghostplay.NewPixel('-', ghostplay.ColorFromRGB(0xffffff))
	shimmerColor = []ghostplay.Color{openDoorPx.Fg, yamPx.Fg, playerPx.Fg}
)

// art is what an actor or a cell looks like. Both are 2 rows high. Spaces are transparent.
type art [cellH]string

var cellArt = [numCells]art{
	cellSolid:   {"::", "::"},
	cellBrick:   {"_|", "|_"},
	cellFloor:   {"==", "  "},
	cellLadderL: {"|-", "|-"},
	cellLadderR: {"-|", "-|"},
	cellYam:     {"  ", "()"},
	cellLava1:   {"~^", "^~"},
	cellLava2:   {"^~", "~~"},
	cellLava3:   {"~~", "^^"},
	cellLava4:   {"^^", "~^"},
	cellDoorL:   {"[#", "[#"},
	cellDoorR:   {"#]", "#]"},
}

var (
	openDoorL = art{"[ ", "[ "}
	openDoorR = art{" ]", " ]"}

	hitArt     = [...]art{{"**", "**"}, {"''", "''"}} // A brick that was just hit, for hitTicks each.
	closingArt = [...]art{{"  ", ".."}, {"::", "::"}} // For a third of closingTicks each. Then it is a dim brick.
)

const (
	hitTicks    = 2
	rebornLast  = 2 // For this long at the end, a guard that is reborn has a body.
	guardHead   = '@'
	yamHead     = '%' // Head of a guard with a yam.
	playerHead  = 'o'
	closingStep = closingTicks / 3
)

// The shapes of the actors have two frames. The heads are those of the player.
var (
	runRightArt   = [2]art{{" o/ ", " /> "}, {" o- ", " |\\ "}}
	runLeftArt    = [2]art{{" \\o ", " <\\ "}, {" -o ", " /| "}}
	climbArt      = [2]art{{"\\o  ", " |\\ "}, {" o/ ", "/|  "}}
	fallArt       = art{"\\o/ ", " || "}
	shootRightArt = art{" o__", " |\\ "}
	shootLeftArt  = art{"__o ", " /| "}
	rebornArt     = [...]art{{"    ", " @  "}, {" @  ", " |  "}}
)

// cellLook returns the shape and the colors of a cell of the map.
func cellLook(c cell, doorOpen bool) (art, ghostplay.Pixel) {
	switch {
	case c == cellBrick:
		return cellArt[c], brickPx
	case c == cellSolid:
		return cellArt[c], solidPx
	case c == cellFloor:
		return cellArt[c], floorPx
	case c == cellYam:
		return cellArt[c], yamPx
	case c.is(isLava):
		return cellArt[c], lavaPx
	case c == cellDoorL && doorOpen:
		return openDoorL, openDoorPx
	case c == cellDoorR && doorOpen:
		return openDoorR, openDoorPx
	case c == cellDoorL || c == cellDoorR:
		return cellArt[c], doorPx
	default:
		return cellArt[c], ladderPx
	}
}

// holeLook returns the shape and the colors of a hole.
func holeLook(h hole) (art, ghostplay.Pixel) {
	if i := h.age() / hitTicks; i < len(hitArt) {
		return hitArt[i], holePx
	}
	ticks, ok := h.closing()
	if !ok {
		return art{}, holePx
	}
	if i := ticks / closingStep; i < len(closingArt) {
		return closingArt[i], holePx
	}
	return cellArt[cellBrick], dimBrickPx
}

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
	case dir == dirLeft:
		return runLeftArt[frame]
	default:
		return runRightArt[frame]
	}
}

// drawArt draws a in the colors of px.
func drawArt(c *ghostplay.Canvas, a art, px ghostplay.Pixel, x, y, z int) {
	for dy, row := range a {
		for dx, ch := range []rune(row) {
			if ch != ' ' {
				c.DrawPixel(px.WithChar(ch), x+dx, y+dy, z)
			}
		}
	}
}

// drawGuard draws a guard, which has the shapes of the player with another head.
func drawGuard(c *ghostplay.Canvas, a art, hasYam bool, x, y, z int) {
	head := guardPx.WithChar(guardHead)
	if hasYam {
		head = yamPx.WithChar(yamHead)
	}
	drawArt(c, a, guardPx, x, y, z)
	for dx, ch := range []rune(a[0]) {
		if ch == playerHead {
			c.DrawPixel(head, x+dx, y, z)
		}
	}
}
