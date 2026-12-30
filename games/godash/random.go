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

// c64Rand is the random number generator of the original game. It fills the caves, and slime uses it.
type c64Rand struct{ a, b int }

// next returns a number from 0 to 255.
func (r *c64Rand) next() int {
	t1, t2 := r.a&1<<7, r.b>>1&0x7f
	s := r.b + r.b&1<<7
	s = s&255 + s>>8 + 0x13
	r.b = s & 255
	s = r.a + s>>8 + t1
	s = s&255 + s>>8 + t2
	r.a = s & 255
	return r.a
}

const (
	mtSize  = 624
	mtShift = 397
)

// glibRand is the generator of GLib, which is a Mersenne Twister, MT19937. The recorded games need exactly
// these numbers. A copy of it goes on with the same numbers.
type glibRand struct {
	x   [mtSize]uint32
	pos int
}

func (r *glibRand) seed(seed uint32) {
	r.x[0] = seed
	for i := 1; i < mtSize; i++ {
		r.x[i] = 1812433253*(r.x[i-1]^r.x[i-1]>>30) + uint32(i)
	}
	r.pos = mtSize
}

func (r *glibRand) next() uint32 {
	if r.pos == mtSize {
		for i := range r.x {
			y := r.x[i]&0x80000000 | r.x[(i+1)%mtSize]&0x7fffffff
			r.x[i] = r.x[(i+mtShift)%mtSize] ^ y>>1 ^ y&1*0x9908b0df
		}
		r.pos = 0
	}
	y := r.x[r.pos]
	r.pos++
	y ^= y >> 11
	y ^= y << 7 & 0x9d2c5680
	y ^= y << 15 & 0xefc60000
	return y ^ y>>18
}

// intn returns a number from 0 to n-1, like g_rand_int_range.
func (r *glibRand) intn(n uint32) uint32 {
	left := 0x80000000 % n * 2
	if left >= n {
		left -= n
	}
	for {
		if v := r.next(); v <= 0xffffffff-left {
			return v % n
		}
	}
}

// chance returns true with a probability of p in a million.
func (r *glibRand) chance(p uint32) bool { return r.intn(1_000_000) < p }
