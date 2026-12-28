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

func bgSkin(fg, bg Color) func(rune) Pixel {
	return func(ch rune) Pixel { return NewPixelBg(ch, fg, bg) }
}

// TestMarkupProcess is a port of CPMarkupTests.checkMarkupProcess, with cases added after
// the first four.
func TestMarkupProcess(t *testing.T) {
	elements := []MarkupElement{
		{"<$", "$>", bgSkin(ColorRed, ColorWhite)},
		{"{#", "#}", bgSkin(ColorBlue, ColorYellow)},
		{"(?", "?)", bgSkin(ColorBlack, ColorWhite)},
	}
	markup := NewMarkupBg(ColorGreen, ColorBlack, elements...)
	elements[0] = MarkupElement{} // Must not change the markup.

	def := func(ch rune) Pixel { return NewPixelBg(ch, ColorGreen, ColorBlack) }
	red := func(ch rune) Pixel { return NewPixelBg(ch, ColorRed, ColorWhite) }
	blue := func(ch rune) Pixel { return NewPixelBg(ch, ColorBlue, ColorYellow) }
	black := func(ch rune) Pixel { return NewPixelBg(ch, ColorBlack, ColorWhite) }
	tests := []struct {
		in   string
		want []Pixel
	}{
		{"a<$b$>", []Pixel{def('a'), red('b')}},
		{"a<$b{#c#}$>{#d#}", []Pixel{def('a'), red('b'), blue('c'), blue('d')}},
		{"a<$b{#c#}$>{#d#}e", []Pixel{def('a'), red('b'), blue('c'), blue('d'), def('e')}},
		{"a<$b{#c(?x?)#}$>{#d#}e", []Pixel{def('a'), red('b'), blue('c'), black('x'), blue('d'), def('e')}},
		{"", nil},
		{"a b", []Pixel{def('a'), def(' '), def('b')}},
		{"<$$>", nil},
		{"<$a{#b#}c$>", []Pixel{red('a'), blue('b'), red('c')}},
		{"<$a", []Pixel{red('a')}},                                    // Not closed.
		{"<$a#}b", []Pixel{red('a'), def('b')}},                       // Closed with another tag.
		{"<<$a$$>$", []Pixel{def('<'), red('a'), red('$'), def('$')}}, // Parts of tags.
		{"ä<$→$>ö", []Pixel{def('ä'), red('→'), def('ö')}},
	}
	for _, tt := range tests {
		if got := markup.Process(tt.in); !slices.Equal(got, tt.want) {
			t.Errorf("Process(%q) = %v, want %v", tt.in, got, tt.want)
		}
	}
	expectPanic(t, "closing tag without an opening one", func() { markup.Process("<$a$>b$>") })
}

func TestMarkupWithoutBg(t *testing.T) {
	markup := NewMarkup(ColorGreen, MarkupElement{"«", "»", bgSkin(ColorRed, ColorWhite)})
	want := []Pixel{NewPixel('a', ColorGreen), NewPixelBg('b', ColorRed, ColorWhite)}
	if got := markup.Process("a«b»"); !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	want = []Pixel{NewPixel('<', ColorGreen)}
	if got := NewMarkup(ColorGreen).Process("<"); !slices.Equal(got, want) {
		t.Errorf("without elements: got %v, want %v", got, want)
	}
}

// TestMarkupTags is a port of CPMarkupTests.checksTest, with cases added.
func TestMarkupTags(t *testing.T) {
	newMarkup := func(tags ...[2]string) {
		var elements []MarkupElement
		for _, tag := range tags {
			elements = append(elements, MarkupElement{tag[0], tag[1], bgSkin(ColorWhite, ColorRed)})
		}
		NewMarkupBg(ColorGreen, ColorGray1, elements...)
	}
	newMarkup([2]string{"<%", "%>"}) // Should not panic.
	newMarkup([2]string{"<%", "%>"}, [2]string{"<@", "@>"})

	tests := map[string][][2]string{
		"space in opening tag":   {{" a", "%>>"}},
		"space in closing tag":   {{"a", "b "}},
		"empty closing tag":      {{"a", ""}},
		"empty opening tag":      {{"", "a"}},
		"same tags":              {{"%", "%"}},
		"same closing tags":      {{"<%", "%>"}, {"<$", "$>"}, {"<~", "%>"}},
		"same opening tags":      {{"<%", "%>"}, {"<%", "%>>"}},
		"tag in a later tag":     {{"<%", "%>"}, {"<<%", "$>"}},
		"tag in an earlier tag":  {{"<%", "%>>"}, {"<$", "%>"}},
		"closing in opening tag": {{"<%", "%>"}, {"%>>", "$>"}},
	}
	for name, tags := range tests {
		expectPanic(t, name, func() { newMarkup(tags...) })
	}
}

func TestMarkupProperties(t *testing.T) {
	e := MarkupElement{"<", ">", bgSkin(ColorRed, ColorBlue)}
	m := NewMarkupBg(ColorGreen, ColorBlack, e)
	if bg, ok := m.Bg(); m.Fg() != ColorGreen || !ok || bg != ColorBlack {
		t.Errorf("Fg = %v, Bg = %v, %t", m.Fg(), bg, ok)
	}
	if _, ok := NewMarkup(ColorGreen).Bg(); ok {
		t.Error("NewMarkup should have no background color")
	}
	es := m.Elements()
	if len(es) != 1 || es[0].OpenTag != "<" || es[0].CloseTag != ">" {
		t.Errorf("Elements = %v", es)
	}
	es[0].OpenTag = "x"
	if m.Elements()[0].OpenTag != "<" {
		t.Error("Elements should return a copy")
	}
}
