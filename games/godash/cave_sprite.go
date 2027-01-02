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

// Z-indexes. The cells that don't move have 0.
const (
	moverZ  = iota + 1 // Everything that moves between two cells.
	dustZ              // Particles behind the player.
	playerZ            // The player, and the open exit in front of what falls past it.
	fxZ                // Particles.
	bubbleZ            // Points that move up.
	hudZ               // The status line. Lights and waves only change what is below it.
	dialogZ
)

// caveSprite draws the world. It moves things smoothly from where they were before the last tick.
type caveSprite struct {
	*gp.CanvasSprite
	world    *world
	skin     *skin
	x0, y0   int     // The position of the cave in the scene.
	clip     gp.Rect // Where it is visible, or empty for everywhere.
	tick     int     // In frames.
	progress float32 // How much of the last tick is over, from 0 to 1.
	covered  float32 // The part of the cells that is covered at the start and the end of a cave.

	isLeft bool // Where the player looks.
	idle   int  // Frames for which the player has done nothing.
}

func newCaveSprite(w *world, k *skin) *caveSprite {
	return &caveSprite{CanvasSprite: gp.NewCanvasSprite("cave", nil, nil), world: w, skin: k, progress: 1}
}

// cellPos returns the position of a cell in the scene.
func (s *caveSprite) cellPos(i int) (x, y int) {
	v := s.world.cave.visible
	return s.x0 + (i%mapW-v[0])*cellW, s.y0 + (i/mapW-v[1])*cellH
}

// offset returns how far something that moves in a direction still is from its cell, in characters.
func (s *caveSprite) offset(dir direction) (x, y int) {
	dx, dy := dir.delta()
	rest := 1 - min(max(s.progress, 0), 1)
	return -dx * floor(rest*cellW+0.5), -dy * floor(rest*cellH+0.5)
}

// playerPos returns the position where the player is drawn.
func (s *caveSprite) playerPos() (x, y int) {
	x, y = s.cellPos(s.world.player)
	if s.world.cells[s.world.player] == elPlayer {
		dx, dy := s.offset(s.world.moved[s.world.player])
		x, y = x+dx, y+dy
	}
	return x, y
}

// cellAt returns the cell at a position of the scene, or false if there is none.
func (s *caveSprite) cellAt(x, y int) (int, bool) {
	v := s.world.cave.visible
	w, h := s.world.cave.visibleDim()
	x, y = x-s.x0, y-s.y0
	if x < 0 || y < 0 || x >= w*cellW || y >= h*cellH {
		return 0, false
	}
	return (y/cellH+v[1])*mapW + x/cellW + v[0], true
}

// afterTick has to be called after each tick of the world.
func (s *caveSprite) afterTick() {
	switch a := s.world.doing; {
	case a.dir == dirNone:
		return
	case a.dir.isHorizontal():
		s.isLeft = a.dir == dirLeft
	}
	s.idle = 0
}

// isCovered reports whether a cell is covered. The order of the cells is random.
func (s *caveSprite) isCovered(i int) bool { return s.covered > 0 && shaders.Hash(i, 77) <= s.covered }

// Render implements [gp.SceneObject].
func (s *caveSprite) Render(ctx gp.SceneObjectContext) {
	c, w := ctx.Canvas(), s.world
	v, frame := w.cave.visible, ctx.CameraFrame()
	if s.clip.IsEmpty() {
		s.clip = c.Rect()
	}
	// One more cell on each side, because something can move into the frame or out of it.
	frame.X, frame.Y = frame.X-s.x0, frame.Y-s.y0
	left, top := max(frame.X/cellW+v[0]-1, v[0]), max(frame.Y/cellH+v[1]-1, v[1])
	right, bottom := min(frame.XMax()/cellW+v[0]+1, v[2]), min(frame.YMax()/cellH+v[1]+1, v[3])
	for y := top; y <= bottom; y++ {
		for x := left; x <= right; x++ {
			s.drawCell(c, x, y)
		}
	}
}

func (s *caveSprite) drawCell(c *gp.Canvas, x, y int) {
	w, k, i := s.world, s.skin, y*mapW+x
	px, py := s.cellPos(i)
	if s.isCovered(i) {
		k.coverTile(x, y, s.tick).draw(c, s.clip, px, py, playerZ)
		return
	}
	e, dir := w.cells[i], w.moved[i]
	if dir == dirNone || s.progress >= 1 {
		if e == elPlayer {
			s.tileOfCell(i, elSpace).draw(c, s.clip, px, py, 0)
			k.playerTile(s.playerArt()).draw(c, s.clip, px, py, playerZ)
			return
		}
		t := s.tileOfCell(i, e)
		if old := w.before[i]; (e == elAmoeba || e == elExpandingWall) && old != e && s.progress < 1 {
			t.grow(s.tileOfCell(i, old), x, y, s.progress)
		}
		z := 0
		if e == elExitOpen {
			z = playerZ
		}
		t.draw(c, s.clip, px, py, z)
		return
	}

	dx, dy := s.offset(dir)
	under := s.tileOfCell(i, elSpace)
	if e == elPlayer && w.before[i] == elDirt { // The dirt in front of the player is still there.
		dirt := s.tileOfCell(i, elDirt)
		for ty := range cellH {
			for tx := range cellW {
				if dx < 0 && tx >= cellW+dx || dx > 0 && tx < dx || dy < 0 && ty >= cellH+dy || dy > 0 && ty < dy {
					under[ty][tx] = dirt[ty][tx]
				}
			}
		}
	}
	under.draw(c, s.clip, px, py, 0)
	if e == elPlayer {
		k.playerTile(s.playerArt()).draw(c, s.clip, px+dx, py+dy, playerZ)
		return
	}
	turn := 0
	if dir.isHorizontal() {
		turn = dx
	} else if dy != 0 {
		turn = int(w.fallen[i])*cellH + dy + 1
	}
	k.tileOf(e, x, y, s.tick, turn).draw(c, s.clip, px+dx, py+dy, moverZ)
}

// tileOfCell returns the look of an element that doesn't move.
func (s *caveSprite) tileOfCell(i int, e element) tile {
	x, y := i%mapW, i/mapW
	if e == elMagicWall && s.world.magic == magicActive {
		return s.skin.magicTile(x, y, s.tick)
	}
	t := s.skin.tileOf(e, x, y, s.tick, 0)
	if e == elDirt {
		s.fray(&t, i)
	}
	return t
}

// fray makes the edges of dirt ragged where there is space next to it.
func (s *caveSprite) fray(t *tile, i int) {
	k, x, y := s.skin, i%mapW, i/mapW
	isOpen := func(i int) bool {
		e := s.world.at(i)
		return e == elSpace || e == elPlayer
	}
	for dx := range cellW {
		n := shaders.Hash(x*cellW+dx, y*cellH+1000)
		if isOpen(i-mapW) && n < 0.45 {
			t[0][dx] = gp.NewPixelBg('▄', k.dirtBg[0], k.bg)
		}
		if isOpen(i+mapW) && n > 0.55 {
			t[cellH-1][dx] = gp.NewPixelBg('▀', k.dirtBg[cellH-1], k.bg)
		}
	}
	for dy := range cellH {
		n := shaders.Hash(x*cellW+2000, y*cellH+dy)
		if isOpen(i-1) && n < 0.45 {
			t[dy][0] = gp.NewPixelBg('▐', k.dirtBg[dy], k.bg)
		}
		if isOpen(i+1) && n > 0.55 {
			t[dy][cellW-1] = gp.NewPixelBg('▌', k.dirtBg[dy], k.bg)
		}
	}
}

// grow shows only a part of a tile, and the old one in the other places.
func (t *tile) grow(old tile, x, y int, part float32) {
	for dy := range cellH {
		for dx := range cellW {
			if shaders.Hash(x*cellW+dx+3000, y*cellH+dy) > part {
				t[dy][dx] = old[dy][dx]
			}
		}
	}
}

// coverTile returns the look of a covered cell: a plate over which a light runs.
func (k *skin) coverTile(x, y, tick int) tile {
	var t tile
	t.paint(coverArt, oneColor(k.steelFg), func(dx, dy int) (gp.Color, bool) {
		pos := float32(((x*cellW+dx+2*(y*cellH+dy)-2*tick)%48+48)%48) / 48
		return gp.MixColors(k.steelBg, k.c3, 0.35*max(0, 1-6*pos)), true
	})
	return t
}

// playerArt returns the picture of what the player does now.
func (s *caveSprite) playerArt() art {
	w := s.world
	flip := func(a art) art {
		if s.isLeft {
			return a.mirrored()
		}
		return a
	}
	frame := 0
	if s.progress >= 0.5 {
		frame = 1
	}
	dir, isMoving := w.moved[w.player], s.progress < 1
	isPushing := w.hasPushed() || isBoulderAhead(w, w.doing)
	switch {
	case w.doing.dir == dirNone:
	case isPushing && dir != dirUp && dir != dirDown && w.doing.dir.isHorizontal():
		return flip(pushArt[frame])
	case dir.isHorizontal() && isMoving:
		return flip(runArt[frame])
	case dir != dirNone && isMoving:
		return flip(climbArt[(w.ticks+frame)%2])
	case w.doing.isSnap && w.doing.dir == dirUp:
		return flip(snapUpArt)
	case w.doing.isSnap && w.doing.dir == dirDown:
		return flip(snapDownArt)
	case w.doing.isSnap:
		return flip(snapArt)
	}
	switch {
	case s.idle%100 > 95:
		return flip(blinkArt)
	case s.idle > numIdleTicks && s.idle/6%2 == 0 && s.idle%150 < 90:
		return flip(tapArt)
	}
	return flip(standArt)
}
