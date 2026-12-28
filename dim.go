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
	"cmp"
	"errors"
	"fmt"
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

// Dim is an immutable 2D dimension in characters. Width and height are never
// negative. The zero value is the 0x0 dimension, and dimensions can be compared
// with ==.
type Dim struct {
	w, h int
}

// NewDim returns a w x h dimension. It returns an error if w or h is negative.
func NewDim(w, h int) (Dim, error) {
	if w < 0 || h < 0 {
		return Dim{}, fmt.Errorf("invalid dimension %dx%d: width and height must be >= 0", w, h)
	}
	return Dim{w, h}, nil
}

// NewSquareDim returns a d x d dimension. It returns an error if d is negative.
func NewSquareDim(d int) (Dim, error) {
	return NewDim(d, d)
}

// MustDim is like NewDim but panics if w or h is negative. Use it for sizes that
// are known to be valid, such as constants.
func MustDim(w, h int) Dim {
	d, err := NewDim(w, h)
	if err != nil {
		panic(err)
	}
	return d
}

// Width returns the width in characters.
func (d Dim) Width() int { return d.w }

// Height returns the height in characters.
func (d Dim) Height() int { return d.h }

// Area returns the area in characters.
func (d Dim) Area() int { return d.w * d.h }

// IsEmpty reports whether the width or the height is zero.
func (d Dim) IsEmpty() bool { return d.w == 0 || d.h == 0 }

// IsZero reports whether both the width and the height are zero.
func (d Dim) IsZero() bool { return d == Dim{} }

// Compare orders dimensions by area. It returns -1, 0 or +1. Dimensions with the
// same area compare as 0 even when they are not equal.
func (d Dim) Compare(other Dim) int { return cmp.Compare(d.Area(), other.Area()) }

// Less reports whether both the width and the height are less than those of other.
func (d Dim) Less(other Dim) bool { return d.w < other.w && d.h < other.h }

// LessOrEqual reports whether both the width and the height are less than or equal
// to those of other.
func (d Dim) LessOrEqual(other Dim) bool { return d.w <= other.w && d.h <= other.h }

// Greater reports whether both the width and the height are greater than those of
// other.
func (d Dim) Greater(other Dim) bool { return other.Less(d) }

// GreaterOrEqual reports whether both the width and the height are greater than or
// equal to those of other.
func (d Dim) GreaterOrEqual(other Dim) bool { return other.LessOrEqual(d) }

// Int2 returns the width as X and the height as Y, for arithmetic with coordinates.
func (d Dim) Int2() Int2 { return Int2{d.w, d.h} }

// Map applies f to the width and the height. It returns an error if either result
// is negative.
func (d Dim) Map(f func(int) int) (Dim, error) { return NewDim(f(d.w), f(d.h)) }

// Add adds the widths and the heights.
func (d Dim) Add(other Dim) Dim { return Dim{d.w + other.w, d.h + other.h} }

// Sub subtracts the width and the height of other. It returns an error if either
// result is negative.
func (d Dim) Sub(other Dim) (Dim, error) { return NewDim(d.w-other.w, d.h-other.h) }

// Mul multiplies the widths and the heights.
func (d Dim) Mul(other Dim) Dim { return Dim{d.w * other.w, d.h * other.h} }

// Div divides by the width and the height of other, truncating toward zero. It
// returns an error if either of them is zero.
func (d Dim) Div(other Dim) (Dim, error) {
	if other.IsEmpty() {
		return Dim{}, errDivByZero
	}
	return Dim{d.w / other.w, d.h / other.h}, nil
}

// AddInt adds n to the width and the height. It returns an error if either result
// is negative.
func (d Dim) AddInt(n int) (Dim, error) { return NewDim(d.w+n, d.h+n) }

// SubInt subtracts n from the width and the height. It returns an error if either
// result is negative.
func (d Dim) SubInt(n int) (Dim, error) { return NewDim(d.w-n, d.h-n) }

// MulInt multiplies the width and the height by n. It returns an error if either
// result is negative.
func (d Dim) MulInt(n int) (Dim, error) { return NewDim(d.w*n, d.h*n) }

// DivInt divides the width and the height by n, truncating toward zero. It returns
// an error if n is zero or either result is negative.
func (d Dim) DivInt(n int) (Dim, error) {
	if n == 0 {
		return Dim{}, errDivByZero
	}
	return NewDim(d.w/n, d.h/n)
}

// String returns the dimension as "[WxH]".
func (d Dim) String() string { return fmt.Sprintf("[%dx%d]", d.w, d.h) }

var errDivByZero = errors.New("division by zero")
