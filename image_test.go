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
	"encoding/binary"
	"os"
	"path/filepath"
	"slices"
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

// textImage returns an image of white characters. A '?' is a transparent pixel.
func textImage(lines ...string) *Image {
	return ImageFromLines(lines, func(ch rune, _, _ int) Pixel {
		if ch == '?' {
			return XRayPixel
		}
		return NewPixel(ch, ColorWhite)
	})
}

// imageLines is the opposite of textImage.
func imageLines(img *Image) []string {
	lines := make([]string, img.Height())
	for y := range lines {
		for x := range img.Width() {
			ch := img.Pixel(x, y).Char
			if ch == 0 {
				ch = '?'
			}
			lines[y] += string(ch)
		}
	}
	return lines
}

func checkImage(t *testing.T, name string, img *Image, want ...string) {
	t.Helper()
	if got := imageLines(img); !slices.Equal(got, want) {
		t.Errorf("%s: got\n%s\nwant\n%s", name, strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// TestImageSaveLoad is a port of CPImageTests.saveLoadTest, with the XP format added.
func TestImageSaveLoad(t *testing.T) {
	dim := MustDim(50, 50)
	canv := NewCanvas(dim, NewPixelBg('.', ColorGray3, ColorGray1))
	// The XP format uses this color for no background.
	bgs := slices.DeleteFunc(slices.Clone(ColorsXtermAll), func(c Color) bool { return c == Color{255, 0, 255} })
	canv.FillRect(NewRect(1, 1, MustDim(49, 49)), 0, func(_, _ int) Pixel {
		return NewPixelBg(rune(RandInt('!', '~')), Rand(ColorsXtermAll), Rand(bgs))
	})
	img := canv.Capture(canv.Rect())
	dir := t.TempDir()
	for name, save := range map[string]func(string, Color) error{
		"img.csv": img.SaveRexCSV, "img.xp": img.SaveRexXP,
	} {
		if err := save(filepath.Join(dir, name), ColorBlack); err != nil {
			t.Fatal(err)
		}
		got, err := LoadImage(os.DirFS(dir), name)
		if err != nil {
			t.Fatal(err)
		}
		if !got.SamePixels(img) || !got.Array2D().Equal(img.Array2D()) {
			t.Errorf("%s: loaded image is different", name)
		}
		if got.Origin() != name {
			t.Errorf("Origin = %q, want %q", got.Origin(), name)
		}
	}
}

func TestImageSaveDefaultBg(t *testing.T) {
	path := filepath.Join(t.TempDir(), "img.xp")
	if err := textImage("a?").SaveRexXP(path, ColorRed); err != nil {
		t.Fatal(err)
	}
	img, err := LoadImage(os.DirFS(filepath.Dir(path)), "img.xp")
	if err != nil {
		t.Fatal(err)
	}
	if got, want := img.Pixel(0, 0), NewPixelBg('a', ColorWhite, ColorRed); got != want {
		t.Errorf("got %v, want %v", got, want)
	}
	if got := img.Pixel(1, 0); got.Char != ' ' {
		t.Errorf("a transparent pixel should be saved as a space, got %v", got)
	}
}

func TestImageTxt(t *testing.T) {
	path := filepath.Join(t.TempDir(), "img.txt")
	if err := textImage("ab", "ü ", "  ").SaveTxt(path); err != nil {
		t.Fatal(err)
	}
	img, err := LoadImage(os.DirFS(filepath.Dir(path)), "img.txt")
	if err != nil {
		t.Fatal(err)
	}
	checkImage(t, "txt", img, "ab", "ü ", "  ")
}

// xpFile returns a compressed XP file with the given values after the version.
func xpFile(vals ...any) []byte {
	data := []byte{0xFF, 0xFF, 0xFF, 0xFF}
	for _, v := range vals {
		data, _ = binary.Append(data, binary.LittleEndian, v)
	}
	return gzipBytes(data)
}

func TestLoadRexXPLayers(t *testing.T) {
	white, black, clear := [3]byte{255, 255, 255}, [3]byte{}, [3]byte{255, 0, 255}
	data := xpFile(int32(2),
		int32(1), int32(2), int32('a'), white, black, int32('b'), white, black,
		int32(1), int32(2), int32(0), white, black, int32('c'), white, clear,
	)
	img, err := LoadImage(fstest.MapFS{"a.xp": {Data: data}}, "a.xp")
	if err != nil {
		t.Fatal(err)
	}
	checkImage(t, "layers", img, "a", "c")
	if _, ok := img.Pixel(0, 1).Bg(); ok {
		t.Error("RGB(255,0,255) should be no background")
	}
}

func TestLoadImageErrors(t *testing.T) {
	files := map[string][]byte{
		"img.png":     nil,
		"empty.csv":   nil,
		"header.csv":  []byte("X,Y\n"),
		"parts.csv":   []byte("X,Y\n0,0,32,0\n"),
		"number.csv":  []byte("X,Y\n0,z,32,0,0\n"),
		"neg.csv":     []byte("X,Y\n-1,0,32,0,0\n"),
		"nogzip.xp":   []byte("abc"),
		"short.xp":    gzipBytes([]byte{1, 2}),
		"nolayers.xp": xpFile(int32(0)),
		"nosize.xp":   xpFile(int32(1), int32(1)),
		"nopixels.xp": xpFile(int32(1), int32(1<<30), int32(1<<30)),
		"negsize.xp":  xpFile(int32(1), int32(-1), int32(1)),
		"larger.xp":   xpFile(int32(2), int32(0), int32(0), int32(1), int32(1), make([]byte, 10)),
	}
	fsys := fstest.MapFS{}
	for name, data := range files {
		fsys[name] = &fstest.MapFile{Data: data}
	}
	for name := range files {
		if _, err := LoadImage(fsys, name); err == nil || !strings.Contains(err.Error(), name) {
			t.Errorf("%s: got error %v, want one with the file name", name, err)
		}
	}
	if _, err := LoadImage(fsys, "missing.xp"); err == nil {
		t.Error("a missing file should return an error")
	}
}

// TestImageSamePixels is a port of CPImageTests.sameAsTest, with different images added.
func TestImageSamePixels(t *testing.T) {
	img := ImageFromPixels(StyledString("test image", ColorWhite))
	same := ImageFromPixels(StyledString("test image", ColorWhite))
	if img.ID() == same.ID() {
		t.Error("images should have different IDs")
	}
	if !img.SamePixels(same) {
		t.Error("images should have the same pixels")
	}
	for _, other := range []*Image{textImage("test imagE"), textImage("test"), textImage("test image", "")} {
		if img.SamePixels(other) {
			t.Errorf("should not have the same pixels as %v", other)
		}
	}
}

// TestImageResize is a port of CPImageTests.resizeTest, with checks of the pixels.
func TestImageResize(t *testing.T) {
	img := textImage("abc", "def")
	px := NewPixel('.', ColorRed)
	checkImage(t, "larger", img.ResizeByDim(MustDim(7, 4), px), ".......", "..abc..", "..def..", ".......")
	checkImage(t, "smaller", img.ResizeByDim(MustDim(1, 2), px), "b", "e")
	checkImage(t, "odd difference", img.ResizeByDim(MustDim(4, 2), px), "abc.", "def.")

	for _, tt := range []struct {
		in   Insets
		want []string
	}{
		{Insets{1, 2, 1, 1}, []string{"......", "..abc.", "..def.", "......"}},
		{Insets{-1, 2, 1, -2}, []string{"..d", "..."}},
	} {
		got, err := img.ResizeByInsets(tt.in, px)
		if err != nil {
			t.Fatal(err)
		}
		checkImage(t, tt.in.String(), got, tt.want...)
	}
	if _, err := img.ResizeByInsets(NewInsets(-2, 0), px); err == nil {
		t.Error("removing more than the width should return an error")
	}
}

func TestImageReplaceBg(t *testing.T) {
	img := textImage(
		"  xxx ",
		" x x x",
		"  xxx ",
	)
	checkImage(t, "TrimBg", img.TrimBg(),
		"??xxx?",
		"?x x x",
		"??xxx?",
	)
	// Enclosed pixels are replaced if they are next to a pixel equal to the new one.
	checkImage(t, "seed inside", textImage("xxxxx", "x? .x", "xxxxx").TrimBg(), "xxxxx", "x??.x", "xxxxx")
}

func TestImageAntialias(t *testing.T) {
	isBlank := func(px Pixel) bool { return px.Char == ' ' }
	checkImage(t, "Antialias", textImage(
		"  xx  ",
		" xxxx ",
		"xxxxxx",
		" xxxx ",
		"  xx  ",
		"x     ",
	).Antialias(isBlank),
		"  db  ",
		" dxxb ",
		"<xxxx>",
		" YxxF ",
		"  YF  ",
		"@     ",
	)
}

func TestImageFlip(t *testing.T) {
	checkImage(t, "HorFlip", textImage(`/(a7`, `'e_g`).HorFlip(), `\a)\`, `e_g'`)
	checkImage(t, "VerFlip", textImage(`/V.`, `-b"`).VerFlip(), `-p,`, `\^.`)
	checkImage(t, "single pixel", textImage("<").HorFlip(), ">")
}

func TestImageStitch(t *testing.T) {
	a, b := textImage("ab", "?c"), textImage("def")
	checkImage(t, "StitchBelow", a.StitchBelow(b, XRayPixel), "ab?", "?c?", "def")
	checkImage(t, "StitchRight", a.StitchRight(b, NewPixel('.', ColorRed)), "abdef", ".c...")
	if bg, _ := a.StitchBelow(b, NewPixelBg('.', ColorRed, ColorBlue)).Pixel(0, 0).Bg(); bg != ColorBlue {
		t.Errorf("Bg = %v, want the one of the background pixel", bg)
	}
}

func TestImageSplitAndTrim(t *testing.T) {
	img := textImage("abcd", "efgh")
	parts, err := img.Split(2, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(parts) != 2 {
		t.Fatalf("got %d parts", len(parts))
	}
	checkImage(t, "part 0", parts[0], "ab", "ef")
	checkImage(t, "part 1", parts[1], "cd", "gh")
	if _, err := img.Split(3, 2); err == nil {
		t.Error("an uneven split should return an error")
	}
	checkImage(t, "Trim", textImage("   ", " a ").Trim(func(px Pixel) bool { return px.Char == ' ' }), "a")
}

func TestImageSkin(t *testing.T) {
	calls := 0
	img := textImage("ab").Skin(func(px Pixel, x, _ int) Pixel {
		calls++
		return px.WithChar(px.Char + rune(x))
	})
	if calls != 0 {
		t.Error("the skin should not be called before a pixel is read")
	}
	cp := img.Copy()
	checkImage(t, "Skin", cp, "ac")
	checkImage(t, "Skin again", cp, "ac")
	if calls != 2 {
		t.Errorf("a copy should not call the skin again, got %d calls", calls)
	}
}

func TestVertAndHorImage(t *testing.T) {
	a, b, c := textImage("a"), textImage("bcd"), textImage("e", "f")
	checkImage(t, "VertImage", VertImage(a, b, c), "a??", "bcd", "e??", "f??")
	checkImage(t, "HorImage", HorImage(a, b, c), "abcde", "????f")
	checkImage(t, "one image", VertImage(b), "bcd")
	expectPanic(t, "VertImage", func() { VertImage() })
	expectPanic(t, "HorImage", func() { HorImage() })
}

func TestImageCopyRect(t *testing.T) {
	img := textImage("abc", "def", "ghi")
	checkImage(t, "part", img.CopyRect(testRect(1, 1, 2, 2)), "ef", "hi")
	checkImage(t, "outside", img.CopyRect(testRect(2, 2, 2, 2)), "abc", "def", "ghi")
}
