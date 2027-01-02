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

// The camera of the game and the picture that the scenes paint on. The picture
// has 2 dots above each other in each character, so that a dot is square, and
// printable characters on top.
//
// The camera works in whole characters. Everything is rounded down once from
// subs, and then moved by the same camera column, so that nothing shakes
// against the ground.

const (
	tileCols = 6 // Characters in the width of a tile; also dots.
	tileLine = 3 // Characters in the height of a tile.
	tileDots = 6 // Dots in the height of a tile.

	hudRows  = 2
	maxCols  = 32 * tileCols // Widest picture.
	maxLeft  = 4 * tileCols  // Columns shown left of the logical view at most.
	logicalW = viewTiles * tileCols
	levelH   = rows * tileLine
)

// floorDiv divides and rounds down, also for negative numbers.
func floorDiv(a, b int) int {
	q := a / b
	if a%b != 0 && (a < 0) != (b < 0) {
		q--
	}
	return q
}

// dotOf turns a distance in subs into whole dots, rounded down.
func dotOf(subs int) int { return floorDiv(subs*tileCols, tileSize) }

// view says where the parts of an area are on the screen.
type view struct {
	w, h   int // Terminal, in characters.
	x0     int // First screen column of the picture. Beside it are curtains.
	cols   int // Width of the picture.
	left   int // Column of the area at screen column x0.
	camCol int // Column of the area at the left edge of the logical view.
	top    int // Screen row of row 0 of the level.
}

// newView returns the view of a terminal at a scroll position in an area that
// is width tiles wide.
func newView(termW, termH, scroll, width int) view {
	v := view{w: termW, h: termH, cols: min(termW, maxCols), camCol: dotOf(scroll)}
	levelCols := width * tileCols
	if levelCols <= v.cols {
		v.cols = levelCols // A room that is narrower is centered between curtains.
	} else {
		extra := v.cols - logicalW
		v.left = v.camCol - min(extra/2, maxLeft)
		v.left = max(0, min(v.left, levelCols-v.cols))
	}
	v.x0 = (termW - v.cols) / 2
	// More rows show more sky above and more earth below.
	extra := max(termH-hudRows-levelH, 0)
	v.top = hudRows + (extra*2+2)/3
	return v
}

// x returns the screen column of a position in subs.
func (v view) x(subs int) int { return v.x0 + dotOf(subs) - v.left }

// y returns the screen dot row of a position in subs, from the top of the
// screen.
func (v view) y(subs int) int { return v.top*2 + dotOf(subs) }

// logicalX is the screen column of the left edge of the logical view.
func (v view) logicalX() int { return v.x0 + v.camCol - v.left }

// letter is a printable character on top of the dots.
type letter struct {
	ch rune
	fg gp.Color
}

// painter is the picture of a frame.
type painter struct {
	w, h    int // Characters.
	dots    []gp.Color
	letters []letter
	outline outline // Of the actors; reset keeps it.
}

// reset clears the picture and sets its size.
func (p *painter) reset(w, h int, bg gp.Color) {
	p.w, p.h = w, h
	if cap(p.dots) < w*h*2 {
		p.dots = make([]gp.Color, w*h*2)
		p.letters = make([]letter, w*h)
	}
	p.dots, p.letters = p.dots[:w*h*2], p.letters[:w*h]
	for i := range p.dots {
		p.dots[i] = bg
	}
	clear(p.letters)
}

// dot sets a dot. y is in dots.
func (p *painter) dot(x, y int, c gp.Color) {
	if x >= 0 && y >= 0 && x < p.w && y < p.h*2 {
		p.dots[y*p.w+x] = c
		p.letters[y/2*p.w+x].ch = 0
	}
}

// at returns the color of a dot.
func (p *painter) at(x, y int) gp.Color {
	if x >= 0 && y >= 0 && x < p.w && y < p.h*2 {
		return p.dots[y*p.w+x]
	}
	return gp.Color{}
}

// fill sets a rectangle of dots.
func (p *painter) fill(x, y, w, h int, c gp.Color) {
	x1, y1 := min(x+w, p.w), min(y+h, p.h*2)
	x, y = max(x, 0), max(y, 0)
	for ; y < y1; y++ {
		for i := x; i < x1; i++ {
			p.dots[y*p.w+i] = c
			p.letters[y/2*p.w+i].ch = 0
		}
	}
}

// sprite draws dots from lines of text. The colors map says which color each
// character has; other characters are transparent. flipX and flipY mirror it.
func (p *painter) sprite(x, y int, art []string, colors map[rune]gp.Color, flipX, flipY bool) {
	for dy, line := range art {
		if flipY {
			line = art[len(art)-1-dy]
		}
		for dx, r := range line {
			if c, ok := colors[r]; ok {
				if flipX {
					p.dot(x+len(line)-1-dx, y+dy, c)
				} else {
					p.dot(x+dx, y+dy, c)
				}
			}
		}
	}
}

// text writes characters from column x in row y (in characters).
func (p *painter) text(x, y int, s string, fg gp.Color) {
	for _, r := range s {
		if x >= 0 && y >= 0 && x < p.w && y < p.h && r != ' ' {
			p.letters[y*p.w+x] = letter{r, fg}
		}
		x++
	}
}

// center writes a text in the middle of the picture.
func (p *painter) center(y int, s string, fg gp.Color) { p.text((p.w-len(s))/2, y, s, fg) }

// big writes large letters of dots, each dot size x size. y is in dots.
func (p *painter) big(x, y, size int, s string, c gp.Color) {
	for _, r := range s {
		for dy := range glyphH {
			for dx := range glyphW {
				if glyphDot(r, dx, dy) {
					p.fill(x+dx*size, y+dy*size, size, size, c)
				}
			}
		}
		x += (glyphW + 1) * size
	}
}

// bigWidth is the width of a text of large letters.
func bigWidth(size int, s string) int { return (len(s)*(glyphW+1) - 1) * size }

// darken makes the dots and letters of a rectangle of characters darker. A
// factor of 1 is black.
func (p *painter) darken(x, y, w, h int, factor float32) {
	x1, y1 := min(x+w, p.w), min(y+h, p.h)
	x, y = max(x, 0), max(y, 0)
	var from, to gp.Color
	for ; y < y1; y++ {
		for i := x; i < x1; i++ {
			for _, k := range [2]int{2*y*p.w + i, (2*y+1)*p.w + i} {
				if c := p.dots[k]; c != from || to == (gp.Color{}) {
					from, to = c, c.Darker(factor)
				}
				p.dots[k] = to
			}
			if l := &p.letters[y*p.w+i]; l.ch != 0 {
				l.fg = l.fg.Darker(factor)
			}
		}
	}
}

var black = gp.NewColor(0, 0, 0)

// pixel returns the character at x, y. A character of one color is a space with
// a background, which the terminal writer sends in the fewest bytes. All spaces
// have the same foreground, so that it does not change between them.
func (p *painter) pixel(x, y int) gp.Pixel {
	top, bottom := p.dots[2*y*p.w+x], p.dots[(2*y+1)*p.w+x]
	if l := p.letters[y*p.w+x]; l.ch != 0 {
		return gp.NewPixelBg(l.ch, l.fg, top)
	}
	if top == bottom {
		return gp.NewPixelBg(' ', black, top)
	}
	return gp.NewPixelBg('▀', top, bottom)
}

// flush writes the picture onto the canvas.
func (p *painter) flush(c *gp.Canvas, x0, y0 int) {
	for y := range p.h {
		for x := range p.w {
			c.DrawPixel(p.pixel(x, y), x0+x, y0+y, 1)
		}
	}
}
