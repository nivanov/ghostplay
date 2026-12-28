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

func TestImageFromLines(t *testing.T) {
	img := ImageFromLines([]string{"ab", "c"}, func(ch rune, x, y int) Pixel {
		return NewPixel(ch, ColorRed).WithTag(10*x + y)
	})
	checkImage(t, "ImageFromLines", img, "ab", "c ")
	if got, want := img.Pixel(1, 1), NewPixel(' ', ColorRed).WithTag(11); got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestImageFromText(t *testing.T) {
	pxs := StyledString(" ab \nlonger\n\nx", ColorWhite)
	tests := []struct {
		align Align
		want  []string
	}{
		{AlignNone, []string{" ab ..", "longer", "......", "x....."}},
		{AlignLeft, []string{" ab ..", "longer", "......", "x....."}},
		{AlignCenter, []string{". ab .", "longer", "......", "..x..."}},
		{AlignRight, []string{".. ab ", "longer", "......", ".....x"}},
	}
	for _, tt := range tests {
		checkImage(t, "ImageFromText", ImageFromText(pxs, NewPixel('.', ColorRed), tt.align), tt.want...)
	}

	// Characters equal to the padding are removed first, except with AlignNone.
	pxs, space := StyledString("  a \nbcd", ColorWhite), NewPixel(' ', ColorRed)
	checkImage(t, "AlignLeft", ImageFromText(pxs, space, AlignLeft), "a  ", "bcd")
	checkImage(t, "AlignNone", ImageFromText(pxs, space, AlignNone), "  a ", "bcd ")
	if img := ImageFromText(nil, space, AlignLeft); !img.Dim().IsEmpty() {
		t.Errorf("no pixels should give an empty image, got %v", img)
	}
}

func TestArtLines(t *testing.T) {
	tests := []struct {
		name, s string
		want    []string
	}{
		{"margins", "\n\t\t| a |\n  |b\n\t", []string{" a |", "b"}},
		{"no margin", "a\n  b", []string{"a", "  b"}},
		{"one blank line at each end", "\n|\n|a\n|\n|\n", []string{"", "a", ""}},
		{"text before margin", "x|a", []string{"x|a"}},
		{"blank", " \n ", nil},
		{"empty", "", nil},
	}
	for _, tt := range tests {
		if got := ArtLines(tt.s); !slices.Equal(got, tt.want) {
			t.Errorf("%s: got %q, want %q", tt.name, got, tt.want)
		}
	}
	if got := ArtLinesMargin('#', " #a|\n |b"); !slices.Equal(got, []string{"a|", " |b"}) {
		t.Errorf("ArtLinesMargin = %q", got)
	}
}

func TestPadLines(t *testing.T) {
	if got := PadLines([]string{"ü", "", "abcd"}, 3); !slices.Equal(got, []string{"ü  ", "   ", "abcd"}) {
		t.Errorf("PadLines = %q", got)
	}
}

func TestArtLinesUntrimmed(t *testing.T) {
	got := ArtLinesUntrimmed('#', `
		#
		# a|
		#
	`)
	if want := []string{"", "", " a|", "", "\t"}; !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}
