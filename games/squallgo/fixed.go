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

// Integer math of the world: angles in 1/65536 of a turn, sine values in 1/16384.

const (
	turnFull = 1 << 16
	turnHalf = turnFull / 2
	quarter  = turnFull / 4
	unit     = 1 << 14 // Sine of a quarter turn.
)

// degrees returns an angle of the world for a number of degrees.
func degrees(d int) int32 { return int32(d * turnFull / 360) }

// sine returns the sine of an angle, from -unit to unit.
func sine(a int32) int32 {
	a &= turnFull - 1
	sign := int32(1)
	if a >= turnHalf {
		a -= turnHalf
		sign = -1
	}
	if a > quarter {
		a = turnHalf - a
	}
	i, f := a>>6, a&63
	v := sineTable[i]
	if f != 0 {
		v += (sineTable[i+1] - v) * f >> 6
	}
	return sign * v
}

func cosine(a int32) int32 { return sine(a + quarter) }

// scale returns f times a sine value.
func scale(f fix, s int32) fix { return fix(int64(f) * int64(s) / unit) }

// perTick returns the speed per tick of a speed in dots per second.
func perTick(dotsPerSecond int) fix { return fix(dotsPerSecond) * fixOne / tickRate }

// isqrt returns the square root of n, rounded down.
func isqrt(n int64) int64 {
	if n < 2 {
		return max(n, 0)
	}
	x, y := n, (n+1)/2
	for y < x {
		x, y = y, (y+n/y)/2
	}
	return x
}

// length returns the length of the vector (x, y).
func length(x, y fix) fix { return fix(isqrt(int64(x)*int64(x) + int64(y)*int64(y))) }

func absFix(f fix) fix { return max(f, -f) }

// toward returns p moved by at most step toward to, and true if it arrived.
func toward(p, to vec, step fix) (vec, bool) {
	dx, dy := to.x-p.x, to.y-p.y
	d := length(dx, dy)
	if d <= step {
		return to, true
	}
	return vec{p.x + fix(int64(dx)*int64(step)/int64(d)), p.y + fix(int64(dy)*int64(step)/int64(d))}, false
}

// nextRandom is SplitMix64. The state is a part of the world, so a run can be repeated.
func nextRandom(state *uint64) uint64 {
	*state += 0x9e3779b97f4a7c15
	z := *state
	z = (z ^ z>>30) * 0xbf58476d1ce4e5b9
	z = (z ^ z>>27) * 0x94d049bb133111eb
	return z ^ z>>31
}

// sineTable is a quarter of a sine wave in 256 steps.
var sineTable = [257]int32{
	0, 101, 201, 302, 402, 503, 603, 704, 804, 904, 1005, 1105,
	1205, 1306, 1406, 1506, 1606, 1706, 1806, 1906, 2006, 2105, 2205, 2305,
	2404, 2503, 2603, 2702, 2801, 2900, 2999, 3098, 3196, 3295, 3393, 3492,
	3590, 3688, 3786, 3883, 3981, 4078, 4176, 4273, 4370, 4467, 4563, 4660,
	4756, 4852, 4948, 5044, 5139, 5235, 5330, 5425, 5520, 5614, 5708, 5803,
	5897, 5990, 6084, 6177, 6270, 6363, 6455, 6547, 6639, 6731, 6823, 6914,
	7005, 7096, 7186, 7276, 7366, 7456, 7545, 7635, 7723, 7812, 7900, 7988,
	8076, 8163, 8250, 8337, 8423, 8509, 8595, 8680, 8765, 8850, 8935, 9019,
	9102, 9186, 9269, 9352, 9434, 9516, 9598, 9679, 9760, 9841, 9921, 10001,
	10080, 10159, 10238, 10316, 10394, 10471, 10549, 10625, 10702, 10778, 10853, 10928,
	11003, 11077, 11151, 11224, 11297, 11370, 11442, 11514, 11585, 11656, 11727, 11797,
	11866, 11935, 12004, 12072, 12140, 12207, 12274, 12340, 12406, 12472, 12537, 12601,
	12665, 12729, 12792, 12854, 12916, 12978, 13039, 13100, 13160, 13219, 13279, 13337,
	13395, 13453, 13510, 13567, 13623, 13678, 13733, 13788, 13842, 13896, 13949, 14001,
	14053, 14104, 14155, 14206, 14256, 14305, 14354, 14402, 14449, 14497, 14543, 14589,
	14635, 14680, 14724, 14768, 14811, 14854, 14896, 14937, 14978, 15019, 15059, 15098,
	15137, 15175, 15213, 15250, 15286, 15322, 15357, 15392, 15426, 15460, 15493, 15525,
	15557, 15588, 15619, 15649, 15679, 15707, 15736, 15763, 15791, 15817, 15843, 15868,
	15893, 15917, 15941, 15964, 15986, 16008, 16029, 16049, 16069, 16088, 16107, 16125,
	16143, 16160, 16176, 16192, 16207, 16221, 16235, 16248, 16261, 16273, 16284, 16295,
	16305, 16315, 16324, 16332, 16340, 16347, 16353, 16359, 16364, 16369, 16373, 16376,
	16379, 16381, 16383, 16384, 16384,
}
