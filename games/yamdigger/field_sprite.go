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

// Size of the field in characters.
const (
	fieldW = mapW * cellW
	fieldH = mapH * cellH
	hudH   = 2 // Rows below the field.
)

var bgPx = ghostplay.NewPixelBg(' ', ghostplay.ColorBlack, ghostplay.ColorBlack)

// cellArt has the two rows of each cell. Spaces are transparent.
var cellArt = [numCells][cellH]string{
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

func cellColor(c cell) ghostplay.Color {
	switch {
	case c == cellBrick:
		return ghostplay.ColorIndianRed
	case c == cellSolid:
		return ghostplay.ColorGray8
	case c == cellFloor:
		return ghostplay.ColorSandyBrown
	case c == cellYam:
		return ghostplay.ColorYellow
	case c.is(isLava):
		return ghostplay.ColorOrangeRed1
	default:
		return ghostplay.ColorWhite
	}
}

var poseArt = map[pose][actorH]string{
	poseStand: {" o  ", "/|\\ "},
	poseRun:   {" o- ", " |\\ "},
	poseClimb: {" o/ ", "/|  "},
	poseFall:  {"\\o/ ", " || "},
	poseShoot: {"_o__", " |  "},
}

// fieldSprite draws the world in the center of the canvas.
type fieldSprite struct {
	*ghostplay.CanvasSprite
	world *world
}

func newFieldSprite(w *world) *fieldSprite {
	return &fieldSprite{CanvasSprite: ghostplay.NewCanvasSprite("field", nil, nil), world: w}
}

// Render implements [ghostplay.SceneObject].
func (s *fieldSprite) Render(ctx ghostplay.SceneObjectContext) {
	c, w := ctx.Canvas(), s.world
	x0, y0 := fieldOrigin(c)
	draw := func(rows [2]string, fg ghostplay.Color, x, y, z int) {
		for dy, row := range rows {
			for dx, ch := range []rune(row) {
				if ch != ' ' {
					c.DrawPixel(ghostplay.NewPixel(ch, fg), x0+x+dx, y0+y+dy, z)
				}
			}
		}
	}
	for x := range mapW {
		for y := range mapH {
			cl := w.cells[x][y]
			art := cellArt[cl]
			if w.doorOpen && cl == cellDoorL {
				art = [2]string{"[ ", "[ "}
			} else if w.doorOpen && cl == cellDoorR {
				art = [2]string{" ]", " ]"}
			}
			draw(art, cellColor(cl), x*cellW, y*cellH, 0)
		}
	}
	for _, h := range w.openHoles() {
		if ticks, ok := h.closing(); ok {
			art := [2]string{"", ".."}
			if ticks >= closingTicks/2 {
				art = [2]string{"::", "::"}
			}
			draw(art, cellColor(cellBrick), int(h.x)*cellW, int(h.y)*cellH, 0)
		}
	}
	if b := w.bullet; b.dir != dirNone {
		draw([2]string{"-", ""}, ghostplay.ColorWhite, b.x*cellW, b.y*cellH, 3)
	}
	for i := range w.guards {
		g := &w.guards[i]
		art := poseArt[g.pose()]
		if g.reborn > 0 {
			art = [actorH]string{"", " @  "}
		}
		fg := ghostplay.ColorMagenta1
		if g.hasYam {
			fg = ghostplay.ColorYellow
		}
		draw(art, fg, g.px, g.py, 1)
	}
	draw(poseArt[w.player.pose()], ghostplay.ColorWhite, w.player.px, w.player.py, 2)
}

// fieldOrigin returns the position of the field on the canvas.
func fieldOrigin(c *ghostplay.Canvas) (x, y int) {
	return max(0, (c.Width()-fieldW)/2), max(0, (c.Height()-fieldH-hudH)/2)
}
