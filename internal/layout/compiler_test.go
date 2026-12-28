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

package layout

import (
	"slices"
	"strings"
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

func TestCompile(t *testing.T) {
	src := `
		// The spec of spr1 is before the one of spr2, which it refers to.
		spr1 = off: [1, -12], x: center(), y: top(spr2);
		spr2=y:center();/* A comment
		in two lines. **/ $a-b_1 = x: after(ж), x: same(unknown), y: below(spr1);
		x = x: right(5); 5 = off: [0,0]; // Keywords and numbers can be IDs.`
	want := []Spec{
		{ID: "spr2", X: Relation{Dir: Left}, Y: Relation{Dir: Center}},
		{ID: "spr1", OffX: 1, OffY: -12, X: Relation{Dir: Center}, Y: Relation{Dir: Top, Ref: "spr2"}},
		{ID: "$a-b_1", X: Relation{Dir: Same, Ref: "unknown"}, Y: Relation{Dir: Below, Ref: "spr1"}},
		{ID: "5", X: Relation{Dir: Left}, Y: Relation{Dir: Top}},
		{ID: "x", X: Relation{Dir: Right, Ref: "5"}, Y: Relation{Dir: Top}},
	}
	got, err := Compile(src)
	if err != nil || !slices.Equal(got, want) {
		t.Errorf("got %+v, %v, want %+v", got, err, want)
	}

	for _, src := range []string{"", " \n", "// a", "/**/"} {
		if got, err := Compile(src); len(got) != 0 || err != nil {
			t.Errorf("%q: got %v, %v, want no specs", src, got, err)
		}
	}
}

func TestCompileDirections(t *testing.T) {
	for axis, dirs := range map[string][]Direction{"x": xDirections, "y": yDirections} {
		for _, dir := range slices.Concat(xDirections, yDirections) {
			specs, err := Compile("a = " + axis + ": " + string(dir) + "(b);")
			if (err == nil) != slices.Contains(dirs, dir) {
				t.Errorf("%s: %s: error = %v", axis, dir, err)
			}
			if err != nil {
				continue
			}
			got := specs[0].X
			if axis == "y" {
				got = specs[0].Y
			}
			if got != (Relation{dir, "b"}) {
				t.Errorf("%s: %s: got %v", axis, dir, got)
			}
		}
	}
}

func TestCompileErrors(t *testing.T) {
	tests := []struct{ src, want string }{
		{"spr1 = offset: [1, 1], x: center(), y: top(spr2);", `1:8: got "offset"`},
		{"a", `1:2: got the end, want "="`},
		{"a = ;", `1:5: got ";"`},
		{"a =", `1:4: got the end`},
		{"= x: left();", `1:1: got "=", want an ID`},
		{"a = x: left()", `1:14: got the end, want "," or ";"`},
		{"a = x: left(),;", `1:15: got ";"`},
		{"a = x: left();;", `1:15: got ";", want an ID`},
		{"a = x: left() y: top();", `1:15: got "y"`},
		{"a = x: left;", `1:12: got ";", want "("`},
		{"a = x: left(b c);", `1:15: got "c", want ")"`},
		{"a = x left();", `1:7: got "left", want ":"`},
		{"a = x: ();", `1:8: got "("`},
		{"a = off: [1];", `1:12: got "]", want ","`},
		{"a = off: [1, b];", `1:14: got "b", want a number`},
		{"a = off: [+1, 1];", `1:11: got "+"`},
		{"a = off: [, 1];", `1:11: got ","`},
		{"a = off: [", `1:11: got the end, want a number`},
		{"a = off: [99999999999999999999, 1];", "want a number"},
		{"a = off: [1, 1;", `1:15: got ";", want "]"`},
		{"\n a = x: left(#);", `2:14: got "#", want ")"`},
		{"/*/", "1:1: comment has no end"},
		{"a /* b", "1:3: comment has no end"},
		{"a = x: left();\na = x: right();", `2:1: duplicate ID "a"`},
		{"a = x: left(a);", `"a" depends on itself`},
		{"a = x: left(b); b = y: top(c); c = x: same(d), y: same(a);", "depends on itself"},
	}
	for _, tt := range tests {
		if _, err := Compile(tt.src); err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%q: got error %v, want %q", tt.src, err, tt.want)
		}
	}
}
