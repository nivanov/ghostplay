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

package main

import (
	"math"
	"testing"

	gp "github.com/nivanov/ghostplay"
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

func TestSchemes(t *testing.T) {
	sets := testSets(t)
	for _, set := range sets {
		if len(set.schemes) != len(set.caves) {
			t.Fatalf("%s: %d schemes for %d caves", set.name, len(set.schemes), len(set.caves))
		}
		for i := range set.caves {
			s := set.scheme(i)
			c1, c2, c3 := s.c1, s.c2, s.c3
			if c1 == c2 || c2 == c3 || c1 == c3 {
				t.Errorf("%s %s: two colors are the same: %v %v %v", set.name, set.label(i), c1, c2, c3)
			}
			if a, b, c := c1.Xterm(), c2.Xterm(), c3.Xterm(); a == b || b == c || a == c {
				t.Errorf("%s %s: two 8-bit colors are the same: %d %d %d", set.name, set.label(i), a, b, c)
			}
		}
	}
	for _, tt := range []struct {
		set   int
		label string
		want  [5]int
	}{
		{0, "A", [5]int{0x380f0c, 0x98510e, 0x5b595d, 0xbebebe, 0x4e5606}},
		{0, "B", [5]int{0x000000, 0x671869, 0x0d4596, 0xa9c83c, 0x404040}},
		{0, "E", [5]int{0x000000, 0x64421f, 0x4d378a, 0xe0a4ea, 0x404040}},
		{0, "G", [5]int{0x000000, 0x69312c, 0x893d8e, 0xe8a7ae, 0x4e5606}},
		{0, "H", [5]int{0x000000, 0x56252b, 0x1963a2, 0x78a4db, 0x404040}},
		{1, "D", [5]int{0x000000, 0x0a5651, 0x98510e, 0xfdcf81, 0x4e5606}},
	} {
		i, err := sets[tt.set].find(tt.label)
		if err != nil {
			t.Fatal(err)
		}
		s := sets[tt.set].scheme(i)
		for j, c := range []gp.Color{s.bg, s.c1, s.c2, s.c3, s.amoeba} {
			if c.RGB() != tt.want[j] {
				t.Errorf("game %d, cave %s: color %d is %s, want #%06X", tt.set+1, tt.label, j, c.CSSHex(), tt.want[j])
			}
		}
	}
}

func TestSchemesOfOtherFiles(t *testing.T) {
	first, _ := parseScheme([]string{"20", "26", "06", "0c", "d4", "d4"})
	for _, tt := range []struct {
		names      []string
		bg, c1, c3 int
	}{
		{[]string{"Black", "Black", "Orange", "Gray1", "White", "Green", "Blue"}, 0, 0x905f25, 0xffffff},
		{[]string{"Black", "Blue", "Orange", "Gray1", "White"}, 0x3e31a2, 0x905f25, 0xffffff},
		{[]string{"orange", "GRAY1", "White"}, 0, 0x905f25, 0xffffff},
		{[]string{"Atari00", "Atari20", "Atari26", "Atari06", "Atari0c", "Atarid4", "Atarid4"}, 0x380f0c, 0x98510e, 0xbebebe},
		{nil, first.bg.RGB(), first.c1.RGB(), first.c3.RGB()},
		{[]string{"Black", "Black", "Pink", "Gray1", "White", "Green", "Blue"}, first.bg.RGB(), first.c1.RGB(), first.c3.RGB()},
		{[]string{"Atari01", "Atari01", "Atari01"}, first.bg.RGB(), first.c1.RGB(), first.c3.RGB()},
		{[]string{"Black", "White"}, first.bg.RGB(), first.c1.RGB(), first.c3.RGB()},
	} {
		set := &caveSet{caves: []*cave{{colors: tt.names}}}
		if s := set.scheme(0); s.bg.RGB() != tt.bg || s.c1.RGB() != tt.c1 || s.c3.RGB() != tt.c3 {
			t.Errorf("%v: %+v", tt.names, s)
		}
	}
	same := &caveSet{caves: []*cave{{colors: []string{"White", "White", "White"}}}}
	if s := same.scheme(0); s.c1 == s.c2 || s.c2 == s.c3 || s.c1 == s.c3 {
		t.Errorf("the colors of a cave with only white are the same: %+v", s)
	}
}

func TestContrast(t *testing.T) {
	if c := contrast(gp.ColorBlack, white); math.Abs(c-21) > 0.01 {
		t.Errorf("contrast of black and white = %f, want 21", c)
	}
	// An example with a well-known result.
	if c := contrast(gp.ColorFromRGB(0x767676), white); math.Abs(c-4.54) > 0.01 {
		t.Errorf("contrast of #767676 and white = %f, want 4.54", c)
	}
	for _, set := range testSets(t) {
		for i := range set.caves {
			k := newSkin(set.scheme(i))
			for name, c := range map[string]gp.Color{
				"boulder 1": k.boulderFg[0], "boulder 2": k.boulderFg[1],
				"diamond": k.diamondFg, "edge of a diamond": k.diamondEdge,
				"fly": k.flyFg, "edge of a butterfly": k.flyEdge,
				"head": k.head, "lamp": k.lamp, "body": k.body, "exit": k.exit,
			} {
				if got := contrast(c, k.bg); got < minContrast {
					t.Errorf("%s %s: contrast of the %s is %.2f", set.name, set.label(i), name, got)
				}
			}
			for name, c := range map[string]gp.Color{"diamonds": k.needFg, "score": k.restFg} {
				if got := contrast(c, gp.ColorBlack); got < minContrast {
					t.Errorf("%s %s: contrast of the %s in the status line is %.2f", set.name, set.label(i), name, got)
				}
			}
		}
	}
}
