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

// TestInsets is a port of CPInsetsTests.insetTest.
func TestInsets(t *testing.T) {
	ins := Insets{1, 1, 1, 1}
	ins1 := ins.AddInt(2)
	if ins1.Top != 3 || ins1.Left != 3 || ins1.Right != 3 || ins1.Bottom != 3 {
		t.Errorf("AddInt(2) = %v", ins1)
	}
	ins3 := Insets{1, 1, 1, 1}
	if ins3 != ins {
		t.Errorf("%v should equal %v", ins3, ins)
	}
	ins4 := ins1.Add(ins3)
	if ins4.Top != 4 || ins4.Right != 4 {
		t.Errorf("Add = %v", ins4)
	}
	if !ins4.IsWhole() || !ins4.IsPositive() {
		t.Errorf("%v should be whole and positive", ins4)
	}
	if UniformInsets(-1).IsPositive() {
		t.Error("UniformInsets(-1) should not be positive")
	}
	if got := NewInsets(2, 4); got != (Insets{4, 2, 4, 2}) {
		t.Errorf("NewInsets(2, 4) = %v", got)
	}
	if UniformInsets(1) != NewInsets(1, 1) {
		t.Error("UniformInsets(1) should equal NewInsets(1, 1)")
	}
	if NewInsets(2, 4) == (Insets{2, 2, 2, 4}) {
		t.Error("NewInsets(2, 4) should not equal [2,2,2,4]")
	}
	if s := ins4.String(); s != "[4,4,4,4]" {
		t.Errorf("String() = %q", s)
	}
}

func TestInsetsCopies(t *testing.T) {
	in := Insets{Top: 1, Left: 2, Bottom: 3, Right: 4}
	if in.Horizontal() != 6 || in.Vertical() != 4 {
		t.Errorf("Horizontal() = %d, Vertical() = %d", in.Horizontal(), in.Vertical())
	}
	tests := []struct {
		name      string
		got, want Insets
	}{
		{"top", in.WithTop(9), Insets{9, 2, 3, 4}},
		{"left", in.WithLeft(9), Insets{1, 9, 3, 4}},
		{"bottom", in.WithBottom(9), Insets{1, 2, 9, 4}},
		{"right", in.WithRight(9), Insets{1, 2, 3, 9}},
		{"vertical", in.WithVertical(9), Insets{9, 2, 9, 4}},
		{"horizontal", in.WithHorizontal(9), Insets{1, 9, 3, 9}},
	}
	for _, tt := range tests {
		if tt.got != tt.want {
			t.Errorf("%s: got %v, want %v", tt.name, tt.got, tt.want)
		}
	}
}

func TestInsetsArithmetic(t *testing.T) {
	a, b := Insets{7, -9, 8, 3}, Insets{2, 4, -8, 1}
	tests := []struct {
		name      string
		got, want Insets
	}{
		{"map", a.Map(func(i int) int { return -i }), Insets{-7, 9, -8, -3}},
		{"add", a.Add(b), Insets{9, -5, 0, 4}},
		{"sub", a.Sub(b), Insets{5, -13, 16, 2}},
		{"mul", a.Mul(b), Insets{14, -36, -64, 3}},
		{"sub int", a.SubInt(1), Insets{6, -10, 7, 2}},
		{"mul int", a.MulInt(2), Insets{14, -18, 16, 6}},
	}
	for _, tt := range tests {
		if tt.got != tt.want {
			t.Errorf("%s: got %v, want %v", tt.name, tt.got, tt.want)
		}
	}

	if got, err := a.Div(b); err != nil || got != (Insets{3, -2, -1, 3}) {
		t.Errorf("Div = %v, %v", got, err)
	}
	if got, err := a.DivInt(2); err != nil || got != (Insets{3, -4, 4, 1}) {
		t.Errorf("DivInt(2) = %v, %v", got, err)
	}
	for _, zero := range []Insets{{0, 1, 1, 1}, {1, 0, 1, 1}, {1, 1, 0, 1}, {1, 1, 1, 0}} {
		if _, err := a.Div(zero); err == nil {
			t.Errorf("Div(%v) should return an error", zero)
		}
	}
}

func TestInsetsPredicates(t *testing.T) {
	tests := []struct {
		v                     Insets
		zero, whole, positive bool
	}{
		{Insets{}, true, true, false},
		{Insets{1, 1, 1, 0}, false, true, false},
		{Insets{1, 1, -1, 1}, false, false, false},
		{Insets{1, 2, 3, 4}, false, true, true},
	}
	for _, tt := range tests {
		if tt.v.IsZero() != tt.zero || tt.v.IsWhole() != tt.whole || tt.v.IsPositive() != tt.positive {
			t.Errorf("%v: zero %t, whole %t, positive %t", tt.v, tt.v.IsZero(), tt.v.IsWhole(), tt.v.IsPositive())
		}
	}
}

func TestInsetsLess(t *testing.T) {
	a := Insets{5, 5, 5, 5}
	tests := []struct {
		b                 Insets
		less, lessOrEqual bool
	}{
		{Insets{6, 6, 6, 6}, true, true},
		{Insets{5, 5, 5, 5}, false, true},
		{Insets{5, 6, 6, 6}, false, true},
		{Insets{4, 6, 6, 6}, false, false},
		{Insets{6, 5, 6, 6}, false, true},
		{Insets{6, 4, 6, 6}, false, false},
		{Insets{6, 6, 5, 6}, false, true},
		{Insets{6, 6, 4, 6}, false, false},
		{Insets{6, 6, 6, 5}, false, true},
		{Insets{6, 6, 6, 4}, false, false},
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

func TestInsetsInt4(t *testing.T) {
	if got, want := (Insets{1, 2, 3, 4}).Int4(), (Int4{1, 2, 3, 4}); got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}
