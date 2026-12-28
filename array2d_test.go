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

// TestArray2DEqual is a port of CPArray2DTests.equalityTest.
func TestArray2DEqual(t *testing.T) {
	a := NewFilledArray2D(MustDim(2, 2), 'a')
	if !a.Equal(Array2DFromLines("aa", "aa")) {
		t.Error("arrays with the same values should be equal")
	}
	for _, other := range []*Array2D[rune]{
		Array2DFromLines("aa", "1aa"), Array2DFromLines("aa", "ab"), Array2DFromLines("aaaa"),
	} {
		if a.Equal(other) {
			t.Errorf("should not be equal to %v", other)
		}
	}
}

// TestArray2DCopy is a port of CPArray2DTests.copyTest, with checks for independence.
func TestArray2DCopy(t *testing.T) {
	a := NewFilledArray2D(MustDim(100, 100), 'a')
	b := a.Copy()
	if !a.Equal(b) {
		t.Error("a copy should be equal")
	}
	b.Set(0, 0, 'b')
	if a.Get(0, 0) != 'a' {
		t.Error("changing a copy should not change the array")
	}
	if b.Clear(); !a.Equal(b) {
		t.Error("a copy should have the same clear value")
	}
}

// TestArray2DFromLines is a port of CPArray2DTests.applyTest.
func TestArray2DFromLines(t *testing.T) {
	a := Array2DFromLines("cosplay", "gäme", "engine")
	if a.Dim() != MustDim(7, 3) {
		t.Fatalf("Dim = %v", a.Dim())
	}
	for y, want := range []string{"cosplay", "gäme   ", "engine "} {
		if got := string(a.Row(y)); got != want {
			t.Errorf("row %d = %q, want %q", y, got, want)
		}
	}
	if !Array2DFromLines().IsEmpty() {
		t.Error("no lines should give an empty array")
	}
}

func TestArray2DFromSlice(t *testing.T) {
	a, err := Array2DFromSlice([]int{1, 2, 3, 4, 5, 6}, 3)
	if err != nil {
		t.Fatal(err)
	}
	if a.Dim() != MustDim(3, 2) || a.Get(2, 0) != 3 || a.Get(0, 1) != 4 {
		t.Errorf("got %v", a)
	}
	for _, width := range []int{-1, 0, 4, 7} {
		if _, err := Array2DFromSlice([]int{1, 2, 3, 4, 5, 6}, width); err == nil {
			t.Errorf("width %d should return an error", width)
		}
	}
}

func TestArray2DFromPosPixels(t *testing.T) {
	px := NewPixel('x', ColorRed)
	a, err := Array2DFromPosPixels([]PosPixel{{px, 2, 0}, {px, 0, 1}})
	if err != nil {
		t.Fatal(err)
	}
	if a.Dim() != MustDim(3, 2) || a.Get(2, 0) != px || a.Get(0, 1) != px || a.Get(0, 0) != XRayPixel {
		t.Errorf("got %v", a)
	}
	if _, err := Array2DFromPosPixels([]PosPixel{{px, -1, 0}}); err == nil {
		t.Error("a negative coordinate should return an error")
	}
}

// TestArray2DTrim is a port of CPArray2DTests.trimTest, with more cases.
func TestArray2DTrim(t *testing.T) {
	isSpace := func(ch rune) bool { return ch == ' ' }
	tests := []struct {
		name      string
		arr, want []string
	}{
		{"all sides", []string{"    ", " a  ", "  b ", "    "}, []string{"a ", " b"}},
		{"bottom only", []string{"ab", "  "}, []string{"ab"}},
		{"inner blanks", []string{"a a", "   ", "a a"}, []string{"a a", "   ", "a a"}},
		{"all blank", []string{"  ", "  "}, []string{"  ", "  "}},
		{"empty", nil, nil},
	}
	for _, tt := range tests {
		if got := Array2DFromLines(tt.arr...).Trim(isSpace); !got.Equal(Array2DFromLines(tt.want...)) {
			t.Errorf("%s: got %v", tt.name, got)
		}
	}
}

func TestArray2DClear(t *testing.T) {
	a := NewArray2D[int](MustDim(2, 1))
	a.Set(1, 0, 5)
	if a.Clear(); !slices.Equal(a.Row(0), []int{0, 0}) {
		t.Errorf("Clear: %v", a)
	}
	a.ClearWith(7)
	a.Set(1, 0, 5)
	if a.Clear(); !slices.Equal(a.Row(0), []int{7, 7}) {
		t.Errorf("Clear after ClearWith: %v", a)
	}
}

func TestArray2DMapAndFlip(t *testing.T) {
	a := Array2DFromLines("abc", "def")
	got := a.Map(func(ch rune, x, y int) int { return int(ch-'a')*100 + x*10 + y })
	if want, _ := Array2DFromSlice([]int{0, 110, 220, 301, 411, 521}, 3); !got.Equal(want) {
		t.Errorf("Map = %v", got)
	}
	if got := a.Flip(); !got.Equal(Array2DFromLines("ad", "be", "cf")) {
		t.Errorf("Flip = %v", got)
	}
}

func TestArray2DSplit(t *testing.T) {
	a := Array2DFromLines("aabb", "ccdd")
	parts, err := a.Split(2, 1)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.EqualFunc(parts, []string{"aa", "cc", "bb", "dd"}, func(p *Array2D[rune], s string) bool {
		return p.Equal(Array2DFromLines(s))
	}) {
		t.Errorf("Split = %v", parts)
	}
	for _, d := range []Int2{{0, 1}, {1, -1}, {3, 1}, {8, 1}, {1, 3}} {
		if _, err := a.Split(d.X, d.Y); err == nil {
			t.Errorf("Split(%d, %d) should return an error", d.X, d.Y)
		}
	}
	if parts, err := Array2DFromLines().Split(2, 2); err != nil || len(parts) != 0 {
		t.Errorf("Split of an empty array = %v, %v", parts, err)
	}
}

func TestArray2DExtractAndCopyTo(t *testing.T) {
	a := Array2DFromLines("abc", "def", "ghi")
	if got := a.Extract(testRect(1, 1, 2, 2)); !got.Equal(Array2DFromLines("ef", "hi")) {
		t.Errorf("Extract = %v", got)
	}
	if got := a.Extract(testRect(2, 2, 2, 2)); got != a {
		t.Error("Extract with a rectangle outside the array should return the array")
	}

	b := Array2DFromLines("....", "....")
	a.CopyTo(b, testRect(1, 0, 2, 2))
	if !b.Equal(Array2DFromLines(".bc.", ".ef.")) {
		t.Errorf("CopyTo = %v", b)
	}
	before := b.Copy()
	if a.CopyTo(b, testRect(2, 2, 2, 2)); !b.Equal(before) {
		t.Error("CopyTo with a frame outside the array should do nothing")
	}
	expectPanic(t, "CopyTo a smaller array", func() { a.CopyTo(b, a.Rect()) })
}

func TestArray2DOutside(t *testing.T) {
	a := NewArray2D[int](MustDim(2, 2))
	for _, p := range []Int2{{2, 0}, {-1, 1}, {0, 2}, {0, -1}} {
		expectPanic(t, "Get", func() { a.Get(p.X, p.Y) })
		expectPanic(t, "Set", func() { a.Set(p.X, p.Y, 1) })
	}
}

func TestArray2DColumn(t *testing.T) {
	a := Array2DFromLines("abc", "def")
	if got := string(a.Column(1)); got != "be" {
		t.Errorf("Column(1) = %q", got)
	}
	a.Column(0)[0] = 'x'
	if a.Get(0, 0) != 'a' {
		t.Error("Column should return a copy")
	}
	expectPanic(t, "Column(-1)", func() { a.Column(-1) })
	expectPanic(t, "Column(3)", func() { a.Column(3) })
}

func TestArray2DSplitN(t *testing.T) {
	tests := []struct {
		name  string
		lines []string
		n     int
		want  []string // The rows of each part, joined. Nil if there should be an error.
	}{
		{"wide", []string{"abcd", "efgh"}, 2, []string{"abef", "cdgh"}},
		{"high", []string{"ab", "cd", "ef"}, 3, []string{"ab", "cd", "ef"}},
		{"square", []string{"ab", "cd"}, 2, []string{"ac", "bd"}},
		{"one part", []string{"ab", "cd"}, 1, []string{"abcd"}},
		{"empty", nil, 3, []string{}},
		{"uneven", []string{"abc", "def"}, 2, nil},
		{"no parts", []string{"ab"}, 0, nil},
	}
	for _, tt := range tests {
		parts, err := Array2DFromLines(tt.lines...).SplitN(tt.n)
		if (err != nil) != (tt.want == nil) {
			t.Errorf("%s: error is %v", tt.name, err)
			continue
		}
		var got []string
		for _, p := range parts {
			got = append(got, string(p.data))
		}
		if !slices.Equal(got, tt.want) {
			t.Errorf("%s: got %q, want %q", tt.name, got, tt.want)
		}
	}
}
