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

func TestStyledString(t *testing.T) {
	got := slices.Concat(StyledString("[ä]", ColorRed), StyledStringBg("ok", ColorGreen, ColorBlue))
	want := []Pixel{
		NewPixel('[', ColorRed), NewPixel('ä', ColorRed), NewPixel(']', ColorRed),
		NewPixelBg('o', ColorGreen, ColorBlue), NewPixelBg('k', ColorGreen, ColorBlue),
	}
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	if got := StyledString("", ColorRed); len(got) != 0 {
		t.Errorf("empty string gave %v", got)
	}
}

func TestStyledBuilder(t *testing.T) {
	b := NewStyledBuilder(ColorWhite).Str("a").Bg(ColorBlue).Str(12).Fg(ColorRed).NoBg().Str("b")
	want := []Pixel{
		NewPixel('a', ColorWhite),
		NewPixelBg('1', ColorWhite, ColorBlue), NewPixelBg('2', ColorWhite, ColorBlue),
		NewPixel('b', ColorRed),
	}
	got := b.Pixels()
	checkSlice(t, "Pixels", got, want...)
	b.Str("c")
	got[0] = XRayPixel
	checkSlice(t, "Pixels after a change", b.Pixels(), append(want, NewPixel('c', ColorRed))...)
	checkSlice(t, "Pixels after Clear", b.Clear().Str("d").Pixels(), NewPixel('d', ColorRed))
}
