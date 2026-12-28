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

// Int2 is a pair of ints, mostly used as XY-coordinates. The zero value is (0, 0),
// and pairs can be compared with ==.
type Int2 struct {
	X, Y int
}

// Compare orders pairs by X, then by Y. It returns -1, 0 or +1.
func (a Int2) Compare(b Int2) int {
	return cmp.Or(cmp.Compare(a.X, b.X), cmp.Compare(a.Y, b.Y))
}

// Less reports whether each value is less than the matching one of b. This is not the order
// of [Int2.Compare].
func (a Int2) Less(b Int2) bool { return a.X < b.X && a.Y < b.Y }

// LessOrEqual reports whether each value is less than or equal to the matching one
// of b.
func (a Int2) LessOrEqual(b Int2) bool { return a.X <= b.X && a.Y <= b.Y }

// Greater reports whether each value is greater than the matching one of b.
func (a Int2) Greater(b Int2) bool { return b.Less(a) }

// GreaterOrEqual reports whether each value is greater than or equal to the matching one
// of b.
func (a Int2) GreaterOrEqual(b Int2) bool { return b.LessOrEqual(a) }

// IsZero reports whether both values are zero.
func (a Int2) IsZero() bool { return a == Int2{} }

// IsWhole reports whether both values are >= 0.
func (a Int2) IsWhole() bool { return a.X >= 0 && a.Y >= 0 }

// IsPositive reports whether both values are > 0.
func (a Int2) IsPositive() bool { return a.X > 0 && a.Y > 0 }

// Map applies f to each value.
func (a Int2) Map(f func(int) int) Int2 { return Int2{f(a.X), f(a.Y)} }

// Add adds the matching values.
func (a Int2) Add(b Int2) Int2 { return Int2{a.X + b.X, a.Y + b.Y} }

// Sub subtracts the matching values of b.
func (a Int2) Sub(b Int2) Int2 { return Int2{a.X - b.X, a.Y - b.Y} }

// Mul multiplies the matching values.
func (a Int2) Mul(b Int2) Int2 { return Int2{a.X * b.X, a.Y * b.Y} }

// Div divides by the matching values of b, truncating toward zero. It returns an
// error if any of them is zero.
func (a Int2) Div(b Int2) (Int2, error) {
	if b.X == 0 || b.Y == 0 {
		return Int2{}, errDivByZero
	}
	return Int2{a.X / b.X, a.Y / b.Y}, nil
}

// AddInt adds n to each value.
func (a Int2) AddInt(n int) Int2 { return a.Add(Int2{n, n}) }

// SubInt subtracts n from each value.
func (a Int2) SubInt(n int) Int2 { return a.Sub(Int2{n, n}) }

// MulInt multiplies each value by n.
func (a Int2) MulInt(n int) Int2 { return a.Mul(Int2{n, n}) }

// DivInt divides each value by n, truncating toward zero. It returns an error if n
// is zero.
func (a Int2) DivInt(n int) (Int2, error) { return a.Div(Int2{n, n}) }

// String returns the pair as "[x,y]".
func (a Int2) String() string { return fmt.Sprintf("[%d,%d]", a.X, a.Y) }
