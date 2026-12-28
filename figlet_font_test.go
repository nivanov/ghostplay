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
	"os"
	"strings"
	"testing"
	"testing/fstest"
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

func loadTestFont(t *testing.T, name string) *FIGletFont {
	t.Helper()
	f, err := LoadFIGletFont(os.DirFS("prefabs/fonts"), name)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

// The expected images are from the Scala code.
func TestFIGletFontLayouts(t *testing.T) {
	ogre := loadTestFont(t, "Ogre.flf")
	if ogre.Origin() != "Ogre.flf" || ogre.Height() != 6 {
		t.Errorf("got origin %q and height %d, want Ogre.flf and 6", ogre.Origin(), ogre.Height())
	}
	if ogre.Baseline() != 5 || ogre.MaxWidth() != 20 {
		t.Errorf("got baseline %d and max width %d, want 5 and 20", ogre.Baseline(), ogre.MaxWidth())
	}
	control := []string{
		`   ___            ___ _             `,
		`  / __\___  ___  / _ \ | __ _ _   _ `,
		` / /  / _ \/ __|/ /_)/ |/ _' | | | |`,
		`/ /__| (_) \__ \ ___/| | (_| | |_| |`,
		`\____/\___/|___\/    |_|\__,_|\__, |`,
		`                              |___/ `,
	}
	for _, tt := range []struct {
		name string
		font *FIGletFont
		want []string
	}{
		{"default", ogre, control},
		{"control smushing", ogre.WithControlSmushing(), control},
		{"universal smushing", ogre.WithUniversalSmushing(), []string{
			`   ___            ___ _             `,
			`  / __\___  ___  / _ \ | __ _ _   _ `,
			` / /  / _ \/ __|/ /_)/ |/ _' | | | |`,
			`/ /___ (_) |__ \ ___/| | (_| | |_| |`,
			`\____/\___/|___//    |_|\__,_|\__, |`,
			`                              |___/ `,
		}},
		{"kerning", ogre.WithKerning(), []string{
			`   ___               ___  _               `,
			`  / __\ ___   ___   / _ \| |  __ _  _   _ `,
			` / /   / _ \ / __| / /_)/| | / _' || | | |`,
			`/ /___| (_) |\__ \/ ___/ | || (_| || |_| |`,
			`\____/ \___/ |___/\/     |_| \__,_| \__, |`,
			`                                    |___/ `,
		}},
		{"full width", ogre.WithFullWidth(), []string{
			`   ___                ___  _               `,
			`  / __\  ___   ___   / _ \| |  __ _  _   _ `,
			` / /    / _ \ / __| / /_)/| | / _' || | | |`,
			`/ /___ | (_) |\__ \/ ___/ | || (_| || |_| |`,
			`\____/  \___/ |___/\/     |_| \__,_| \__, |`,
			`                                     |___/ `,
		}},
	} {
		// A raw string can't have a backquote, so the tests have ' in its place.
		for i, line := range tt.want {
			tt.want[i] = strings.ReplaceAll(line, "'", "`")
		}
		checkImage(t, tt.name, tt.font.Render("CosPlay", ColorWhite), tt.want...)
	}
}

// In Scala the second character is one column too far to the left, and a part of it is lost.
func TestFIGletFontOverlap(t *testing.T) {
	ogre := loadTestFont(t, "Ogre.flf")
	checkImage(t, "at the start", ogre.Render(" x", ColorWhite),
		`__  __`,
		`\ \/ /`,
		` >  < `,
		`/_/\_\`,
	)
	checkImage(t, "after a dot below T", ogre.Render("T.T", ColorWhite),
		` _____ _____ `,
		`/__   \__   \`,
		`  / /\/ / /\/`,
		` / /   / /   `,
		` \(_)  \/    `,
	)
}

func TestFIGletFontColors(t *testing.T) {
	font := loadTestFont(t, "Ogre.flf")
	img, imgBg := font.Render("Go", ColorLime), font.RenderBg("Go", ColorLime, ColorNavy)
	for x, y := range img.Rect().Points() {
		ch := img.Pixel(x, y).Char
		if got, want := img.Pixel(x, y), NewPixel(ch, ColorLime); got != want {
			t.Errorf("Render: pixel at (%d,%d) is %v, want %v", x, y, got, want)
		}
		if got, want := imgBg.Pixel(x, y), NewPixelBg(ch, ColorLime, ColorNavy); got != want {
			t.Errorf("RenderBg: pixel at (%d,%d) is %v, want %v", x, y, got, want)
		}
	}
}

// Scala throws for text that has only spaces.
func TestFIGletFontBlank(t *testing.T) {
	font := loadTestFont(t, "Ogre.flf")
	if w := font.Render("", ColorWhite).Width(); w != 0 {
		t.Errorf("empty text: width is %d, want 0", w)
	}
	for _, line := range imageLines(font.Render("  ", ColorWhite)) {
		if strings.Trim(line, " ") != "" {
			t.Errorf("spaces: got line %q, want a blank one", line)
		}
	}
}

func TestFIGletFontMissingCharacter(t *testing.T) {
	font := loadTestFont(t, "Ogre.flf")
	defer func() {
		if msg, _ := recover().(string); !strings.Contains(msg, "'Ж'") {
			t.Errorf("got panic %q, want one about the character", msg)
		}
	}()
	font.Render("Ж", ColorWhite)
}

func TestFIGletFontSmush(t *testing.T) {
	for _, tt := range []struct {
		rules       int
		left, right rune
		want        rune
	}{
		{0, ' ', 'a', 'a'},
		{0, 'a', ' ', 'a'},
		{0, '_', '|', '_'},
		{figUnderscoreRule, '_', '|', '|'},
		{figUnderscoreRule, '|', '_', '|'},
		{figUnderscoreRule, '_', 'a', '_'},
		{figHierarchyRule, '|', '/', '/'},
		{figHierarchyRule, '>', '[', '>'},
		{figHierarchyRule, 'a', '[', 'a'},
		{figPairRule, '[', ']', '|'},
		{figPairRule, ')', '(', '|'},
		{figPairRule, '[', ')', '['},
		{figBigXRule, '/', '\\', '|'},
		{figBigXRule, '\\', '/', 'Y'},
		{figBigXRule, '>', '<', 'X'},
		{figBigXRule, '<', '>', '<'},
		{figHierarchyRule | figPairRule | figBigXRule, '/', '\\', '|'},
		{figHierarchyRule | figPairRule | figBigXRule, '{', '}', '|'},
	} {
		f := &FIGletFont{layout: figControlSmushing, rules: tt.rules}
		if got := f.smush(tt.left, tt.right); got != tt.want {
			t.Errorf("rules %d: smush(%q, %q) = %q, want %q", tt.rules, tt.left, tt.right, got, tt.want)
		}
	}
}

// Each character is a hardblank and a "|". The hardblank is drawn as a space in all layouts.
func TestFIGletFontHardblank(t *testing.T) {
	font, err := parseFIGletFont([]byte("flf2a$ 1 1 9 1 0\n" + strings.Repeat("$|@\n", 102)))
	if err != nil {
		t.Fatal(err)
	}
	for name, f := range map[string]*FIGletFont{
		"full width":         font.WithFullWidth(),
		"kerning":            font.WithKerning(),
		"control smushing":   font.WithControlSmushing(),
		"universal smushing": font.WithUniversalSmushing(),
	} {
		checkImage(t, name, f.Render("ab", ColorWhite), "| |")
	}
}

func TestParseFIGLayout(t *testing.T) {
	for _, tt := range []struct {
		oldLayout, fullLayout int
		want                  figLayout
	}{
		{-1, 0, figFullWidth},
		{-1, 7999, figFullWidth},
		{0, 0, figKerning},
		{0, 8256, figKerning},
		{0, 1920, figUniversalSmushing},
		{15, 0, figControlSmushing},
		{15, 24463, figControlSmushing},
	} {
		got, err := parseFIGLayout(tt.oldLayout, tt.fullLayout)
		if err != nil || got != tt.want {
			t.Errorf("parseFIGLayout(%d, %d) = %d, %v, want %d", tt.oldLayout, tt.fullLayout, got, err, tt.want)
		}
	}
}

func TestLoadFIGletFont(t *testing.T) {
	const header = "flf2a$ 1 1 9 0 1\ncomment\n"
	utf8Font := header + strings.Repeat("é@@ \r\n", 102)
	fsys := fstest.MapFS{
		"utf8.flf":        {Data: []byte(utf8Font)},
		"windows1252.flf": {Data: []byte(header + strings.Repeat("\xe9\x80@\n", 102))},
	}
	for name, want := range map[string]string{"utf8.flf": "é", "windows1252.flf": "é€"} {
		font, err := LoadFIGletFont(fsys, name)
		if err != nil {
			t.Fatal(err)
		}
		checkImage(t, name, font.Render("ß", ColorWhite), want)
	}

	for name, data := range map[string]string{
		"empty":                 "",
		"few fields":            "flf2a$ 1 1 9 0\n",
		"wrong signature":       strings.Replace(utf8Font, "flf2a", "tlf2a", 1),
		"no hardblank":          strings.Replace(utf8Font, "$", "", 1),
		"not a number":          strings.Replace(utf8Font, "9", "x", 1),
		"zero height":           strings.Replace(utf8Font, "1 1 9", "0 0 9", 1),
		"baseline":              strings.Replace(utf8Font, "1 1 9", "1 2 9", 1),
		"line length":           strings.Replace(utf8Font, "1 1 9", "1 1 1", 1),
		"negative comments":     strings.Replace(utf8Font, "0 1\n", "0 -1\n", 1),
		"too many comments":     strings.Replace(utf8Font, "0 1\n", "0 9223372036854775806\n", 1),
		"right to left":         strings.Replace(utf8Font, "0 1\n", "0 1 1\n", 1),
		"layout":                strings.Replace(utf8Font, "9 0 1", "9 64 1", 1),
		"missing character":     strings.TrimSuffix(utf8Font, "é@@ \r\n"),
		"blank line":            header + strings.Repeat("\n", 102) + "@\n",
		"different end markers": "flf2a$ 2 1 9 0 0\n" + strings.Repeat("a@\na#\n", 102),
	} {
		_, err := LoadFIGletFont(fstest.MapFS{"x.flf": {Data: []byte(data)}}, "x.flf")
		if err == nil || !strings.Contains(err.Error(), "x.flf") {
			t.Errorf("%s: got error %v, want one with the file name", name, err)
		}
	}
	if _, err := LoadFIGletFont(fsys, "none.flf"); err == nil {
		t.Error("no error for a missing file")
	}
}
