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
	"regexp"
	"slices"
	"testing"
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

func TestGUID(t *testing.T) {
	tests := []struct {
		name, pattern string
		f             func() string
	}{
		{"GUID", `^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`, GUID},
		{"GUID6", `^[0-9a-z]{6}$`, GUID6},
	}
	for _, tt := range tests {
		a, b := tt.f(), tt.f()
		if !regexp.MustCompile(tt.pattern).MatchString(a) {
			t.Errorf("%s = %q", tt.name, a)
		}
		if a == b {
			t.Errorf("%s returned %q twice", tt.name, a)
		}
	}
}

// TestRandInts checks that each function returns all the values in its range and no
// others.
func TestRandInts(t *testing.T) {
	tests := []struct {
		name string
		f    func() int
		want []int
	}{
		{"Rand", func() int { return Rand([]int{5, 7}) }, []int{5, 7}},
		{"RandInt", func() int { return RandInt(-1, 2) }, []int{-1, 0, 1}},
		{"RandInt reversed", func() int { return RandInt(2, -1) }, []int{-1, 0, 1}},
		{"RandIntIncl", func() int { return RandIntIncl(-1, 2) }, []int{-1, 0, 1, 2}},
	}
	for _, tt := range tests {
		var got []int
		for range 1000 {
			got = append(got, tt.f())
		}
		slices.Sort(got)
		if got = slices.Compact(got); !slices.Equal(got, tt.want) {
			t.Errorf("%s returned %v, want %v", tt.name, got, tt.want)
		}
	}
}

func TestRandFloat(t *testing.T) {
	for range 1000 {
		if f := RandFloat(3, -2); f < -2 || f >= 3 {
			t.Fatalf("RandFloat(3, -2) = %v", f)
		}
		// There are no values between these two, so rounding often gives the larger one.
		if f := RandFloat(16777216, 16777218); f != 16777216 {
			t.Fatalf("RandFloat returned its exclusive end: %v", f)
		}
	}
}

func TestRandPanics(t *testing.T) {
	expectPanic(t, "Rand", func() { Rand([]int{}) })
	expectPanic(t, "RandInt", func() { RandInt(1, 1) })
	expectPanic(t, "RandIntIncl", func() { RandIntIncl(2, 1) })
	expectPanic(t, "RandFloat", func() { RandFloat(1, 1) })
}
