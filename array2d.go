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
	"errors"
	"fmt"
	"slices"
	"unicode/utf8"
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

// Array2D is a 2D array with a fixed dimension. Use [Rect.Points] of its Rect to
// iterate over the XY-coordinates.
//
// The array also has a clear value, which is what [Array2D.Clear] fills it with.
type Array2D[T comparable] struct {
	dim      Dim
	data     []T // Row by row.
	clearVal T
}

// NewArray2D returns an array filled with zero values. The clear value is also the zero
// value.
func NewArray2D[T comparable](dim Dim) *Array2D[T] {
	return &Array2D[T]{dim: dim, data: make([]T, dim.Area())}
}

// NewFilledArray2D returns an array with the given clear value, filled with it.
func NewFilledArray2D[T comparable](dim Dim, clearVal T) *Array2D[T] {
	a := NewArray2D[T](dim)
	a.ClearWith(clearVal)
	return a
}

// Array2DFromSlice returns an array with the given width and a copy of the values, which
// must be in order row by row. It returns an error if the values don't fill all rows.
func Array2DFromSlice[T comparable](vals []T, width int) (*Array2D[T], error) {
	if width <= 0 || len(vals)%width != 0 {
		return nil, fmt.Errorf("invalid width %d for %d values", width, len(vals))
	}
	return &Array2D[T]{dim: Dim{width, len(vals) / width}, data: slices.Clone(vals)}, nil
}

// Array2DFromPosPixels returns the smallest array that starts at (0, 0) and contains all
// the pixels. Positions without a pixel are set to [XRayPixel]. It returns an error if a
// coordinate is negative.
func Array2DFromPosPixels(pxs []PosPixel) (*Array2D[Pixel], error) {
	var dim Dim
	for _, p := range pxs {
		if p.X < 0 || p.Y < 0 {
			return nil, fmt.Errorf("invalid pixel position (%d,%d): coordinates must be >= 0", p.X, p.Y)
		}
		dim = Dim{max(dim.w, p.X+1), max(dim.h, p.Y+1)}
	}
	a := NewArray2D[Pixel](dim)
	for _, p := range pxs {
		a.Set(p.X, p.Y, p.Px)
	}
	return a, nil
}

// Array2DFromLines returns an array with one row for each line. Shorter lines are padded
// with spaces, and the clear value is a space.
func Array2DFromLines(lines ...string) *Array2D[rune] {
	width := 0
	for _, line := range lines {
		width = max(width, utf8.RuneCountInString(line))
	}
	a := NewFilledArray2D(Dim{width, len(lines)}, ' ')
	for y, line := range lines {
		x := 0
		for _, ch := range line {
			a.Set(x, y, ch)
			x++
		}
	}
	return a
}

// Dim returns the dimension.
func (a *Array2D[T]) Dim() Dim { return a.dim }

// Width returns the width.
func (a *Array2D[T]) Width() int { return a.dim.w }

// Height returns the height.
func (a *Array2D[T]) Height() int { return a.dim.h }

// Rect returns the rectangle at (0, 0) with the dimension of the array.
func (a *Array2D[T]) Rect() Rect { return Rect{dim: a.dim} }

// IsEmpty reports whether the array has no values.
func (a *Array2D[T]) IsEmpty() bool { return len(a.data) == 0 }

// Get returns the value at the given position. It panics if the position is outside the
// array.
func (a *Array2D[T]) Get(x, y int) T { return a.data[a.index(x, y)] }

// Set sets the value at the given position. It panics if the position is outside the
// array.
func (a *Array2D[T]) Set(x, y int, v T) { a.data[a.index(x, y)] = v }

// Row returns a copy of row y. It panics if there is no such row.
func (a *Array2D[T]) Row(y int) []T {
	return slices.Clone(a.data[y*a.dim.w : (y+1)*a.dim.w])
}

// Column returns a copy of column x. It panics if there is no such column.
func (a *Array2D[T]) Column(x int) []T {
	if x < 0 || x >= a.dim.w {
		panic(fmt.Sprintf("ghostplay: column %d is outside the array %v", x, a.dim))
	}
	col := make([]T, a.dim.h)
	for y := range col {
		col[y] = a.Get(x, y)
	}
	return col
}

// Clear sets all values to the clear value.
func (a *Array2D[T]) Clear() {
	for i := range a.data {
		a.data[i] = a.clearVal
	}
}

// ClearWith changes the clear value and sets all values to it.
func (a *Array2D[T]) ClearWith(clearVal T) {
	a.clearVal = clearVal
	a.Clear()
}

// Map returns a new array with the results of calling f for each value and its position,
// row by row.
func (a *Array2D[T]) Map[U comparable](f func(v T, x, y int) U) *Array2D[U] {
	res := NewArray2D[U](a.dim)
	for x, y := range a.Rect().Points() {
		res.Set(x, y, f(a.Get(x, y), x, y))
	}
	return res
}

// Split returns copies of the w x h parts of the array, column by column. An empty array
// has no parts. It returns an error if w or h is not positive or the array can't be
// split evenly.
func (a *Array2D[T]) Split(w, h int) ([]*Array2D[T], error) {
	if w <= 0 || h <= 0 {
		return nil, errors.New("split width and height must be > 0")
	}
	if a.dim.w%w != 0 || a.dim.h%h != 0 {
		return nil, fmt.Errorf("can't split %v evenly into parts of %v", a.dim, Dim{w, h})
	}
	var parts []*Array2D[T]
	for x := 0; x < a.dim.w; x += w {
		for y := 0; y < a.dim.h; y += h {
			parts = append(parts, a.Extract(Rect{x, y, Dim{w, h}}))
		}
	}
	return parts, nil
}

// SplitN returns copies of n parts of the same size. A wide array is split into parts next to
// each other, and a high one into parts below each other. A square is split like a wide one. An
// empty array has no parts. It returns an error if n is not positive or the array can't be split
// evenly in that direction.
func (a *Array2D[T]) SplitN(n int) ([]*Array2D[T], error) {
	if n <= 0 {
		return nil, fmt.Errorf("invalid number of parts %d: must be > 0", n)
	}
	w, h := a.dim.w, a.dim.h
	switch {
	case a.IsEmpty():
		return nil, nil
	case w >= h && w%n == 0:
		return a.Split(w/n, h)
	case w < h && h%n == 0:
		return a.Split(w, h/n)
	}
	return nil, fmt.Errorf("can't split %v evenly into %d parts", a.dim, n)
}

// Trim returns a copy without the outer rows and columns that have only blank values. If
// there is nothing to trim or all values are blank, it returns the array itself.
func (a *Array2D[T]) Trim(isBlank func(T) bool) *Array2D[T] {
	var used Rect
	for x, y := range a.Rect().Points() {
		if !isBlank(a.Get(x, y)) {
			used = used.Union(Rect{x, y, Dim{1, 1}})
		}
	}
	if used.IsEmpty() || used == a.Rect() {
		return a
	}
	return a.Extract(used)
}

// Copy returns a copy of the array with the same clear value.
func (a *Array2D[T]) Copy() *Array2D[T] {
	return &Array2D[T]{dim: a.dim, data: slices.Clone(a.data), clearVal: a.clearVal}
}

// Extract returns a copy of the part inside r. If r is empty or not fully inside the
// array, it returns the array itself.
func (a *Array2D[T]) Extract(r Rect) *Array2D[T] {
	if !a.Rect().ContainsRect(r) {
		return a
	}
	res := NewArray2D[T](r.dim)
	for y := range r.dim.h {
		from := a.index(r.X, r.Y+y)
		copy(res.data[y*r.dim.w:], a.data[from:from+r.dim.w])
	}
	return res
}

// CopyTo copies the part inside frame to the same position in other. It does nothing if
// frame is empty or not fully inside this array, or if other is empty. It panics if frame
// is not fully inside other.
func (a *Array2D[T]) CopyTo(other *Array2D[T], frame Rect) {
	if other.IsEmpty() || !a.Rect().ContainsRect(frame) {
		return
	}
	if !other.Rect().ContainsRect(frame) {
		panic(fmt.Sprintf("ghostplay: frame %v is outside the target array %v", frame, other.dim))
	}
	for y := frame.Y; y <= frame.YMax(); y++ {
		from, to := a.index(frame.X, y), other.index(frame.X, y)
		copy(other.data[to:], a.data[from:from+frame.dim.w])
	}
}

// Flip returns a copy with the X and Y coordinates swapped.
func (a *Array2D[T]) Flip() *Array2D[T] {
	res := NewArray2D[T](Dim{a.dim.h, a.dim.w})
	for x, y := range a.Rect().Points() {
		res.Set(y, x, a.Get(x, y))
	}
	return res
}

// Equal reports whether both arrays have the same dimension and values. Clear values are
// not compared.
func (a *Array2D[T]) Equal(other *Array2D[T]) bool {
	return a.dim == other.dim && slices.Equal(a.data, other.data)
}

func (a *Array2D[T]) index(x, y int) int {
	// Without this check a wrong x would give a value from another row.
	if x < 0 || x >= a.dim.w || y < 0 || y >= a.dim.h {
		panic(fmt.Sprintf("ghostplay: position (%d,%d) is outside the array %v", x, y, a.dim))
	}
	return y*a.dim.w + x
}
