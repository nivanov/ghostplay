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

// TestInt2 is a port of CPInt2Tests.int2Test.
func TestInt2(t *testing.T) {
	d := Int2{1, 1}
	if got := d.AddInt(2); got.X != 3 || got.Y != 3 {
		t.Errorf("AddInt(2) = %v", got)
	}
	d2 := d.MulInt(2)
	if d2.X != 2 || d2.Y != 2 {
		t.Errorf("MulInt(2) = %v", d2)
	}
	if !d2.IsWhole() || !d2.IsPositive() {
		t.Errorf("%v should be whole and positive", d2)
	}
	if (Int2{-1, -1}).IsPositive() {
		t.Error("[-1,-1] should not be positive")
	}
	if (Int2{1, 2}) == (Int2{2, 1}) {
		t.Error("[1,2] should not equal [2,1]")
	}
	if (Int2{1, 2}) != (Int2{1, 2}) {
		t.Error("[1,2] should equal [1,2]")
	}
}

func TestInt2Arithmetic(t *testing.T) {
	a, b := Int2{7, -9}, Int2{2, 4}
	tests := []struct {
		name      string
		got, want Int2
	}{
		{"map", a.Map(func(i int) int { return -i }), Int2{-7, 9}},
		{"add", a.Add(b), Int2{9, -5}},
		{"sub", a.Sub(b), Int2{5, -13}},
		{"mul", a.Mul(b), Int2{14, -36}},
		{"sub int", a.SubInt(1), Int2{6, -10}},
	}
	for _, tt := range tests {
		if tt.got != tt.want {
			t.Errorf("%s: got %v, want %v", tt.name, tt.got, tt.want)
		}
	}

	if got, err := a.Div(b); err != nil || got != (Int2{3, -2}) {
		t.Errorf("Div = %v, %v", got, err)
	}
	if got, err := a.DivInt(2); err != nil || got != (Int2{3, -4}) {
		t.Errorf("DivInt(2) = %v, %v", got, err)
	}
	for _, zero := range []Int2{{0, 1}, {1, 0}} {
		if _, err := a.Div(zero); err == nil {
			t.Errorf("Div(%v) should return an error", zero)
		}
	}
	if _, err := a.DivInt(0); err == nil {
		t.Error("DivInt(0) should return an error")
	}
}

func TestInt2Compare(t *testing.T) {
	tests := []struct {
		a, b Int2
		want int
	}{
		{Int2{1, 2}, Int2{1, 2}, 0},
		{Int2{1, 9}, Int2{2, 0}, -1},
		{Int2{2, 0}, Int2{1, 9}, 1},
		{Int2{1, 1}, Int2{1, 2}, -1},
		{Int2{1, 2}, Int2{1, 1}, 1},
	}
	for _, tt := range tests {
		if got := tt.a.Compare(tt.b); got != tt.want {
			t.Errorf("%v.Compare(%v) = %d, want %d", tt.a, tt.b, got, tt.want)
		}
	}
}

func TestInt2Predicates(t *testing.T) {
	tests := []struct {
		v                     Int2
		zero, whole, positive bool
	}{
		{Int2{}, true, true, false},
		{Int2{0, 1}, false, true, false},
		{Int2{1, 0}, false, true, false},
		{Int2{1, -1}, false, false, false},
		{Int2{1, 2}, false, true, true},
	}
	for _, tt := range tests {
		if tt.v.IsZero() != tt.zero || tt.v.IsWhole() != tt.whole || tt.v.IsPositive() != tt.positive {
			t.Errorf("%v: zero %t, whole %t, positive %t", tt.v, tt.v.IsZero(), tt.v.IsWhole(), tt.v.IsPositive())
		}
	}
	if s := (Int2{1, -2}).String(); s != "[1,-2]" {
		t.Errorf("String() = %q", s)
	}
}

func TestInt2Less(t *testing.T) {
	a := Int2{5, 5}
	tests := []struct {
		b                 Int2
		less, lessOrEqual bool
	}{
		{Int2{6, 6}, true, true},
		{Int2{5, 5}, false, true},
		{Int2{5, 6}, false, true},
		{Int2{4, 6}, false, false},
		{Int2{6, 5}, false, true},
		{Int2{6, 4}, false, false},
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
