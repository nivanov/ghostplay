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
	"errors"
	"fmt"
	"io/fs"
	"strconv"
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

// FIGletFont is a FIGlet font, where each character is ASCII art. Load it with [LoadFIGletFont],
// or use one from the package prefabs/fonts:
//
//	img := fonts.Ogre().Render("GhostPlay", ColorWhite).TrimBg()
//
// The layout is how close characters are to each other. A font file has a default layout, and the
// With methods return a copy of the font with another one.
//
// A font has the printable ASCII characters and ÄÖÜäöüß. Characters with code tags in a font
// file are ignored. Vertical smushing and right-to-left fonts are not supported.
//
// The format is described at http://www.jave.de/figlet/figfont.html. To try out fonts and
// layouts, see https://patorjk.com/software/taag.
type FIGletFont struct {
	origin    string
	height    int
	baseline  int
	maxWidth  int
	hardblank rune // It is drawn as a space, but other characters can't move over it.
	glyphs    map[rune]*Array2D[rune]
	layout    figLayout
	rules     int // The smushing rules of the file, as a sum of the fig...Rule bits.
}

type figLayout int

const (
	figFullWidth figLayout = iota
	figKerning
	figControlSmushing
	figUniversalSmushing
)

// Smushing rules, with the values they have in a font file. Rule 1, for two equal characters,
// needs no code, because one of them is drawn anyway.
const (
	figUnderscoreRule = 2
	figHierarchyRule  = 4
	figPairRule       = 8
	figBigXRule       = 16
	figHardblankRule  = 32
)

// LoadFIGletFont loads a font from an .flf file in fsys, which can be an [embed.FS] or, for a
// folder on disk, [os.DirFS]. The text in the file can be in UTF-8 or windows-1252.
func LoadFIGletFont(fsys fs.FS, name string) (*FIGletFont, error) {
	data, err := fs.ReadFile(fsys, name)
	if err != nil {
		return nil, fmt.Errorf("load font: %w", err)
	}
	f, err := parseFIGletFont(data)
	if err != nil {
		return nil, fmt.Errorf("load font %s: %w", name, err)
	}
	f.origin = name
	return f, nil
}

func parseFIGletFont(data []byte) (*FIGletFont, error) {
	text := string(data)
	if !utf8.ValidString(text) {
		text = decodeWindows1252(data)
	}
	lines := splitLines(text)
	if len(lines) == 0 {
		return nil, errors.New("file is empty")
	}
	for i, line := range lines {
		lines[i] = strings.TrimRight(line, " \t\f\v") // Some fonts have spaces after the end marks.
	}
	f := &FIGletFont{glyphs: map[rune]*Array2D[rune]{}}
	comments, err := f.parseHeader(lines[0])
	if err != nil {
		return nil, fmt.Errorf("invalid header: %w", err)
	}
	lines = lines[min(comments+1, len(lines)):]

	codes := make([]rune, 0, 102)
	for ch := ' '; ch <= '~'; ch++ {
		codes = append(codes, ch)
	}
	for _, ch := range append(codes, []rune("ÄÖÜäöüß")...) {
		if len(lines) < f.height {
			return nil, fmt.Errorf("character %q is missing", ch)
		}
		if f.glyphs[ch], err = parseFIGlyph(lines[:f.height]); err != nil {
			return nil, fmt.Errorf("character %q: %w", ch, err)
		}
		lines = lines[f.height:]
	}
	return f, nil
}

// parseHeader sets the fields that are in the first line of a font file, and returns the number
// of comment lines after it. This is an example of a header:
//
//	flf2a$ 6 5 20 15 3 0 143 229
//
// The fields are the signature with the hardblank, the height, the baseline, the maximum line
// length, the old layout, the number of comment lines, the print direction, the full layout and
// the number of code tags. The last three are optional.
func (f *FIGletFont) parseHeader(line string) (comments int, err error) {
	fields := strings.Fields(line)
	if len(fields) < 6 {
		return 0, errors.New("fewer than 6 fields")
	}
	hardblank, ok := strings.CutPrefix(fields[0], "flf2a")
	if !ok || utf8.RuneCountInString(hardblank) != 1 {
		return 0, fmt.Errorf("got %q, want flf2a and a hardblank", fields[0])
	}
	f.hardblank, _ = utf8.DecodeRuneInString(hardblank)

	var nums [8]int
	for i, field := range fields[1:min(len(fields), len(nums)+1)] {
		if nums[i], err = strconv.Atoi(field); err != nil {
			return 0, err
		}
	}
	height, baseline, maxLen, oldLayout := nums[0], nums[1], nums[2], nums[3]
	comments, direction, fullLayout := nums[4], nums[5], nums[6]
	switch {
	case height <= 0:
		return 0, fmt.Errorf("height %d is not positive", height)
	case baseline > height:
		return 0, fmt.Errorf("baseline %d is larger than the height %d", baseline, height)
	case maxLen < 2:
		return 0, fmt.Errorf("maximum line length %d is less than 2", maxLen)
	case comments < 0:
		return 0, fmt.Errorf("number of comment lines %d is negative", comments)
	case direction == 1:
		return 0, errors.New("right-to-left fonts are not supported")
	}
	f.height, f.baseline, f.maxWidth = height, baseline, maxLen
	if f.layout, err = parseFIGLayout(oldLayout, fullLayout); err != nil {
		return 0, err
	}
	if f.layout == figControlSmushing || f.layout == figUniversalSmushing {
		f.rules = oldLayout | fullLayout
	}
	return comments, nil
}

// parseFIGLayout returns the default layout. The full layout is 0 if the file doesn't have it.
func parseFIGLayout(oldLayout, fullLayout int) (figLayout, error) {
	const (
		allRules = 63
		kerning  = 64
		smushing = 128
	)
	mode := fullLayout & (kerning | smushing)
	switch {
	case fullLayout <= 0 && oldLayout == -1, fullLayout > 0 && oldLayout == -1 && mode == 0:
		return figFullWidth, nil
	case fullLayout <= 0 && oldLayout == 0, fullLayout > 0 && oldLayout == 0 && mode == kerning:
		return figKerning, nil
	case fullLayout > 0 && oldLayout == 0 && mode&smushing != 0 && fullLayout&allRules == 0:
		return figUniversalSmushing, nil
	case fullLayout <= 0 && oldLayout > 0 && oldLayout <= allRules,
		fullLayout > 0 && oldLayout > 0 && mode&smushing != 0:
		return figControlSmushing, nil
	}
	return 0, fmt.Errorf("invalid old layout %d with full layout %d", oldLayout, fullLayout)
}

// parseFIGlyph parses the lines of one character. Each line ends with one or two end marks,
// which can be any character.
func parseFIGlyph(lines []string) (*Array2D[rune], error) {
	mark, size := utf8.DecodeLastRuneInString(lines[0])
	if size == 0 {
		return nil, errors.New("the first line is blank")
	}
	rows := make([]string, len(lines))
	for i, line := range lines {
		row, ok := strings.CutSuffix(line, string(mark))
		if !ok {
			return nil, fmt.Errorf("line %q doesn't end with %q", line, mark)
		}
		rows[i] = strings.TrimSuffix(row, string(mark))
	}
	return Array2DFromLines(rows...), nil
}

// decodeWindows1252 converts text to UTF-8.
func decodeWindows1252(data []byte) string {
	// The characters from 0x80 to 0x9F. The others are the same as in Unicode.
	special := []rune("€\uFFFD‚ƒ„…†‡ˆ‰Š‹Œ\uFFFDŽ\uFFFD\uFFFD\u2018\u2019\u201C\u201D•\u2013\u2014˜™š›œ\uFFFDžŸ")
	res := make([]rune, len(data))
	for i, b := range data {
		res[i] = rune(b)
		if b >= 0x80 && b <= 0x9F {
			res[i] = special[b-0x80]
		}
	}
	return string(res)
}

// WithFullWidth returns a copy of the font where characters have their full width and don't
// move closer.
func (f *FIGletFont) WithFullWidth() *FIGletFont { return f.withLayout(figFullWidth) }

// WithKerning returns a copy of the font where characters move closer until they touch.
func (f *FIGletFont) WithKerning() *FIGletFont { return f.withLayout(figKerning) }

// WithControlSmushing returns a copy of the font where characters move closer until they
// overlap by one column. The rules in the font file say what is drawn where they overlap. Not all
// font files have rules.
func (f *FIGletFont) WithControlSmushing() *FIGletFont { return f.withLayout(figControlSmushing) }

// WithUniversalSmushing returns a copy of the font where characters move closer until they
// overlap by one column. Where they overlap, the left one is drawn.
func (f *FIGletFont) WithUniversalSmushing() *FIGletFont { return f.withLayout(figUniversalSmushing) }

func (f *FIGletFont) withLayout(layout figLayout) *FIGletFont {
	res := *f
	res.layout = layout
	return &res
}

// Origin returns the name of the file that the font was loaded from.
func (f *FIGletFont) Origin() string { return f.origin }

// Height returns the height of a line in characters. Images from Render can be lower, because
// blank rows and columns around the text are removed.
func (f *FIGletFont) Height() int { return f.height }

// Baseline returns the number of rows from the top of a line to the baseline.
func (f *FIGletFont) Baseline() int { return f.baseline }

// MaxWidth returns the maximum line length in the font file, which is often a little larger than
// the widest character.
func (f *FIGletFont) MaxWidth() int { return f.maxWidth }

// Render returns an image of one line of text, without the blank rows and columns around it. It
// panics if the font doesn't have one of the characters.
func (f *FIGletFont) Render(s string, fg Color) *Image {
	return NewImage(f.render(s).Map(func(ch rune, _, _ int) Pixel { return NewPixel(ch, fg) }))
}

// RenderBg is like Render with a background color.
func (f *FIGletFont) RenderBg(s string, fg, bg Color) *Image {
	return NewImage(f.render(s).Map(func(ch rune, _, _ int) Pixel { return NewPixelBg(ch, fg, bg) }))
}

func (f *FIGletFont) render(s string) *Array2D[rune] {
	var glyphs []*Array2D[rune]
	width := 0
	for _, ch := range s {
		g, ok := f.glyphs[ch]
		if !ok {
			panic(fmt.Sprintf("ghostplay: font %s doesn't have the character %q", f.origin, ch))
		}
		glyphs = append(glyphs, g)
		width += g.Width()
	}
	arr := NewFilledArray2D(Dim{width, f.height}, ' ')
	end := 0
	for _, g := range glyphs {
		left := end
		if f.layout != figFullWidth {
			left = f.fit(arr, g, end)
		}
		for x, y := range g.Rect().Points() {
			arr.Set(left+x, y, f.smush(arr.Get(left+x, y), g.Get(x, y)))
		}
		end = left + g.Width()
	}
	return arr.Map(func(ch rune, _, _ int) rune {
		if ch == f.hardblank {
			return ' '
		}
		return ch
	}).Trim(func(ch rune) bool { return ch == ' ' })
}

// fit returns the column for the next character g, which is moved to the left from column x.
func (f *FIGletFont) fit(arr, g *Array2D[rune], x int) int {
	// A narrow character can be below a part of the one before it, such as the dot in "T.". Then
	// column x can still be in use.
	for {
		if _, _, ok := figOverlap(arr, g, x); !ok {
			break
		}
		x++
	}
	for x--; x >= 0; x-- {
		if left, right, ok := figOverlap(arr, g, x); ok {
			if f.canSmush(left, right) {
				return x
			}
			return x + 1
		}
	}
	return 0
}

// figOverlap returns the first two characters that are in the same place if g is at column x.
func figOverlap(arr, g *Array2D[rune], x int) (left, right rune, ok bool) {
	for gx, y := range g.Rect().PointsByColumn() {
		left, right = arr.Get(x+gx, y), g.Get(gx, y)
		if left != ' ' && right != ' ' {
			return left, right, true
		}
	}
	return 0, 0, false
}

// canSmush reports whether characters can overlap by one column, where left and right are in the
// same place.
func (f *FIGletFont) canSmush(left, right rune) bool {
	switch {
	case f.layout == figKerning:
		return false
	case f.rules&figHardblankRule != 0:
		return left == f.hardblank && right == f.hardblank
	}
	return left != f.hardblank && right != f.hardblank
}

// smush returns what is drawn where left and right are in the same place.
func (f *FIGletFont) smush(left, right rune) rune {
	const hierarchy = `|/\[]{}()<>`
	if left == ' ' {
		return right
	}
	if f.layout != figControlSmushing {
		return left
	}
	pair := string([]rune{left, right})
	if f.rules&figBigXRule != 0 {
		switch pair {
		case `/\`:
			return '|'
		case `\/`:
			return 'Y'
		case "><":
			return 'X'
		}
	}
	if f.rules&figPairRule != 0 {
		switch pair {
		case "[]", "][", "{}", "}{", "()", ")(":
			return '|'
		}
	}
	l, r := strings.IndexRune(hierarchy, left), strings.IndexRune(hierarchy, right)
	if f.rules&figHierarchyRule != 0 && l >= 0 && r > l {
		return right
	}
	if f.rules&figUnderscoreRule != 0 && left == '_' && r >= 0 {
		return right
	}
	return left
}
