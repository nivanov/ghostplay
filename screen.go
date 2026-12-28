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

import "math"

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

// screen has the pixels of a whole scene. The engine draws a frame on it, and the terminal
// renders the part that the camera shows.
type screen struct {
	arrayPane
}

// newScreen returns a screen filled with bgPx, which is below all z-indexes. It panics if
// bgPx is transparent.
func newScreen(dim Dim, bgPx Pixel) *screen {
	return &screen{newArrayPane(NewFilledArray2D(dim, ZPixel{bgPx, math.MinInt}), bgPx)}
}

// rect returns the rectangle at (0, 0) with the dimension of the screen.
func (s *screen) rect() Rect { return s.arr.Rect() }

// clear fills the screen with the background pixel.
func (s *screen) clear() { s.arr.Clear() }

// canvas returns a canvas that draws on the screen.
func (s *screen) canvas() *Canvas { return newCanvas(s, s.rect()) }

// SetZPixel is like in [zpixelPane], but it ignores positions outside the screen.
func (s *screen) SetZPixel(x, y int, zpx ZPixel) {
	if s.rect().Contains(x, y) {
		s.arr.Set(x, y, zpx)
	}
}
