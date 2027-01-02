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

// Pictures have 2 colored dots in each character, one above the other. Positions
// of the functions here are in dots of the canvas: x is a column, y is 2 * row.

// artStyle changes the colors of a picture. The zero value draws it as it is.
type artStyle struct {
	dim   float32 // 0 to 1, how much darker.
	mono  bool    // Everything has the color below, for white hits and shape tests.
	color gp.Color
}

func (s artStyle) apply(c gp.Color) gp.Color {
	if s.mono {
		c = s.color
	}
	if s.dim > 0 {
		c = blend(c, colBlack, s.dim)
	}
	return c
}

var whiteStyle = artStyle{mono: true, color: rgbHex(0xFFFFFF)}

// halves returns the colors of the upper and lower dot of a pixel of the canvas.
func halves(px gp.Pixel) (top, bottom gp.Color, hasTop, hasBottom bool) {
	bg, has := px.Bg()
	top, bottom, hasTop, hasBottom = bg, bg, has, has
	switch px.Char {
	case '▀':
		top, hasTop = px.Fg, true
	case '▄':
		bottom, hasBottom = px.Fg, true
	case '█':
		top, bottom, hasTop, hasBottom = px.Fg, px.Fg, true, true
	}
	return
}

// cellAt returns the pixel below the dot, and false if it can't be drawn at z.
func cellAt(c *gp.Canvas, x, y, z int) (gp.ZPixel, bool) {
	if !c.ClipRect().Contains(x, y>>1) || !c.Rect().Contains(x, y>>1) {
		return gp.ZPixel{}, false
	}
	old := c.ZPixel(x, y>>1)
	return old, z >= old.Z
}

// putDot colors one dot. The other dot of the character keeps the color that it has.
func putDot(c *gp.Canvas, x, y, z int, col gp.Color) {
	old, ok := cellAt(c, x, y, z)
	if !ok {
		return
	}
	top, bottom, hasTop, hasBottom := halves(old.Px)
	if y&1 == 0 {
		top, hasTop = col, true
	} else {
		bottom, hasBottom = col, true
	}
	var px gp.Pixel
	switch {
	case hasTop && hasBottom && top == bottom:
		px = gp.NewPixelBg(' ', top, top)
	case hasTop && hasBottom:
		px = gp.NewPixelBg('▀', top, bottom)
	case hasTop:
		px = gp.NewPixel('▀', top)
	default:
		px = gp.NewPixel('▄', bottom)
	}
	c.DrawPixel(px, x, y>>1, z)
}

// putChar draws a character over the dots. Its background is the color of the dot at y.
func putChar(c *gp.Canvas, x, y, z int, ch rune, fg gp.Color) {
	old, ok := cellAt(c, x, y, z)
	if !ok {
		return
	}
	top, bottom, hasTop, hasBottom := halves(old.Px)
	bg, has := top, hasTop
	if y&1 == 1 {
		bg, has = bottom, hasBottom
	}
	px := gp.NewPixel(ch, fg)
	if has {
		px = gp.NewPixelBg(ch, fg, bg)
	}
	c.DrawPixel(px, x, y>>1, z)
}

// dotAt returns the color of a dot, for things that let the background shine through.
func dotAt(c *gp.Canvas, x, y int) (gp.Color, bool) {
	if !c.Rect().Contains(x, y>>1) {
		return gp.Color{}, false
	}
	top, bottom, hasTop, hasBottom := halves(c.ZPixel(x, y>>1).Px)
	if y&1 == 0 {
		return top, hasTop
	}
	return bottom, hasBottom
}

// eyeAt is the top left dot of an eye in a picture.
type eyeAt struct{ x, y int }

// creaturePic is one picture. Letters of the rows: a body, c light, d dark,
// f face, m mouth. A dot is transparent.
type creaturePic struct {
	rows []string
	eyes []eyeAt
}

// creaturePics has the pictures for rest and for a dive, which take turns.
// Pictures with more than 6 rows stick out at the top.
var creaturePics = [creatureKinds][2][]creaturePic{
	drizzlet: {
		{
			{[]string{"...a...", "..aaa..", ".acaaa.", "aaaaaaa", "aaaaaaa", ".ddddd."}, []eyeAt{{1, 3}, {4, 3}}},
			{[]string{"....a..", "..aaa..", ".acaaa.", ".aaaaa.", "aaaaaaa", "..ddd.."}, []eyeAt{{1, 3}, {4, 3}}},
		},
		{
			{[]string{"...d...", "...d...", "...a...", "..aaa..", "..caa..", ".aaaaa.", ".aaaaa.", "..ddd.."}, []eyeAt{{1, 5}, {4, 5}}},
			{[]string{"..d....", "...d...", "...a...", "..aaa..", "..caa..", ".aaaaa.", ".aaaaa.", "..ddd.."}, []eyeAt{{1, 5}, {4, 5}}},
		},
	},
	gustling: {
		{ // A pinwheel of three arms, a third of a turn in three pictures.
			{[]string{".....dd", "ddaa.dd", "daaaaad", ".aaaaa.", "..aaa..", "..aa...", "..ddddd"}, []eyeAt{{2, 2}}},
			{[]string{"dddd...", "d.aaa..", "..aaa.d", ".aaaaad", ".aaaaad", ".daa...", ".dd...."}, []eyeAt{{2, 2}}},
			{[]string{"...ddd.", "...aad.", ".aaaaa.", "daaaaa.", "daaaa..", "d..aadd", "d...ddd"}, []eyeAt{{2, 2}}},
		},
		{
			{[]string{"d....dd", "ddaa.dd", "daaaaad", ".aaaaa.", "..aaa.d", "d.aa...", "..ddddd"}, []eyeAt{{2, 2}}},
			{[]string{"dddd..d", "d.aaa..", "..aaa.d", ".aaaaad", "daaaaad", ".daa...", ".dd..d."}, []eyeAt{{2, 2}}},
			{[]string{"d..ddd.", "...aad.", ".aaaaa.", "daaaaa.", "daaaa.d", "d..aadd", "d...ddd"}, []eyeAt{{2, 2}}},
		},
	},
	murk: {
		{
			{[]string{".........", "..aac.aa.", "aaaaaaaaa", "aaaaaaaaa", ".daaaaad.", "d..d..d.."}, []eyeAt{{1, 2}, {6, 2}}},
			{[]string{".........", ".aa.caa..", "aaaaaaaaa", "aaaaaaaaa", "daaaaaaa.", "..d..d..d"}, []eyeAt{{1, 2}, {6, 2}}},
		},
		{
			{[]string{".........", ".acaa.aa.", "aaaaaaaaa", "aaaaaaaaa", ".aaaaaaa.", "d.d.d.d.d"}, []eyeAt{{1, 2}, {6, 2}}},
			{[]string{".........", ".aa.aaca.", "aaaaaaaaa", "aaaaaaaaa", ".aaaaaaa.", ".d.d.d.d."}, []eyeAt{{1, 2}, {6, 2}}},
		},
	},
	hailback: {
		{
			{[]string{"...c...", ".ccaad.", "ccaaadd", "ammmmma", ".aaadd.", "...d..."}, nil},
			{[]string{"...c...", ".caacd.", "caaaadd", "ammmmma", ".aaadd.", "...d..."}, nil},
		},
		{
			{[]string{"d.d.d.d", ".d...d.", "...c...", ".ccaad.", "ccaaadd", "ammmmma", ".aaadd.", "...d..."}, nil},
			{[]string{".d.d.d.", "d.....d", "...c...", ".caacd.", "caaaadd", "ammmmma", ".aaadd.", "...d..."}, nil},
		},
	},
	stormcrown: {
		{
			{[]string{"..1.2.3..", "0.1.2.3.4", "0.aaaaa.4", ".fffffff.", ".fffmfff.", "..fffff.."}, []eyeAt{{2, 3}, {5, 3}}},
			{[]string{"..1.2.3..", "0.1.2.3.4", "0.aaaaa.4", ".fffffff.", ".ffmmmff.", "..fffff.."}, []eyeAt{{2, 3}, {5, 3}}},
		},
		{ // It never dives.
			{[]string{"..1.2.3..", "0.1.2.3.4", "0.aaaaa.4", ".fffffff.", ".fffmfff.", "..fffff.."}, []eyeAt{{2, 3}, {5, 3}}},
			{[]string{"..1.2.3..", "0.1.2.3.4", "0.aaaaa.4", ".fffffff.", ".ffmmmff.", "..fffff.."}, []eyeAt{{2, 3}, {5, 3}}},
		},
	},
}

// creatureLook is everything about a creature that changes its picture, apart from its kind.
type creatureLook struct {
	dive     bool
	look     int  // -1, 0 or 1: where the skiff is.
	lit      bool // Its eyes are lit, before a dive.
	glow     bool // Chosen by the Stormcrown.
	eyesOnly bool // Behind fog.
	cracked  bool // A Hailback after the first hit.
	points   int  // Lit points of a Stormcrown, 0 to 5.
	tick     int  // For the glow.
	style    artStyle
}

// drawCreature draws a creature with its center at the dot (x, y). The pictures of
// a pose take turns with frame.
func drawCreature(c *gp.Canvas, kind creatureKind, frame, x, y, z int, l creatureLook) {
	pose := 0
	if l.dive {
		pose = 1
	}
	pics := creaturePics[kind][pose]
	pic := &pics[frame%len(pics)]
	left, top := x-creatureW[kind]/2, y+creatureH[kind]/2-len(pic.rows)
	body := creatureColors[kind]
	st := l.style
	if l.glow && l.tick/8%2 == 0 {
		body = blend(body, colWhite, 0.35)
	}
	if !l.eyesOnly {
		for dy, row := range pic.rows {
			for dx, ch := range []byte(row) {
				var col gp.Color
				switch {
				case ch == 'a':
					col = body
				case ch == 'c':
					col = blend(body, colWhite, 0.6)
				case ch == 'd':
					col = blend(body, colPupil, 0.35)
				case ch == 'f':
					col = blend(body, colWhite, 0.55)
				case ch == 'm': // A mouth, or the slit of a Hailback.
					col = colPupil
					if kind == hailback {
						col = rgbHex(0x2A2350)
					}
				case ch >= '0' && ch <= '4': // A point of the crown.
					col = blend(body, colPupil, 0.3)
					if int(ch-'0') < l.points {
						col = colWhite
					}
				default:
					continue
				}
				putDot(c, left+dx, top+dy, z, st.apply(col))
			}
		}
	}
	white, pupil := colEye, colPupil
	if l.lit {
		white, pupil = colLitEye, colWhite
	}
	white, pupil = st.apply(white), st.apply(pupil)
	switch kind {
	case drizzlet:
		for i, e := range pic.eyes {
			drawEye(c, left+e.x, top+e.y, z, i, l.look, white, pupil)
		}
	case gustling: // One round eye in the middle.
		e := pic.eyes[0]
		// Soft corners make the square of 3x3 dots round.
		soft := blend(white, st.apply(body), 0.5)
		if l.eyesOnly {
			soft = white
		}
		for dy := range 3 {
			for dx := range 3 {
				col := white
				if dx != 1 && dy != 1 {
					col = soft
				}
				putDot(c, left+e.x+dx, top+e.y+dy, z, col)
			}
		}
		putDot(c, left+e.x+1+l.look, top+e.y+1, z, pupil)
	case murk: // Sleepy: the lids hang over half of the eyes.
		for i, e := range pic.eyes {
			lid := st.apply(blend(body, colPupil, 0.6))
			if l.lit {
				drawEye(c, left+e.x, top+e.y, z, i, l.look, white, pupil)
				continue
			}
			px := pupilColumn(i, l.look)
			for dx := range 2 {
				putDot(c, left+e.x+dx, top+e.y, z, lid)
				col := white
				if dx == px {
					col = pupil
				}
				putDot(c, left+e.x+dx, top+e.y+1, z, col)
			}
		}
	case hailback: // A grim slit of light below a brow.
		slit := len(pic.rows) - 3
		light := st.apply(rgbHex(0x8FF6FF))
		if l.lit {
			light = white
		}
		for dx := 1; dx <= 5; dx++ {
			col := light
			if frame&1 == 1 && (dx == 1 || dx == 5) && !l.lit {
				col = st.apply(blend(light, colPupil, 0.5))
			}
			putDot(c, left+dx, top+slit, z, col)
		}
		putDot(c, left+3+l.look, top+slit, z, st.apply(colWhite))
		if !l.eyesOnly {
			brow := st.apply(rgbHex(0x2A2350))
			putDot(c, left+1, top+slit-1, z, brow)
			putDot(c, left+5, top+slit-1, z, brow)
			putDot(c, left+3, top+slit, z, brow)
		}
		if l.cracked && !l.eyesOnly {
			crack := st.apply(rgbHex(0x2A2350))
			for _, d := range [...]eyeAt{{4, -3}, {3, -2}, {4, -1}, {3, 1}, {2, 2}} {
				putDot(c, left+d.x, top+slit+d.y, z, crack)
			}
			putDot(c, left+3, top+slit-1, z, light)
		}
	case stormcrown: // Calm, narrow eyes.
		for i, e := range pic.eyes {
			if l.lit {
				drawEye(c, left+e.x, top+e.y, z, i, l.look, white, pupil)
				continue
			}
			px := pupilColumn(i, l.look)
			for dx := range 2 {
				col := white
				if dx == px {
					col = pupil
				}
				putDot(c, left+e.x+dx, top+e.y, z, col)
			}
		}
	}
	if l.glow && !l.eyesOnly {
		spark := st.apply(creatureColors[stormcrown])
		ch := '+'
		if l.tick/8%2 == 1 {
			ch = '*'
		}
		putChar(c, left-1, top, z, ch, spark)
		putChar(c, left+creatureW[kind], top, z, ch, spark)
		putChar(c, left-1, top+5, z, ch, spark)
		putChar(c, left+creatureW[kind], top+5, z, ch, spark)
	}
}

// pupilColumn returns the column of the pupil in eye 0 (left) or 1 (right) that is 2
// dots wide. With the skiff below, both eyes look inward.
func pupilColumn(eye, look int) int {
	switch {
	case look < 0:
		return 0
	case look > 0:
		return 1
	}
	return 1 - eye
}

// drawEye draws an open eye of 2x2 dots.
func drawEye(c *gp.Canvas, x, y, z, eye, look int, white, pupil gp.Color) {
	for dy := range 2 {
		for dx := range 2 {
			col := white
			if dy == 1 && dx == pupilColumn(eye, look) {
				col = pupil
			}
			putDot(c, x+dx, y+dy, z, col)
		}
	}
}

// skiffLook is what changes the picture of the skiff.
type skiffLook struct {
	sparks int
	dir    int // Where it moves: -1, 0 or 1.
	tick   int
	spray  bool
	style  artStyle
}

// skiffRows: r ring, m mast, h hull, d keel. The fins are drawn apart.
var skiffRows = [skiffH]string{
	"....r....",
	"...r.r...",
	"....r....",
	"....m....",
	".hhhhhhh.",
	"..ddddd..",
}

// drawSkiff draws the skiff with its center at the dot (x, y).
func drawSkiff(c *gp.Canvas, x, y, z int, l skiffLook) {
	left, top := x-skiffW/2, y-skiffH/2
	st := l.style
	ring := blend(rgbHex(0x8A7F72), colSpark, float32(l.sparks)/boltSparks)
	if l.sparks >= overloadSparks && l.tick/4%2 == 0 {
		ring = colWhite
	}
	for dy, row := range skiffRows {
		for dx, ch := range []byte(row) {
			var col gp.Color
			switch ch {
			case 'r':
				col = ring
			case 'm':
				col = blend(colSkiff, colPupil, 0.3)
			case 'h':
				col = colSkiff
			case 'd':
				col = blend(colSkiff, colPupil, 0.35)
			default:
				continue
			}
			putDot(c, left+dx, top+dy, z, st.apply(col))
		}
	}
	// With enough sparks for a bolt the ring glows.
	if l.sparks >= boltSparks {
		glow := st.apply(colSparkEdge)
		putDot(c, x-2, top+1, z, glow)
		putDot(c, x+2, top+1, z, glow)
		if l.sparks >= overloadSparks {
			putDot(c, x-1, top, z, glow)
			putDot(c, x+1, top, z, glow)
			putChar(c, x-3+6*(l.tick/6%2), top, z, '*', st.apply(colSpark))
		}
	}
	if l.sparks > 0 {
		putDot(c, x, top+1, z, st.apply(blend(colPupil, colSpark, float32(l.sparks)/maxSparks)))
	}
	// Fins tilt against the direction.
	for i := range 3 {
		dy := 4 - i
		col := st.apply(colFin)
		putDot(c, left-l.dir*i, top+dy, z, col)
		putDot(c, left+skiffW-1-l.dir*i, top+dy, z, col)
	}
	if !l.spray {
		return
	}
	spray := st.apply(colSpray)
	drops := [...]rune{'\'', '.', ':', ',', '.'}
	sides := []int{-l.dir}
	n := 5
	if l.dir == 0 {
		sides, n = []int{-1, 1}, 2
	}
	for _, side := range sides {
		for i := range n {
			if k := l.tick/4 + i*2 + side; k%3 != 0 {
				putChar(c, x+side*(skiffW/2+1+i), top+5-(k%2)*2*min(i, 1), z, drops[(k%5+5)%5], spray)
			}
		}
	}
}
