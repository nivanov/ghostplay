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
	"math"
	"math/rand/v2"
	"strings"
	"uuid"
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

// GUID returns a new random (version 4) UUID in lower case.
func GUID() string { return uuid.NewV4().String() }

// GUID6 returns a random ID of 6 lower case letters and digits. Unlike [GUID], it is
// too short to be globally unique.
func GUID6() string {
	const chars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	var id [6]byte
	for i := range id {
		id[i] = chars[rand.IntN(len(chars))]
	}
	return strings.ToLower(string(id[:]))
}

// Rand returns a random element of s. It panics if s is empty.
func Rand[T any](s []T) T { return s[rand.IntN(len(s))] }

// RandInt returns a random int between a and b, which can be in any order. The smaller
// one is inclusive and the larger one is exclusive. It panics if a and b are equal.
func RandInt(a, b int) int {
	lo, hi := min(a, b), max(a, b)
	return lo + rand.IntN(hi-lo)
}

// RandIntIncl returns a random int in [from,to]. It panics if from >= to.
func RandIntIncl(from, to int) int {
	if from >= to {
		panic("ghostplay: RandIntIncl needs from < to")
	}
	return from + rand.IntN(to-from+1)
}

// RandFloat returns a random float32 between a and b, which can be in any order. The
// smaller one is inclusive and the larger one is exclusive. It panics if a and b are
// equal.
func RandFloat(a, b float32) float32 {
	if a == b {
		panic("ghostplay: RandFloat needs two different values")
	}
	lo, hi := min(a, b), max(a, b)
	f := rand.Float32()*(hi-lo) + lo
	if f >= hi { // Possible because of rounding.
		return math.Nextafter32(hi, lo)
	}
	return f
}

// RandFloat64 is like [RandFloat] for float64 values.
func RandFloat64(a, b float64) float64 {
	if a == b {
		panic("ghostplay: RandFloat64 needs two different values")
	}
	lo, hi := min(a, b), max(a, b)
	f := rand.Float64()*(hi-lo) + lo
	if f >= hi { // Possible because of rounding.
		return math.Nextafter(hi, lo)
	}
	return f
}

const (
	lowerLetters = "abcdefghijklmnopqrstuvwxyz"
	upperLetters = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
)

// RandLetter returns a random letter from a-z and A-Z.
func RandLetter() rune { return randChar(lowerLetters + upperLetters) }

// RandLowerLetter returns a random letter from a-z.
func RandLowerLetter() rune { return randChar(lowerLetters) }

// RandUpperLetter returns a random letter from A-Z.
func RandUpperLetter() rune { return randChar(upperLetters) }

// RandDigit returns a random character from 0-9.
func RandDigit() rune { return randChar("0123456789") }

// RandSymbol returns a random character from ~!@#$%^&*()_+-=[]{}';:",.<>/?
func RandSymbol() rune { return randChar(`~!@#$%^&*()_+-=[]{}';:",.<>/?`) }

// randChar returns a random character of s, which must be ASCII.
func randChar(s string) rune { return rune(s[rand.IntN(len(s))]) }

// CoinFlip returns true or false at random.
func CoinFlip() bool { return rand.IntN(2) == 0 }
