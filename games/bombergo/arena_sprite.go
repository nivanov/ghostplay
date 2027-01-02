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

// Z-indexes. What doesn't move has 0.
const (
	itemZ = iota + 1
	bombZ
	enemyZ
	dustZ // Particles behind the player.
	playerZ
	bossZ
	fxZ     // Particles.
	bubbleZ // Points that move up.
	hudZ    // The status line. Lights and waves only change what is below it.
	dialogZ
)

// arenaSprite draws a world.
type arenaSprite struct {
	*gp.CanvasSprite
	view   *arenaView
	x0, y0 int     // The position of the arena in the scene.
	clip   gp.Rect // Where it is visible, or empty for everywhere.
	intro  int     // Frames since the start of the stage. The bricks fall down at the start.
	hidden bool    // Whether the player isn't drawn.
	wave   bool    // Whether the player waves after a win.
	camera int     // The column of the camera, for the stars in the void.

	mirrors []mirror
}

// mirror is something that is reflected in the ground below it.
type mirror struct{ x, y int }

const (
	introDone = 60 // Frames until all bricks are down and the player is there.
	fallTime  = 7
	dropTime  = 16 // When the player starts to come down.
)

func rounded(f float32) int { return floor(f + 0.5) }

// actorPos returns the position where something is drawn that is at a place of the world.
func (s *arenaSprite) actorPos(p place) (x, y int) {
	return s.x0 + rounded(float32(tileUnit*p.x+p.u-halfUnit)*tileW/tileUnit), s.y0 + rounded(float32(tileUnit*p.y+p.v-halfUnit)*tileH/tileUnit)
}

// flightPos returns the position of a thrown bomb, and its height in rows.
func (s *arenaSprite) flightPos(b *bomb) (x, y, height int) {
	part := 1 - float32(b.flight.left)/float32(b.flight.total)
	tx, ty := s.view.world.xy(b.flight.to)
	fx := float32(b.x) + (float32(tx-b.x))*part
	fy := float32(b.y) + (float32(ty-b.y))*part
	high := float32(5)
	if b.flight.total == bounceTicks {
		high = 2
	}
	return s.x0 + rounded(fx*tileW), s.y0 + rounded(fy*tileH), rounded(high * 4 * part * (1 - part))
}

func (s *arenaSprite) bombCenter(b *bomb) (x, y float32) {
	px, py := s.actorPos(b.place)
	if b.state == bombFlies {
		h := 0
		px, py, h = s.flightPos(b)
		py -= h
	}
	return float32(px) + tileW/2, float32(py) + tileH/2.0
}

// fallen returns how many rows a brick is still above its place at the start of a stage, or false if it
// isn't there yet.
func (s *arenaSprite) fallen(cell int) (int, bool) {
	x, y := s.view.world.xy(cell)
	t := s.intro - x - y/2
	switch {
	case t < 0:
		return 0, false
	case t >= fallTime:
		return 0, true
	}
	return (fallTime - t) * (fallTime - t) / 4, true
}

// isLanded reports whether a brick is at its place.
func (s *arenaSprite) isLanded(cell int) bool {
	rows, isThere := s.fallen(cell)
	return isThere && rows == 0
}

func (s *arenaSprite) playerShown() bool { return !s.hidden && s.intro > dropTime }

// Render implements [gp.SceneObject].
func (s *arenaSprite) Render(ctx gp.SceneObjectContext) {
	c, w, frame := ctx.Canvas(), s.view.world, ctx.CameraFrame()
	if s.clip.IsEmpty() {
		s.clip = c.Rect()
	}
	s.camera = frame.X
	s.mirrors = s.mirrors[:0]
	// One more tile on each side, because something can move into the frame or out of it.
	left, top := max((frame.X-s.x0)/tileW-1, 0), max((frame.Y-s.y0)/tileH-1, 0)
	right, bottom := min((frame.XMax()-s.x0)/tileW+1, w.w-1), min((frame.YMax()-s.y0)/tileH+1, w.h-1)
	for y := top; y <= bottom; y++ {
		for x := left; x <= right; x++ {
			s.drawTile(c, x, y)
		}
	}
	for i := range w.bombs {
		if w.bombs[i].state != bombNone {
			s.drawBomb(c, &w.bombs[i])
		}
	}
	for i := range w.enemies {
		if e := &w.enemies[i]; e.isLiving() && s.isLanded(w.cellOf(e.place)) {
			s.drawEnemy(c, e)
		}
	}
	if s.playerShown() {
		s.drawPlayer(c)
	}
	if w.extras.boss.world > 0 {
		s.drawBoss(c)
	}
	s.drawMirrors(c)
}

// pixel draws a character that belongs to the ground.
func (s *arenaSprite) pixel(c *gp.Canvas, px gp.Pixel, x, y, z int) {
	if s.clip.Contains(x, y) {
		c.DrawPixel(px, x, y, z)
	}
}

func (s *arenaSprite) drawTile(c *gp.Canvas, x, y int) {
	w := s.view.world
	i := w.cell(x, y)
	px, py := s.x0+x*tileW, s.y0+y*tileH
	t := w.tiles[i]
	if t == tileSolid {
		s.drawPillar(c, x, y, px, py)
		return
	}
	s.drawFloor(c, i, px, py)
	switch t {
	case tileBrick, tileExitBrick, tilePowerBrick:
		if rows, isThere := s.fallen(i); isThere {
			s.drawBrick(c, i, px, py-rows)
		}
	case tileExit:
		s.drawExit(c, px, py)
	case tilePower:
		s.drawItem(c, w.stageRules().power, px, py)
	case tileItem:
		s.drawItem(c, w.extras.items[i], px, py)
	}
	if s.view.world.secret.left > 0 && w.secret.cell == i {
		s.drawSecret(c, px, py)
	}
	if w.extras.aim[i] > 0 && w.extras.boss.dying == 0 {
		s.drawAim(c, i, px, py)
	}
	if w.isStruck(i) {
		s.drawStrike(c, i, px, py)
	}
}

// drawPillar draws a solid tile: a block with a bright top and a dark front.
func (s *arenaSprite) drawPillar(c *gp.Canvas, x, y, px, py int) {
	k := s.view.look
	rows := [tileH]gp.Color{k.pillar.Lighter(0.12), k.pillar.Darker(0.12), k.pillar.Darker(0.42)}
	if k.world == 4 || k.world == 5 {
		rows[0] = k.pillar.Lighter(0.18)
	}
	sign, hasSign := s.view.sign(x, y)
	for dy := range tileH {
		for dx := range tileW {
			n := shaders.Hash(px-s.x0+dx, py-s.y0+dy+500)
			ch, fg, bg := ' ', k.trim, rows[dy]
			if dx == tileW-1 {
				bg = bg.Darker(0.18)
			}
			switch k.world {
			case 1:
				if n < 0.30-0.08*float32(dy) {
					ch = []rune{'"', ',', '\''}[int(n*100)%3]
				}
			case 2:
				if dy != 1 && (dx == 0 || dx == tileW-1) {
					ch, fg = 'o', k.trim.Darker(0.3)
				} else if dy == 1 && (x+y)%4 == 0 && dx > 0 && dx < tileW-1 {
					ch, fg = '=', k.pillar.Darker(0.5)
				}
			case 3:
				if (dx+2*dy+x*3)%7 == 0 {
					ch = '/'
				}
			case 4:
				switch {
				case dy == 0:
					ch, fg = '▀', k.trim.Darker(0.35)
				case hasSign && dy == 1 && dx > 0 && dx < tileW-1:
					ch, fg = []rune("/\\[]<>{}")[int(shaders.Hash(x, y)*3)*2+(dx-1)%2], sign
				case n < 0.2:
					ch, fg = '.', lampColor.Darker(0.3)
				}
			case 5:
				if n < 0.12 {
					ch = []rune{'\\', '/', '.'}[int(n*1000)%3]
				}
				if dy == tileH-1 { // The stones float, so there is space below them.
					ch, fg, bg = '▀', rows[2], k.floor[0]
				}
			}
			s.pixel(c, gp.NewPixelBg(ch, fg, bg), px+dx, py+dy, 0)
		}
	}
}

// drawFloor draws the ground of a tile, with hazards and the traces of explosions.
func (s *arenaSprite) drawFloor(c *gp.Canvas, i, px, py int) {
	v, w := s.view, s.view.world
	x, y := w.xy(i)
	g := w.extras.ground[i]
	for dy := range tileH {
		for dx := range tileW {
			ax, ay := x*tileW+dx, y*tileH+dy
			p := v.floorPixel(ax, ay, (x+y)%numFloors, s.camera)
			if g != groundPlain {
				p = v.groundPixel(p, g, i, ax, ay, dx, dy)
			}
			bg, _ := p.Bg()
			if soot := v.marks.at(ax, ay); soot > 0 && g != groundHole && g != groundGap {
				p = p.WithBg(mix(bg, gp.ColorBlack, soot)).WithFg(mix(p.Fg, gp.ColorBlack, soot))
				if v.look.world == 4 { // It glows for a moment.
					if age := v.tick - v.marks.fresh[i]; age < 2*gp.FPS {
						bg, _ = p.Bg()
						p = p.WithBg(mix(bg, v.look.accent, 0.5*soot*(1-float32(age)/(2*gp.FPS))))
					}
				}
			}
			if v.marks.rubble[i] > 0 && shaders.Hash(ax, ay+300) < 0.22 {
				p = p.WithChar([]rune{',', '.', '`', '-'}[int(shaders.Hash(ay, ax)*4)%4]).WithFg(v.look.brick.Darker(0.25))
			}
			s.pixel(c, p, px+dx, py+dy, 0)
		}
	}
}

// floorPixel returns a character of the plain floor.
func (v *arenaView) floorPixel(x, y, kind, camera int) gp.Pixel {
	k := v.look
	bg := k.floor[kind]
	n := shaders.Hash(x+w1000(v.world.stage), y)
	ch, fg := ' ', k.speck
	switch k.world {
	case 1:
		if n < 0.10 {
			ch = []rune{'.', ',', '\'', '"'}[int(n*400)%4]
		}
	case 2:
		if n < 0.03 {
			ch = '.'
		} else if y%tileH == tileH-1 && x%(2*tileW) == 0 {
			ch, fg = '+', k.speck.Darker(0.3)
		}
	case 3:
		if n < 0.03 {
			ch = []rune{'\'', '.', '*'}[int(n*1000)%3]
		}
	case 4: // Wet asphalt.
		if n < 0.05 {
			ch = []rune{'.', '-'}[int(n*400)%2]
		}
	case 5: // Stars in 3 layers, which move at different speeds with the camera.
		if gp.Uses8BitColors() && n > 0.04 {
			break
		}
		for layer := 1; layer <= 3; layer++ {
			sx := x - camera*layer/5
			if m := shaders.Hash(sx+layer*4000, y+layer*70); m < 0.012 {
				blink := 0.5 + 0.5*sin(float32(v.tick/10)*0.5+m*2000)
				ch, fg = []rune{'*', '.', '.'}[layer-1], mix(k.speck, white, 0.3+0.4*blink)
				break
			}
		}
	}
	return gp.NewPixelBg(ch, fg, bg)
}

func w1000(n int) int { return 1000 * n }

// groundPixel changes a character of the floor for a hazard.
func (v *arenaView) groundPixel(p gp.Pixel, g ground, cell, x, y, dx, dy int) gp.Pixel {
	bg, _ := p.Bg()
	n := shaders.Hash(x+5000, y)
	switch g {
	case groundGrass:
		wind := rounded(2*v.gust(x, y) + 0.7*sin(float32(v.tick/6)*0.5+float32(x)*0.3+float32(y)))
		ch := []rune{'\\', '|', '/'}[min(max(wind+1, 0), 2)]
		if n < 0.25 {
			ch = '"'
		}
		return gp.NewPixelBg(ch, mix(hex(0xc8a842), hex(0xe8d070), n), mix(bg, hex(0x6a5a1c), 0.55))
	case groundFire:
		return gp.NewPixelBg('^', fireColors[1], mix(bg, hex(0x5a2408), 0.8))
	case groundBeltLeft, groundBeltRight:
		step := v.tick / 3
		if g == groundBeltRight {
			step = -step
		}
		bg = hex(0x3b3a44)
		ch, fg := ' ', hex(0x8d8a9a)
		if pos := ((x+step)%4 + 4) % 4; pos == 0 && dy == 1 {
			ch, fg = '>', lampColor
			if g == groundBeltLeft {
				ch = '<'
			}
		} else if dy != 1 {
			ch = '-'
			if pos == 0 {
				ch = '='
			}
		}
		return gp.NewPixelBg(ch, fg, bg)
	case groundIce:
		bg = mix(hex(0x3f7fa6), hex(0x6cb4d8), 0.5*shaders.Noise(float32(x)*0.2, float32(y)*0.4))
		ch := ' '
		if (x+2*y)%11 == 0 {
			ch = '/'
		}
		return gp.NewPixelBg(ch, hex(0xd8f4ff), bg)
	case groundPortal:
		light := portalLight(v.world, cell).Color()
		fx, fy := float32(dx)-2.5, 2*(float32(dy)-1)
		ring := sin(sqrt(fx*fx+fy*fy)*2.1 - float32(v.tick)*0.25)
		return gp.NewPixelBg([]rune("(@o  o@)")[1+dx], light, mix(bg, light, 0.32+0.22*ring))
	case groundCrack:
		bg = mix(bg, hex(0x5a4f86), 0.55)
		if v.world.extras.timer[cell] > 0 { // It breaks soon.
			bg = mix(bg, alarmColor, 0.25+0.25*float32(v.tick/3%2))
		}
		return gp.NewPixelBg([]rune(`\_/ .\_ \/_  \. /\`)[dy*tileW+dx], hex(0xb8a8ff), bg)
	case groundHole, groundGap:
		ch, fg := ' ', hex(0x5a4a90)
		if n < 0.08 {
			ch = '.'
		}
		if dy == 0 {
			ch, fg = '▀', mix(v.look.floor[1], white, 0.25)
		}
		return gp.NewPixelBg(ch, fg, hex(0x020106))
	}
	return p
}

// isWet reports whether the ground at a position of the scene is like a mirror.
func (v *arenaView) isWet(x, y int) bool {
	i, ok := v.cellAt(x, y)
	if !ok || v.world.tiles[i] != tileFloor {
		return false
	}
	return v.look.world == 4 || v.world.extras.ground[i] == groundIce
}

// drawMirrors draws the reflections of all actors on wet ground: the lower rows upside down, and darker.
func (s *arenaSprite) drawMirrors(c *gp.Canvas) {
	for _, m := range s.mirrors {
		for dy := range 2 {
			y := m.y + tileH + dy
			for dx := range tileW {
				x, from := m.x+dx, m.x+dx+rounded(0.6*sin(float32(s.view.tick)*0.15+float32(y)*1.7))
				if !s.clip.Contains(x, y) || !s.clip.Contains(from, y-1-2*dy) || !s.view.isWet(x, y) || c.ZPixel(x, y).Z != 0 {
					continue
				}
				src := c.ZPixel(from, y-1-2*dy)
				if src.Z < bombZ {
					continue
				}
				color := src.Px.Fg
				if bg, _ := src.Px.Bg(); src.Px.Char == ' ' {
					color = bg
				}
				old := c.ZPixel(x, y).Px
				bg, _ := old.Bg()
				s.pixel(c, old.WithBg(mix(bg, color, 0.38-0.14*float32(dy))), x, y, 0)
			}
		}
	}
}

// brickArt are the joints of the bricks for the kinds of walls of the 5 worlds.
var brickArt = [numWorlds + 1][tileH]string{
	1: {"__|___", "____|_", "_|____"},
	2: {"[__][_", "_][__]", "[__][_"},
	3: {"/   \\ ", "  /   ", "\\   / "},
	4: {"|=|==|", "|==|=|", "|=|==|"},
	5: {"_/ \\__", " \\__/ ", "_/  \\_"},
}

func (s *arenaSprite) drawBrick(c *gp.Canvas, i, px, py int) {
	v, w := s.view, s.view.world
	k := v.look
	burn := float32(0)
	if w.burning[i] > 0 {
		burn = 1 - float32(w.burning[i]-1)/brickSteps
	}
	z := 0
	if !s.isLanded(i) {
		z = itemZ
	}
	x, y := w.xy(i)
	for dy := range tileH {
		for dx := range tileW {
			ax, ay := x*tileW+dx, y*tileH+dy
			bg := mix(k.brick, gp.ColorBlack, 0.10*float32(dy)+0.12*shaders.Hash(ax/3, ay))
			fg := k.mortar
			ch := rune(brickArt[k.world][dy][dx])
			if burn > 0 { // It glows from the inside, and gets cracks.
				heat := burn * (0.6 + 0.6*shaders.Noise(float32(ax)*0.6, float32(ay)*0.9+float32(v.tick)*0.2))
				if shaders.Hash(ax, ay+w1000(7)) < burn*0.6 {
					ch = []rune{'\\', '/', 'X', '%'}[int(shaders.Hash(ay, ax)*4)%4]
				}
				bg = mix(bg, shaders.Gradient([]gp.Color{fireColors[4], fireColors[3], fireColors[2]}, heat), min(heat*1.3, 1))
				fg = mix(fireColors[1], white, burn)
			} else if dy == 0 {
				bg = bg.Lighter(0.10)
			}
			s.pixel(c, gp.NewPixelBg(ch, fg, bg), px+dx, py+dy, z)
		}
	}
}

// drawText draws characters over a picture.
func (s *arenaSprite) drawText(c *gp.Canvas, text string, fg gp.Color, x, y, z int) {
	for i, ch := range text {
		if ch != ' ' {
			s.pixel(c, gp.NewPixel(ch, fg), x+i, y, z)
		}
	}
}

func (s *arenaSprite) drawExit(c *gp.Canvas, px, py int) {
	isOpen := s.view.world.numLiving() == 0
	pal := artPalette{'d': hex(0xb8b0a0), 'a': hex(0x5a1c1c)}
	text := "##"
	if isOpen {
		blink := 0.5 + 0.5*sin(float32(s.view.tick)*0.2)
		pal['a'] = mix(hex(0x0c5a34), openColor, 0.6*blink)
		text = []string{">>", " >", "> "}[s.view.tick/8%3]
	}
	exitArt.draw(c, s.clip, px, py, itemZ, pal, nil)
	s.drawText(c, text, white, px+2, py+1, itemZ)
}

func (s *arenaSprite) drawItem(c *gp.Canvas, p power, px, py int) {
	color := powerColors[p]
	if p == powerMystery {
		color = gp.ColorFromHSB(float32(s.view.tick%90)/90, 0.6, 1)
	}
	blink := 0.5 + 0.5*sin(float32(s.view.tick)*0.18)
	itemArt.draw(c, s.clip, px, py, itemZ, artPalette{'d': mix(color, white, 0.6*blink), 'a': color.Darker(0.72)}, nil)
	s.drawText(c, powerSymbols[p], mix(color, white, 0.35), px+2, py+1, itemZ)
}

var secretSymbols = [numSecrets]string{"(+)", "{=}", "\\o/", "[:]", "|U|", "-#-"}

func (s *arenaSprite) drawSecret(c *gp.Canvas, px, py int) {
	if left := s.view.world.secret.left; left < 120 && left/8%2 == 0 {
		return
	}
	glow := gp.ColorFromHSB(0.13, 0.7, 0.7+0.3*sin(float32(s.view.tick)*0.3))
	itemArt.draw(c, s.clip, px, py, itemZ, artPalette{'d': glow, 'a': hex(0x3a2c08)}, nil)
	s.drawText(c, secretSymbols[secretOf(s.view.world.stage)], white, px+1, py+1, itemZ)
}

// bombFrame returns how far a bomb pulses: 4 times in its fuse, faster at the end.
func bombFrame(b *bomb) int {
	part := 1 - float32(b.fuse)/fuseTicks
	if phase := 4 * part * (0.4 + 0.6*part); phase-float32(int(phase)) < 0.5 {
		return 1
	}
	return 0
}

func (s *arenaSprite) drawBomb(c *gp.Canvas, b *bomb) {
	w := s.view.world
	x, y := s.actorPos(b.place)
	z, height := bombZ, 0
	if b.state == bombFlies {
		x, y, height = s.flightPos(b)
		z = bossZ
		for dx := 1; dx < tileW-1; dx++ { // Its shadow.
			if s.clip.Contains(x+dx, y+2) && c.ZPixel(x+dx, y+2).Z < bombZ {
				old := c.ZPixel(x+dx, y+2)
				c.DrawPixel(old.Px.WithDarkerBg(0.6).WithDarkerFg(0.6), x+dx, y+2, old.Z)
			}
		}
	} else {
		s.mirrors = append(s.mirrors, mirror{x, y})
	}
	y -= height
	hasLamp := w.powers.Detonator && !b.slag
	body := hex(0x6e7ec4)
	if b.slag {
		body = hex(0xd8683a)
	}
	frame := bombFrame(b)
	if hasLamp {
		frame = s.view.tick / 20 % 2
	} else if b.fuse < 30 && s.view.tick/2%2 == 0 {
		body = mix(body, alarmColor, 0.6)
	}
	pal := artPalette{'b': body, 'c': body.Lighter(0.6), 'd': body.Darker(0.35)}
	bombArt[frame].draw(c, s.clip, x, y, z, pal, nil)
	if hasLamp {
		color := hex(0x7a1c1c)
		if s.view.tick/8%2 == 0 {
			color = alarmColor
		}
		s.drawText(c, "o", color, x+3, y, z)
		return
	}
	// The spark goes along the fuse, which gets shorter.
	left := min(b.fuse*3/fuseTicks, 2)
	for i := range left {
		s.drawText(c, "~", hex(0xc8a878), x+2+i, y, z)
	}
	s.drawText(c, []string{"*", "+", "x"}[s.view.tick/2%3], shaders.Gradient(fireColors[:3], shaders.Hash(s.view.tick/2, 3)), x+2+left, y, z)
}

func (s *arenaSprite) drawEnemy(c *gp.Canvas, e *enemy) {
	x, y := s.actorPos(e.place)
	tick := s.view.tick
	if e.wait > 0 && tick/2%2 == 0 { // It is just coming in.
		return
	}
	s.mirrors = append(s.mirrors, mirror{x, y})
	frame := tick / 7 % 2
	if e.typ == typeSpark || e.typ == typeFang {
		frame = tick / 4 % 2
	}
	pal := enemyPalette(e.typ)
	a := enemyArt[e.typ][frame]
	if e.dir == dirLeft {
		a = a.mirrored()
	}
	if e.stun > 0 {
		pal['a'] = mix(pal['a'], hex(0x8080a0), 0.6)
	}
	if e.typ == typeWisp { // One can see the floor through it.
		if bg, ok := c.ZPixel(max(x, 0), max(y, 0)).Px.Bg(); ok {
			pal['a'] = mix(pal['a'], bg, 0.25)
		}
	}
	a.draw(c, s.clip, x, y, enemyZ, pal, nil)
	if e.dir == dirUp && e.stun == 0 && e.typ != typeSpark { // It looks away.
		return
	}
	cols, ch := enemyEyes(e.dir, e.sees > 0, e.stun > 0, tick+31*e.x)
	color := ink
	if e.sees > 0 {
		color = hex(0xb00020)
	}
	for _, col := range cols {
		if s.clip.Contains(x+col, y+1) {
			c.DrawPixel(gp.NewPixelBg(rune(ch), color, pal['a']), x+col, y+1, enemyZ)
		}
	}
}

// playerArt returns the picture of what the player does now.
func (s *arenaSprite) playerArt() art {
	p := &s.view.world.player
	if s.wave {
		return []art{playerWave, playerDown[0]}[s.view.tick/6%2]
	}
	frame := 0
	if p.isMoving {
		frame = []int{1, 0, 2, 0}[p.walked/6%4]
	}
	switch p.dir {
	case dirUp:
		return playerUp[frame]
	case dirRight:
		return playerRight[frame]
	case dirLeft:
		return playerRight[frame].mirrored()
	}
	return playerDown[frame]
}

func (s *arenaSprite) drawPlayer(c *gp.Canvas) {
	w, tick := s.view.world, s.view.tick
	p := &w.player
	x, y := s.actorPos(p.place)
	if t := s.intro - dropTime; t < 16 { // The player comes down on a rope.
		rows := (16 - t) * 3 / 4
		for i := range y - rows {
			s.pixel(c, gp.NewPixel('|', hex(0xc8a878)), x+3, i, playerZ)
		}
		y -= rows
	}
	if p.dying > 0 && deathTicks-p.dying > 24 {
		return // Only the effects are left.
	}
	pal := playerPalette()
	var tint func(gp.Color) gp.Color
	if m := w.powers.Mystery; m > 180 || m > 0 && tick/3%2 == 0 {
		tint = func(c gp.Color) gp.Color {
			return mix(c, gp.ColorFromHSB(float32(tick%30)/30, 0.8, 1), 0.55)
		}
	}
	if p.dying > 0 && tick/2%2 == 0 {
		tint = func(gp.Color) gp.Color { return white }
	}
	s.mirrors = append(s.mirrors, mirror{x, y})
	s.drawGhosts(c)
	a := s.playerArt()
	a.draw(c, s.clip, x, y, playerZ, pal, tint)
	back := dirNone // The scarf flies behind them, or with a blast wave.
	if p.isMoving {
		back = p.dir
	}
	if gust := s.view.gust(x-s.x0+tileW/2, y-s.y0+1); gust > 0 {
		back = dirLeft
	} else if gust < 0 {
		back = dirRight
	}
	if back != dirNone {
		wave := s.view.tick / 3 % 2
		switch back {
		case dirRight:
			s.drawText(c, []string{"~-", "-~"}[wave], scarfColor, x-1, y+1, playerZ)
		case dirLeft:
			s.drawText(c, []string{"-~", "~-"}[wave], scarfColor, x+tileW-1, y+1, playerZ)
		case dirDown:
			s.drawText(c, []string{"'", "`"}[wave], scarfColor, x+tileW-1, y, playerZ)
		case dirUp:
			s.drawText(c, []string{"s", "z"}[wave], scarfColor, x+2+wave, y+2, playerZ)
		}
	}
}

// drawAim draws a tile of an attack during the warning.
func (s *arenaSprite) drawAim(c *gp.Canvas, i, px, py int) {
	w := s.view.world
	pulse := 0.5 + 0.5*sin(float32(s.view.tick)*0.5-float32(w.extras.aim[i])*0.12)
	for dy := range tileH {
		for dx := range tileW {
			if !s.clip.Contains(px+dx, py+dy) {
				continue
			}
			old := c.ZPixel(px+dx, py+dy)
			bg, _ := old.Px.Bg()
			p := old.Px.WithBg(mix(bg, alarmColor, 0.25+0.4*pulse))
			if dy == 1 && (dx == 2 || dx == 3) && old.Px.Char == ' ' {
				p = p.WithChar('!').WithFg(lampColor)
			}
			c.DrawPixel(p, px+dx, py+dy, old.Z)
		}
	}
}
