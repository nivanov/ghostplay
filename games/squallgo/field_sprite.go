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

import gp "github.com/nivanov/ghostplay"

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

// fieldRows is the height of the field in characters, and statusRows the height of
// the status line below it.
const (
	fieldRows  = fieldH / 2
	statusRows = 2
)

// fieldOrigin returns the position of the top left character of the field in a
// screen of this size.
func fieldOrigin(width, height int) (x, y int) {
	return (width - fieldW) / 2, max((height-fieldRows-statusRows)/2, 0)
}

// newFieldSprite draws the world that w returns: fog, boss, creatures, skiff, shots,
// sparks and threats. The sky, the sea, the rain and the bolt are not part of it.
// Where it draws nothing, what was on the canvas stays.
func newFieldSprite(w func() *world) *gp.CanvasSprite {
	return gp.NewCanvasSprite("field", func(ctx gp.SceneObjectContext) {
		if wd := w(); wd != nil {
			c := ctx.Canvas()
			x, y := fieldOrigin(c.Width(), c.Height())
			drawField(c, wd, x, y)
		}
	}, nil)
}

// fieldPainter draws a world. ox and oy are the dot of the canvas where the field starts.
type fieldPainter struct {
	c      *gp.Canvas
	w      *world
	ox, oy int

	bossEyes bool // Only the eyes of the boss are drawn.
}

// at returns the dot of the canvas for a position of the world.
func (f fieldPainter) at(p vec) (int, int) { return f.ox + p.x.dots(), f.oy + p.y.dots() }

// lookAt returns where the skiff is, seen from x: -1, 0 or 1.
func (f fieldPainter) lookAt(x fix) int {
	switch d := f.w.skiff.x - x; {
	case d < -toFix(6):
		return -1
	case d > toFix(6):
		return 1
	}
	return 0
}

// drawField draws a world with the top left of its field at the character (x, y).
func drawField(c *gp.Canvas, w *world, x, y int) {
	drawFieldEyes(c, w, x, y, false)
}

// drawFieldEyes draws like drawField. With bossEyes, only the eyes of the boss are there.
func drawFieldEyes(c *gp.Canvas, w *world, x, y int, bossEyes bool) {
	f := fieldPainter{c: c, w: w, ox: x, oy: 2 * y, bossEyes: bossEyes}
	f.buoys(x, y)
	for _, b := range w.fogs {
		bx, by := f.at(b.pos)
		strength := min(float32(b.left)/60, 1)
		drawFog(c, bx, by, b.w, b.h, zFog, w.time, colFog, strength)
	}
	f.boss()
	for i := range w.threats {
		f.threat(&w.threats[i])
	}
	for i := range w.creatures {
		f.creature(&w.creatures[i])
	}
	f.skiff()
	f.shots()
	for i, s := range w.sparks {
		sx, sy := f.at(s.pos)
		drawSpark(c, sx, sy, zSpark, (s.age/8+i)%2)
	}
}

// buoys marks the left and right edge of the field, if the screen is wider than it.
func (f fieldPainter) buoys(x, y int) {
	for row := range fieldRows {
		ch, col := ':', blend(colBuoy, colBlack, 0.55)
		if (row+f.w.time/40)%6 == 0 {
			ch, col = 'o', colBuoy
		}
		for _, bx := range [...]int{x - 1, x + fieldW} {
			putChar(f.c, bx, 2*(y+row), zBuoys, ch, col)
		}
	}
}

func (f fieldPainter) creature(cr *creature) {
	if cr.state == stWaiting {
		return
	}
	x, y := f.at(cr.pos)
	t := f.w.time
	period := 32
	l := creatureLook{
		look: f.lookAt(cr.pos.x), glow: cr.glow, eyesOnly: cr.hidden, tick: t,
		cracked: cr.kind == hailback && cr.health < 2,
	}
	if cr.state == stDiving {
		l.dive, period = true, 10
	}
	if cr.state == stWarning {
		l.lit = true
		x += t/3%2*2 - 1
	}
	switch {
	case cr.kind == gustling:
		period /= 3
	case cr.kind == murk:
		period = 45
	case cr.kind == stormcrown:
		l.points = f.w.crownUp
		period = 90
	}
	if cr.flash > 0 {
		l.style = whiteStyle
	}
	drawCreature(f.c, cr.kind, (t/period+cr.id)%6, x, y, zCreature, l)
}

func (f fieldPainter) skiff() {
	s := &f.w.skiff
	// A safe skiff blinks.
	if !s.alive || s.safe/6%2 == 1 {
		return
	}
	dir := 0
	switch {
	case s.vx > 0:
		dir = 1
	case s.vx < 0:
		dir = -1
	}
	drawSkiff(f.c, f.ox+s.x.dots(), f.oy+skiffY, zSkiff,
		skiffLook{sparks: s.sparks, dir: dir, tick: f.w.time, spray: true})
}

func (f fieldPainter) shots() {
	for _, s := range f.w.shots {
		x, y := f.at(s.pos)
		drawShot(f.c, x, y, zShot)
	}
	for _, s := range f.w.enemyShots {
		x, y := f.at(s.pos)
		drawEnemyShot(f.c, x, y, zShot)
	}
	for _, h := range f.w.hail {
		x, y := f.at(h.pos)
		drawHail(f.c, x, y, zShot)
	}
}

// drawShot draws a shot of the skiff, 1x3 dots around (x, y).
func drawShot(c *gp.Canvas, x, y, z int) {
	putDot(c, x, y-1, z, colWhite)
	putDot(c, x, y, z, colSpark)
	putDot(c, x, y+1, z, colSparkEdge)
}

// drawEnemyShot draws an enemy shot: a white core of 1x2 dots, as large as what
// hits, in a coat of the danger color and a dark rim. The white is seen on every
// sky, also where #FF5577 alone is weak.
func drawEnemyShot(c *gp.Canvas, x, y, z int) {
	for _, d := range [...][2]int{{-1, -1}, {1, -1}, {-1, 0}, {1, 0}, {0, -2}} {
		putDot(c, x+d[0], y+d[1], z, colDanger)
	}
	putDot(c, x, y-1, z, colDangerCore)
	putDot(c, x, y, z, colDangerCore)
	outlineDanger(c, x-1, y-2, x+1, y, z)
}

// outlineDanger gives the dangers inside of a box of dots a dark rim.
func outlineDanger(c *gp.Canvas, x0, y0, x1, y1, z int) {
	danger := func(x, y int) bool {
		if x < x0 || x > x1 || y < y0 || y > y1 {
			return false
		}
		col, ok := dotAt(c, x, y)
		return ok && (col == colDanger || col == colDangerCore)
	}
	for y := y0 - 1; y <= y1+1; y++ {
		for x := x0 - 1; x <= x1+1; x++ {
			if !danger(x, y) && (danger(x-1, y) || danger(x+1, y) || danger(x, y-1) || danger(x, y+1)) {
				putDot(c, x, y, z, colDangerEdge)
			}
		}
	}
}

// drawHail draws a hailstone: a white core of 2x2 dots in the danger color.
func drawHail(c *gp.Canvas, x, y, z int) {
	for _, d := range [...][2]int{{-1, -2}, {0, -2}, {-2, -1}, {-2, 0}, {1, -1}, {1, 0}, {-1, 1}, {0, 1}} {
		putDot(c, x+d[0], y+d[1], z, colDanger)
	}
	for dy := -1; dy <= 0; dy++ {
		for dx := -1; dx <= 0; dx++ {
			putDot(c, x+dx, y+dy, z, colDangerCore)
		}
	}
	outlineDanger(c, x-2, y-2, x+1, y+1, z)
}

// drawSpark draws a falling spark with a blue edge. frame is 0 or 1 and makes it twinkle.
func drawSpark(c *gp.Canvas, x, y, z, frame int) {
	edge := [...][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}
	if frame == 1 {
		edge = [...][2]int{{-1, -1}, {1, -1}, {-1, 1}, {1, 1}}
	}
	for _, d := range edge {
		putDot(c, x+d[0], y+d[1], z, colSparkEdge)
	}
	putDot(c, x, y, z, colSpark)
}

// artNoise returns a value from 0 to 1 that changes smoothly with x and y.
func artNoise(x, y float32) float32 {
	hash := func(a, b int) float32 {
		h := uint32(a)*374761393 + uint32(b)*668265263
		h = (h ^ h>>13) * 1274126177
		return float32(h>>24) / 255
	}
	ix, iy := int(x+1000)-1000, int(y+1000)-1000
	fx, fy := x-float32(ix), y-float32(iy)
	top := hash(ix, iy) + (hash(ix+1, iy)-hash(ix, iy))*fx
	bottom := hash(ix, iy+1) + (hash(ix+1, iy+1)-hash(ix, iy+1))*fx
	return top + (bottom-top)*fy
}

// drawFog draws a ragged bank of w x h dots around (cx, cy). strength from 0 to 1
// is how thick it is. Its edges change slowly.
func drawFog(c *gp.Canvas, cx, cy, w, h, z, tick int, col gp.Color, strength float32) {
	if w <= 0 || h <= 0 {
		return
	}
	drift := float32(tick) / 50
	for y := cy - h/2 - 1; y <= cy+h/2; y++ {
		for x := cx - w/2 - 1; x <= cx+w/2; x++ {
			dx, dy := 2*float32(x-cx)/float32(w), 2*float32(y-cy)/float32(h)
			n := artNoise(float32(x)/4+drift, float32(y)/3)
			d := dx*dx + dy*dy + (n-0.5)*0.9
			if d >= 1 {
				continue
			}
			// 4 steps of thickness, so that few characters change.
			thick := float32(int(min(1.2-d, 1)*(0.65+0.35*n)*4+1)) / 4
			under, ok := dotAt(c, x, y)
			if !ok {
				under = colBlack
			}
			putDot(c, x, y, z, blend(under, col, min(thick, 1)*0.9*strength))
		}
	}
}

// boss draws the parts: first the wire, then the bodies, then what is on them.
func (f fieldPainter) boss() {
	w := f.w
	if w.boss == bossNone {
		return
	}
	var bodyX fix
	for _, p := range w.parts {
		if p.kind == partBody {
			bodyX = p.pos.x
		}
	}
	layer := func(k partKind) int {
		switch k {
		case partWire:
			return 0
		case partBody, partCoil, partCoda, partEyes:
			return 1
		}
		return 2
	}
	for n := range 3 {
		for _, p := range w.parts {
			if !p.alive || layer(p.kind) != n {
				continue
			}
			x, y := f.at(p.pos)
			if p.kind == partLid && w.boss == bossKettle && kettleLifted(w) {
				y -= 4 // The lid is up while the Kettle can be hurt.
			}
			drawBossPart(f.c, x, y, zBoss+n, p, bossLook{
				boss: w.boss, phase: w.bossPhase, hush: f.bossEyes, look: f.lookAt(p.pos.x), tick: w.time, flip: p.pos.x < bodyX,
			})
		}
	}
	f.hurtMarks()
}

// kettleLifted reports whether the body of Old Kettle can be hurt.
func kettleLifted(w *world) bool {
	for i := range w.parts {
		if w.parts[i].kind == partBody {
			return hurts(&w.parts[i])
		}
	}
	return false
}

// hurtMarks puts bright corners around the parts of a boss that can be hurt now.
// The eyes of Mother Murk are left out: open eyes say it, and a mark would tell
// which pair is the real one.
func (f fieldPainter) hurtMarks() {
	if f.bossEyes {
		return
	}
	col := colSpark
	if f.w.time/12%2 == 1 {
		col = colSparkEdge
	}
	for i := range f.w.parts {
		p := &f.w.parts[i]
		if !hurts(p) || p.kind == partEyes || p.kind == partLid || p.kind == partWire {
			continue
		}
		x, y := f.at(p.pos)
		left, right := x-p.w/2-1, x+(p.w+1)/2
		top, bottom := (y-p.h/2)/2-1, (y+(p.h+1)/2)/2+1
		for _, m := range [...]struct {
			x, y int
			ch   rune
		}{
			{left, top, '┌'}, {left + 1, top, '─'}, {right, top, '┐'}, {right - 1, top, '─'},
			{left, bottom, '└'}, {left + 1, bottom, '─'}, {right, bottom, '┘'}, {right - 1, bottom, '─'},
		} {
			putChar(f.c, m.x, 2*m.y, zBoss+3, m.ch, col)
		}
	}
}

// threat draws the warning of an attack, which shows where it will hit, or the attack.
func (f fieldPainter) threat(t *threat) {
	box := boxAt(t.pos, t.w, t.h)
	left, top := f.ox+box.x, f.oy+box.y
	if t.warn > 0 {
		f.warning(t, left, top)
		return
	}
	tick := f.w.time
	w, h := max(t.w, 1), max(t.h, 1)
	switch t.kind {
	case threatColumn: // Hot rain: streaks in each column, the whole box hits.
		for x := range w {
			offset := x * x * 7 % 13
			for y := range h {
				col := colDanger
				if x > 0 && x < w-1 && ((y-tick+offset)%13+13)%13 < 3 {
					col = colDangerCore
				}
				putDot(f.c, left+x, top+y, zShot, col)
			}
		}
	case threatIcicle: // A spike with a white core.
		for y := range h {
			half := (w*(h-y) + h - 1) / (2 * h)
			for x := w/2 - half; x <= w/2+half; x++ {
				col := colDanger
				if artAbs(x-w/2) < half/2 || x == w/2 && y < h-1 {
					col = colDangerCore
				}
				putDot(f.c, left+x, top+y, zShot, col)
			}
		}
	case threatCharge: // A crackling wall that runs on the sea.
		for x := range w {
			if fx := box.x + x; fx >= t.gapLo && fx < t.gapHi {
				continue
			}
			jag := int(artNoise(float32(x)+float32(tick)/3, float32(tick)/5) * float32(h))
			for y := range h {
				switch {
				case y == min(jag, h-1):
					putDot(f.c, left+x, top+y, zShot, colDangerCore)
				case y > jag-2:
					putDot(f.c, left+x, top+y, zShot, colDanger)
				case (x+y+tick/3)%4 == 0:
					putChar(f.c, left+x, top+y, zShot, '^', colDanger)
				}
			}
		}
	case threatSwoop: // A ragged shadow with two eyes.
		for y := range h {
			for x := range w {
				dx, dy := 2*float32(x)/float32(w)-1, 2*float32(y)/float32(h)-1
				n := artNoise(float32(x)/3+float32(tick)/6, float32(y)/2)
				if dx*dx+dy*dy+(n-0.5)*0.5 < 1 {
					putDot(f.c, left+x, top+y, zShot, colDanger)
				}
			}
		}
		for _, x := range [...]int{w / 3, w * 2 / 3} {
			putDot(f.c, left+x, top+h/2, zShot, colDangerCore)
			putDot(f.c, left+x, top+h/2-1, zShot, colDangerCore)
		}
	}
	outlineDanger(f.c, left, top, left+w-1, top+h-1, zShot)
}

// warning marks the box of a threat. It blinks faster shortly before it hits.
func (f fieldPainter) warning(t *threat, left, top int) {
	rate := 10
	if t.warn*3 < t.warnAll {
		rate = 4
	}
	col := colDanger
	if t.warn/rate%2 == 1 {
		col = blend(colDanger, colBlack, 0.25)
	}
	w, h := max(t.w, 1), max(t.h, 1)
	sea := f.oy + fieldH - 2
	glow := float32(0.3)
	if t.warn/rate%2 == 1 {
		glow = 0.16
	}
	// tint colors the ground of a box of dots, to show where the hit will be.
	tint := func(x0, y0, wide, high int) {
		for y := y0 >> 1; y <= (y0+high-1)>>1; y++ {
			for x := x0; x < x0+wide; x++ {
				tintCell(f.c, x, y, glow)
			}
		}
	}
	mark := func(x, y int, ch rune) { // On the dark of the rim, so that it stands out.
		if _, ok := cellAt(f.c, x, y, zShot); ok {
			f.c.DrawPixel(gp.NewPixelBg(ch, col, colDangerEdge), x, y>>1, zShot)
		}
	}
	arrow := '!'
	switch {
	case t.vel.x > 0:
		arrow = '>'
	case t.vel.x < 0:
		arrow = '<'
	}
	switch t.kind {
	case threatColumn, threatSwoop: // Its box and the edges of it.
		tint(left, top, w, h)
		for y := 0; y < h; y += 4 {
			mark(left, top+y, ':')
			mark(left+w-1, top+y, ':')
		}
		for x := 1; x < w-1; x += 3 {
			mark(left+x, min(top+h-1, sea), arrow)
		}
	case threatIcicle: // A line down to the sea.
		tint(left, top+h, w, max(sea+2-top-h, 0))
		for y := top + h; y < sea; y += 4 {
			mark(left+w/2, y, ':')
		}
		for x := range w {
			mark(left+x, sea, '_')
		}
		mark(left+w/2, sea, '!')
	case threatFan: // A mark on the sea where each shot will come down.
		x, y := f.at(t.pos)
		for i := -2; i <= 2; i++ {
			land := t.pos.x + t.vel.x + toFix(i*t.w)
			end := f.ox + land.dots()
			if end < f.ox || end >= f.ox+fieldW {
				continue
			}
			mark(x+(end-x)/5, y+(sea-y)/5, '*')
			tint(end-1, sea-4, 3, 6)
			mark(end, sea, '!')
		}
	case threatCharge: // The stretch of sea that it will run over, with its gap.
		for x := boxAt(t.pos, t.w, t.h).x; x >= 0 && x < fieldW; x += sideOf(t.vel.x < 0) {
			if x < t.gapLo || x >= t.gapHi {
				tint(f.ox+x, top, 1, h)
				mark(f.ox+x, min(top+h-1, sea), []rune{arrow, '_'}[x%2])
			}
		}
	}
}

// tintCell mixes the danger color into the colors of a cell of the sky or of the
// sea. The mix is never the danger color itself. Things stay as they are.
func tintCell(c *gp.Canvas, x, y int, f float32) {
	old, ok := cellAt(c, x, 2*y, zShot)
	if !ok || old.Z >= zCreature {
		return
	}
	bg, has := old.Px.Bg()
	if !has {
		return
	}
	fg := old.Px.Fg
	if old.Px.Char == '▀' || old.Px.Char == '▄' || old.Px.Char == '█' { // Half a cell of sky.
		fg = blend(fg, colDanger, f)
	}
	c.DrawPixel(gp.NewPixelBg(old.Px.Char, fg, blend(bg, colDanger, f)), x, y, old.Z)
}
