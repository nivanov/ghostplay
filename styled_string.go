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
	"fmt"
	"slices"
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

// StyledString returns the pixels of s in one color, without a background color. The
// pixels are drawn as text in the system font.
//
// To use several colors in one text, use a [StyledBuilder] or join the results:
//
//	pxs := slices.Concat(
//		StyledString("[SPACE]", ColorWhite), StyledString(" Play  ", ColorGreen),
//		StyledString("[Q]", ColorWhite), StyledString(" Quit", ColorGreen),
//	)
func StyledString(s string, fg Color) []Pixel {
	return PixelSeq(s, func(ch rune) Pixel { return NewPixel(ch, fg) })
}

// StyledStringBg is like [StyledString] with a background color.
func StyledStringBg(s string, fg, bg Color) []Pixel {
	return PixelSeq(s, func(ch rune) Pixel { return NewPixelBg(ch, fg, bg) })
}

// StyledBuilder builds text with several colors step by step, for example in a loop. Its methods
// return the builder, so that calls can be chained:
//
//	b := NewStyledBuilder(ColorWhite)
//	b.Str("Score: ").Fg(ColorGreen).Str(score)
//	canvas.DrawPixels(b.Pixels(), 0, 0, 1)
//
// Create it with [NewStyledBuilder].
type StyledBuilder struct {
	style Pixel // Has the current colors.
	pxs   []Pixel
}

// NewStyledBuilder returns a builder without text. The text that is added has the given
// foreground color and no background color, until they are changed.
func NewStyledBuilder(fg Color) *StyledBuilder { return &StyledBuilder{style: NewPixel(' ', fg)} }

// Fg sets the foreground color for the text that is added after it.
func (b *StyledBuilder) Fg(c Color) *StyledBuilder {
	b.style = b.style.WithFg(c)
	return b
}

// Bg sets the background color for the text that is added after it.
func (b *StyledBuilder) Bg(c Color) *StyledBuilder {
	b.style = b.style.WithBg(c)
	return b
}

// NoBg removes the background color for the text that is added after it.
func (b *StyledBuilder) NoBg() *StyledBuilder {
	b.style = b.style.WithoutBg()
	return b
}

// Str adds v in the current colors. It can be any value, and it is formatted like in [fmt.Print].
// To add a rune, convert it to a string first, because a rune is formatted as a number.
func (b *StyledBuilder) Str(v any) *StyledBuilder {
	b.pxs = append(b.pxs, PixelSeq(fmt.Sprint(v), b.style.WithChar)...)
	return b
}

// Clear removes the text. The current colors stay the same.
func (b *StyledBuilder) Clear() *StyledBuilder {
	b.pxs = nil
	return b
}

// Pixels returns a copy of the pixels of the text.
func (b *StyledBuilder) Pixels() []Pixel { return slices.Clone(b.pxs) }
