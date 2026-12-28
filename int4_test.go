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

import "testing"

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

// TestInt4 is a port of CPInt4Tests.int4Test.
func TestInt4(t *testing.T) {
	d := Int4{1, 1, 1, 1}
	d1 := d.AddInt(2)
	if d1 != (Int4{3, 3, 3, 3}) {
		t.Errorf("AddInt(2) = %v", d1)
	}
	d3 := Int4{1, 1, 1, 1}
	if d3 != d {
		t.Errorf("%v should equal %v", d3, d)
	}
	d4 := d1.Add(d3)
	if d4.I1 != 4 || d4.I2 != 4 {
		t.Errorf("Add = %v", d4)
	}
	if !d4.IsWhole() || !d4.IsPositive() {
		t.Errorf("%v should be whole and positive", d4)
	}
	if (Int4{-1, -1, -1, -1}).IsPositive() {
		t.Error("[-1,-1,-1,-1] should not be positive")
	}
}

func TestInt4Arithmetic(t *testing.T) {
	a, b := Int4{7, -9, 8, 3}, Int4{2, 4, -8, 1}
	tests := []struct {
		name      string
		got, want Int4
	}{
		{"from pairs", Int4FromPairs(Int2{1, 2}, Int2{3, 4}), Int4{1, 2, 3, 4}},
		{"map", a.Map(func(i int) int { return -i }), Int4{-7, 9, -8, -3}},
		{"add", a.Add(b), Int4{9, -5, 0, 4}},
		{"sub", a.Sub(b), Int4{5, -13, 16, 2}},
		{"mul", a.Mul(b), Int4{14, -36, -64, 3}},
		{"sub int", a.SubInt(1), Int4{6, -10, 7, 2}},
		{"mul int", a.MulInt(2), Int4{14, -18, 16, 6}},
	}
	for _, tt := range tests {
		if tt.got != tt.want {
			t.Errorf("%s: got %v, want %v", tt.name, tt.got, tt.want)
		}
	}

	if got, err := a.Div(b); err != nil || got != (Int4{3, -2, -1, 3}) {
		t.Errorf("Div = %v, %v", got, err)
	}
	if got, err := a.DivInt(2); err != nil || got != (Int4{3, -4, 4, 1}) {
		t.Errorf("DivInt(2) = %v, %v", got, err)
	}
	for _, zero := range []Int4{{0, 1, 1, 1}, {1, 0, 1, 1}, {1, 1, 0, 1}, {1, 1, 1, 0}} {
		if _, err := a.Div(zero); err == nil {
			t.Errorf("Div(%v) should return an error", zero)
		}
	}
	if _, err := a.DivInt(0); err == nil {
		t.Error("DivInt(0) should return an error")
	}
}

func TestInt4Compare(t *testing.T) {
	a := Int4{1, 1, 1, 1}
	if got := a.Compare(a); got != 0 {
		t.Errorf("%v.Compare(itself) = %d", a, got)
	}
	// Each one is greater at one position and smaller at all later ones.
	for _, b := range []Int4{{2, 0, 0, 0}, {1, 2, 0, 0}, {1, 1, 2, 0}, {1, 1, 1, 2}} {
		if got := a.Compare(b); got != -1 {
			t.Errorf("%v.Compare(%v) = %d, want -1", a, b, got)
		}
		if got := b.Compare(a); got != 1 {
			t.Errorf("%v.Compare(%v) = %d, want 1", b, a, got)
		}
	}
}

func TestInt4Predicates(t *testing.T) {
	tests := []struct {
		v                     Int4
		zero, whole, positive bool
	}{
		{Int4{}, true, true, false},
		{Int4{1, 1, 1, 0}, false, true, false},
		{Int4{1, 1, -1, 1}, false, false, false},
		{Int4{1, 2, 3, 4}, false, true, true},
	}
	for _, tt := range tests {
		if tt.v.IsZero() != tt.zero || tt.v.IsWhole() != tt.whole || tt.v.IsPositive() != tt.positive {
			t.Errorf("%v: zero %t, whole %t, positive %t", tt.v, tt.v.IsZero(), tt.v.IsWhole(), tt.v.IsPositive())
		}
	}
	if s := (Int4{1, -2, 3, 4}).String(); s != "[1,-2,3,4]" {
		t.Errorf("String() = %q", s)
	}
}

func TestInt4Less(t *testing.T) {
	a := Int4{5, 5, 5, 5}
	tests := []struct {
		b                 Int4
		less, lessOrEqual bool
	}{
		{Int4{6, 6, 6, 6}, true, true},
		{Int4{5, 5, 5, 5}, false, true},
		{Int4{5, 6, 6, 6}, false, true},
		{Int4{4, 6, 6, 6}, false, false},
		{Int4{6, 5, 6, 6}, false, true},
		{Int4{6, 4, 6, 6}, false, false},
		{Int4{6, 6, 5, 6}, false, true},
		{Int4{6, 6, 4, 6}, false, false},
		{Int4{6, 6, 6, 5}, false, true},
		{Int4{6, 6, 6, 4}, false, false},
	}
	for _, tt := range tests {
		if a.Less(tt.b) != tt.less || tt.b.Greater(a) != tt.less {
			t.Errorf("%v < %v should be %t", a, tt.b, tt.less)
		}
		if a.LessOrEqual(tt.b) != tt.lessOrEqual || tt.b.GreaterOrEqual(a) != tt.lessOrEqual {
			t.Errorf("%v <= %v should be %t", a, tt.b, tt.lessOrEqual)
		}
	}
}
