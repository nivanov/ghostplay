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

package shaders

import (
	"fmt"
	"math"

	"github.com/nivanov/ghostplay"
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

// SlideDirection is the order in which [SlideInShader] and [SlideOutShader] change the pixels.
type SlideDirection int

const (
	SlideLeftToRight    SlideDirection = iota // From left to right.
	SlideRightToLeft                          // From right to left.
	SlideTopToBottom                          // From top to bottom.
	SlideBottomToTop                          // From bottom to top.
	SlideHorCollapse                          // From the top and bottom to the center.
	SlideHorExpand                            // From the center to the top and bottom.
	SlideVerCollapse                          // From the left and right to the center.
	SlideVerExpand                            // From the center to the left and right.
	SlideCentrifugal                          // In a circle, from the center outward.
	SlideCentripetal                          // In a circle, from the outside to the center.
	SlideRandom                               // Pixels in random order.
	SlideRandomVertLine                       // Vertical lines in random order.
	SlideRandomHorLine                        // Horizontal lines in random order.

	numSlideDirections = iota
)

// SlideDirections returns all directions.
func SlideDirections() []SlideDirection {
	dirs := make([]SlideDirection, numSlideDirections)
	for i := range dirs {
		dirs[i] = SlideDirection(i)
	}
	return dirs
}

// String returns the name in upper case, such as "LEFT_TO_RIGHT".
func (d SlideDirection) String() string {
	names := [numSlideDirections]string{
		"LEFT_TO_RIGHT", "RIGHT_TO_LEFT", "TOP_TO_BOTTOM", "BOTTOM_TO_TOP",
		"HOR_COLLAPSE", "HOR_EXPAND", "VER_COLLAPSE", "VER_EXPAND",
		"CENTRIFUGAL", "CENTRIPETAL",
		"RANDOM", "RANDOM_VERT_LINE", "RANDOM_HOR_LINE",
	}
	if d < 0 || d >= numSlideDirections {
		return fmt.Sprintf("SlideDirection(%d)", int(d))
	}
	return names[d]
}

// Matrix returns the frame on which each pixel of an area is finished, if the slide has the given
// number of frames. The values are from 0 to frames. For the random directions each call returns
// other values. Use it to write your own shaders. It panics if d is unknown or frames is not
// positive.
func (d SlideDirection) Matrix(dim ghostplay.Dim, frames int) *ghostplay.Array2D[int] {
	if d < 0 || d >= numSlideDirections {
		panic(fmt.Sprintf("shaders: unknown slide direction: %d", int(d)))
	}
	if frames <= 0 {
		panic(fmt.Sprintf("shaders: number of frames of a slide must be > 0: %d", frames))
	}
	w, h := dim.Width(), dim.Height()

	// Each function returns the time of a pixel, from 0 for the start to 1 for the end.
	var at func(x, y int) float64
	ratio := func(a, b int) float64 { return float64(a) / float64(b) }
	circle := func(x, y int) float64 {
		const yFactor = 2 // Characters are about twice as high as they are wide.
		r := float64(min(w, h*yFactor)) / 2
		return min(math.Hypot(float64(w/2-x), float64((h/2-y)*yFactor))/r, 1)
	}
	switch d {
	case SlideLeftToRight:
		at = func(x, _ int) float64 { return ratio(x+1, w) }
	case SlideRightToLeft:
		at = func(x, _ int) float64 { return ratio(w-x, w) }
	case SlideTopToBottom:
		at = func(_, y int) float64 { return ratio(y+1, h) }
	case SlideBottomToTop:
		at = func(_, y int) float64 { return ratio(h-y, h) }
	case SlideHorCollapse:
		at = func(_, y int) float64 { return ratio(2*min(y, h-1-y), h) }
	case SlideHorExpand:
		at = func(_, y int) float64 { return 1 - ratio(2*min(y, h-1-y), h) }
	case SlideVerCollapse:
		at = func(x, _ int) float64 { return ratio(2*min(x, w-1-x), w) }
	case SlideVerExpand:
		at = func(x, _ int) float64 { return 1 - ratio(2*min(x, w-1-x), w) }
	case SlideCentrifugal:
		at = circle
	case SlideCentripetal:
		at = func(x, y int) float64 { return 1 - circle(x, y) }
	}

	m := ghostplay.NewArray2D[int](dim)
	random := func() int { return ghostplay.RandInt(0, frames) }
	switch d {
	case SlideRandom:
		for x, y := range m.Rect().Points() {
			m.Set(x, y, random())
		}
	case SlideRandomVertLine:
		for x := range w {
			f := random()
			for y := range h {
				m.Set(x, y, f)
			}
		}
	case SlideRandomHorLine:
		for y := range h {
			f := random()
			for x := range w {
				m.Set(x, y, f)
			}
		}
	default:
		for x, y := range m.Rect().Points() {
			m.Set(x, y, int(math.Round(at(x, y)*float64(frames))))
		}
	}
	return m
}
