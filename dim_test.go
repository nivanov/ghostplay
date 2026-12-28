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

// TestDim is a port of CPDimTests.dimTest.
func TestDim(t *testing.T) {
	d1 := MustDim(5, 5)
	d2, err := d1.AddInt(5)
	if err != nil || d2.Width() != 10 || d2.Height() != 10 {
		t.Errorf("AddInt(5) = %v, %v", d2, err)
	}

	d3 := MustDim(5, 5)
	d4 := d3.Add(d1)
	if d4.Width() != 10 || d4.Height() != 10 {
		t.Errorf("Add = %v", d4)
	}
	if d4.Compare(d1) <= 0 || d4.Compare(d3) <= 0 {
		t.Errorf("%v should be greater than %v and %v", d4, d1, d3)
	}

	if d6 := MustDim(1, 1).Mul(Dim{}); !d6.IsZero() {
		t.Errorf("Mul by zero dimension = %v", d6)
	}

	if MustDim(1, 2) != MustDim(1, 2) {
		t.Error("[1x2] should equal [1x2]")
	}
	if MustDim(1, 2) == MustDim(2, 1) {
		t.Error("[1x2] should not equal [2x1]")
	}

	if !MustDim(1, 2).LessOrEqual(MustDim(1, 3)) || !MustDim(1, 2).LessOrEqual(MustDim(2, 2)) {
		t.Error("LessOrEqual should be true")
	}
	if !MustDim(4, 2).Greater(MustDim(1, 1)) || !MustDim(5, 3).Greater(MustDim(4, 2)) {
		t.Error("Greater should be true")
	}

	if s := d3.String(); s != "[5x5]" {
		t.Errorf("String() = %q", s)
	}
}

func TestDimOrdering(t *testing.T) {
	tests := []struct {
		a, b           Dim
		cmp            int
		lt, le, gt, ge bool
	}{
		{MustDim(1, 1), MustDim(2, 2), -1, true, true, false, false},
		{MustDim(2, 2), MustDim(1, 1), 1, false, false, true, true},
		{MustDim(2, 2), MustDim(2, 2), 0, false, true, false, true},
		{MustDim(2, 1), MustDim(2, 2), -1, false, true, false, false},
		// Same area, different shape.
		{MustDim(1, 4), MustDim(2, 2), 0, false, false, false, false},
		// Smaller area, but wider.
		{MustDim(5, 1), MustDim(3, 3), -1, false, false, false, false},
	}
	for _, tt := range tests {
		if got := tt.a.Compare(tt.b); got != tt.cmp {
			t.Errorf("%v.Compare(%v) = %d, want %d", tt.a, tt.b, got, tt.cmp)
		}
		if got := tt.a.Less(tt.b); got != tt.lt {
			t.Errorf("%v.Less(%v) = %t", tt.a, tt.b, got)
		}
		if got := tt.a.LessOrEqual(tt.b); got != tt.le {
			t.Errorf("%v.LessOrEqual(%v) = %t", tt.a, tt.b, got)
		}
		if got := tt.a.Greater(tt.b); got != tt.gt {
			t.Errorf("%v.Greater(%v) = %t", tt.a, tt.b, got)
		}
		if got := tt.a.GreaterOrEqual(tt.b); got != tt.ge {
			t.Errorf("%v.GreaterOrEqual(%v) = %t", tt.a, tt.b, got)
		}
	}
}

func TestDimArithmetic(t *testing.T) {
	d := MustDim(7, 4)
	tests := []struct {
		name    string
		op      func() (Dim, error)
		want    Dim
		wantErr bool
	}{
		{"new negative width", func() (Dim, error) { return NewDim(-1, 0) }, Dim{}, true},
		{"new negative height", func() (Dim, error) { return NewDim(0, -1) }, Dim{}, true},
		{"square", func() (Dim, error) { return NewSquareDim(3) }, MustDim(3, 3), false},
		{"map", func() (Dim, error) { return d.Map(func(i int) int { return i * i }) }, MustDim(49, 16), false},
		{"sub", func() (Dim, error) { return d.Sub(MustDim(2, 4)) }, MustDim(5, 0), false},
		{"sub negative", func() (Dim, error) { return d.Sub(MustDim(0, 5)) }, Dim{}, true},
		{"div", func() (Dim, error) { return d.Div(MustDim(2, 3)) }, MustDim(3, 1), false},
		{"div by zero", func() (Dim, error) { return d.Div(MustDim(1, 0)) }, Dim{}, true},
		{"add int negative", func() (Dim, error) { return d.AddInt(-5) }, Dim{}, true},
		{"sub int", func() (Dim, error) { return d.SubInt(4) }, MustDim(3, 0), false},
		{"mul int", func() (Dim, error) { return d.MulInt(2) }, MustDim(14, 8), false},
		{"mul int negative", func() (Dim, error) { return d.MulInt(-1) }, Dim{}, true},
		{"div int", func() (Dim, error) { return d.DivInt(2) }, MustDim(3, 2), false},
		{"div int zero", func() (Dim, error) { return d.DivInt(0) }, Dim{}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.op()
			if got != tt.want || (err != nil) != tt.wantErr {
				t.Errorf("got %v, %v; want %v, error %t", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestDimEmpty(t *testing.T) {
	if d := MustDim(0, 3); !d.IsEmpty() || d.IsZero() || d.Area() != 0 {
		t.Errorf("%v should be empty but not zero", d)
	}
	if d := MustDim(2, 3); d.IsEmpty() || d.Area() != 6 {
		t.Errorf("%v should have area 6", d)
	}
}

func TestMustDimPanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("MustDim(-1, 1) should panic")
		}
	}()
	MustDim(-1, 1)
}

func TestDimInt2(t *testing.T) {
	if got, want := (Int2{10, 20}).Add(MustDim(1, 2).Int2()), (Int2{11, 22}); got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}
