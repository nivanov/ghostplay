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

// MarkupElement is a pair of tags and the look of the text between them. See [Markup].
type MarkupElement struct {
	OpenTag  string
	CloseTag string
	Skin     func(ch rune) Pixel // Returns the pixel for a character between the tags.
}

// Markup converts text with tags to pixels. Text outside of all tags has the default
// colors:
//
//	markup := NewMarkupBg(ColorGreen, ColorBlack,
//		MarkupElement{"<$", "$>", func(ch rune) Pixel { return NewPixelBg(ch, ColorRed, ColorWhite) }},
//		MarkupElement{"{#", "#}", func(ch rune) Pixel { return NewPixelBg(ch, ColorBlue, ColorYellow) }},
//	)
//	img := ImageFromPixels(markup.Process("green <$ red {# blue #} red $> green"))
//
// For several lines of text use [ImageFromText].
type Markup struct {
	style    Pixel // Has the default colors.
	elements []MarkupElement
}

// NewMarkup returns a markup with a default foreground color and no default background
// color. It panics if a tag is empty or has a space, if the two tags of an element are the
// same, or if a tag is a part of a tag of another element.
func NewMarkup(fg Color, elements ...MarkupElement) *Markup {
	return newMarkup(NewPixel(' ', fg), elements)
}

// NewMarkupBg is like [NewMarkup] with a default background color.
func NewMarkupBg(fg, bg Color, elements ...MarkupElement) *Markup {
	return newMarkup(NewPixelBg(' ', fg, bg), elements)
}

func newMarkup(style Pixel, elements []MarkupElement) *Markup {
	for i, e := range elements {
		tags := []string{e.OpenTag, e.CloseTag}
		for _, tag := range tags {
			if tag == "" || strings.Contains(tag, " ") {
				panic(fmt.Sprintf("ghostplay: markup tag %q is empty or has a space", tag))
			}
		}
		if e.OpenTag == e.CloseTag {
			panic(fmt.Sprintf("ghostplay: markup opening and closing tags are the same: %q", e.OpenTag))
		}
		for _, other := range elements[:i] {
			for _, a := range tags {
				for _, b := range []string{other.OpenTag, other.CloseTag} {
					if strings.Contains(a, b) || strings.Contains(b, a) {
						panic(fmt.Sprintf("ghostplay: markup tags %q and %q intersect", b, a))
					}
				}
			}
		}
	}
	return &Markup{style, slices.Clone(elements)}
}

// Fg returns the default foreground color.
func (m *Markup) Fg() Color { return m.style.Fg }

// Bg returns the default background color, or false if there is none.
func (m *Markup) Bg() (Color, bool) { return m.style.Bg() }

// Elements returns the elements, for example to create another markup with more of them.
func (m *Markup) Elements() []MarkupElement { return slices.Clone(m.elements) }

// Process returns the pixels for the given text, without the tags. Elements can be nested. A
// closing tag ends the last opened element, even if the tag is from another one. Elements
// that are still open at the end of the text are closed there. It panics if there are more
// closing tags than opening ones.
func (m *Markup) Process(s string) []Pixel {
	pxs := make([]Pixel, 0, len(s))
	skins := []func(rune) Pixel{m.style.WithChar} // The last one is for the current text.
	add := func(text string) { pxs = append(pxs, PixelSeq(text, skins[len(skins)-1])...) }
	start := 0 // End of the last tag.
	for end := 1; end <= len(s); end++ {
		for _, e := range m.elements {
			if text, ok := strings.CutSuffix(s[start:end], e.OpenTag); ok {
				add(text)
				skins = append(skins, e.Skin)
				start = end
				break
			}
			if text, ok := strings.CutSuffix(s[start:end], e.CloseTag); ok {
				if len(skins) == 1 {
					panic(fmt.Sprintf("ghostplay: markup closing tag %q without an opening tag in %q", e.CloseTag, s))
				}
				add(text)
				skins = skins[:len(skins)-1]
				start = end
				break
			}
		}
	}
	add(s[start:])
	return pxs
}
