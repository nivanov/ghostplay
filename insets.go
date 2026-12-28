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

import "fmt"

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

// Insets are the offsets from each side of a rectangle. They can be negative. The
// zero value is no insets, and insets can be compared with ==.
type Insets struct {
	Top, Left, Bottom, Right int
}

// NewInsets returns insets with hor on the left and right, and vert on the top and
// bottom.
func NewInsets(hor, vert int) Insets { return Insets{vert, hor, vert, hor} }

// UniformInsets returns insets with d on every side.
func UniformInsets(d int) Insets { return Insets{d, d, d, d} }

// Horizontal returns the total horizontal offset (left + right).
func (in Insets) Horizontal() int { return in.Left + in.Right }

// Vertical returns the total vertical offset (top + bottom).
func (in Insets) Vertical() int { return in.Top + in.Bottom }

// WithTop returns a copy with the given top inset.
func (in Insets) WithTop(d int) Insets { return Insets{d, in.Left, in.Bottom, in.Right} }

// WithLeft returns a copy with the given left inset.
func (in Insets) WithLeft(d int) Insets { return Insets{in.Top, d, in.Bottom, in.Right} }

// WithBottom returns a copy with the given bottom inset.
func (in Insets) WithBottom(d int) Insets { return Insets{in.Top, in.Left, d, in.Right} }

// WithRight returns a copy with the given right inset.
func (in Insets) WithRight(d int) Insets { return Insets{in.Top, in.Left, in.Bottom, d} }

// WithVertical returns a copy with the given top and bottom insets.
func (in Insets) WithVertical(d int) Insets { return Insets{d, in.Left, d, in.Right} }

// WithHorizontal returns a copy with the given left and right insets.
func (in Insets) WithHorizontal(d int) Insets { return Insets{in.Top, d, in.Bottom, d} }

// Less reports whether each inset is less than the matching one of other.
func (in Insets) Less(other Insets) bool {
	return in.Top < other.Top && in.Left < other.Left && in.Bottom < other.Bottom && in.Right < other.Right
}

// LessOrEqual reports whether each inset is less than or equal to the matching one
// of other.
func (in Insets) LessOrEqual(other Insets) bool {
	return in.Top <= other.Top && in.Left <= other.Left && in.Bottom <= other.Bottom && in.Right <= other.Right
}

// Greater reports whether each inset is greater than the matching one of other.
func (in Insets) Greater(other Insets) bool { return other.Less(in) }

// GreaterOrEqual reports whether each inset is greater than or equal to the matching one
// of other.
func (in Insets) GreaterOrEqual(other Insets) bool { return other.LessOrEqual(in) }

// IsZero reports whether all insets are zero.
func (in Insets) IsZero() bool { return in == Insets{} }

// IsWhole reports whether all insets are >= 0.
func (in Insets) IsWhole() bool { return min(in.Top, in.Left, in.Bottom, in.Right) >= 0 }

// IsPositive reports whether all insets are > 0.
func (in Insets) IsPositive() bool { return min(in.Top, in.Left, in.Bottom, in.Right) > 0 }

// Int4 returns the top, left, bottom and right insets as a tuple.
func (in Insets) Int4() Int4 { return Int4{in.Top, in.Left, in.Bottom, in.Right} }

// Map applies f to each inset.
func (in Insets) Map(f func(int) int) Insets {
	return Insets{f(in.Top), f(in.Left), f(in.Bottom), f(in.Right)}
}

// Add adds the matching insets.
func (in Insets) Add(other Insets) Insets {
	return Insets{in.Top + other.Top, in.Left + other.Left, in.Bottom + other.Bottom, in.Right + other.Right}
}

// Sub subtracts the matching insets of other.
func (in Insets) Sub(other Insets) Insets {
	return Insets{in.Top - other.Top, in.Left - other.Left, in.Bottom - other.Bottom, in.Right - other.Right}
}

// Mul multiplies the matching insets.
func (in Insets) Mul(other Insets) Insets {
	return Insets{in.Top * other.Top, in.Left * other.Left, in.Bottom * other.Bottom, in.Right * other.Right}
}

// Div divides by the matching insets of other, truncating toward zero. It returns
// an error if any of them is zero.
func (in Insets) Div(other Insets) (Insets, error) {
	if other.Top == 0 || other.Left == 0 || other.Bottom == 0 || other.Right == 0 {
		return Insets{}, errDivByZero
	}
	return Insets{in.Top / other.Top, in.Left / other.Left, in.Bottom / other.Bottom, in.Right / other.Right}, nil
}

// AddInt adds n to each inset.
func (in Insets) AddInt(n int) Insets { return in.Add(UniformInsets(n)) }

// SubInt subtracts n from each inset.
func (in Insets) SubInt(n int) Insets { return in.Sub(UniformInsets(n)) }

// MulInt multiplies each inset by n.
func (in Insets) MulInt(n int) Insets { return in.Mul(UniformInsets(n)) }

// DivInt divides each inset by n, truncating toward zero. It returns an error if n
// is zero.
func (in Insets) DivInt(n int) (Insets, error) { return in.Div(UniformInsets(n)) }

// String returns the insets as "[top,left,bottom,right]".
func (in Insets) String() string {
	return fmt.Sprintf("[%d,%d,%d,%d]", in.Top, in.Left, in.Bottom, in.Right)
}
