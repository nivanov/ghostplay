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
	"strings"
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

// Font renders text as an image. A font can be the system font, where each character is one
// character on the screen, or a FIGlet font, where each character is ASCII art.
//
// To render text with several lines, use [RenderText] or [RenderLines].
type Font interface {
	Asset

	// Height returns the height of a line in characters. It is 1 for the system font.
	Height() int

	// Baseline returns the number of rows from the top of a line to the baseline, which is where
	// letters without a descender end. It is 1 for the system font.
	Baseline() int

	// MaxWidth returns the largest width of a character. It is 1 for the system font. For a
	// FIGlet font it is from the font file, where it is often a little too large.
	MaxWidth() int

	// Render returns an image of one line of text. It panics if the font doesn't have one
	// of the characters.
	Render(s string, fg Color) *Image

	// RenderBg is like Render with a background color.
	RenderBg(s string, fg, bg Color) *Image
}

// RenderText returns an image of text with one or more lines. Blank lines are left out. It
// panics if there are no other lines.
//
// Shorter lines are padded with spaces. Spaces that are already in a line are kept, so
// [AlignNone] is the same as [AlignLeft].
func RenderText(font Font, s string, fg Color, align Align) *Image {
	return RenderLines(font, textLines(s), fg, align)
}

// RenderTextBg is like [RenderText] with a background color.
func RenderTextBg(font Font, s string, fg, bg Color, align Align) *Image {
	return RenderLinesBg(font, textLines(s), fg, bg, align)
}

// RenderLines is like [RenderText] for text that is already split into lines. Blank lines are
// kept. It panics if there are no lines.
func RenderLines(font Font, lines []string, fg Color, align Align) *Image {
	return renderLines(lines, align, NewPixel(' ', fg), func(line string) *Image {
		return font.Render(line, fg)
	})
}

// RenderLinesBg is like [RenderLines] with a background color.
func RenderLinesBg(font Font, lines []string, fg, bg Color, align Align) *Image {
	return renderLines(lines, align, NewPixelBg(' ', fg, bg), func(line string) *Image {
		return font.RenderBg(line, fg, bg)
	})
}

// textLines returns the lines of s that are not blank. It panics if there are none.
func textLines(s string) []string {
	lines := slices.DeleteFunc(splitLines(s), func(line string) bool {
		return strings.TrimSpace(line) == ""
	})
	if len(lines) == 0 {
		panic("ghostplay: text to render has only blank lines")
	}
	return lines
}

func renderLines(lines []string, align Align, bgPx Pixel, render func(line string) *Image) *Image {
	if len(lines) == 0 {
		panic("ghostplay: no lines to render")
	}
	imgs := make([]*Image, len(lines))
	width := 0
	for i, line := range lines {
		imgs[i] = render(line)
		width = max(width, imgs[i].Width())
	}
	var res *Image
	for _, img := range imgs {
		left := 0
		switch align {
		case AlignCenter:
			left = (width - img.Width()) / 2
		case AlignRight:
			left = width - img.Width()
		}
		if left > 0 {
			img = img.resize(Dim{width, img.Height()}, left, 0, bgPx)
		}
		if res == nil {
			res = img
		} else {
			res = res.StitchBelow(img, bgPx)
		}
	}
	return res
}
