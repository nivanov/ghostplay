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

// testFont draws each character twice, one above the other. A '?' is a transparent pixel.
type testFont struct{}

func (testFont) Origin() string { return "test" }

func (testFont) Height() int { return 2 }

func (testFont) Baseline() int { return 2 }

func (testFont) MaxWidth() int { return 1 }

func (testFont) Render(s string, fg Color) *Image {
	return testFontImage(s, func(ch rune) Pixel { return NewPixel(ch, fg) })
}

func (testFont) RenderBg(s string, fg, bg Color) *Image {
	return testFontImage(s, func(ch rune) Pixel { return NewPixelBg(ch, fg, bg) })
}

func testFontImage(s string, f func(rune) Pixel) *Image {
	return ImageFromLines([]string{s, s}, func(ch rune, _, _ int) Pixel {
		if ch == '?' {
			return XRayPixel
		}
		return f(ch)
	})
}

func TestRenderText(t *testing.T) {
	const text = "\n  \nabcd\r\n\ne\n"
	for _, tt := range []struct {
		name  string
		s     string
		align Align
		want  []string
	}{
		{"left", text, AlignLeft, []string{"abcd", "abcd", "e   ", "e   "}},
		{"none", text, AlignNone, []string{"abcd", "abcd", "e   ", "e   "}},
		{"center", text, AlignCenter, []string{"abcd", "abcd", " e  ", " e  "}},
		{"right", text, AlignRight, []string{"abcd", "abcd", "   e", "   e"}},
		{"short line first", "a\nbcd", AlignRight, []string{"  a", "  a", "bcd", "bcd"}},
		{"spaces are kept", " a\nbcd", AlignLeft, []string{" a ", " a ", "bcd", "bcd"}},
		{"one line", "\n a?b \n", AlignCenter, []string{" a?b ", " a?b "}},
		{"transparent pixels", "a?b\nc", AlignLeft, []string{"a b", "a b", "c  ", "c  "}},
	} {
		checkImage(t, tt.name, RenderText(testFont{}, tt.s, ColorWhite, tt.align), tt.want...)
	}
}

func TestRenderLines(t *testing.T) {
	lines := []string{"abc", " ", "", "d"}
	img := RenderLines(testFont{}, lines, ColorLime, AlignRight)
	checkImage(t, "RenderLines", img, "abc", "abc", "   ", "   ", "   ", "   ", "  d", "  d")
	imgBg := RenderLinesBg(testFont{}, lines, ColorLime, ColorNavy, AlignRight)
	for x, y := range img.Rect().Points() {
		if got, want := imgBg.Pixel(x, y), NewPixelBg(img.Pixel(x, y).Char, ColorLime, ColorNavy); got != want {
			t.Errorf("RenderLinesBg: pixel at (%d,%d) is %v, want %v", x, y, got, want)
		}
	}
	defer func() {
		if recover() == nil {
			t.Error("no panic without lines")
		}
	}()
	RenderLines(testFont{}, nil, ColorLime, AlignLeft)
}

func TestRenderTextColors(t *testing.T) {
	const text = "a\nbcd\nef"
	img := RenderText(testFont{}, text, ColorLime, AlignCenter)
	imgBg := RenderTextBg(testFont{}, text, ColorLime, ColorNavy, AlignCenter)
	for x, y := range img.Rect().Points() {
		px := img.Pixel(x, y)
		if want := NewPixel(px.Char, ColorLime); px != want {
			t.Errorf("RenderText: pixel at (%d,%d) is %v, want %v", x, y, px, want)
		}
		if got, want := imgBg.Pixel(x, y), NewPixelBg(px.Char, ColorLime, ColorNavy); got != want {
			t.Errorf("RenderTextBg: pixel at (%d,%d) is %v, want %v", x, y, got, want)
		}
	}
}

func TestRenderTextBlank(t *testing.T) {
	for _, s := range []string{"", "\n", "  \n\t\n"} {
		func() {
			defer func() {
				if msg, _ := recover().(string); !strings.Contains(msg, "blank") {
					t.Errorf("RenderText(%q): got panic %q, want one about blank lines", s, msg)
				}
			}()
			RenderText(testFont{}, s, ColorWhite, AlignLeft)
		}()
	}
}
