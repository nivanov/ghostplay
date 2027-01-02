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
	"math/rand/v2"
	"slices"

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

// The bolt of the skiff, and lightning that writes large letters.

const (
	glowFrames  = 20 // Afterglow of a bolt.
	renewFrames = 2  // The line of a bolt is made again this often.
)

// boltDot is a dot of the line. y counts dots, 2 per character.
type boltDot struct {
	x, y   int
	branch bool
}

// skyBolt draws dots of lightning and remembers its cells.
type skyInk struct {
	cells map[int]uint8 // Cell to bits: 1 top, 2 bottom, 4 top of the core, 8 bottom of the core.
	order []int
	w     int
}

func (k *skyInk) reset(w int) {
	if k.cells == nil {
		k.cells = map[int]uint8{}
	}
	clear(k.cells)
	k.order, k.w = k.order[:0], w
}

func (k *skyInk) dot(d boltDot) {
	if d.x < 0 || d.x >= k.w || d.y < 0 {
		return
	}
	i := d.y/2*k.w + d.x
	bit := uint8(1) << (d.y & 1)
	if !d.branch {
		bit |= bit << 2
	}
	old, ok := k.cells[i]
	if !ok {
		k.order = append(k.order, i)
	}
	k.cells[i] = old | bit
}

// draw draws the cells with half blocks. Cells of the core get the color core.
func (k *skyInk) draw(c *gp.Canvas, core, branch gp.Color, z int, keep func(i int) bool) {
	for _, i := range k.order {
		if keep != nil && !keep(i) {
			continue
		}
		bits := k.cells[i]
		ch := '▀'
		switch bits & 3 {
		case 2:
			ch = '▄'
		case 3:
			ch = '█'
		}
		col := branch
		if bits&12 != 0 {
			col = core
		}
		c.DrawPixel(gp.NewPixel(ch, col), i%k.w, i/k.w, z)
	}
}

// skyJag appends the dots of a jagged line from (x0, y0) to (x1, y1) in dots.
func skyJag(dots []boltDot, rng *rand.Rand, x0, y0, x1, y1, rough float32, branch bool) []boltDot {
	dx, dy := x1-x0, y1-y0
	length := skySqrt(dx*dx + dy*dy)
	if length > 4 {
		// The middle moves to a side, then both halves are made the same way.
		off := (rng.Float32() - 0.5) * length * rough
		mx, my := (x0+x1)/2-dy/length*off, (y0+y1)/2+dx/length*off
		dots = skyJag(dots, rng, x0, y0, mx, my, rough, branch)
		return skyJag(dots, rng, mx, my, x1, y1, rough, branch)
	}
	n := max(skyFloor(max(max(dx, -dx), max(dy, -dy))+0.5), 1)
	for i := range n + 1 {
		t := float32(i) / float32(n)
		d := boltDot{skyFloor(x0 + dx*t), skyFloor(y0 + dy*t), branch}
		if len(dots) == 0 || dots[len(dots)-1] != d {
			dots = append(dots, d)
		}
	}
	return dots
}

// boltView is the bolt on the screen, with its afterglow.
type boltView struct {
	points []skyPoint // The ring of the mast and the targets hit so far.
	live   bool       // It still jumps.
	age    int        // Frames since the bolt ended.
	frame  int
	dots   []boltDot
	ink    skyInk
	rng    *rand.Rand
}

func newBoltView() *boltView { return &boltView{rng: rand.New(rand.NewPCG(rand.Uint64(), 3))} }

// strike shows a bolt along the points, the first one is the ring of the mast.
// Call it again when it reaches the next target. It reports whether the bolt
// has changed, so it can be called in each frame.
func (b *boltView) strike(points []skyPoint) bool {
	if len(points) < 2 || (b.live && slices.Equal(b.points, points)) {
		return false
	}
	b.points = append(b.points[:0], points...)
	b.live, b.age, b.dots = true, 0, b.dots[:0]
	return true
}

// end starts the afterglow.
func (b *boltView) end() { b.live = false }

// on reports whether the bolt or its afterglow is on the screen.
func (b *boltView) on() bool { return len(b.points) > 1 }

func (b *boltView) update() {
	b.frame++
	if !b.on() {
		return
	}
	if !b.live {
		if b.age++; b.age >= glowFrames {
			b.points = b.points[:0]
			return
		}
	}
	if len(b.dots) == 0 || (b.frame%renewFrames == 0 && b.age < glowFrames/3) {
		b.shape()
	}
}

// shape makes a new jagged line with branches through all points.
func (b *boltView) shape() {
	b.dots = b.dots[:0]
	for i := 1; i < len(b.points); i++ {
		a, e := b.points[i-1], b.points[i]
		from := len(b.dots)
		b.dots = skyJag(b.dots, b.rng, a.x, a.y*2, e.x, e.y*2, 0.42, false)
		main := len(b.dots)
		dx, dy := e.x-a.x, (e.y-a.y)*2
		length := skySqrt(dx*dx+dy*dy) + 0.01
		for range 1 + int(length/14) {
			if main == from {
				break
			}
			s := b.dots[from+b.rng.IntN(main-from)]
			side := float32(1)
			if b.rng.IntN(2) == 0 {
				side = -1
			}
			l := 4 + b.rng.Float32()*min(length*0.4, 11)
			bx := (dx/length*0.6 - dy/length*side*0.8) * l
			by := (dy/length*0.6 + dx/length*side*0.8) * l
			b.dots = skyJag(b.dots, b.rng, float32(s.x), float32(s.y), float32(s.x)+bx, float32(s.y)+by, 0.5, true)
		}
	}
}

// colors returns the color of the line and of its branches: white, then blue,
// then violet.
func (b *boltView) colors() (core, branch shaders.RGB) {
	if b.live {
		return skyWhite, skyBlue.Mix(skyViolet, 0.3)
	}
	t := float32(b.age/renewFrames*renewFrames) / glowFrames
	if t < 0.35 {
		core = skyWhite.Mix(skyBlue, t/0.35)
	} else {
		core = skyBlue.Mix(skyViolet, (t-0.35)/0.65).Scale(1.1 - 0.45*t)
	}
	return core, core.Mix(skyViolet, 0.5).Scale(0.8)
}

func (b *boltView) draw(c *gp.Canvas) {
	if !b.on() {
		return
	}
	b.ink.reset(c.Width())
	for _, d := range b.dots {
		if b.age > glowFrames/2 && d.branch {
			continue
		}
		b.ink.dot(d)
	}
	core, branch := b.colors()
	// In the last part of the afterglow the line falls apart.
	gone := float32(b.age-glowFrames/2) / (glowFrames / 2)
	b.ink.draw(c, core.Color(), branch.Color(), zBolt, func(i int) bool { return skyHash(i, 5) >= gone*0.8 })
	if b.live { // Where it hits.
		for _, p := range b.points[1:] {
			c.DrawPixel(gp.NewPixel('*', skySpark.Color()), skyFloor(p.x), skyFloor(p.y), zBolt)
		}
	}
}

// lights appends the light of the bolt.
func (b *boltView) lights(l []skyLight) []skyLight {
	if !b.on() {
		return l
	}
	col := skyBlue.Mix(skyWhite, 0.3)
	strength := float32(0.55)
	if !b.live {
		t := float32(b.age) / glowFrames
		col = skyBlue.Mix(skyViolet, t)
		strength = 0.5 * (1 - t)
	}
	for i := 1; i < len(b.points); i++ {
		a, e := b.points[i-1], b.points[i]
		dx, dy := e.x-a.x, (e.y-a.y)*2
		n := int(skySqrt(dx*dx+dy*dy)/9) + 1
		for j := range n {
			t := (float32(j) + 0.5) / float32(n)
			l = append(l, skyLight{a.x + (e.x-a.x)*t, a.y + (e.y-a.y)*t, 10, col, strength * 0.6})
		}
		l = append(l, skyLight{e.x, e.y, 16, col, strength})
	}
	return l
}

// skyGlyphs are the letters as strokes on a grid of 5x7 points. A stroke is a
// list of points "xy".
var skyGlyphs = map[rune]string{
	'A': "06 01 10 30 41 46,03 43", 'B': "00 06 36 45 44 33 03,00 30 41 42 33", 'C': "41 30 10 01 05 16 36 45",
	'D': "00 06 26 44 42 20 00", 'E': "40 00 06 46,03 33", 'F': "40 00 06,03 33", 'G': "41 30 10 01 05 16 36 45 43 23",
	'H': "00 06,40 46,03 43", 'I': "00 40,20 26,06 46", 'J': "40 45 36 16 05", 'K': "00 06,40 03 46", 'L': "00 06 46",
	'M': "06 00 23 40 46", 'N': "06 00 46 40", 'O': "10 30 41 45 36 16 05 01 10", 'P': "06 00 30 41 42 33 03",
	'Q': "10 30 41 45 36 16 05 01 10,24 46", 'R': "06 00 30 41 42 33 03,23 46", 'S': "41 30 10 01 02 13 33 44 45 36 16 05",
	'T': "00 40,20 26", 'U': "00 05 16 36 45 40", 'V': "00 03 26 43 40", 'W': "00 06 23 46 40", 'X': "00 46,40 06",
	'Y': "00 23 40,23 26", 'Z': "00 40 06 46",
}

// boltStroke is one line of a letter, in dots.
type boltStroke struct{ x0, y0, x1, y1 float32 }

// boltScript is lightning that writes large letters as it is drawn.
type boltScript struct {
	strokes []boltStroke
	length  []float32 // Length of each stroke.
	total   float32
	frames  int // Frames for all letters.
	frame   int
	x, y    float32 // Top left, in characters.
	w, h    float32 // Size in characters.
	dots    []boltDot
	tip     skyPoint
	ink     skyInk
	rng     *rand.Rand
}

// newBoltScript writes text centered at column cx with its top in row y. A
// letter is cw columns wide and ch rows high. The letters A to Z can be written,
// all other characters are a space.
func newBoltScript(text string, cx, y, cw, ch, frames int) *boltScript {
	gap := max(cw/4, 2)
	width := 0
	for _, r := range text {
		if _, ok := skyGlyphs[skyUpper(r)]; ok {
			width += cw + gap
		} else {
			width += cw/2 + gap
		}
	}
	width -= gap
	s := &boltScript{frames: max(frames, 1), x: float32(cx - width/2), y: float32(y), w: float32(width), h: float32(ch),
		rng: rand.New(rand.NewPCG(rand.Uint64(), 4))}
	x := s.x
	sx, sy := float32(cw-1)/4, float32(ch*2-1)/6
	for _, r := range text {
		g, ok := skyGlyphs[skyUpper(r)]
		if !ok {
			x += float32(cw/2 + gap)
			continue
		}
		var px, py float32
		start := true
		for i := 0; i < len(g); {
			if g[i] == ',' {
				start = true
				i++
				continue
			}
			if g[i] == ' ' {
				i++
				continue
			}
			nx, ny := x+float32(g[i]-'0')*sx+0.5, float32(y*2)+float32(g[i+1]-'0')*sy+0.5
			if !start {
				s.strokes = append(s.strokes, boltStroke{px, py, nx, ny})
				l := skySqrt((nx-px)*(nx-px) + (ny-py)*(ny-py))
				s.length = append(s.length, l)
				s.total += l
			}
			px, py, start = nx, ny, false
			i += 2
		}
		x += float32(cw + gap)
	}
	return s
}

func skyUpper(r rune) rune {
	if r >= 'a' && r <= 'z' {
		return r - 'a' + 'A'
	}
	return r
}

// written reports whether all letters are there.
func (s *boltScript) written() bool { return s.frame >= s.frames }

func (s *boltScript) update() {
	s.frame++
	if s.frame%renewFrames != 0 && len(s.dots) > 0 {
		return
	}
	s.dots = s.dots[:0]
	left := s.total * min(float32(s.frame)/float32(s.frames), 1)
	// Wild while it writes, then almost still, so that it can be read.
	jitter := float32(0.9)
	if s.written() {
		jitter = 0.35
	}
	for i, st := range s.strokes {
		if left <= 0 {
			break
		}
		t := min(left/s.length[i], 1)
		left -= s.length[i]
		x1, y1 := st.x0+(st.x1-st.x0)*t, st.y0+(st.y1-st.y0)*t
		s.tip = skyPoint{x1, y1 / 2}
		// Points along the stroke shake a bit.
		n := max(int(s.length[i]*t/4), 1)
		px, py := st.x0, st.y0
		for j := 1; j <= n; j++ {
			f := float32(j) / float32(n)
			qx, qy := st.x0+(x1-st.x0)*f, st.y0+(y1-st.y0)*f
			if j < n {
				qx += (s.rng.Float32() - 0.5) * 2 * jitter
				qy += (s.rng.Float32() - 0.5) * 2 * jitter
			}
			s.dots = skyJag(s.dots, s.rng, px, py, qx, qy, 0, false)
			px, py = qx, qy
		}
	}
	if !s.written() && len(s.strokes) > 0 { // A branch comes down from above to the tip.
		s.dots = skyJag(s.dots, s.rng, s.tip.x+(s.rng.Float32()-0.5)*18, 0, s.tip.x, s.tip.y*2, 0.4, true)
	}
}

func (s *boltScript) draw(c *gp.Canvas) {
	s.ink.reset(c.Width())
	// A shadow below the letters keeps them apart from the clouds.
	for _, d := range s.dots {
		if !d.branch {
			s.ink.dot(boltDot{d.x + 1, d.y + 1, true})
		}
	}
	shadow := skyViolet.Scale(0.45).Color()
	s.ink.draw(c, shadow, shadow, zBolt, nil)
	s.ink.reset(c.Width())
	for _, d := range s.dots {
		s.ink.dot(d)
	}
	core := skyWhite.Mix(skyBlue, 0.15)
	if s.written() { // A slow wave of light runs over the letters.
		s.ink.draw(c, core.Mix(skyBlue, 0.3).Color(), skyViolet.Color(), zBolt, nil)
		at := float32((s.frame/renewFrames*3)%int(s.w+60)) + s.x - 10
		s.ink.draw(c, core.Color(), core.Color(), zBolt, func(i int) bool {
			x := float32(i % s.ink.w)
			return x > at-4 && x < at+4
		})
		return
	}
	s.ink.draw(c, core.Color(), skyViolet.Mix(skyBlue, 0.4).Color(), zBolt, nil)
	c.DrawPixel(gp.NewPixel('*', skySpark.Color()), skyFloor(s.tip.x), skyFloor(s.tip.y), zBolt)
}

// lights appends the light of the letters.
func (s *boltScript) lights(l []skyLight) []skyLight {
	col := skyBlue.Mix(skyViolet, 0.5)
	if !s.written() {
		return append(l, skyLight{s.tip.x, s.tip.y, 20, col.Mix(skyWhite, 0.3), 0.5})
	}
	n := max(int(s.w/16), 1)
	pulse := 0.2 + 0.04*skySin(float32(s.frame)*0.07)
	for i := range n {
		l = append(l, skyLight{s.x + (float32(i)+0.5)*s.w/float32(n), s.y + s.h/2, 16, col, pulse})
	}
	return l
}
