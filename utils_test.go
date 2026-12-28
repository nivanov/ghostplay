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
	"bytes"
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

// TestGzip is a port of CPUtilsTests.zipUnzipTest, with checks for invalid data.
func TestGzip(t *testing.T) {
	data := []byte{1, 2, 3, 4, 5, 6}
	zipped := gzipBytes(data)
	if bytes.Equal(zipped, data) {
		t.Error("compressed data should be different")
	}
	if got, err := gunzipBytes(zipped); err != nil || !bytes.Equal(got, data) {
		t.Errorf("gunzipBytes = %v, %v, want %v", got, err, data)
	}
	for _, bad := range [][]byte{nil, data, zipped[:len(zipped)-1]} {
		if _, err := gunzipBytes(bad); err == nil {
			t.Errorf("gunzipBytes(%v) should return an error", bad)
		}
	}
}

// TestTrimBy is a port of CPUtilsTests.trimByTest.
func TestTrimBy(t *testing.T) {
	tests := []struct{ s, want string }{
		{"  a b c     ", "a b c"},
		{"     ", ""},
		{"", ""},
		{"a b c", "a b c"},
		{"a b c  ", "a b c"},
		{"  a b c", "a b c"},
		{"x  a b c     x", "a b c"},
	}
	for _, tt := range tests {
		got := trimBy([]rune(tt.s), func(ch rune) bool { return ch == ' ' || ch == 'x' })
		if string(got) != tt.want {
			t.Errorf("trimBy(%q) = %q, want %q", tt.s, string(got), tt.want)
		}
	}
}

// TestSplitBy is a port of CPUtilsTests.splitByTest.
func TestSplitBy(t *testing.T) {
	tests := []struct {
		s    string
		want []string
	}{
		{"123", []string{"123"}},
		{"  123x456  a", []string{"", "", "123", "456", "", "a"}},
		{"ab  c d", []string{"ab", "", "c", "d"}},
		{"a ", []string{"a", ""}},
		{"", []string{""}},
	}
	for _, tt := range tests {
		var got []string
		for _, part := range splitBy([]rune(tt.s), func(ch rune) bool { return ch == ' ' || ch == 'x' }) {
			got = append(got, string(part))
		}
		if !slices.Equal(got, tt.want) {
			t.Errorf("splitBy(%q) = %q, want %q", tt.s, got, tt.want)
		}
	}
}

func TestSplitAndTrimAppend(t *testing.T) {
	s := []rune("ab cd ")
	isSpace := func(ch rune) bool { return ch == ' ' }
	_ = append(splitBy(s, isSpace)[0], '!')
	_ = append(trimBy(s, isSpace), '!')
	if string(s) != "ab cd " {
		t.Errorf("appending to a result changed the source to %q", string(s))
	}
}

func TestSplitLines(t *testing.T) {
	tests := []struct {
		s    string
		want []string
	}{
		{"a\nb", []string{"a", "b"}},
		{"\r\na\r\n\r\nb\r\n\r\n", []string{"", "a", "", "b"}},
		{"\n\n", nil},
		{"", nil},
	}
	for _, tt := range tests {
		if got := splitLines(tt.s); !slices.Equal(got, tt.want) {
			t.Errorf("splitLines(%q) = %q, want %q", tt.s, got, tt.want)
		}
	}
}

func TestAAChar(t *testing.T) {
	tests := []struct {
		top, left, bottom, right bool
		want                     rune
	}{
		{false, false, true, true, 'd'},
		{false, true, true, false, 'b'},
		{true, true, false, false, 'F'},
		{true, false, false, true, 'Y'},
		{false, false, true, false, ';'},
		{true, false, false, false, 'V'},
		{false, true, false, false, '>'},
		{false, false, false, true, '<'},
		{false, false, false, false, '@'},
		{true, false, true, false, '#'},
		{true, true, true, true, '#'},
	}
	for _, tt := range tests {
		if got := aaChar('#', tt.top, tt.left, tt.bottom, tt.right); got != tt.want {
			t.Errorf("aaChar(%v) = %q, want %q", tt, got, tt.want)
		}
	}
}
