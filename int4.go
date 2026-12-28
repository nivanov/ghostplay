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

// Int4 is a tuple of four ints. The zero value is all zeros, and tuples can be
// compared with ==.
type Int4 struct {
	I1, I2, I3, I4 int
}

// Int4FromPairs returns a tuple with the values of a followed by the values of b.
func Int4FromPairs(a, b Int2) Int4 { return Int4{a.X, a.Y, b.X, b.Y} }

// Compare orders tuples by their first different value. It returns -1, 0 or +1.
func (a Int4) Compare(b Int4) int {
	return cmp.Or(
		cmp.Compare(a.I1, b.I1),
		cmp.Compare(a.I2, b.I2),
		cmp.Compare(a.I3, b.I3),
		cmp.Compare(a.I4, b.I4),
	)
}

// Less reports whether each value is less than the matching one of b. This is not the order
// of [Int4.Compare].
func (a Int4) Less(b Int4) bool {
	return a.I1 < b.I1 && a.I2 < b.I2 && a.I3 < b.I3 && a.I4 < b.I4
}

// LessOrEqual reports whether each value is less than or equal to the matching one
// of b.
func (a Int4) LessOrEqual(b Int4) bool {
	return a.I1 <= b.I1 && a.I2 <= b.I2 && a.I3 <= b.I3 && a.I4 <= b.I4
}

// Greater reports whether each value is greater than the matching one of b.
func (a Int4) Greater(b Int4) bool { return b.Less(a) }

// GreaterOrEqual reports whether each value is greater than or equal to the matching one
// of b.
func (a Int4) GreaterOrEqual(b Int4) bool { return b.LessOrEqual(a) }

// IsZero reports whether all values are zero.
func (a Int4) IsZero() bool { return a == Int4{} }

// IsWhole reports whether all values are >= 0.
func (a Int4) IsWhole() bool { return min(a.I1, a.I2, a.I3, a.I4) >= 0 }

// IsPositive reports whether all values are > 0.
func (a Int4) IsPositive() bool { return min(a.I1, a.I2, a.I3, a.I4) > 0 }

// Map applies f to each value.
func (a Int4) Map(f func(int) int) Int4 {
	return Int4{f(a.I1), f(a.I2), f(a.I3), f(a.I4)}
}

// Add adds the matching values.
func (a Int4) Add(b Int4) Int4 {
	return Int4{a.I1 + b.I1, a.I2 + b.I2, a.I3 + b.I3, a.I4 + b.I4}
}

// Sub subtracts the matching values of b.
func (a Int4) Sub(b Int4) Int4 {
	return Int4{a.I1 - b.I1, a.I2 - b.I2, a.I3 - b.I3, a.I4 - b.I4}
}

// Mul multiplies the matching values.
func (a Int4) Mul(b Int4) Int4 {
	return Int4{a.I1 * b.I1, a.I2 * b.I2, a.I3 * b.I3, a.I4 * b.I4}
}

// Div divides by the matching values of b, truncating toward zero. It returns an
// error if any of them is zero.
func (a Int4) Div(b Int4) (Int4, error) {
	if b.I1 == 0 || b.I2 == 0 || b.I3 == 0 || b.I4 == 0 {
		return Int4{}, errDivByZero
	}
	return Int4{a.I1 / b.I1, a.I2 / b.I2, a.I3 / b.I3, a.I4 / b.I4}, nil
}

// AddInt adds n to each value.
func (a Int4) AddInt(n int) Int4 { return a.Add(Int4{n, n, n, n}) }

// SubInt subtracts n from each value.
func (a Int4) SubInt(n int) Int4 { return a.Sub(Int4{n, n, n, n}) }

// MulInt multiplies each value by n.
func (a Int4) MulInt(n int) Int4 { return a.Mul(Int4{n, n, n, n}) }

// DivInt divides each value by n, truncating toward zero. It returns an error if n
// is zero.
func (a Int4) DivInt(n int) (Int4, error) { return a.Div(Int4{n, n, n, n}) }

// String returns the tuple as "[i1,i2,i3,i4]".
func (a Int4) String() string {
	return fmt.Sprintf("[%d,%d,%d,%d]", a.I1, a.I2, a.I3, a.I4)
}
