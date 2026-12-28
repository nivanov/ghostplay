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

func testRect(x, y, w, h int) Rect { return NewRect(x, y, MustDim(w, h)) }

// TestRectZero is a port of CPRectTests.zeroRectTest.
func TestRectZero(t *testing.T) {
	zero, r := Rect{}, testRect(1, 1, 5, 5)
	if zero.Contains(1, 1) || zero.Contains(0, 0) {
		t.Error("the zero Rect should not contain points")
	}
	if zero.IsAboveOf(r) {
		t.Error("the zero Rect should not be above another one")
	}
	if got := zero.Union(r); got != r {
		t.Errorf("zero.Union = %v", got)
	}
	if got := r.Union(zero); got != r {
		t.Errorf("Union(zero) = %v", got)
	}
	if got := zero.Union(zero); got != zero {
		t.Errorf("zero.Union(zero) = %v", got)
	}
	if got := r.Intersect(zero); got != zero {
		t.Errorf("Intersect(zero) = %v", got)
	}
}

func TestRectProperties(t *testing.T) {
	tests := []struct {
		r                            Rect
		xMax, yMax, centerX, centerY int
		empty                        bool
		str                          string
	}{
		{testRect(2, 3, 5, 4), 6, 6, 4, 4, false, "[x=2,y=3,w=5,h=4]"},
		{testRect(2, 3, 1, 1), 2, 3, 2, 3, false, "[x=2,y=3,w=1,h=1]"},
		{testRect(2, 3, 0, 4), 1, 6, 2, 4, true, "[x=2,y=3,w=0,h=4]"},
	}
	for _, tt := range tests {
		r := tt.r
		if r.XMax() != tt.xMax || r.YMax() != tt.yMax || r.CenterX() != tt.centerX ||
			r.CenterY() != tt.centerY || r.IsEmpty() != tt.empty || r.String() != tt.str {
			t.Errorf("%v: max (%d,%d), center (%d,%d), empty %v",
				r, r.XMax(), r.YMax(), r.CenterX(), r.CenterY(), r.IsEmpty())
		}
	}
}

func TestRectFromPoints(t *testing.T) {
	want := testRect(1, 2, 3, 4)
	for _, p := range [][2]Int2{{{1, 2}, {3, 5}}, {{3, 5}, {1, 2}}, {{3, 2}, {1, 5}}} {
		if got := RectFromPoints(p[0], p[1]); got != want {
			t.Errorf("RectFromPoints(%v, %v) = %v, want %v", p[0], p[1], got, want)
		}
	}
}

// TestRectCombinations is a port of unionTest, intersectionTest and growToTest in
// CPRectTests, with more cases.
func TestRectCombinations(t *testing.T) {
	tests := []struct {
		name      string
		got, want Rect
	}{
		{"union", testRect(0, 0, 1, 1).Union(testRect(3, 3, 2, 2)), testRect(0, 0, 5, 5)},
		{"union not at zero", testRect(1, 1, 2, 2).Union(testRect(4, 5, 2, 2)), testRect(1, 1, 5, 6)},
		{"union negative", testRect(-3, -3, 1, 1).Union(testRect(0, 0, 1, 1)), testRect(-3, -3, 4, 4)},
		{"intersect inside", testRect(0, 0, 10, 10).Intersect(testRect(3, 3, 2, 2)), testRect(3, 3, 2, 2)},
		{"intersect part", testRect(0, 0, 10, 10).Intersect(testRect(5, 5, 7, 7)), testRect(5, 5, 5, 5)},
		{"intersect none", testRect(1, 1, 1, 1).Intersect(testRect(3, 3, 1, 1)), Rect{}},
		{"grow", testRect(0, 0, 1, 1).GrowTo(2, 2), testRect(0, 0, 3, 3)},
		{"grow to the left", testRect(2, 2, 2, 2).GrowTo(0, 0), testRect(0, 0, 4, 4)},
		{"grow to inside", testRect(2, 2, 2, 2).GrowTo(3, 3), testRect(2, 2, 2, 2)},
		{"grow empty", testRect(2, 2, 0, 2).GrowTo(3, 3), Rect{}},
	}
	for _, tt := range tests {
		if tt.got != tt.want {
			t.Errorf("%s: got %v, want %v", tt.name, tt.got, tt.want)
		}
	}
}

// TestRectContains is a port of CPRectTests.containsTest.
func TestRectContains(t *testing.T) {
	r := testRect(0, 0, 10, 10)
	for _, p := range []Int2{{1, 1}, {9, 9}, {0, 0}} {
		if !r.Contains(p.X, p.Y) {
			t.Errorf("should contain %v", p)
		}
	}
	for _, p := range []Int2{{-1, 1}, {10, 10}, {11, 11}, {11, 0}, {0, 11}} {
		if r.Contains(p.X, p.Y) {
			t.Errorf("should not contain %v", p)
		}
	}
	tests := []struct {
		other     Rect
		hor, vert bool
	}{
		{testRect(2, 2, 3, 3), true, true},
		{r, true, true},
		{testRect(2, 8, 3, 3), true, false},
		{testRect(8, 2, 3, 3), false, true},
		{testRect(2, 2, 0, 3), false, false},
	}
	for _, tt := range tests {
		if r.ContainsHor(tt.other) != tt.hor || r.ContainsVer(tt.other) != tt.vert ||
			r.ContainsRect(tt.other) != (tt.hor && tt.vert) {
			t.Errorf("wrong result for %v", tt.other)
		}
	}
}

// TestRectOverlaps is a port of CPRectTests.overlapTest.
func TestRectOverlaps(t *testing.T) {
	r := testRect(0, 0, 10, 10)
	tests := []struct {
		a, b Rect
		want bool
	}{
		{r, testRect(1, 1, 5, 5), true},
		{r, testRect(1, 1, 50, 5), true},
		{testRect(5, 5, 1, 1), testRect(1, 1, 50, 50), true},
		{r, testRect(-1, -2, 8, 15), true},
		{r, Rect{}, false},
		{r, testRect(10, 0, 5, 5), false},
	}
	for _, tt := range tests {
		if tt.a.Overlaps(tt.b) != tt.want || tt.b.Overlaps(tt.a) != tt.want {
			t.Errorf("Overlaps of %v and %v should be %v", tt.a, tt.b, tt.want)
		}
	}
}

func TestRectPosition(t *testing.T) {
	r, right, below := testRect(0, 0, 2, 2), testRect(2, 0, 2, 2), testRect(0, 2, 2, 2)
	if !r.IsLeftOf(right) || !right.IsRightOf(r) || !r.IsAboveOf(below) || !below.IsBelowOf(r) {
		t.Error("touching rectangles should be next to each other")
	}
	if r.IsLeftOf(below) || r.IsRightOf(below) || r.IsAboveOf(right) || r.IsBelowOf(right) {
		t.Error("rectangles in one row or column should not be next to each other in the other direction")
	}
}

func TestRectPoints(t *testing.T) {
	r := testRect(1, 5, 2, 2)
	var rows, cols []Int2
	for x, y := range r.Points() {
		rows = append(rows, Int2{x, y})
	}
	for x, y := range r.PointsByColumn() {
		cols = append(cols, Int2{x, y})
	}
	if want := []Int2{{1, 5}, {2, 5}, {1, 6}, {2, 6}}; !slices.Equal(rows, want) {
		t.Errorf("Points = %v", rows)
	}
	if want := []Int2{{1, 5}, {1, 6}, {2, 5}, {2, 6}}; !slices.Equal(cols, want) {
		t.Errorf("PointsByColumn = %v", cols)
	}
	for range testRect(1, 5, 0, 2).Points() {
		t.Error("an empty Rect should have no points")
	}
}

func TestRectRand(t *testing.T) {
	r := testRect(3, 7, 2, 1)
	seen := map[Int2]bool{}
	for range 200 {
		seen[Int2{r.RandX(), r.RandY()}] = true
	}
	if len(seen) != 2 || !seen[Int2{3, 7}] || !seen[Int2{4, 7}] {
		t.Errorf("random points = %v", seen)
	}
	if empty := testRect(3, 7, 0, 0); empty.RandX() != 3 || empty.RandY() != 7 {
		t.Error("random point of an empty Rect should be its corner")
	}
}

func TestRectRandXY(t *testing.T) {
	r := testRect(3, 7, 2, 2)
	seen := map[Int2]bool{}
	for range 500 {
		seen[r.RandXY()] = true
	}
	if len(seen) != 4 {
		t.Errorf("found %d of 4 points: %v", len(seen), seen)
	}
	for p := range seen {
		if !r.Contains(p.X, p.Y) {
			t.Errorf("%v is outside %v", p, r)
		}
	}
	if p := testRect(3, 7, 0, 0).RandXY(); p != (Int2{3, 7}) {
		t.Errorf("random point of an empty Rect is %v, want its corner", p)
	}
}

func TestRectInt4(t *testing.T) {
	if got, want := testRect(1, 2, 3, 4).Int4(), (Int4{1, 2, 3, 4}); got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}
