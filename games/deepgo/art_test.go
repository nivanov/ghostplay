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
	"strings"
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

func TestCharacterContrast(t *testing.T) {
	for region := 1; region <= len(regions); region++ {
		air := colorsOf(region).air
		for i, fg := range append([]gp.Color{hoodColor, scarfColor, lanternColor, angryEye}, kindColors[:]...) {
			if got := contrast(fg, air); got < minContrast {
				t.Errorf("region %d, color %d (%v): contrast %.1f", region, i, fg, got)
			}
		}
	}
}

func TestShapesDiffer(t *testing.T) {
	shapes := map[string]art{
		"player": playerArt, "empty handed": emptyHandedArt, "lantern": lanternArt, "relic": relicArt,
		"slab": slabArt, "prop": propArt, "web": webArt, "rock": rockArt,
	}
	for k, frames := range creatureArt {
		name := []string{"snuffler", "burr", "weaver", "filch"}[k]
		shapes[name+" a"], shapes[name+" b"] = frames[0], frames[1]
		shapes[name+" dazzled"] = dazzledArt[k]
	}
	seen := map[string]string{}
	for name, a := range shapes {
		for _, s := range []art{a, a.mirrored()} {
			key := strings.Join(s[:], "\n")
			other, ok := seen[key]
			// The two frames of a Filch differ only in a foot, and some shapes are the same when mirrored.
			if ok && other != name {
				t.Errorf("%s and %s have the same shape", name, other)
			}
			seen[key] = name
		}
		for _, row := range a {
			if n := len([]rune(row)); n != cellW {
				t.Errorf("%s: a row of %d characters", name, n)
			}
		}
	}
}

const minContrast = 3 // Of the characters of the player and the creatures to the air, after WCAG.

// contrast returns the contrast ratio of two colors after WCAG, from 1 to 21.
func contrast(a, b gp.Color) float64 {
	light := func(c gp.Color) float64 {
		channel := func(v uint8) float64 {
			f := float64(v) / 255
			if f <= 0.04045 {
				return f / 12.92
			}
			return math.Pow((f+0.055)/1.055, 2.4)
		}
		return 0.2126*channel(c.R) + 0.7152*channel(c.G) + 0.0722*channel(c.B)
	}
	la, lb := light(a), light(b)
	return (max(la, lb) + 0.05) / (min(la, lb) + 0.05)
}
