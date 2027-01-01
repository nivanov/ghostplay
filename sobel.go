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

import "math"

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

// Gradient is how fast a value changes at a position, and in which direction. See [Image.Sobel].
type Gradient struct {
	X float32 // Positive if the value grows to the right.
	Y float32 // Positive if the value grows downwards.
}

// Magnitude returns how strong the edge is, and 0 if there is none. At a straight horizontal or
// vertical edge between two areas it is the difference between their values.
func (g Gradient) Magnitude() float32 { return float32(math.Hypot(float64(g.X), float64(g.Y))) }

// Angle returns the direction in which the value grows, in degrees from -180 to 180. As for
// [VectorEnd], 0 points to the right and 90 points down. The edge itself is perpendicular to it. The
// angle is measured in characters, which on the screen are about twice as high as they are wide. It
// is 0 if there is no edge.
func (g Gradient) Angle() float32 {
	return float32(math.Atan2(float64(g.Y), float64(g.X)) * (180 / math.Pi))
}

// Sobel finds edges with a Sobel filter. It returns the gradient of each pixel, calculated from the
// values of its eight neighbors. An edge between two areas is two pixels wide, one on each side.
//
// value returns the value of a pixel. If it is nil, [Pixel.Luma] is used. For the outline of a
// shape that is drawn with different characters, use [SolidLuma]. Outside the image the pixels at its
// border are repeated, so the border itself is not an edge.
//
// To draw the edges, pick the pixels with a large [Gradient.Magnitude]:
//
//	edges := img.Sobel(nil)
//	outline := img.Skin(func(px gp.Pixel, x, y int) gp.Pixel {
//		if edges.Get(x, y).Magnitude() < 40 {
//			return gp.XRayPixel
//		}
//		return px
//	})
func (img *Image) Sobel(value func(Pixel) float32) *Array2D[Gradient] {
	return sobel(img.Rect(), img.Rect(), img.Pixel, value)
}

// Sobel finds edges on the part of the canvas inside r. It is like [Image.Sobel], but pixels next to
// r are used too if they are on the canvas. The result has the size of r, and its position (0,0) is
// the top left corner of r. Positions outside the canvas have no edges.
//
// The canvas is not changed, and drawing on it later doesn't change the result.
func (c *Canvas) Sobel(r Rect, value func(Pixel) float32) *Array2D[Gradient] {
	return sobel(r, c.Rect(), func(x, y int) Pixel { return c.ZPixel(x, y).Px }, value)
}

// SolidLuma returns a function for [Image.Sobel] and [Canvas.Sobel] that only finds the outlines of
// shapes. The value is 0 for blank and transparent pixels and 255 for all others, whatever their
// characters and colors are.
func SolidLuma(isBlank func(Pixel) bool) func(Pixel) float32 {
	return func(px Pixel) float32 {
		if px.IsXRay() || isBlank(px) {
			return 0
		}
		return 255
	}
}

// sobel returns the gradients inside r. pixel is only called for positions inside bounds.
func sobel(r, bounds Rect, pixel func(x, y int) Pixel, value func(Pixel) float32) *Array2D[Gradient] {
	if value == nil {
		value = Pixel.Luma
	}
	res := NewArray2D[Gradient](r.dim)
	area := r.Intersect(bounds)
	if area.IsEmpty() {
		return res
	}

	// The values of the area and of the pixels around it, so that value is not called again for
	// each neighbor.
	vals := NewArray2D[float32](Dim{area.dim.w + 2, area.dim.h + 2})
	for x, y := range vals.Rect().Points() {
		px := pixel(
			min(max(area.X+x-1, bounds.X), bounds.XMax()),
			min(max(area.Y+y-1, bounds.Y), bounds.YMax()),
		)
		vals.Set(x, y, value(px))
	}

	for x, y := range area.Points() {
		at := func(dx, dy int) float32 { return vals.Get(x-area.X+1+dx, y-area.Y+1+dy) }
		// The weights on each side add up to 4. Dividing by it keeps the scale of the values.
		res.Set(x-r.X, y-r.Y, Gradient{
			X: (at(1, -1) + 2*at(1, 0) + at(1, 1) - at(-1, -1) - 2*at(-1, 0) - at(-1, 1)) / 4,
			Y: (at(-1, 1) + 2*at(0, 1) + at(1, 1) - at(-1, -1) - 2*at(0, -1) - at(1, -1)) / 4,
		})
	}
	return res
}
