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
	"fmt"
	"iter"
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

// Rect is a rectangle. X and Y are the coordinates of its top left corner. The zero
// value is an empty rectangle at (0, 0), and rectangles can be compared with ==.
type Rect struct {
	X, Y int
	dim  Dim
}

// NewRect returns the rectangle with the given top left corner and dimension.
func NewRect(x, y int, dim Dim) Rect { return Rect{x, y, dim} }

// RectFromPoints returns the smallest rectangle that contains both points. They can be
// any two opposite corners.
func RectFromPoints(a, b Int2) Rect {
	return rectFromEdges(min(a.X, b.X), min(a.Y, b.Y), max(a.X, b.X), max(a.Y, b.Y))
}

// rectFromEdges needs xMax >= x-1 and yMax >= y-1.
func rectFromEdges(x, y, xMax, yMax int) Rect {
	return Rect{x, y, Dim{xMax - x + 1, yMax - y + 1}}
}

// Dim returns the dimension.
func (r Rect) Dim() Dim { return r.dim }

// Width returns the width.
func (r Rect) Width() int { return r.dim.w }

// Height returns the height.
func (r Rect) Height() int { return r.dim.h }

// Area returns the width multiplied by the height.
func (r Rect) Area() int { return r.dim.Area() }

// IsEmpty reports whether the width or the height is zero.
func (r Rect) IsEmpty() bool { return r.dim.IsEmpty() }

// XMax returns the largest X-coordinate inside the rectangle, or X-1 if the width is
// zero.
func (r Rect) XMax() int { return r.X + r.dim.w - 1 }

// YMax returns the largest Y-coordinate inside the rectangle, or Y-1 if the height is
// zero.
func (r Rect) YMax() int { return r.Y + r.dim.h - 1 }

// CenterX returns the X-coordinate of the center, rounded to the left.
func (r Rect) CenterX() int { return r.X + max(r.dim.w-1, 0)/2 }

// CenterY returns the Y-coordinate of the center, rounded up on the screen.
func (r Rect) CenterY() int { return r.Y + max(r.dim.h-1, 0)/2 }

// RandX returns a random X-coordinate inside the rectangle, or X if the width is zero.
func (r Rect) RandX() int {
	if r.dim.w == 0 {
		return r.X
	}
	return RandInt(r.X, r.X+r.dim.w)
}

// RandY returns a random Y-coordinate inside the rectangle, or Y if the height is zero.
func (r Rect) RandY() int {
	if r.dim.h == 0 {
		return r.Y
	}
	return RandInt(r.Y, r.Y+r.dim.h)
}

// RandXY returns a random point inside the rectangle. If the width or the height is zero,
// it is like [Rect.RandX] and [Rect.RandY].
func (r Rect) RandXY() Int2 { return Int2{r.RandX(), r.RandY()} }

// Points iterates over the XY-coordinates of all points row by row: (0,0) (1,0) (0,1)
// (1,1) for a 2x2 rectangle.
func (r Rect) Points() iter.Seq2[int, int] {
	return func(yield func(x, y int) bool) {
		for y := r.Y; y <= r.YMax(); y++ {
			for x := r.X; x <= r.XMax(); x++ {
				if !yield(x, y) {
					return
				}
			}
		}
	}
}

// PointsByColumn iterates over the XY-coordinates of all points column by column:
// (0,0) (0,1) (1,0) (1,1) for a 2x2 rectangle.
func (r Rect) PointsByColumn() iter.Seq2[int, int] {
	return func(yield func(x, y int) bool) {
		for x := r.X; x <= r.XMax(); x++ {
			for y := r.Y; y <= r.YMax(); y++ {
				if !yield(x, y) {
					return
				}
			}
		}
	}
}

// IsLeftOf reports whether the rectangle is fully to the left of other. It is false if
// the width is zero.
func (r Rect) IsLeftOf(other Rect) bool { return r.dim.w != 0 && r.XMax() < other.X }

// IsRightOf reports whether the rectangle is fully to the right of other. It is false
// if the width is zero.
func (r Rect) IsRightOf(other Rect) bool { return r.dim.w != 0 && r.X > other.XMax() }

// IsAboveOf reports whether the rectangle is fully above other. It is false if the
// height is zero.
func (r Rect) IsAboveOf(other Rect) bool { return r.dim.h != 0 && r.YMax() < other.Y }

// IsBelowOf reports whether the rectangle is fully below other. It is false if the
// height is zero.
func (r Rect) IsBelowOf(other Rect) bool { return r.dim.h != 0 && r.Y > other.YMax() }

// Contains reports whether the point is inside the rectangle, including its edges.
func (r Rect) Contains(x, y int) bool {
	return x >= r.X && y >= r.Y && x <= r.XMax() && y <= r.YMax()
}

// ContainsRect reports whether other is fully inside the rectangle. It is false if
// either rectangle is empty.
func (r Rect) ContainsRect(other Rect) bool { return r.ContainsHor(other) && r.ContainsVer(other) }

// ContainsHor is like [Rect.ContainsRect], but it checks only the X-coordinates.
func (r Rect) ContainsHor(other Rect) bool {
	return !r.IsEmpty() && !other.IsEmpty() && r.X <= other.X && r.XMax() >= other.XMax()
}

// ContainsVer is like [Rect.ContainsRect], but it checks only the Y-coordinates.
func (r Rect) ContainsVer(other Rect) bool {
	return !r.IsEmpty() && !other.IsEmpty() && r.Y <= other.Y && r.YMax() >= other.YMax()
}

// Overlaps reports whether the rectangles have at least one common point.
func (r Rect) Overlaps(other Rect) bool { return !r.Intersect(other).IsEmpty() }

// Intersect returns the common part of both rectangles, or the zero Rect if they don't
// overlap.
func (r Rect) Intersect(other Rect) Rect {
	x, y := max(r.X, other.X), max(r.Y, other.Y)
	xMax, yMax := min(r.XMax(), other.XMax()), min(r.YMax(), other.YMax())
	if x > xMax || y > yMax {
		return Rect{}
	}
	return rectFromEdges(x, y, xMax, yMax)
}

// Union returns the smallest rectangle that contains both rectangles. If one of them
// is empty, it returns the other one.
func (r Rect) Union(other Rect) Rect {
	if r.IsEmpty() {
		return other
	}
	if other.IsEmpty() {
		return r
	}
	return rectFromEdges(
		min(r.X, other.X), min(r.Y, other.Y),
		max(r.XMax(), other.XMax()), max(r.YMax(), other.YMax()),
	)
}

// GrowTo returns the smallest rectangle that contains this rectangle and the point. An
// empty rectangle does not grow, the result is the zero Rect.
func (r Rect) GrowTo(x, y int) Rect {
	if r.IsEmpty() {
		return Rect{}
	}
	return r.Union(Rect{x, y, Dim{1, 1}})
}

// Int4 returns X, Y, the width and the height as a tuple, for example to sort rectangles with
// [Int4.Compare].
func (r Rect) Int4() Int4 { return Int4{r.X, r.Y, r.dim.w, r.dim.h} }

// String returns the rectangle as "[x=X,y=Y,w=W,h=H]".
func (r Rect) String() string {
	return fmt.Sprintf("[x=%d,y=%d,w=%d,h=%d]", r.X, r.Y, r.dim.w, r.dim.h)
}
