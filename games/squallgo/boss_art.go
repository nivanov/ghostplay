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
	"math"

	gp "github.com/nivanov/ghostplay"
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

// partSizes are the sizes of the pictures of boss parts, in dots. The body of the
// Eye is larger, see bossPartSizeOf. Pictures scale to other sizes of a part.
var partSizes = [...][2]int{
	partBody:   {40, 20},
	partLid:    {22, 6},
	partSpout:  {12, 8},
	partIcicle: {5, 10},
	partEyes:   {16, 6},
	partCoil:   {30, 18},
	partCoda:   {30, 18},
	partWire:   {36, 10},
	partIris:   {12, 10},
}

// bossPartSize returns the size of the picture of a part.
func bossPartSize(kind partKind) (w, h int) { return partSizes[kind][0], partSizes[kind][1] }

// bossPartSizeOf is bossPartSize with the sizes that differ for one boss.
func bossPartSizeOf(boss bossKind, kind partKind) (w, h int) {
	if boss == bossEye && kind == partBody {
		return 44, 24
	}
	return bossPartSize(kind)
}

// bossLook is what changes the picture of a boss part, apart from the part itself.
type bossLook struct {
	boss  bossKind
	phase int // 1 or 2.
	look  int // -1, 0 or 1: where the skiff is.
	tick  int
	flip  bool // The spout points to the left.
	style artStyle
}

// partPainter draws one part. x and y are dots inside of its box.
type partPainter struct {
	c          *gp.Canvas
	left, top  int
	w, h, z    int
	st         artStyle
	fw, fh, cx float64 // Size and middle, as floats.
}

func (p *partPainter) dot(x, y int, col gp.Color) {
	putDot(p.c, p.left+x, p.top+y, p.z, p.st.apply(col))
}

func (p *partPainter) char(x, y int, ch rune, col gp.Color) {
	putChar(p.c, p.left+x, p.top+y, p.z, ch, p.st.apply(col))
}

// fill calls f for each dot of the box with the position from 0 to 1.
func (p *partPainter) fill(f func(u, v float64) (gp.Color, bool)) {
	for y := range p.h {
		for x := range p.w {
			if col, ok := f((float64(x)+0.5)/p.fw, (float64(y)+0.5)/p.fh); ok {
				p.dot(x, y, col)
			}
		}
	}
}

// lobe is an ellipse of a cloud, in parts of the box.
type lobe struct{ x, y, rx, ry float64 }

// cloud draws a union of lobes with light from above.
func (p *partPainter) cloud(col gp.Color, lobes []lobe) {
	p.fill(func(u, v float64) (gp.Color, bool) {
		best, ny := 9.0, 0.0
		for _, l := range lobes {
			dx, dy := (u-l.x)/l.rx, (v-l.y)/l.ry
			if d := dx*dx + dy*dy; d <= 1 && d < best {
				best, ny = d, dy
			}
		}
		switch {
		case best > 1:
			return col, false
		case v > 0.86:
			return blend(col, colPupil, 0.45), true
		case best > 0.55 && ny < -0.3:
			return blend(col, colWhite, 0.45), true
		case v > 0.68:
			return blend(col, colPupil, 0.22), true
		}
		return col, true
	})
}

// eye draws an eye with its center at (x, y), rx and ry in dots. lid from 0 (open)
// to 1 closes it from above.
func (p *partPainter) eye(x, y, rx, ry, look int, lid float64, white, pupil gp.Color) {
	for dy := -ry; dy <= ry; dy++ {
		for dx := -rx; dx <= rx; dx++ {
			ex, ey := float64(dx)/(float64(rx)+0.4), float64(dy)/(float64(ry)+0.4)
			if ex*ex+ey*ey > 1 {
				continue
			}
			col := white
			if px := dx - look*max(rx-1, 0); px >= -1 && px <= 0 && dy >= 0 && dy <= 1 {
				col = pupil
			}
			if float64(dy+ry) < lid*float64(2*ry+1) {
				col = colPupil
			}
			p.dot(x+dx, y+dy, col)
		}
	}
}

// brow draws a thick line from (x0, y0) to (x1, y1).
func (p *partPainter) brow(x0, y0, x1, y1 int, col gp.Color) {
	n := max(artAbs(x1-x0), artAbs(y1-y0), 1)
	for i := range n + 1 {
		p.dot(x0+(x1-x0)*i/n, y0+(y1-y0)*i/n, col)
	}
}

func artAbs(n int) int { return max(n, -n) }

// face draws 2 eyes, brows and a mouth around the middle of the box. angry is
// the slant of the brows in dots: above 0 they go down to the middle.
func (p *partPainter) face(l bossLook, eyeY, gap, rx, ry, angry int, white gp.Color) {
	mid := p.w / 2
	lid := 0.0
	if l.phase < 2 {
		lid = 0.3
	}
	for _, side := range [...]int{-1, 1} {
		x := mid + side*gap
		if side > 0 && p.w%2 == 0 {
			x--
		}
		p.eye(x, eyeY, rx, ry, l.look, lid, white, colPupil)
		out, in := x+side*(rx+1), x-side*rx
		p.brow(out, eyeY-ry-1-max(-angry, 0), in, eyeY-ry-1+max(angry, 0)-max(-angry, 0)*2, colPupil)
	}
}

// mouth draws a mouth of w dots around the middle. open is its height, and teeth
// are drawn if it is 3 or more. curve above 0 is a smile.
func (p *partPainter) mouth(y, w, open, curve int) {
	left := (p.w - w) / 2
	for x := range w {
		bend := 0
		if x == 0 || x == w-1 {
			bend = -curve
		}
		for dy := range open {
			col := colPupil
			if open >= 3 && (dy == 0 && x%2 == 1 || dy == open-1 && x%2 == 0) {
				col = colWhite
			}
			if open >= 3 && (x == 0 || x == w-1) && (dy == 0 || dy == open-1) {
				continue
			}
			p.dot(left+x, y+dy+bend, col)
		}
	}
}

// drawBossPart draws a part with its center at the dot (x, y). A part without a
// size has the one of bossPartSizeOf.
func drawBossPart(c *gp.Canvas, x, y, z int, part bossPart, l bossLook) {
	w, h := part.w, part.h
	if w <= 0 || h <= 0 {
		w, h = bossPartSizeOf(l.boss, part.kind)
	}
	st := l.style
	if part.flash > 0 {
		st = whiteStyle
	}
	p := &partPainter{c: c, left: x - w/2, top: y - h/2, w: w, h: h, z: z, st: st, fw: float64(w), fh: float64(h)}
	switch part.kind {
	case partBody:
		switch l.boss {
		case bossChandelier:
			p.chandelier(l)
		case bossEye:
			p.stormEye(part, l)
		default:
			p.kettle(l)
		}
	case partLid:
		if l.boss == bossEye {
			p.eyeLid(part.open, l)
		} else {
			p.lid()
		}
	case partSpout:
		p.spout(l.flip)
	case partIcicle:
		p.icicle()
	case partEyes:
		p.murkEyes(part, l)
	case partCoil:
		p.thunderhead(colCoil, false, l)
	case partCoda:
		p.thunderhead(colCoda, true, l)
	case partWire:
		p.wire(l.tick)
	case partIris:
		p.iris(l)
	}
}

// kettle is a fat cloud with a face.
func (p *partPainter) kettle(l bossLook) {
	col := colKettle
	if l.phase == 2 {
		col = blend(col, rgbHex(0x6B3F66), 0.4)
	}
	p.cloud(col, []lobe{
		{0.5, 0.6, 0.4, 0.4}, {0.22, 0.6, 0.22, 0.3}, {0.78, 0.6, 0.22, 0.3},
		{0.33, 0.33, 0.2, 0.3}, {0.67, 0.33, 0.2, 0.3}, {0.5, 0.28, 0.2, 0.28},
		{0.09, 0.72, 0.09, 0.16}, {0.91, 0.72, 0.09, 0.16},
	})
	white, angry, eyeY := colEye, 0, p.h*9/20
	if l.phase == 2 {
		white, angry = colLitEye, 3
	}
	p.face(l, eyeY, p.w*7/40, 3, 2, angry, white)
	my := p.h * 14 / 20
	if l.phase == 2 {
		p.mouth(my, p.w*2/5, 4, -1)
		for i := range 4 { // Steam.
			x := p.w/6 + i*p.w*2/9
			p.char(x, -2-2*((l.tick/10+i)%2), '~', colWhite)
		}
		return
	}
	// It whistles: a round mouth and notes that leave it.
	for _, d := range [...][2]int{{-1, 0}, {0, 0}, {-2, 1}, {1, 1}, {-2, 2}, {1, 2}, {-1, 3}, {0, 3}} {
		p.dot(p.w/2+d[0], my+d[1], colPupil)
	}
	for i := range 3 {
		if (l.tick/15+i)%3 == 0 {
			p.char(p.w/2+4+i*3, my-i, '~', colWhite)
		}
	}
}

func (p *partPainter) lid() {
	p.fill(func(u, v float64) (gp.Color, bool) {
		dx := u - 0.5
		switch {
		case v < 0.4: // The knob.
			return blend(colBrass, colWhite, 0.4), math.Abs(dx) < 0.13
		case v > 0.8: // The rim.
			return blend(colBrass, colPupil, 0.35), true
		}
		dy := (0.85 - v) / 0.5
		in := dx*dx/0.2+dy*dy <= 1
		if u > 0.22 && u < 0.36 {
			return blend(colBrass, colWhite, 0.5), in
		}
		return colBrass, in
	})
}

func (p *partPainter) spout(flip bool) {
	p.fill(func(u, v float64) (gp.Color, bool) {
		if flip {
			u = 1 - u
		}
		if v < 0.2 { // The lip.
			return blend(colBrass, colWhite, 0.5), u > 0.6
		}
		mid := 0.12 + 0.72*(1-v)
		thick := 0.14 + 0.12*v
		d := u - mid
		if d < -thick*0.3 {
			return blend(colBrass, colWhite, 0.3), d > -thick-0.08
		}
		return blend(colBrass, colPupil, 0.25*float32(v)), d < thick
	})
}

// chandelier is a crown of ice with 5 points and a cold face.
func (p *partPainter) chandelier(l bossLook) {
	p.fill(func(u, v float64) (gp.Color, bool) {
		// Each point has a light and a dark side.
		facet := math.Mod(u*5+0.05*math.Floor(v*6), 1)
		col := colIce
		switch {
		case facet < 0.25:
			col = blend(colIce, colWhite, 0.65)
		case facet > 0.75:
			col = blend(colIce, rgbHex(0x3F7FB0), 0.35)
		}
		if v >= 0.4 {
			// The band gets narrower to the bottom.
			if v > 0.9 {
				return blend(col, colPupil, 0.3), math.Abs(u-0.5) < 0.38
			}
			return col, math.Abs(u-0.5) < 0.52-0.16*v
		}
		// 5 points, the middle one is the highest.
		for i := range 5 {
			cx := 0.1 + 0.2*float64(i)
			tip := []float64{0.16, 0.08, 0, 0.08, 0.16}[i]
			if v > tip && math.Abs(u-cx) < 0.1*(v-tip)/(0.4-tip)+0.012 {
				return col, true
			}
		}
		return col, false
	})
	white, angry := colEye, 1
	if l.phase == 2 {
		white, angry = colLitEye, 3
	}
	eyeY := p.h * 13 / 20
	p.face(l, eyeY, p.w*6/40, 3, 1, angry, white)
	if l.phase == 2 {
		p.mouth(eyeY+3, p.w/3, 3, -1)
		crack := rgbHex(0x2B5275)
		p.brow(p.w/4, p.h*2/5, p.w/4+3, p.h*2/5+3, crack)
		p.brow(p.w/4+3, p.h*2/5+3, p.w/4, p.h*2/5+6, crack)
		p.brow(p.w*3/4, p.h-2, p.w*3/4+2, p.h*3/5, crack)
		p.brow(p.w*3/4+2, p.h*3/5, p.w*3/4+5, p.h/2, crack)
		return
	}
	p.mouth(eyeY+4, p.w/5, 1, -1)
}

func (p *partPainter) icicle() {
	p.fill(func(u, v float64) (gp.Color, bool) {
		half := 0.5*(1-v) + 0.08
		d := u - 0.5
		switch {
		case math.Abs(d) > half:
			return colIce, false
		case v < 0.15:
			return blend(colIce, rgbHex(0x3F7FB0), 0.4), true
		case d < -0.05:
			return blend(colIce, colWhite, 0.7), true
		}
		return colIce, true
	})
}

// murkEyes is a pair of eyes in its own bank of fog. Closed eyes can't be hurt.
func (p *partPainter) murkEyes(part bossPart, l bossLook) {
	// The fog lets the sky shine through.
	rx, ry := p.w+2, p.h*2
	if l.phase == 2 {
		rx, ry = p.w*3/4, p.h*3/2
	}
	drawFog(p.c, p.left+p.w/2, p.top+p.h/2, 2*rx, 2*ry, p.z, l.tick, p.st.apply(colMurkFog), 1)
	iris := rgbHex(0xE8F28C)
	shut := part.blink || !part.open
	for _, side := range [...]int{0, 1} {
		cx := p.w/4 - 1 + side*(p.w/2+1)
		if shut {
			slant := 1 - 2*side
			p.brow(cx-3, p.h/2-slant, cx+3, p.h/2+slant, blend(iris, colMurkFog, 0.35))
			continue
		}
		for y := range p.h {
			for dx := -3; dx <= 3; dx++ {
				ex, ey := float64(dx)/3.6, (float64(y)+0.5-p.fh/2)/(p.fh/2)
				// The lids hang to the outer side: a sad, heavy look.
				outer := float64(dx*(2*side-1)) / 3
				if ex*ex+ey*ey > 1 || float64(y) < 1+outer && l.phase < 2 {
					continue
				}
				col := iris
				if dx == l.look && y >= p.h/3 {
					col = colPupil
				}
				p.dot(cx+dx, y, col)
			}
		}
	}
}

// thunderhead is Coil, who grins, or Coda, who frowns.
func (p *partPainter) thunderhead(col gp.Color, coda bool, l bossLook) {
	anvil := []lobe{
		{0.5, 0.2, 0.5, 0.17}, {0.5, 0.45, 0.28, 0.32}, {0.34, 0.68, 0.24, 0.24},
		{0.66, 0.68, 0.24, 0.24}, {0.5, 0.72, 0.3, 0.28},
	}
	if coda {
		anvil = []lobe{
			{0.5, 0.15, 0.3, 0.16}, {0.28, 0.3, 0.24, 0.22}, {0.72, 0.3, 0.24, 0.22},
			{0.5, 0.52, 0.36, 0.36}, {0.17, 0.66, 0.17, 0.2}, {0.83, 0.66, 0.17, 0.2}, {0.5, 0.75, 0.32, 0.24},
		}
	}
	p.cloud(col, anvil)
	white, angry := colEye, 1
	if coda {
		angry = -1
	}
	if l.phase == 2 {
		white, angry = colLitEye, 3
	}
	eyeY := p.h * 9 / 18
	p.face(l, eyeY, p.w*5/30, 2, 2, angry, white)
	curve := 1
	if coda {
		curve = -1
	}
	if l.phase == 2 {
		p.mouth(eyeY+4, p.w/3, 3, curve)
	} else {
		p.mouth(eyeY+5, p.w/4, 1, curve)
	}
	// Bolts below its base.
	for i, x := range [...]int{p.w / 4, p.w * 3 / 4} {
		if (l.tick/8+i)%3 != 0 {
			p.char(x, p.h, '/', colSpark)
			p.char(x-1, p.h+2, '/', colSparkEdge)
		}
	}
}

// wire sags from the top corners of its box to the bottom.
func (p *partPainter) wire(tick int) {
	prev := 0
	for x := range p.w {
		t := 2*(float64(x)+0.5)/p.fw - 1
		y := int((1 - t*t) * float64(p.h-1))
		if x == 0 {
			prev = y
		}
		for yy := min(prev, y); yy <= max(prev, y); yy++ {
			p.dot(x, yy, colSpark)
		}
		prev = y
		switch (x*7 + tick/3) % 19 {
		case 0:
			p.char(x, y, '*', colWhite)
		case 5:
			p.char(x, y+2, '\'', colSparkEdge)
		}
	}
}

// stormEye is the storm itself: spiral arms around one eye.
func (p *partPainter) stormEye(part bossPart, l bossLook) {
	spin := float64(l.tick) / 90
	if l.phase == 2 {
		spin *= 2.5
	}
	p.fill(func(u, v float64) (gp.Color, bool) {
		dx, dy := 2*u-1, 2*v-1
		r := math.Hypot(dx, dy)
		arm := math.Sin(3*math.Atan2(dy, dx) + 7*r - spin)
		if r > 1 || r > 0.72 && arm < (r-0.72)*5-0.4 {
			return colStorm, false
		}
		col := blend(colStorm, colPupil, 0.25)
		switch {
		case arm > 0.5:
			col = blend(colStorm, colWhite, 0.45)
		case arm > -0.2:
			col = colStorm
		}
		if l.phase == 2 {
			col = blend(col, rgbHex(0x3A1060), 0.3)
		}
		return col, true
	})
	q := *p
	q.w, q.h = p.w*3/5, p.h/2
	q.fw, q.fh = float64(q.w), float64(q.h)
	q.left, q.top = p.left+(p.w-q.w)/2, p.top+(p.h-q.h)/2
	q.eyeLid(part.open || l.phase == 2, l)
}

// almond returns how far (u, v) is from the middle of the shape of an eye. Up to 1 is inside.
func almond(u, v float64) float64 {
	dx := 2*u - 1
	edge := 1 - dx*dx
	if edge <= 0 {
		return 9
	}
	return math.Abs(2*v-1) / math.Pow(edge, 0.7)
}

// eyeLid is the closed lid of the Eye, or the eye that it opens.
func (p *partPainter) eyeLid(open bool, l bossLook) {
	skin := blend(colStorm, colWhite, 0.25)
	p.fill(func(u, v float64) (gp.Color, bool) {
		d := almond(u, v)
		switch {
		case d > 1:
			return skin, false
		case open && d > 0.72:
			return colPupil, true
		case open:
			return colSclera, true
		}
		// The line where the lids meet.
		line := 0.55 + 0.3*(1-(2*u-1)*(2*u-1))
		switch {
		case math.Abs(v-line) < 0.6/p.fh:
			return colPupil, true
		case v < line-0.3:
			return blend(skin, colWhite, 0.35), true
		}
		return skin, true
	})
	if open {
		q := *p
		q.w, q.h = p.h, p.h*3/4
		q.fw, q.fh = float64(q.w), float64(q.h)
		q.left, q.top = p.left+(p.w-q.w)/2+l.look*p.w/8, p.top+(p.h-q.h)/2
		q.iris(l)
		return
	}
	for x := p.w / 4; x < p.w*3/4; x += 3 { // Lashes.
		t := 2*(float64(x)+0.5)/p.fw - 1
		p.dot(x, int((0.55+0.3*(1-t*t))*p.fh)+1, colPupil)
	}
}

func (p *partPainter) iris(l bossLook) {
	col := rgbHex(0xFFD25E)
	if l.phase == 2 {
		col = rgbHex(0xFF9A2E)
	}
	p.fill(func(u, v float64) (gp.Color, bool) {
		dx, dy := 2*u-1, 2*v-1
		r := dx*dx + dy*dy
		switch {
		case r > 1:
			return col, false
		case math.Abs(dx-0.2*float64(l.look)) < 0.22 && math.Abs(dy) < 0.75:
			return colPupil, true
		case math.Abs(dx+0.45) < 0.16 && math.Abs(dy+0.4) < 0.2:
			return colWhite, true
		case r > 0.6:
			return blend(col, colPupil, 0.35), true
		}
		return col, true
	})
}
