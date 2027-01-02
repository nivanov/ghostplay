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
	"sync"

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

// The sky: a gradient, the landmarks of the region at the horizon and three
// layers of clouds that distant lightning lights from inside.

const skyTileW, skyTileH = 256, 128 // Of the noise. Both are powers of 2.

var (
	skyTile     [skyTileW * skyTileH]float32
	skyTileOnce sync.Once
)

// skyMakeTile fills skyTile with noise that repeats at all edges.
func skyMakeTile() {
	lattice := func(x, y float32, nx, ny int) float32 {
		ix, iy := skyFloor(x), skyFloor(y)
		fx, fy := x-float32(ix), y-float32(iy)
		fx, fy = fx*fx*(3-2*fx), fy*fy*(3-2*fy)
		h := func(a, b int) float32 { return skyHash(a%nx+nx*7, b%ny+ny*13) }
		top := h(ix, iy)*(1-fx) + h(ix+1, iy)*fx
		bottom := h(ix, iy+1)*(1-fx) + h(ix+1, iy+1)*fx
		return top*(1-fy) + bottom*fy
	}
	for y := range skyTileH {
		for x := range skyTileW {
			v, amp := float32(0), float32(0.55)
			for n := 8; n <= 32; n *= 2 {
				v += amp * lattice(float32(x*n)/skyTileW, float32(y*n/2)/skyTileH, n, n/2)
				amp *= 0.5
			}
			skyTile[y*skyTileW+x] = v / 0.9625
		}
	}
}

// skyNoise reads the tile between its points.
func skyNoise(x, y float32) float32 {
	ix, iy := skyFloor(x), skyFloor(y)
	fx, fy := x-float32(ix), y-float32(iy)
	x0, x1 := ix&(skyTileW-1), (ix+1)&(skyTileW-1)
	y0, y1 := (iy&(skyTileH-1))*skyTileW, ((iy+1)&(skyTileH-1))*skyTileW
	top := skyTile[y0+x0] + (skyTile[y0+x1]-skyTile[y0+x0])*fx
	bottom := skyTile[y1+x0] + (skyTile[y1+x1]-skyTile[y1+x0])*fx
	return top + (bottom-top)*fy
}

// A layer of clouds. The sizes scale the noise, the speed is in columns per frame.
type skyLayer struct {
	sx, sy, speed, from, to, alpha float32
	seed                           float32
}

var skyLayers = [3]skyLayer{
	{sx: 0.9, sy: 1.1, speed: 0.012, from: 0.42, to: 0.75, alpha: 0.75, seed: 11}, // Far and small.
	{sx: 0.6, sy: 0.9, speed: 0.027, from: 0.50, to: 0.76, alpha: 0.85, seed: 97},
	{sx: 0.4, sy: 0.7, speed: 0.050, from: 0.57, to: 0.82, alpha: 0.80, seed: 173}, // Near and large.
}

// Kinds of landmark dots.
const (
	markNone  uint8 = iota
	markFar         // Pale shapes far away.
	markNear        // Dark shapes.
	markLamp        // A light in the accent color.
	markBlink       // A light that blinks.
	markGlint       // A bright edge, for ice.
)

// skyMarks are the landmarks of a region, 2 dots per row.
type skyMarks struct {
	w, h     int // h is in dots.
	dots     []uint8
	wall     []float32 // Top of the cloud wall in dots, for each column.
	beam     skyPoint  // Lamp of the lighthouse in dots, x is 0 without one.
	horizonY int       // In dots.
}

func (m *skyMarks) set(x, y int, k uint8) {
	if x >= 0 && y >= 0 && x < m.w && y < m.h {
		m.dots[y*m.w+x] = k
	}
}

func (m *skyMarks) box(x, y, w, h int, k uint8) {
	for j := range h {
		for i := range w {
			m.set(x+i, y+j, k)
		}
	}
}

func (m *skyMarks) line(x0, y0, x1, y1 int, k uint8) {
	n := max(max(x1-x0, x0-x1), max(y1-y0, y0-y1), 1)
	for i := 0; i <= n; i++ {
		t := float32(i) / float32(n)
		m.set(x0+skyFloor(float32(x1-x0)*t+0.5), y0+skyFloor(float32(y1-y0)*t+0.5), k)
	}
}

// skyMakeMarks draws the landmarks of region 1 to 5 for a view. Most of them are
// at the sides, so that the middle of the field stays calm.
func skyMakeMarks(region int, v fieldView) *skyMarks {
	m := &skyMarks{w: v.w, h: 2 * max(v.water(), 0)}
	m.dots = make([]uint8, m.w*m.h)
	m.horizonY = m.h
	base, x0 := m.h, v.x0
	rng := rand.New(rand.NewPCG(uint64(region), 2027))
	switch region {
	case 1: // A town and a lighthouse.
		for x := -rng.IntN(4); x < m.w; {
			w := 3 + rng.IntN(5)
			fx := x - x0
			h := 2 + rng.IntN(4)
			switch {
			case fx > 34 && fx < 60: // The bay in the middle is open water.
				h = 0
			case fx < 24 || fx > 74:
				h += 2 + rng.IntN(4)
			}
			if h > 0 {
				m.box(x, base-h, w, h, markNear)
				if rng.IntN(3) == 0 { // A roof.
					m.box(x+1, base-h-1, w-2, 1, markNear)
				}
				for j := base - h + 1; j < base-1; j += 2 {
					for i := x + 1; i < x+w-1; i += 2 {
						if rng.IntN(5) == 0 {
							m.set(i, j, markLamp)
						}
					}
				}
			}
			x += w + rng.IntN(2)
		}
		lx := x0 + 82
		m.box(lx-7, base-3, 15, 3, markNear) // The rock.
		m.box(lx-5, base-4, 11, 1, markNear)
		for j := range 13 {
			half := 1
			if j < 6 {
				half = 2
			}
			k := markNear
			if j%5 == 2 {
				k = markFar
			}
			m.box(lx-half, base-5-j, 2*half+1, 1, k)
		}
		m.box(lx-2, base-18, 5, 1, markNear)
		m.box(lx-1, base-20, 3, 2, markLamp)
		m.box(lx-1, base-21, 3, 1, markNear)
		m.beam = skyPoint{float32(lx) + 0.5, float32(base - 19)}
	case 2: // Ice floes.
		peak := func(cx, half, h int, k uint8) {
			for j := range h {
				w := max(half*(j+1)/h, 1)
				skew := (h - j) / 3
				m.box(cx-w+skew, base-h+j, 2*w-skew, 1, k)
				m.set(cx-w+skew, base-h+j, markGlint)
			}
		}
		for _, p := range [][3]int{{6, 11, 12}, {17, 8, 7}, {29, 6, 3}, {70, 7, 4}, {81, 9, 9}, {92, 12, 14}} {
			peak(x0+p[0], p[1], p[2], markFar)
		}
		for x := 0; x < m.w; x += 5 + rng.IntN(14) { // Flat floes.
			w := 4 + rng.IntN(9)
			m.box(x+1, base-2, w-2, 1, markFar)
			m.box(x, base-1, w, 1, markNear)
		}
		for x := x0 - 20; x > -10; x -= 18 {
			peak(x, 8+rng.IntN(5), 5+rng.IntN(8), markFar)
		}
		for x := x0 + 112; x < m.w+10; x += 18 {
			peak(x, 8+rng.IntN(5), 5+rng.IntN(8), markFar)
		}
	case 3: // Buoys and a wreck.
		wx := x0 + 17
		for i := -12; i <= 13; i++ { // The hull lies on its side.
			top := base - 5 + i/5
			if i < -8 {
				top += (-8 - i)
			}
			if i > 10 {
				top += 2 * (i - 10)
			}
			m.box(wx+i, top, 1, base-top, markNear)
		}
		m.box(wx+2, base-8, 6, 3, markNear)
		m.line(wx-4, base-5, wx-9, base-19, markNear)
		m.line(wx-10, base-14, wx-4, base-17, markNear)
		m.line(wx+6, base-8, wx+9, base-13, markNear)
		m.line(wx-9, base-19, wx+11, base-4, markFar) // A loose stay.
		buoy := func(x, h int) {
			m.box(x-2, base-2, 5, 2, markNear)
			m.line(x-1, base-3, x, base-h, markNear)
			m.line(x+1, base-3, x, base-h, markNear)
			m.set(x, base-h-1, markBlink)
		}
		for _, b := range [][2]int{{44, 5}, {67, 7}, {84, 10}} {
			buoy(x0+b[0], b[1])
		}
		for x := x0 - 24; x > 0; x -= 31 {
			buoy(x, 6)
		}
		for x := x0 + 113; x < m.w; x += 29 {
			buoy(x, 6)
		}
	case 4: // Masts, pylons and wires.
		pylon := func(x, h int) {
			m.line(x-4, base-1, x-1, base-h, markNear)
			m.line(x+4, base-1, x+1, base-h, markNear)
			for j := 2; j < h-3; j += 5 {
				a, b := 4-3*j/h, 4-3*(j+5)/h
				m.line(x-a, base-1-j, x+b, base-1-j-5, markFar)
				m.line(x+a, base-1-j, x-b, base-1-j-5, markFar)
			}
			m.box(x-4, base-h, 9, 1, markNear)
			m.box(x-3, base-h+4, 7, 1, markNear)
			m.set(x, base-h-2, markBlink)
			m.set(x, base-h-1, markNear)
		}
		xs := []int{x0 + 9, x0 + 87}
		hs := []int{24, 20}
		for x, i := x0-26, 0; x > -20; x, i = x-34, i+1 {
			xs, hs = append([]int{x}, xs...), append([]int{18 + i%2*6}, hs...)
		}
		for x, i := x0+122, 0; x < m.w+20; x, i = x+34, i+1 {
			xs, hs = append(xs, x), append(hs, 18+i%2*6)
		}
		for i, x := range xs {
			pylon(x, hs[i])
			if i == 0 {
				continue
			}
			px, sag := xs[i-1], float32(6)
			for c := px + 4; c <= x-4; c++ { // A wire that hangs through.
				t := float32(c-px-4) / float32(x-px-8)
				y := float32(base-hs[i-1]) + float32(hs[i-1]-hs[i])*t + sag*4*t*(1-t)
				m.set(c, skyFloor(y+0.5), markFar)
			}
		}
		// Masts of ships in the harbor, with yards, stays and hulls.
		for _, sh := range [][3]int{{24, 15, 9}, {70, 13, 8}} {
			mx, h, half := x0+sh[0], sh[1], sh[2]
			for i := -half; i <= half; i++ {
				top := base - 3 + max(i*i*2/(half*half+1)-1, 0)
				m.box(mx+i, top-max(i-half+3, 0), 1, base-top+max(i-half+3, 0), markNear)
			}
			for _, d := range []int{-4, 4} {
				mh := h - max(d, 0)
				m.line(mx+d, base-3, mx+d, base-3-mh, markNear)
				m.line(mx+d-3, base-1-mh, mx+d+3, base-1-mh, markNear)
				m.line(mx+d-2, base+3-mh, mx+d+2, base+3-mh, markNear)
			}
			m.line(mx-half, base-4, mx-4, base-3-h, markFar)
			m.line(mx+half, base-5, mx+4, base+1-h, markFar)
			m.line(mx-4, base-3-h, mx+4, base+1-h, markFar)
		}
	case 5: // A wall of cloud at both sides. Its top line, compute fills it softly.
		m.wall = make([]float32, m.w)
		for x := range m.w {
			fx := float32(x - x0)
			side := min(max(1-fx/30, (fx-66)/30, 0), 1.35) // 0 in the middle, 1 at the edges of the field.
			m.wall[x] = float32(base) - 4 - side*side*44 - 11*skyNoise(float32(x)*2.2, 40)
		}
	}
	return m
}

// colors returns the color of a landmark dot over a sky color.
func skyMarkColor(k uint8, bg shaders.RGB, t skyTheme, region, frame, x int) shaders.RGB {
	dark := t.top.Mix(t.sea, 0.5)
	switch k {
	case markFar:
		if region == 2 {
			return bg.Mix(t.accent, 0.13)
		}
		return bg.Mix(dark, 0.45)
	case markNear:
		if region == 2 {
			return bg.Mix(t.cloud, 0.75)
		}
		return bg.Mix(dark, 0.78)
	case markLamp:
		return dark.Mix(t.accent, 0.5)
	case markBlink:
		if (frame/skyFPS+x)%3 == 0 {
			return t.accent.Scale(0.8)
		}
		return dark.Mix(t.accent, 0.15)
	case markGlint:
		return bg.Mix(t.accent, 0.24)
	}
	return bg
}

// skyGlow is lightning far away, inside the clouds.
type skyGlow struct {
	x, y, r, power float32 // x and r in columns, y in dots.
}

// skyView is the sky with its clouds. The rows below the horizon are the sea's.
type skyView struct {
	// strength returns how loud the drums of the music are, from 0 to 1. It can be nil.
	strength func() float64
	plain    bool // Only one color, for 8-bit colors.

	region, next int // 1 to 5. next is the region of a blend, or 0.
	blend        int // Frames of the blend so far.
	blendLen     int

	dark, darkTo   float32
	open, openStep float32 // open goes from 0, closed, to 1, normal.
	gapX           float32 // Column where the clouds part for a won stage.
	gap, gapStep   float32

	view          fieldView
	marks, marks2 *skyMarks
	theme         skyTheme // Of the frame, blended.

	cells []gp.Pixel // Of the rows 0 to water-1.
	zs    []uint8
	frame int
	dirty bool
	peak  float32 // Loudest drum since the last change of the cells.
	last  float32
	glows []skyGlow
	rng   *rand.Rand
}

func newSkyView(region int) *skyView {
	skyTileOnce.Do(skyMakeTile)
	s := &skyView{plain: gp.Uses8BitColors(), open: 1, rng: rand.New(rand.NewPCG(rand.Uint64(), 1))}
	s.setRegion(region)
	return s
}

// setRegion shows region 1 to 5 at once.
func (s *skyView) setRegion(region int) {
	s.region, s.next = min(max(region, 1), 5), 0
	s.theme = skyThemes[s.region-1]
	s.marks, s.marks2, s.dirty = nil, nil, true
}

// blendTo turns the sky into the one of another region in some frames.
func (s *skyView) blendTo(region, frames int) {
	if s.next != 0 {
		s.setRegion(s.next)
	}
	if region == s.region {
		return
	}
	s.next, s.blend, s.blendLen, s.marks2 = min(max(region, 1), 5), 0, max(frames, 1), nil
}

// setDark makes the sky dark for a boss, or lets it get light again.
func (s *skyView) setDark(on bool) {
	s.darkTo = 0
	if on {
		s.darkTo = 1
	}
}

// openStage covers the sky with clouds that then part, at the start of a stage.
func (s *skyView) openStage(frames int) {
	s.open, s.openStep = 0, 1/float32(max(frames, 1))
	s.gap, s.gapStep, s.dirty = 0, 0, true
}

// openAt parts the clouds above column x, when a stage is won.
func (s *skyView) openAt(x float32, frames int) {
	s.gapX, s.gapStep = x, 1/float32(max(frames, 1))
}

// update moves the sky by one frame.
func (s *skyView) update(v fieldView) {
	s.frame++
	if v != s.view {
		s.view, s.marks, s.marks2, s.dirty = v, nil, nil, true
	}
	if s.strength != nil {
		p := float32(min(max(s.strength(), 0), 1))
		if p > 0.35 && p > s.last+0.25 { // A new beat lights another cloud.
			s.glowAt(s.rng.Float32()*float32(v.w), s.rng.Float32()*float32(max(v.water(), 1))*1.3, p)
		}
		s.last, s.peak = p, max(s.peak, p)
	}
	s.open = min(s.open+s.openStep, 1)
	s.gap = min(s.gap+s.gapStep, 1)
	if s.dark < s.darkTo {
		s.dark = min(s.dark+1.0/45, s.darkTo)
	} else {
		s.dark = max(s.dark-1.0/45, s.darkTo)
	}
	if s.next != 0 {
		s.blend++
		if s.blend >= s.blendLen {
			s.setRegion(s.next)
		}
	}
	// Slow clouds are calculated half as often, unless something moves fast.
	step := skyStep
	if len(s.glows) == 0 && s.next == 0 && s.open >= 1 && s.dark == s.darkTo && (s.gap == 0 || s.gap >= 1) {
		step = 2 * skyStep
	}
	if !s.dirty && s.frame%step != 0 {
		return
	}
	s.compute()
	s.dirty, s.peak = false, 0
	for i := 0; i < len(s.glows); {
		s.glows[i].power *= 0.6
		if s.glows[i].power < 0.06 {
			s.glows = append(s.glows[:i], s.glows[i+1:]...)
		} else {
			i++
		}
	}
}

// glowAt starts lightning inside the clouds at column x and dot y.
func (s *skyView) glowAt(x, y, power float32) {
	if len(s.glows) < 4 {
		s.glows = append(s.glows, skyGlow{x, y, 14 + s.rng.Float32()*18, power})
	}
}

// baseAt returns the color of the clear sky at dot y of the scene.
func (s *skyView) baseAt(y int) shaders.RGB {
	t := min(max(float32(y)/float32(max(2*s.view.water()-1, 1)), 0), 1)
	c := s.theme.top.Mix(s.theme.horizon, t*skySqrt(t))
	return c.Scale(1 - 0.45*s.dark)
}

// compute calculates all cells.
func (s *skyView) compute() {
	v := s.view
	rows := min(max(v.water(), 0), v.h)
	if n := rows * v.w; cap(s.cells) < n {
		s.cells, s.zs = make([]gp.Pixel, n), make([]uint8, n)
	} else {
		s.cells, s.zs = s.cells[:n], s.zs[:n]
	}
	blend := float32(0)
	s.theme = skyThemes[s.region-1]
	if s.next != 0 {
		blend = float32(s.blend) / float32(s.blendLen)
		s.theme = s.theme.mix(skyThemes[s.next-1], blend)
		if s.marks2 == nil {
			s.marks2 = skyMakeMarks(s.next, v)
		}
	}
	if s.marks == nil {
		s.marks = skyMakeMarks(s.region, v)
	}
	if s.plain {
		bg := s.theme.top.Mix(s.theme.horizon, 0.3).Color()
		px := gp.NewPixelBg(' ', bg, bg)
		for i := range s.cells {
			s.cells[i], s.zs[i] = px, zSky
		}
		return
	}
	t := s.theme
	dim := 1 - 0.45*s.dark
	var layerColor [3]shaders.RGB
	layerColor[0] = t.cloud.Mix(t.top, 0.45)
	layerColor[1] = t.cloud
	layerColor[2] = t.cloud.Mix(t.horizon, 0.25).Scale(0.9)
	rim := t.horizon.Mix(t.accent, 0.08)
	glow := t.accent.Mix(skyViolet, 0.45).Mix(skyWhite, 0.25)
	var shift [3]float32
	for i, l := range skyLayers {
		shift[i] = float32(s.frame)*l.speed + l.seed
	}
	beam, hasBeam := s.marks.beam, s.marks.beam.x > 0
	dirX, dirY := float32(0), float32(0)
	if hasBeam { // The beam swings slowly over the sky.
		a := 0.55*skySin(float32(s.frame)*0.017) + 0.12
		dirX, dirY = -skyCos(a*1.6), -0.12-0.5*(1+a)*0.5
		n := skySqrt(dirX*dirX + dirY*dirY)
		dirX, dirY = dirX/n, dirY/n
	}
	height := float32(max(2*rows, 1))
	var half [2]shaders.RGB
	var cloudy [2]bool
	for y := range rows {
		var base [2]shaders.RGB
		for h := range 2 {
			base[h] = s.baseAt(2*y + h)
		}
		for x := range v.w {
			fx := float32(x)
			// The clouds part around the middle of the field, and above the gap.
			part := float32(1)
			if s.open < 1 {
				d := max(fx-float32(v.x0)-48, float32(v.x0)+48-fx)
				d += 30 * (skyNoise(fx*0.9, float32(y)*5+60) - 0.5) // A ragged edge.
				edge := s.open*float32(v.w)*0.7 - 4
				veil := 1 - s.open*s.open // The veil thins while it parts.
				part = skySmooth(edge-14, edge+6, d)*veil + (1 - veil)
			}
			gapLight := float32(0)
			if s.gap > 0 {
				d := max(fx-s.gapX, s.gapX-fx)
				width := 6 + 16*s.gap + float32(y)*0.35
				in := 1 - skySmooth(width*0.5, width, d)
				part *= 1 - in*s.gap
				gapLight = in * s.gap
			}
			for h := range 2 {
				dy := 2*y + h
				fy := float32(dy)
				col := base[h]
				density := float32(0)
				high := 1 - 0.55*skySmooth(height*0.62, height, fy) // Thinner near the horizon.
				for i := range skyLayers {
					l := &skyLayers[i]
					n := skyNoise((fx+shift[i])*l.sx*2, fy*l.sy*2+l.seed)
					from := l.from
					if s.open < 1 {
						from -= 0.25 * part * (1 - s.open)
					}
					a := skySmooth(from, l.to, n) * l.alpha * high * min(part*(1+2*(1-s.open)), 1)
					if a <= 0.01 {
						continue
					}
					c := layerColor[i]
					if i > 0 { // A lit underside gives the clouds volume.
						below := skyNoise((fx+shift[i])*l.sx*2, (fy+3)*l.sy*2+l.seed)
						c = c.Mix(rim, min(max((n-below)*5, 0), 0.75))
					}
					col = col.Mix(c.Scale(dim), a)
					density += a
				}
				cloudy[h] = density > 0.12
				var light float32
				for i := range s.glows {
					g := &s.glows[i]
					dx, ddy := fx-g.x, fy-g.y
					if d := 1 - (dx*dx+ddy*ddy)/(g.r*g.r); d > 0 {
						light += d * d * g.power
					}
				}
				if light > 0 {
					light = min(light*(0.04+min(density, 1))*0.22, 0.2)
					col = col.Mix(glow, light)
				}
				if gapLight > 0 {
					col = col.Mix(t.accent.Mix(skySpark, 0.6), gapLight*0.09)
				}
				if s.region == 2 || s.next == 2 { // Pale light above the ice.
					w := float32(1)
					if s.next == 2 {
						w = blend
					} else if s.next != 0 {
						w = 1 - blend
					}
					n := skyNoise(fx*2.6+float32(s.frame)*0.02+30, 7)
					up := (height - fy) / height // 0 at the horizon.
					a := skySmooth(0.5, 0.85, n) * skySmooth(0, 0.12, up) * (1 - skySmooth(0.15, 0.65+0.2*n, up))
					col = col.Mix(t.accent, a*0.07*w*dim)
				}
				if hasBeam {
					rx, ry := fx+0.5-beam.x, fy+0.5-beam.y
					along := rx*dirX + ry*dirY
					if along > 1 && along < 70 {
						across := rx*dirY - ry*dirX
						wide := 0.8 + along*0.09
						if a := 1 - (across*across)/(wide*wide); a > 0 {
							col = col.Mix(t.accent, a*(1-along/70)*(0.07+0.1*min(density, 1))*(1-blend))
						}
					}
				}
				if s.marks.wall != nil {
					col = s.wallAt(col, s.marks.wall[x], fx, fy, dim*(1-blend))
				}
				if s.next != 0 && s.marks2.wall != nil {
					col = s.wallAt(col, s.marks2.wall[x], fx, fy, dim*blend)
				}
				if k := s.marks.dots[dy*v.w+x]; k != markNone {
					mc := skyMarkColor(k, col, t, s.region, s.frame, x).Scale(dim)
					if k == markLamp || k == markBlink {
						mc = skyMarkColor(k, col, t, s.region, s.frame, x)
					}
					col = col.Mix(mc, 1-blend)
				}
				if s.next != 0 {
					if k := s.marks2.dots[dy*v.w+x]; k != markNone {
						col = col.Mix(skyMarkColor(k, col, t, s.next, s.frame, x), blend)
					}
				}
				half[h] = col
			}
			i := y*v.w + x
			// A color that moved by one step only stays as it was, as in
			// steadyShader. Here it also keeps the clouds cheap for the light on them.
			oldTop := s.cells[i].Fg
			oldBottom, had := s.cells[i].Bg()
			if s.cells[i].Char == ' ' {
				oldTop = oldBottom
			}
			a, b := half[0].Color(), half[1].Color()
			if had && skyNear(a, oldTop) && skyNear(b, oldBottom) {
				a, b = oldTop, oldBottom
			}
			if a == b {
				s.cells[i] = gp.NewPixelBg(' ', b, b)
			} else {
				s.cells[i] = gp.NewPixelBg('▀', a, b)
			}
			s.zs[i] = zSky
			if cloudy[0] || cloudy[1] {
				s.zs[i] = zClouds
			}
		}
	}
}

// skyNear reports whether two colors are at most steadySteps apart.
func skyNear(a, b gp.Color) bool {
	d := func(x, y uint8) bool { return max(x, y)-min(x, y) <= steadySteps }
	return d(a.R, b.R) && d(a.G, b.G) && d(a.B, b.B)
}

// wallAt mixes the wall of cloud of the Eyewall into a sky color. top is its top
// line in this column.
func (s *skyView) wallAt(col shaders.RGB, top, x, y, weight float32) shaders.RGB {
	a := skySmooth(top-4, top+6, y) * weight
	if a <= 0 {
		return col
	}
	t := skyThemes[4]
	// Bands that climb slowly around the eye.
	n := skyNoise(x*1.8+y*0.9+float32(s.frame)*0.02, y*4.5-float32(s.frame)*0.012)
	c := t.cloud.Mix(t.top, skySmooth(0.36, 0.66, n)*0.85)
	lit := (1 - skySmooth(0, 9, y-top)) * skySmooth(0.3, 0.7, n)
	return col.Mix(c.Mix(t.accent, lit*0.12), a*0.9)
}

// draw draws the sky and the clouds.
func (s *skyView) draw(c *gp.Canvas) {
	w := s.view.w
	if w == 0 {
		return
	}
	for i, px := range s.cells {
		c.DrawPixel(px, i%w, i/w, int(s.zs[i]))
	}
}
