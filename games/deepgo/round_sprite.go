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

// Z-indexes. The round is at 0.
const (
	moverZ   = iota + 1 // Creatures and everything else that moves.
	playerZ             // The player.
	lanternZ            // The lantern in flight.
	fxZ                 // Effects.
	hudZ                // The status line and the arrows.
	dialogZ
)

const (
	playH      = roundH * cellH // Rows of the round.
	blinkTicks = 15             // Before a dazzled creature wakes up.
	reelTicks  = 33             // A creature with more ticks of dazzle left has only just been dazzled.
)

// class says how much the light changes a color.
type class uint8

const (
	classGround class = iota // Earth, rock and air. They are as bright as the light on them.
	classThing               // What has to be seen also in the dark.
	classGlow                // What shines by itself.
)

// spot is a character of the round before the light.
type spot struct {
	ch     rune
	fg, bg shaders.RGB
	fc, bc class // Of fg and bg.
	isBody bool  // Of the player or a creature. Effects don't cover it.
}

// screen is the picture of a whole round before the light.
type screen [playH][sceneW]spot

func isInRound(x, y int) bool { return x >= 0 && y >= 0 && x < sceneW && y < playH }

// put draws a character and keeps the background.
func (s *screen) put(x, y int, ch rune, fg shaders.RGB, c class) {
	if isInRound(x, y) {
		s[y][x].ch, s[y][x].fg, s[y][x].fc = ch, fg, c
	}
}

// art draws the characters of a cell. They keep the background.
func (s *screen) art(a art, x, y int, c class, fg shaders.RGB) {
	for row, line := range a {
		col := 0
		for _, ch := range line {
			if ch != ' ' {
				s.put(x+col, y+row, ch, fg, c)
			}
			col++
		}
	}
}

// roundSprite draws the world. It only reads it. Its effects go on when frames changes.
type roundSprite struct {
	*gp.CanvasSprite
	world  *world
	colors regionColors
	clock  *tickClock
	frames int

	facesLeft bool  // Where the lamplighter looks.
	dead      int   // Frames since a death, or 0 while the player is alive.
	trail     []pos // Where the lamplighter was, the last one first, for the scarf.
	look            // The light and the effects, see play_effects.go.

	order []int // Of the creatures, see drawOrder.
	buf   screen
}

// newRoundSprite returns the sprite without a world, see [playScene.setRound].
func newRoundSprite(clock *tickClock) *roundSprite {
	s := &roundSprite{CanvasSprite: gp.NewCanvasSprite("round", nil, nil), clock: clock}
	s.look.init()
	return s
}

// Rect implements [gp.SceneObject].
func (s *roundSprite) Rect() gp.Rect { return gp.NewRect(0, 0, gp.MustDim(sceneW, playH)) }

// moverPos returns the place in the scene where a thing that goes from cell to cell is drawn.
func (s *roundSprite) moverPos(m mover) (x, y int) {
	return between(m.at, m.to, m.offset(s.clock.part))
}

// between returns the place on the way from the cell a to the cell b, with part from 0 to 1.
func between(a, b pos, part float32) (x, y int) {
	return a.x*cellW + roundInt(float32((b.x-a.x)*cellW)*part), a.y*cellH + roundInt(float32((b.y-a.y)*cellH)*part)
}

func roundInt(f float32) int {
	if f < 0 {
		return int(f - 0.5)
	}
	return int(f + 0.5)
}

// cellOf returns the cell of a character in the round.
func cellOf(x, y int) pos { return pos{x / cellW, y / cellH} }

// playerPos returns the place where the player is drawn.
func (s *roundSprite) playerPos() (x, y int) { return s.moverPos(s.world.player.mover) }

// afterTick has to be called after each tick of the world.
func (s *roundSprite) afterTick() {
	p := s.world.player
	switch p.look {
	case dirLeft:
		s.facesLeft = true
	case dirRight:
		s.facesLeft = false
	}
	if len(s.trail) == 0 || s.trail[0] != p.at {
		s.trail = append([]pos{p.at}, s.trail[:min(len(s.trail), 3)]...)
	}
}

// Render implements [gp.SceneObject].
func (s *roundSprite) Render(ctx gp.SceneObjectContext) {
	s.advanceLook()
	s.compose()
	s.shade(ctx.Canvas(), ctx.CameraFrame())
}

// compose draws the round into the buffer.
func (s *roundSprite) compose() {
	for y := range roundH {
		for x := range roundW {
			s.drawCell(pos{x, y})
		}
	}
	s.drawSlabs()
	s.drawCrumbs()
	s.drawTrails()
	s.drawScarf()
	s.drawPlayer()
	s.drawCreatures()
	if s.dead > 0 {
		s.drawDeath() // On top of the creature that has caught them.
	}
	s.drawLantern()
	s.drawEffects()
}

// isOpenAt reports whether a cell is in the round and open.
func (s *roundSprite) isOpenAt(p pos) bool {
	return p.x >= 0 && p.y >= 0 && p.x < roundW && p.y < roundH && s.world.at(p).isOpen()
}

func (s *roundSprite) regionIndex() int { return (max(s.world.round.region, 1) - 1) % len(regions) }

// earth returns a character of earth. The texture is always the same at a place.
func (s *roundSprite) earth(x, y int) spot {
	k := s.colors
	dark, light := shaders.ToRGB(k.dark), shaders.ToRGB(k.light)
	// Soft layers with a bit of grain.
	f := 0.75*noise(float32(x)*0.09, float32(y)*0.45) + 0.25*hash(x, y+31)
	bg := dark.Mix(light, min(max(f*1.5-0.3, 0), 1))
	sp := spot{ch: ' ', fg: light, bg: bg}
	switch n := hash(x, y); {
	case n < 0.05:
		sp.ch, sp.fg = '.', bg.Mix(light, 1.6)
	case n < 0.09:
		sp.ch, sp.fg = '·', bg.Scale(0.55)
	}
	// Now and then a thing that belongs to the region, up to 3 characters wide.
	if bx := x - x%5; hash(bx+500, y) < 0.13 {
		bits := earthThings[s.regionIndex()]
		bit := []rune(bits[int(hash(bx, y+700)*float32(len(bits)))%len(bits)])
		if i := x - bx - 1; i >= 0 && i < len(bit) {
			sp.ch, sp.fg = bit[i], light.Mix(shaders.ToRGB(k.accent), 0.4).Scale(1.05)
		}
	}
	return sp
}

func (s *roundSprite) drawCell(p pos) {
	k := s.colors
	x0, y0 := p.x*cellW, p.y*cellH
	air := shaders.ToRGB(k.air)
	what := s.world.at(p)
	fill := func(f func(x, y int) spot) {
		for y := y0; y < y0+cellH; y++ {
			for x := x0; x < x0+cellW; x++ {
				s.buf[y][x] = f(x, y)
			}
		}
	}
	empty := func(int, int) spot { return spot{ch: ' ', fg: air, bg: air} }
	switch what {
	case cellEarth, cellGold, cellRelicEarth:
		fill(s.earth)
		switch what {
		case cellGold:
			s.drawGold(p)
		case cellRelicEarth:
			s.drawRelic(p, 0.7)
		}
		s.fray(p)
	case cellRock:
		s.drawRock(p)
	default:
		fill(empty)
		switch what {
		case cellProp:
			wood := shaders.ToRGB(woodColor)
			for y := y0; y < y0+cellH; y++ {
				for x := x0 + 1; x <= x0+2; x++ { // A solid post.
					s.buf[y][x].bg, s.buf[y][x].bc = wood.Scale(0.36), classThing
				}
			}
			s.buf.art(propArt, x0, y0, classThing, wood.Scale(1.15))
			s.buf.put(x0, y0, '▝', wood, classThing)
			s.buf.put(x0+3, y0, '▘', wood, classThing)
		case cellWeb:
			s.buf.art(webArt, x0, y0, classThing, shaders.ToRGB(webColor))
		case cellRelic:
			s.drawRelic(p, 1)
		case cellGas:
			s.drawGas(p)
		}
	}
	if s.world.fire[p.y][p.x] > 0 {
		s.drawFire(p)
	} else if h := s.heat[p.y][p.x]; h > 0 && what == cellAir {
		s.drawEmbers(p, h)
	}
}

func (s *roundSprite) drawGold(p pos) {
	gold := shaders.ToRGB(goldColor)
	x0, y0 := p.x*cellW, p.y*cellH
	// A nugget with a dark bed, so that it is not taken for a part of the earth.
	for _, n := range [...]struct {
		x, y int
		ch   rune
	}{{1, 0, '$'}, {2, 1, '$'}, {2, 0, '∙'}, {1, 1, '∙'}} {
		s.buf.put(x0+n.x, y0+n.y, n.ch, gold, classThing)
		if n.ch == '$' {
			s.buf[y0+n.y][x0+n.x].bg = s.buf[y0+n.y][x0+n.x].bg.Scale(0.55)
		}
	}
}

// drawRelic draws the relic, with shine from 0 to 1.
func (s *roundSprite) drawRelic(p pos, shine float32) {
	c := shaders.ToRGB(lanternColor)
	near := s.relicGlow(p)
	col := c.Scale(min(shine+near*0.6, 1))
	cl := classThing
	if near > 0.3 {
		cl = classGlow
	}
	s.buf.art(relicArt, p.x*cellW, p.y*cellH, cl, col)
}

func (s *roundSprite) drawRock(p pos) {
	x0, y0 := p.x*cellW, p.y*cellH
	face := shaders.ToRGB(s.colors.rock).Mix(shaders.ToRGB(stoneColor), 0.3)
	line := face.Mix(shaders.ToRGB(stoneColor), 0.95)
	for dy := range cellH {
		for dx := range cellW {
			x, y := x0+dx, y0+dy
			sp := spot{ch: ' ', fg: line, bg: face.Scale(0.88 + 0.24*hash(x/2+90, y))}
			s.buf[y][x] = sp
		}
	}
	isWallSide := s.isOpenAt(p.step(dirUp)) || s.isOpenAt(p.step(dirDown)) || s.isOpenAt(p.step(dirLeft)) || s.isOpenAt(p.step(dirRight))
	// Rock that borders a tunnel stands out. Deep rock is calm.
	col := line.Scale(0.7)
	if isWallSide {
		col = line
	}
	s.buf.art(rockArt, x0, y0, classThing, col) // Walls are seen also in the dark.
}

// fray makes the edges of earth ragged and lights their rim where there is an open cell next to it.
func (s *roundSprite) fray(p pos) {
	x0, y0 := p.x*cellW, p.y*cellH
	air := shaders.ToRGB(s.colors.air)
	rim := shaders.ToRGB(s.colors.light).Mix(shaders.RGB{R: 1, G: 0.95, B: 0.85}, 0.16)
	// bite takes a part of the character away: ch is drawn in the color of the rim.
	bite := func(x, y int, ch rune) {
		s.buf[y][x] = spot{ch: ch, fg: rim, bg: air, fc: classThing}
	}
	line := func(x, y int, ch rune) {
		s.buf[y][x].ch, s.buf[y][x].fg, s.buf[y][x].fc = ch, rim.Scale(1.15), classThing
	}
	up, down := s.isOpenAt(p.step(dirUp)), s.isOpenAt(p.step(dirDown))
	left, right := s.isOpenAt(p.step(dirLeft)), s.isOpenAt(p.step(dirRight))
	for dx := range cellW {
		x := x0 + dx
		if up {
			switch n := hash(x, y0+1000); {
			case n < 0.3:
				bite(x, y0, '▄')
			case n < 0.65:
				bite(x, y0, '▆')
			default:
				line(x, y0, '▔')
			}
		}
		if down {
			switch n := hash(x, y0+1500); {
			case n < 0.4:
				bite(x, y0+1, '▀')
			default:
				line(x, y0+1, '▁')
			}
		}
	}
	for y := y0; y < y0+cellH; y++ {
		isCorner := up && y == y0 || down && y == y0+1
		if left {
			switch {
			case isCorner:
				bite(x0, y, map[bool]rune{true: '▗', false: '▝'}[y == y0 && up])
			case hash(x0+2000, y) < 0.35:
				bite(x0, y, '▐')
			default:
				line(x0, y, '▏')
			}
		}
		if right {
			x := x0 + cellW - 1
			switch {
			case isCorner:
				bite(x, y, map[bool]rune{true: '▖', false: '▘'}[y == y0 && up])
			case hash(x0+2500, y) < 0.35:
				bite(x, y, '▌')
			default:
				line(x, y, '▕')
			}
		}
	}
}

// drawGas draws gas as a slow field of noise.
func (s *roundSprite) drawGas(p pos) {
	air, gas := shaders.ToRGB(s.colors.air), shaders.ToRGB(gasColor)
	t := float32(s.frames/3) * 0.09
	for y := p.y * cellH; y < (p.y+1)*cellH; y++ {
		for x := p.x * cellW; x < (p.x+1)*cellW; x++ {
			n := noise(float32(x)*0.27+t, float32(y)*0.55+noise(float32(x)*0.1, t*0.7)*2)
			sp := spot{ch: ' ', fg: gas, bg: air.Mix(gas, 0.13+0.3*n), fc: classThing, bc: classThing}
			switch {
			case n > 0.68:
				sp.ch = '°'
			case n > 0.5:
				sp.ch = '∘'
			case hash(x, y+int(t*3)) < 0.22:
				sp.ch = '\''
			}
			if sp.ch != ' ' {
				sp.fg = sp.bg.Mix(gas, 0.75)
				if uses8Bit() {
					sp.fg = gas // A mix would be a gray.
				}
			}
			s.buf[y][x] = sp
		}
	}
}

// bend returns by how many columns gas moves what is seen in it in a row.
func (s *roundSprite) bend(x, y int) int {
	if !isInRound(x, y) || s.world.at(cellOf(x, y)) != cellGas {
		return 0
	}
	return floor(noise(float32(y)*1.7, float32(s.frames/3)*0.16+float32(x/cellW))*3) - 1
}

// drawFire draws a burning cell. It is blue and white when it starts and orange when it goes out.
func (s *roundSprite) drawFire(p pos) {
	left := int(s.world.fire[p.y][p.x]) // From 4 down to 1.
	stage := min(max(4-left, 0), 3)
	t := s.frames / 2
	for y := p.y * cellH; y < (p.y+1)*cellH; y++ {
		for x := p.x * cellW; x < (p.x+1)*cellW; x++ {
			n := noise(float32(x)*0.8, float32(y)*1.3+float32(t)*0.8)
			hot := shaders.ToRGB(fireColors[stage])
			cool := shaders.ToRGB(fireColors[min(stage+1, 3)])
			ch := []rune("^*'\"^")[int(hash(x+t, y)*5)%5]
			if n < 0.3 {
				ch = ' '
			}
			s.buf[y][x] = spot{ch: ch, fg: hot.Mix(shaders.RGB{R: 1, G: 1, B: 0.92}, n), bg: cool.Mix(hot, n).Scale(0.62 + 0.3*n), fc: classGlow, bc: classGlow}
		}
	}
}

// drawEmbers draws what cools down after a fire.
func (s *roundSprite) drawEmbers(p pos, heat float32) {
	hot := shaders.ToRGB(fireColors[3])
	for y := p.y * cellH; y < (p.y+1)*cellH; y++ {
		for x := p.x * cellW; x < (p.x+1)*cellW; x++ {
			sp := &s.buf[y][x]
			sp.bg = sp.bg.Mix(hot, heat*0.22*(0.5+noise(float32(x)*0.6, float32(y)+float32(s.frames/6)*0.3)))
			sp.bc = classGlow
			// The floor glows the longest.
			if n := hash(x, y+333); n < heat*0.3 && y%cellH == cellH-1 {
				sp.ch, sp.fg, sp.fc = '▁', hot.Mix(shaders.ToRGB(fireColors[2]), heat), classGlow
			}
		}
	}
}

// drawSlabs draws the slabs. A block shakes to the sides before it falls, and glides while it does.
func (s *roundSprite) drawSlabs() {
	moved := map[pos][2]int{}
	for _, b := range s.world.slabs {
		var off [2]int
		switch b.state {
		case slabShakes:
			off[0] = s.frames/2%2*2 - 1
		case slabFalls:
			if b.age > 0 {
				off[1] = -roundInt(cellH * (1 - min(s.clock.part, 1)))
			}
		}
		for _, p := range b.cells {
			moved[p] = off
		}
	}
	stone := shaders.ToRGB(stoneColor)
	face, edge := stone.Scale(0.7), stone.Mix(shaders.RGB{R: 1, G: 1, B: 1}, 0.65)
	for y := range roundH {
		for x := range roundW {
			p := pos{x, y}
			if s.world.at(p) != cellSlab {
				continue
			}
			off := moved[p]
			px, py := x*cellW+off[0], y*cellH+off[1]
			for dy := range cellH {
				for dx := range cellW {
					ch := []rune(slabArt[dy])[dx]
					// A block has no seams inside.
					if dx == 0 && x > 0 && s.world.at(pos{x - 1, y}) == cellSlab ||
						dx == cellW-1 && x < roundW-1 && s.world.at(pos{x + 1, y}) == cellSlab {
						ch = '#'
					}
					if isInRound(px+dx, py+dy) {
						s.buf[py+dy][px+dx] = spot{ch: ch, fg: edge, bg: face.Scale(1.15 - 0.3*float32(dy)), fc: classThing, bc: classThing}
					}
				}
			}
		}
	}
}

func (s *roundSprite) drawCrumbs() {
	for i := range s.crumbs.list {
		c := &s.crumbs.list[i]
		x, y := int(c.x), int(c.y)
		if isInRound(x, y) && s.world.at(cellOf(x, y)).isOpen() {
			s.buf.put(x+s.bend(x, y), y, s.crumbs.glyph(c), c.color, classGround)
		}
	}
}

// drawScarf draws the end of the scarf, 3 cells long along the way that the player came. It hangs down when
// the lamplighter stands still.
func (s *roundSprite) drawScarf() {
	if s.dead > 0 {
		return
	}
	px, py := s.playerPos()
	scarf := shaders.ToRGB(scarfColor)
	neck := px + 1
	if s.facesLeft {
		neck = px + 2
	}
	draw := func(ch rune, x, y int, fade float32) {
		if isInRound(x, y) && s.world.at(cellOf(x, y)).isOpen() {
			s.buf.put(x+s.bend(x, y), y, ch, scarf.Scale(1-fade), classThing)
		}
	}
	back := 1
	if !s.facesLeft {
		back = -1
	}
	if s.still > 8 { // It hangs at the back.
		x := neck + 2*back
		draw(')', x, py+1, 0)
		if s.isOpenAt(cellOf(px+1, py).step(dirDown)) {
			draw('(', x, py+2, 0.15)
			draw('\'', x, py+3, 0.3)
		}
		return
	}
	// The way back, from the player through the cells before.
	x, y := px, py
	const length = 3 * cellW
	done, n := 0, 0
	for _, p := range s.trail {
		tx, ty := p.x*cellW, p.y*cellH
		for (x != tx || y != ty) && done < length {
			var ch rune
			switch {
			case x != tx:
				step := sign(tx - x)
				x += step
				done++
				// Outside of the lamplighter.
				if x+1 < px || x+1 > px+2 || y != py {
					wave := (x + s.frames/2) % 4
					ch = []rune("~-~-")[(wave+4)%4]
					edge := x
					if step > 0 {
						edge = x + cellW - 1
					}
					if y == py && (edge < px || edge >= px+cellW) {
						draw(ch, edge, y+1, float32(done)/length*0.5)
						n++
					} else if y != py {
						draw(ch, x+1, y+1, float32(done)/length*0.5)
						n++
					}
				}
			default:
				step := sign(ty - y)
				y += step
				done += 2
				ch = []rune(")(")[((y+s.frames/4)%2+2)%2]
				edge := y
				if step > 0 {
					edge = y + 1
				}
				if edge < py || edge >= py+cellH {
					draw(ch, x+1+boolInt(s.facesLeft), edge, float32(done)/length*0.5)
					n++
				}
			}
		}
	}
	if n == 0 {
		draw(')', neck+2*back, py+1, 0)
	}
}

func sign(n int) int { return min(max(n, -1), 1) }

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// body draws the characters of the player or a creature. The effects don't cover it, and gas bends it.
func (s *roundSprite) body(x, y int, ch rune, fg shaders.RGB, c class) {
	x += s.bend(x, y)
	if isInRound(x, y) {
		s.buf.put(x, y, ch, fg, c)
		s.buf[y][x].isBody = true
	}
}

func (s *roundSprite) drawPlayer() {
	p := s.world.player
	x, y := s.playerPos()
	// Earth that the player digs is gone where they are.
	if p.to != p.at && s.world.at(p.to).isDiggable() {
		air := shaders.ToRGB(s.colors.air)
		tx, ty := p.to.x*cellW, p.to.y*cellH
		for yy := ty; yy < ty+cellH; yy++ {
			for xx := tx; xx < tx+cellW; xx++ {
				if xx >= x && xx < x+cellW && yy >= y && yy < y+cellH {
					s.buf[yy][xx] = spot{ch: ' ', fg: air, bg: air}
				}
			}
		}
	}
	if s.dead > 0 {
		return
	}
	a := playerArt
	if s.world.lantern.state != lanternHeld {
		a = emptyHandedArt
	}
	if s.facesLeft {
		a = a.mirrored()
	}
	isBlinking := p.safe > 0 && s.frames/3%2 == 0
	hood, scarf := shaders.ToRGB(hoodColor), shaders.ToRGB(scarfColor)
	for row, line := range a {
		col := 0
		for _, ch := range line {
			if ch != ' ' {
				fg, c := hood, classGlow
				switch {
				case isBlinking:
					fg = shaders.RGB{R: 0.55, G: 0.75, B: 1}
				case ch == 'o':
					fg = shaders.ToRGB(lanternColor)
				case row == 1 && ch == '|':
					fg = scarf
				}
				s.body(x+col, y+row, ch, fg, c)
			}
			col++
		}
	}
}

// creaturePos returns where a creature is drawn, and whether it is drawn at all.
func (s *roundSprite) creaturePos(cr *creature) (x, y int, ok bool) {
	switch cr.mood {
	case moodDead:
		return 0, 0, false
	case moodSliding:
		for _, sl := range s.world.slides {
			for i, id := range sl.riders {
				if id == cr.id {
					x, y = between(sl.prev, sl.at, min(s.clock.part, 1))
					v := dirSteps[sl.dir]
					// Each rider can be seen, the kicked one behind those that it has taken.
					back := len(sl.riders) - 1 - i
					return x - back*v.x*riderGap, y - back*v.y, true
				}
			}
		}
		return 0, 0, false
	}
	x, y = s.moverPos(cr.mover)
	return x, y, true
}

// creatureLook returns the picture, the color and the color of the eyes of a creature.
func (s *roundSprite) creatureLook(cr *creature) (a art, fg, eyes shaders.RGB) {
	fg = shaders.ToRGB(kindColors[cr.kind])
	eyes = shaders.ToRGB(eyeColor)
	px, py := s.playerPos()
	cx, cy, _ := s.creaturePos(cr)
	left := px < cx // The eyes follow the player.
	a = creatureArt[cr.kind][(s.frames/8+cr.id)%2]
	eye := 'o'
	if cr.kind == kindFilch {
		eye = '^'
	}
	switch { // Up and down.
	case py < cy-1:
		eye = '°'
	case py > cy+1:
		eye = '.'
	}
	switch cr.mood {
	case moodDazzled:
		a = dazzledArt[cr.kind]
		eye = '@'
		if cr.dazzle <= reelTicks {
			eye = '-' // Closed.
		}
		eyes = fg
		if cr.dazzle <= blinkTicks && s.frames/3%2 == 0 { // It wakes up soon.
			a = creatureArt[cr.kind][0]
			eye, eyes = 'o', shaders.ToRGB(eyeColor)
		}
	case moodSliding:
		eye = 'O'
	default:
		if s.world.anger > 0 {
			eyes = shaders.ToRGB(angryEye)
		}
	}
	row := []rune(a[0])
	row[eyeCols[cr.kind][0]], row[eyeCols[cr.kind][1]] = eye, eye
	a[0] = string(row)
	if left {
		a = a.mirrored()
	}
	return a, fg, eyes
}

// eyeColumns returns where the eyes are in the first row of a picture.
func eyeColumns(k kind, isLeft bool) (int, int) {
	c := eyeCols[k]
	if isLeft {
		return cellW - 1 - c[1], cellW - 1 - c[0]
	}
	return c[0], c[1]
}

func (s *roundSprite) drawCreatures() {
	for i := len(s.world.creatures) - 1; i >= 0; i-- {
		cr := s.drawOrder(i)
		x, y, ok := s.creaturePos(cr)
		if !ok {
			continue
		}
		px, _ := s.playerPos()
		a, fg, eyes := s.creatureLook(cr)
		e0, e1 := eyeColumns(cr.kind, px < x)
		isFlash := cr.id < len(s.flashed) && s.flashed[cr.id] > 0
		if isFlash { // A white flash with the creature as a dark shape.
			for yy := y; yy < y+cellH; yy++ {
				for xx := x - 1; xx <= x+cellW; xx++ {
					if isInRound(xx, yy) {
						s.buf[yy][xx].bg, s.buf[yy][xx].bc = shaders.RGB{R: 1, G: 0.98, B: 0.9}, classGlow
						s.buf[yy][xx].ch = ' '
					}
				}
			}
			fg, eyes = shaders.RGB{R: 0.12, G: 0.07, B: 0.1}, shaders.RGB{}
		}
		for row, line := range a {
			col := 0
			for _, ch := range line {
				if ch != ' ' {
					c, cl := fg, classThing
					if row == 0 && (col == e0 || col == e1) {
						c, cl = eyes, classGlow // Eyes shine in the dark.
					}
					s.body(x+col, y+row, ch, c, cl)
				}
				col++
			}
		}
		if cr.mood == moodDazzled && !isFlash {
			s.drawStars(x, y, cr.id)
		}
	}
}

const riderGap = cellW // Columns between the creatures of a slide.

// drawOrder returns the creature that is drawn i-th from the end. Those of a slide are last, the front one on
// top of the others.
func (s *roundSprite) drawOrder(i int) *creature {
	n := len(s.order)
	if i == len(s.world.creatures)-1 {
		s.order = s.order[:0]
		for _, sl := range s.world.slides {
			for j := len(sl.riders) - 1; j >= 0; j-- {
				s.order = append(s.order, sl.riders[j])
			}
		}
		for id := range s.world.creatures {
			if s.world.creatures[id].mood != moodSliding {
				s.order = append(s.order, id)
			}
		}
		n = len(s.order)
	}
	return &s.world.creatures[s.order[min(i, n-1)]]
}

// drawStars draws the stars around the head of a dazzled creature.
func (s *roundSprite) drawStars(x, y, id int) {
	star := shaders.ToRGB(lanternColor)
	for i := range 3 {
		a := float32(s.frames/2+i*8+id*3) * 0.26
		sx, sy := x+2+roundInt(2.4*cos(a)-0.5), y
		if sin(a) < 0.2 {
			sy = y - 1
		}
		if isInRound(sx, sy) && !s.buf[sy][sx].isBody {
			s.buf.put(sx, sy, []rune("*+·")[i], star, classGlow)
		}
	}
}

func (s *roundSprite) drawLantern() {
	l := s.world.lantern
	gold := shaders.ToRGB(lanternColor)
	var x, y int
	switch l.state {
	case lanternHeld:
		return
	case lanternTaken:
		var ok bool
		if x, y, ok = s.creaturePos(&s.world.creatures[l.thief]); !ok {
			return
		}
		s.body(x+1, y+1, '(', gold, classGlow)
		s.body(x+2, y+1, ')', gold, classGlow)
		return
	default:
		x, y = between(l.prev, l.at, min(s.clock.part, 1))
	}
	flame := gold.Mix(shaders.RGB{R: 1, G: 1, B: 1}, 0.4*float32(s.frames%2))
	s.buf.art(lanternArt, x, y, classGlow, gold)
	for xx := x + 1; xx <= x+2; xx++ {
		if isInRound(xx, y) {
			s.buf[y][xx].bg, s.buf[y][xx].bc = gold.Scale(0.45), classGlow
			s.buf[y][xx].fg = flame
		}
	}
}
