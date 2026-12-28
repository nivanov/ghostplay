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
	"math"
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

const screenTestChars = "1234567890~!@#$%^&*()-="

func newTestScreen(w, h int) *screen {
	return newScreen(MustDim(w, h), NewPixelBg('.', ColorPink1, ColorLightPink1))
}

func randomPixel(_, _ int) Pixel { return NewPixel(Rand([]rune(screenTestChars)), ColorBlack) }

// TestScreenCopy is a port of CPScreenTests.screenCopy.
func TestScreenCopy(t *testing.T) {
	scr1, scr2 := newTestScreen(500, 100), newTestScreen(500, 100)
	scr1.canvas().FillRect(scr1.rect(), -1, randomPixel)
	if scr1.arr.Equal(scr2.arr) {
		t.Error("the canvas should draw on the screen")
	}
	scr1.arr.CopyTo(scr2.arr, scr1.rect())
	if !scr1.arr.Equal(scr2.arr) {
		t.Error("the copy is different")
	}
}

// TestScreenClear is a port of CPScreenTests.screenClear, with a check after drawing.
func TestScreenClear(t *testing.T) {
	scr := newTestScreen(100, 100)
	check := func(name string) {
		t.Helper()
		for x, y := range scr.rect().Points() {
			if got, want := scr.ZPixel(x, y), (ZPixel{scr.BgPixel(), math.MinInt}); got != want {
				t.Fatalf("%s: pixel at (%d,%d) = %v, want %v", name, x, y, got, want)
			}
		}
	}
	check("new screen")
	scr.canvas().FillRect(scr.rect(), 5, randomPixel)
	scr.clear()
	check("after clear")
}

func TestScreenSetZPixelOutside(t *testing.T) {
	scr := newTestScreen(3, 2)
	for _, p := range []Int2{{-1, 0}, {0, -1}, {3, 0}, {0, 2}} {
		scr.SetZPixel(p.X, p.Y, ZPixel{Px: NewPixel('x', ColorRed)})
	}
	if !scr.arr.Equal(newTestScreen(3, 2).arr) {
		t.Error("pixels outside the screen should be ignored")
	}
}

// BenchmarkScreenCopy and BenchmarkScreenClear are ports of the performance tests in
// CPScreenTests.
func BenchmarkScreenCopy(b *testing.B) {
	scr1, scr2 := newTestScreen(1000, 1000), newTestScreen(1000, 1000)
	for b.Loop() {
		scr1.arr.CopyTo(scr2.arr, scr1.rect())
	}
}

func BenchmarkScreenClear(b *testing.B) {
	scr := newTestScreen(1000, 1000)
	for b.Loop() {
		scr.clear()
	}
}
