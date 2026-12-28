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

package ghostplay

import (
	"iter"
	"math"
	"slices"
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

// Canvas is what scenes and sprites draw on. The top left corner is at (0, 0), and the
// Y-axis points down. Drawing outside the canvas is allowed, those pixels are ignored.
//
// Each pixel on a canvas has a z-index. A new pixel replaces the one at the same position
// if its z-index is larger or equal. Transparent pixels are not drawn. A pixel without a
// background color gets the one that is already at its position.
//
// The engine creates a canvas for each frame. With [NewCanvas] and [Canvas.Capture] a
// canvas can also be used to create an image.
type Canvas struct {
	pane zpixelPane
	clip Rect
}

// PixelFunc returns the pixel to draw at a position. See [SolidPixel] and [CyclePixels].
type PixelFunc func(x, y int) Pixel

// SolidPixel returns a function that always returns px.
func SolidPixel(px Pixel) PixelFunc { return func(_, _ int) Pixel { return px } }

// CyclePixels returns a function that returns the pixels one after the other and starts
// again after the last one. It panics if there are no pixels.
func CyclePixels(pxs ...Pixel) PixelFunc {
	if len(pxs) == 0 {
		panic("ghostplay: at least one pixel is needed")
	}
	i := -1
	return func(_, _ int) Pixel {
		i = (i + 1) % len(pxs)
		return pxs[i]
	}
}

// EndPixels returns a function for a line from a to b with its own pixels for both ends. All other
// points get linePx. If a and b are the same, the only point gets startPx.
func EndPixels(a, b Int2, startPx, linePx, endPx Pixel) PixelFunc {
	return func(x, y int) Pixel {
		switch (Int2{x, y}) {
		case a:
			return startPx
		case b:
			return endPx
		}
		return linePx
	}
}

// NewCanvas returns a canvas filled with bgPx, which is below all z-indexes. It panics if
// bgPx is transparent.
func NewCanvas(dim Dim, bgPx Pixel) *Canvas {
	arr := NewFilledArray2D(dim, ZPixel{bgPx, math.MinInt})
	return newCanvas(newArrayPane(arr, bgPx), arr.Rect())
}

// newCanvas returns a canvas that draws only on the part of the pane inside clip.
func newCanvas(pane zpixelPane, clip Rect) *Canvas {
	return &Canvas{pane, clip.Intersect(Rect{dim: pane.Dim()})}
}

// Dim returns the dimension.
func (c *Canvas) Dim() Dim { return c.pane.Dim() }

// Width returns the width.
func (c *Canvas) Width() int { return c.Dim().w }

// Height returns the height.
func (c *Canvas) Height() int { return c.Dim().h }

// Rect returns the rectangle at (0, 0) with the dimension of the canvas.
func (c *Canvas) Rect() Rect { return Rect{dim: c.Dim()} }

// ClipRect returns the part of the canvas that can be drawn on. All methods take it into
// account.
func (c *Canvas) ClipRect() Rect { return c.clip }

// ZPixel returns the pixel at the given position and its z-index. It panics if the
// position is outside the canvas.
func (c *Canvas) ZPixel(x, y int) ZPixel { return c.pane.ZPixel(x, y) }

// DrawPixel draws a pixel.
func (c *Canvas) DrawPixel(px Pixel, x, y, z int) {
	if px.IsXRay() || !c.clip.Contains(x, y) {
		return
	}
	old := c.ZPixel(x, y)
	if z < old.Z {
		return
	}
	px = withDefaultBg(withDefaultBg(px, old.Px), c.pane.BgPixel())
	c.pane.SetZPixel(x, y, ZPixel{px, z})
}

// InversePixel swaps the foreground and background colors of the pixel at the given position. See
// [Pixel.Inverse].
func (c *Canvas) InversePixel(x, y int) {
	if c.clip.Contains(x, y) {
		zpx := c.ZPixel(x, y)
		c.pane.SetZPixel(x, y, ZPixel{zpx.Px.Inverse(), zpx.Z})
	}
}

// DrawPixels draws pixels in a row, starting at the given position. To draw text, use it
// with [StyledString] or [StyledBuilder].
func (c *Canvas) DrawPixels(pxs []Pixel, x, y, z int) {
	for i, px := range pxs {
		c.DrawPixel(px, x+i, y, z)
	}
}

// DrawImage draws an image with its top left corner at the given position.
func (c *Canvas) DrawImage(img *Image, x, y, z int) {
	for a, b := range c.clip.Intersect(Rect{x, y, img.dim}).Points() {
		c.DrawPixel(img.Pixel(a-x, b-y), a, b, z)
	}
}

// CopyRect copies the part of the canvas inside r, so that the top left corner of the copy is at
// the given position. The two areas can overlap. Pixels keep their z-indexes, so a copied pixel is
// not drawn over one with a larger z-index.
func (c *Canvas) CopyRect(r Rect, x, y int) {
	src := r.Intersect(c.Rect())
	zpxs := make([]ZPixel, 0, src.Area())
	for a, b := range src.Points() {
		zpxs = append(zpxs, c.ZPixel(a, b))
	}
	i := 0
	for a, b := range src.Points() {
		c.DrawPixel(zpxs[i].Px, a-r.X+x, b-r.Y+y, zpxs[i].Z)
		i++
	}
}

// DrawLine draws a line that includes both points.
func (c *Canvas) DrawLine(a, b Int2, z int, pxf PixelFunc) {
	for p := range linePoints(a, b) {
		c.DrawPixel(pxf(p.X, p.Y), p.X, p.Y, z)
	}
}

// DrawPolyline draws lines from each point to the next one. Repeat the first point at the
// end to get a closed shape. Fewer than two points draw nothing.
func (c *Canvas) DrawPolyline(pts []Int2, z int, pxf PixelFunc) {
	for i := 1; i < len(pts); i++ {
		c.DrawLine(pts[i-1], pts[i], z, pxf)
	}
}

// LinePixels returns the pixels that [Canvas.DrawLine] draws, in the order from a to b. Use it to
// draw only a part of a line or to move something along it. For a line with an angle and a length,
// get b from [VectorEnd].
func LinePixels(a, b Int2, pxf PixelFunc) []PosPixel {
	var pxs []PosPixel
	for p := range linePoints(a, b) {
		pxs = append(pxs, PosPixel{pxf(p.X, p.Y), p.X, p.Y})
	}
	return pxs
}

// PolylinePixels returns the pixels that [Canvas.DrawPolyline] draws, line by line. A point where
// two lines meet is there twice.
func PolylinePixels(pts []Int2, pxf PixelFunc) []PosPixel {
	var pxs []PosPixel
	for i := 1; i < len(pts); i++ {
		pxs = append(pxs, LinePixels(pts[i-1], pts[i], pxf)...)
	}
	return pxs
}

// linePoints iterates over the points of a line from a to b, including both.
func linePoints(a, b Int2) iter.Seq[Int2] {
	return func(yield func(Int2) bool) {
		d := b.Sub(a)
		steps := max(d.X, -d.X, d.Y, -d.Y)
		x, y := float32(a.X), float32(a.Y)
		stepX, stepY := float32(d.X)/float32(steps), float32(d.Y)/float32(steps)
		for range steps {
			if !yield(Int2{round32(x), round32(y)}) {
				return
			}
			x += stepX
			y += stepY
		}
		yield(b)
	}
}

// VectorEnd returns the end point of a line that starts at the given point and has the
// given angle and length. The angle is in degrees: 0 points to the right and 90 points down.
// The factors stretch the line. With xFactor 2 and yFactor 1 the length looks the same at
// all angles in fonts whose characters are twice as high as they are wide.
func VectorEnd(start Int2, deg float32, length int, xFactor, yFactor float32) Int2 {
	rad := float64(float32(float64(deg) * (math.Pi / 180)))
	return Int2{
		start.X + round64(float64(length)*math.Cos(rad)*float64(xFactor)),
		start.Y + round64(float64(length)*math.Sin(rad)*float64(yFactor)),
	}
}

// round64 is like [round32], but without its checks for NaN and large values.
func round64(f float64) int { return int(math.Floor(f + 0.5)) }

// ArtStyle is the style of lines that are drawn with ASCII art characters.
type ArtStyle int

const (
	// ArtBlock uses only the characters | \ / and _:
	//
	//	       ____
	//	   ___/
	//	__/
	ArtBlock ArtStyle = iota

	// ArtSmooth also uses the characters , - ' ` and . for a smoother line:
	//
	//	       ____
	//	   _,-'
	//	,-'
	ArtSmooth
)

// DrawArtLine draws a line with ASCII art characters. It calls pxf for each point with the
// pixel that is there now and the character of the line. The result is what is drawn:
//
//	func(p PosPixel) Pixel { return p.Px.WithFg(ColorWhite) }
func (c *Canvas) DrawArtLine(a, b Int2, z int, style ArtStyle, pxf func(PosPixel) Pixel) {
	for _, p := range c.ArtLinePixels(a, b, style, pxf) {
		c.DrawPixel(p.Px, p.X, p.Y, z)
	}
}

// ArtLinePixels returns the pixels that [Canvas.DrawArtLine] draws, in the order from a to b.
func (c *Canvas) ArtLinePixels(a, b Int2, style ArtStyle, pxf func(PosPixel) Pixel) []PosPixel {
	line := c.artLine(a, b, style)
	for i, p := range line {
		line[i].Px = pxf(p)
	}
	return line
}

// DrawArtPolyline is like [Canvas.DrawPolyline] with ASCII art characters. See
// [Canvas.DrawArtLine] for pxf.
func (c *Canvas) DrawArtPolyline(pts []Int2, z int, style ArtStyle, pxf func(PosPixel) Pixel) {
	for i := 1; i < len(pts); i++ {
		c.DrawArtLine(pts[i-1], pts[i], z, style, pxf)
	}
}

// artLine returns the pixels that are now on the line, with the characters of the line.
func (c *Canvas) artLine(a, b Int2, style ArtStyle) []PosPixel {
	var line []PosPixel
	for p := range linePoints(a, b) {
		px := c.pane.BgPixel()
		if c.Rect().Contains(p.X, p.Y) {
			px = c.ZPixel(p.X, p.Y).Px
		}
		line = append(line, PosPixel{px, p.X, p.Y})
	}

	// The character depends on the next point if the line goes up, and on the previous one
	// if it goes down. The point without such a neighbor repeats the one next to it.
	last := len(line) - 1
	switch {
	case last == 0:
		line[0].Px.Char = '.'
	case b.Y <= a.Y:
		for i := range last {
			line[i].Px.Char = artChar(line[i], line[i+1])
		}
		line[last].Px.Char = line[last-1].Px.Char
	default:
		for i := 1; i <= last; i++ {
			line[i].Px.Char = artChar(line[i], line[i-1])
		}
		line[0].Px.Char = line[1].Px.Char
	}

	if style == ArtSmooth {
		smoothArtLine(line)
	}
	return line
}

// artChar returns the character for a point of a line, given one of its neighbors.
func artChar(p, neighbor PosPixel) rune {
	switch {
	case p.X == neighbor.X:
		return '|'
	case p.Y == neighbor.Y:
		return '_'
	case (p.X > neighbor.X) == (p.Y < neighbor.Y):
		return '/'
	}
	return '\\'
}

// smoothArtLine replaces __/ by ,-' and \__ by `-. from left to right.
func smoothArtLine(line []PosPixel) {
	if line[0].Compare(line[len(line)-1]) > 0 {
		slices.Reverse(line)
		defer slices.Reverse(line)
	}
	// As in Scala, the last three points are never replaced.
	for i := range len(line) - 3 {
		p := line[i : i+3]
		var chars [3]rune
		switch [3]rune{p[0].Px.Char, p[1].Px.Char, p[2].Px.Char} {
		case [3]rune{'_', '_', '/'}:
			chars = [3]rune{',', '-', '\''}
		case [3]rune{'\\', '_', '_'}:
			chars = [3]rune{'`', '-', '.'}
		default:
			continue
		}
		for j, ch := range chars {
			p[j].Px.Char = ch
		}
	}
}

// CircleStyle is how [Canvas.DrawCircle] draws a circle. [DefaultCircle] is good for most
// uses.
type CircleStyle struct {
	// The radius is multiplied by these factors. With 2 and 1 the shape looks like a circle
	// in fonts whose characters are twice as high as they are wide.
	XFactor, YFactor float32

	// Step is the distance between the calculated points. It must be > 0. A smaller value
	// gives more points.
	Step float32

	// FillGaps adds points where the calculated ones don't touch.
	FillGaps bool
}

// DefaultCircle is the style for a circle without gaps in most terminal fonts.
var DefaultCircle = CircleStyle{XFactor: 2, YFactor: 1, Step: 0.5, FillGaps: true}

// DrawCircle draws a circle around the given center. It returns the smallest rectangle
// that contains the part of the circle on the canvas, for example for [Canvas.Antialias]. A
// circle with radius <= 0 is not drawn. It panics if the step of the style is not positive.
func (c *Canvas) DrawCircle(center Int2, radius, z int, style CircleStyle, pxf PixelFunc) Rect {
	var bounds Rect
	for _, p := range circlePoints(center, radius, style) {
		c.DrawPixel(pxf(p.X, p.Y), p.X, p.Y, z)
		bounds = bounds.Union(Rect{p.X, p.Y, Dim{1, 1}})
	}
	return bounds.Intersect(c.Rect())
}

// CirclePixels returns the pixels that [Canvas.DrawCircle] draws. They are not sorted, and a point
// can be there several times.
func CirclePixels(center Int2, radius int, style CircleStyle, pxf PixelFunc) []PosPixel {
	var pxs []PosPixel
	for _, p := range circlePoints(center, radius, style) {
		pxs = append(pxs, PosPixel{pxf(p.X, p.Y), p.X, p.Y})
	}
	return pxs
}

func circlePoints(center Int2, radius int, style CircleStyle) []Int2 {
	if !(style.Step > 0) {
		panic("ghostplay: circle step must be > 0")
	}
	var q1, q2, q3, q4 []Int2 // One for each quarter of the circle.
	for i := float32(0); i < float32(radius); i += style.Step {
		// The conversions of products prevent the compiler from skipping the rounding to
		// float32, which it does on some CPUs.
		h := round64(math.Sqrt(float64(float32(radius*radius) - float32(i*i))))
		dx := round32(style.XFactor * i)
		dy := round32(style.YFactor * float32(h))
		q1 = append(q1, Int2{center.X + dx, center.Y - dy})
		q2 = append(q2, Int2{center.X + dx, center.Y + dy})
		q3 = append(q3, Int2{center.X - dx, center.Y + dy})
		q4 = append(q4, Int2{center.X - dx, center.Y - dy})
	}
	// With two quarters reversed, the points go around the circle.
	slices.Reverse(q2)
	slices.Reverse(q4)
	pts := slices.Concat(q1, q2, q3, q4)
	if !style.FillGaps {
		return pts
	}
	for i := range len(pts) - 1 { // The points added below are not checked.
		last, p := pts[i], pts[i+1]
		d := p.Sub(last)
		gap := last
		for range max(d.X, -d.X, d.Y, -d.Y) - 1 {
			gap = gap.Add(Int2{sign(p.X - gap.X), sign(p.Y - gap.Y)})
			pts = append(pts, gap)
		}
	}
	return pts
}

func sign(n int) int { return min(max(n, -1), 1) }

// DrawRect draws the outline of a rectangle. An empty rectangle is not drawn.
func (c *Canvas) DrawRect(r Rect, z int, pxf PixelFunc) {
	if r.IsEmpty() {
		return
	}
	c.DrawPolyline([]Int2{
		{r.X, r.Y}, {r.XMax(), r.Y}, {r.XMax(), r.YMax()}, {r.X, r.YMax()}, {r.X, r.Y},
	}, z, pxf)
}

// Border has the pixels for the sides and corners of a rectangle.
type Border struct {
	Top, TopLeft, Left, BottomLeft, Bottom, BottomRight, Right, TopRight Pixel
}

// NewBorder returns a border with the pixels that f returns for the first 8 characters.
// They go counterclockwise from the top side: top, top left, left, bottom left, bottom,
// bottom right, right, top right. It panics if there are fewer characters.
func NewBorder(chars string, f func(rune) Pixel) Border {
	pxs := PixelSeq(chars, f)
	if len(pxs) < 8 {
		panic("ghostplay: a border needs 8 characters")
	}
	return Border{pxs[0], pxs[1], pxs[2], pxs[3], pxs[4], pxs[5], pxs[6], pxs[7]}
}

// SimpleBorder returns a border with the same pixel for both vertical sides, for both
// horizontal sides and for all corners.
func SimpleBorder(vert, hor, corner Pixel) Border {
	return Border{hor, corner, vert, corner, hor, corner, vert, corner}
}

// DrawBorder is like [Canvas.DrawRect] with separate pixels for the sides and corners. If
// skin is not nil, it is called for each pixel and its position on the canvas, and its
// result is drawn. To add a title, draw it afterwards with [Canvas.DrawPixels].
func (c *Canvas) DrawBorder(r Rect, z int, b Border, skin func(px Pixel, x, y int) Pixel) {
	c.DrawRect(r, z, func(x, y int) Pixel {
		px := b.at(r, x, y)
		if skin != nil {
			px = skin(px, x, y)
		}
		return px
	})
}

func (b Border) at(r Rect, x, y int) Pixel {
	left, right, top, bottom := x == r.X, x == r.XMax(), y == r.Y, y == r.YMax()
	switch {
	case left && top:
		return b.TopLeft
	case left && bottom:
		return b.BottomLeft
	case right && top:
		return b.TopRight
	case right && bottom:
		return b.BottomRight
	case left:
		return b.Left
	case right:
		return b.Right
	case top:
		return b.Top
	}
	return b.Bottom
}

// FillRect fills a rectangle, row by row.
func (c *Canvas) FillRect(r Rect, z int, pxf PixelFunc) {
	for x, y := range r.Points() {
		c.DrawPixel(pxf(x, y), x, y, z)
	}
}

// Fill fills the area around the given point up to the pixels for which isBorder returns
// true, like the bucket tool in paint programs. Diagonal neighbors are not connected. New
// pixels keep the z-indexes of the old ones. It does nothing if the point is outside the
// canvas.
func (c *Canvas) Fill(x, y int, isBorder func(ZPixel) bool, pxf PixelFunc) {
	seen := NewArray2D[bool](c.Dim())
	todo := []Int2{{x, y}}
	for len(todo) > 0 {
		p := todo[len(todo)-1]
		todo = todo[:len(todo)-1]
		if !seen.Rect().Contains(p.X, p.Y) || seen.Get(p.X, p.Y) {
			continue
		}
		seen.Set(p.X, p.Y, true)
		zpx := c.ZPixel(p.X, p.Y)
		if isBorder(zpx) {
			continue
		}
		c.DrawPixel(pxf(p.X, p.Y), p.X, p.Y, zpx.Z)
		todo = append(todo, Int2{p.X - 1, p.Y}, Int2{p.X + 1, p.Y}, Int2{p.X, p.Y - 1}, Int2{p.X, p.Y + 1})
	}
}

// Antialias makes the edges of solid ASCII art inside r smoother. See [Image.Antialias].
func (c *Canvas) Antialias(r Rect, isBlank func(Pixel) bool) {
	isSolid := func(x, y int) bool { return c.Rect().Contains(x, y) && !isBlank(c.ZPixel(x, y).Px) }

	// Pixels are changed only after all of them are checked, because a changed pixel can
	// look blank to its neighbors.
	r = r.Intersect(c.clip)
	pxs := make([]Pixel, 0, r.Area())
	for x, y := range r.Points() {
		pxs = append(pxs, aaPixel(c.ZPixel(x, y).Px, x, y, isSolid))
	}
	i := 0
	for x, y := range r.Points() {
		c.pane.SetZPixel(x, y, ZPixel{pxs[i], c.ZPixel(x, y).Z})
		i++
	}
}

// Capture returns the part of the canvas inside r as an image. If z-indexes are given,
// pixels with other z-indexes are transparent in the image. Pixels outside the canvas are
// always transparent. To capture everything, use c.Capture(c.Rect()).
func (c *Canvas) Capture(r Rect, zs ...int) *Image {
	arr := NewArray2D[Pixel](r.dim)
	for x, y := range r.Intersect(c.Rect()).Points() {
		if zpx := c.ZPixel(x, y); len(zs) == 0 || slices.Contains(zs, zpx.Z) {
			arr.Set(x-r.X, y-r.Y, zpx.Px)
		}
	}
	return NewImage(arr)
}
