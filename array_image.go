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
	"strings"
	"unicode/utf8"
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

// ImageFromLines returns an image with one row for each line. The skin function returns
// the pixel for each character and its position. Shorter lines are padded with spaces,
// which are also passed to skin. Use it with [ArtLines]:
//
//	alien := ImageFromLines(ArtLines(`
//		|    .  .
//		|     \/
//		|    (@@)
//		| g/\_)(_/\e
//		|g/\(=--=)/\e
//		|    //\\
//		|   _|  |_
//	`), func(ch rune, _, _ int) Pixel { return NewPixel(ch, ColorLime) })
func ImageFromLines(lines []string, skin func(ch rune, x, y int) Pixel) *Image {
	return NewImage(Array2DFromLines(lines...).Map(skin))
}

// ImageFromPixels returns an image with one row of pixels, for example from
// [StyledString].
func ImageFromPixels(pxs []Pixel) *Image {
	arr := NewArray2D[Pixel](Dim{len(pxs), 1})
	copy(arr.data, pxs)
	return NewImage(arr)
}

// Align is how lines of text are aligned.
type Align int

const (
	AlignNone   Align = iota // Lines stay as they are, including spaces around them.
	AlignLeft                // Lines start at the left side.
	AlignCenter              // Lines are centered.
	AlignRight               // Lines end at the right side.
)

// ImageFromText returns an image with several lines of text. The lines are separated by
// '\n' pixels. For all alignments except [AlignNone], pixels with the character of spacePx
// are first removed from both ends of each line. Shorter lines are padded with spacePx.
func ImageFromText(pxs []Pixel, spacePx Pixel, align Align) *Image {
	lines := splitBy(pxs, func(px Pixel) bool { return px.Char == '\n' })
	width := 0
	for i, line := range lines {
		if align != AlignNone {
			lines[i] = trimBy(line, func(px Pixel) bool { return px.Char == spacePx.Char })
		}
		width = max(width, len(lines[i]))
	}
	arr := NewFilledArray2D(Dim{width, len(lines)}, spacePx)
	for y, line := range lines {
		x := 0
		switch align {
		case AlignCenter:
			x = (width - len(line)) / 2
		case AlignRight:
			x = width - len(line)
		}
		copy(arr.data[y*width+x:], line)
	}
	return NewImage(arr)
}

// ArtLines returns the lines of ASCII art in a Go string. In each line, everything up to
// the margin character '|' is removed if there are only spaces and tabs before it. One
// blank line at the start and one at the end are dropped, so that the art can start and end
// on its own line. See [ImageFromLines] for an example.
func ArtLines(s string) []string { return ArtLinesMargin('|', s) }

// ArtLinesMargin is like [ArtLines] with another margin character.
func ArtLinesMargin(margin rune, s string) []string {
	lines := ArtLinesUntrimmed(margin, s)
	isBlank := func(line string) bool { return strings.TrimSpace(line) == "" }
	if len(lines) > 0 && isBlank(lines[0]) {
		lines = lines[1:]
	}
	if len(lines) > 0 && isBlank(lines[len(lines)-1]) {
		lines = lines[:len(lines)-1]
	}
	return lines
}

// ArtLinesUntrimmed is like [ArtLinesMargin], but keeps the blank lines at the start and at the
// end. Only empty lines at the end, without a margin or spaces, are dropped.
func ArtLinesUntrimmed(margin rune, s string) []string {
	lines := splitLines(s)
	for i, line := range lines {
		rest := strings.TrimLeft(line, " \t")
		if ch, size := utf8.DecodeRuneInString(rest); size > 0 && ch == margin {
			lines[i] = rest[size:]
		}
	}
	return lines
}

// PadLines returns the lines with spaces added at the end of those that have fewer than
// width characters.
func PadLines(lines []string, width int) []string {
	res := make([]string, len(lines))
	for i, line := range lines {
		res[i] = line + strings.Repeat(" ", max(width-utf8.RuneCountInString(line), 0))
	}
	return res
}
