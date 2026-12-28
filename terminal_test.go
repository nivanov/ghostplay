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
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"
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

// fakeDevice is a terminal in memory. It keeps the characters that are on it.
type fakeDevice struct {
	w, h    int
	chars   *Array2D[rune]
	drawn   int // Number of characters in the last write.
	sizeErr error
	outErr  error
}

func (d *fakeDevice) Size() (int, int, error)              { return d.w, d.h, d.sizeErr }
func (d *fakeDevice) SetTitle(string) error                { return nil }
func (d *fakeDevice) ReadChar(time.Duration) (rune, error) { return 0, nil }
func (d *fakeDevice) Close() error                         { return nil }

var drawnChar = regexp.MustCompile(`\x1b\[(\d+);(\d+)H(?:\x1b\[[\d;]*m)+([^\x1b])`)

func (d *fakeDevice) Write(p []byte) (int, error) {
	if d.outErr != nil {
		return 0, d.outErr
	}
	if d.chars == nil || d.chars.Dim() != MustDim(d.w, d.h) {
		d.chars = NewFilledArray2D(MustDim(d.w, d.h), '?')
	}
	matches := drawnChar.FindAllStringSubmatch(string(p), -1)
	d.drawn = len(matches)
	for _, m := range matches {
		y, _ := strconv.Atoi(m[1])
		x, _ := strconv.Atoi(m[2])
		ch, _ := utf8.DecodeRuneInString(m[3])
		d.chars.Set(x-1, y-1, ch)
	}
	return len(p), nil
}

func (d *fakeDevice) check(t *testing.T, name string, drawn int, want ...string) {
	t.Helper()
	var got []string
	for y := range d.chars.Height() {
		got = append(got, string(d.chars.Row(y)))
	}
	if g, w := strings.Join(got, "\n"), strings.Join(want, "\n"); g != w {
		t.Errorf("%s: got\n%s\nwant\n%s", name, g, w)
	}
	if d.drawn != drawn {
		t.Errorf("%s: %d characters were written, want %d", name, d.drawn, drawn)
	}
}

func newTestTerminal(w, h int) (*terminal, *fakeDevice) {
	dev := &fakeDevice{w: w, h: h}
	return newTerminal(dev, ColorGray1), dev
}

// newLetterScreen returns a 5x3 screen with the letters from a to o.
func newLetterScreen() *screen {
	scr := newTestScreen(5, 3)
	scr.canvas().FillRect(scr.rect(), 0, func(x, y int) Pixel {
		return NewPixel('a'+rune(y*5+x), ColorWhite)
	})
	return scr
}

func TestTerminalRender(t *testing.T) {
	tm, dev := newTestTerminal(5, 3)
	scr := newLetterScreen()
	render := func(camera Rect, redraw bool) {
		t.Helper()
		if err := tm.render(scr, camera, redraw); err != nil {
			t.Fatal(err)
		}
	}
	render(scr.rect(), false)
	dev.check(t, "first frame", 15, "abcde", "fghij", "klmno")
	render(scr.rect(), false)
	dev.check(t, "same frame", 0, "abcde", "fghij", "klmno")

	scr.canvas().DrawPixel(NewPixel('X', ColorWhite), 1, 2, 0)
	scr.canvas().DrawPixel(NewPixel('a', ColorRed), 0, 0, 0)
	render(scr.rect(), false)
	dev.check(t, "two new pixels", 2, "abcde", "fghij", "kXmno")
	render(scr.rect(), true)
	dev.check(t, "redraw", 15, "abcde", "fghij", "kXmno")

	dev.w, dev.h = 8, 4
	render(scr.rect(), false)
	dev.check(t, "bigger terminal", 32, " abcde  ", " fghij  ", " kXmno  ", "        ")
	dev.w, dev.h = 3, 2
	render(scr.rect(), false)
	dev.check(t, "smaller terminal", 6, "abc", "fgh")

	render(NewRect(2, 1, MustDim(3, 2)), false)
	dev.check(t, "moved camera", 6, "hij", "mno")
	dev.w, dev.h = 2, 5
	render(NewRect(2, 1, MustDim(3, 2)), false)
	dev.check(t, "narrow and high terminal", 10, "  ", "hi", "mn", "  ", "  ")
}

func TestTerminalRenderOutput(t *testing.T) {
	tm, dev := newTestTerminal(1, 1)
	scr := newTestScreen(1, 1)
	if err := tm.render(scr, scr.rect(), false); err != nil {
		t.Fatal(err)
	}
	if got, want := tm.buf.String(), "\x1b[?25l\x1b[1;1H"+scr.BgPixel().ANSI(); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	dev.check(t, "one pixel", 1, ".")
}

func TestTerminalRenderErrors(t *testing.T) {
	tm, dev := newTestTerminal(5, 3)
	scr := newLetterScreen()

	dev.sizeErr = errors.New("no size")
	if err := tm.render(scr, scr.rect(), false); !errors.Is(err, dev.sizeErr) {
		t.Errorf("got error %v, want %v", err, dev.sizeErr)
	}
	dev.sizeErr, dev.outErr = nil, errors.New("no output")
	if err := tm.render(scr, scr.rect(), false); !errors.Is(err, dev.outErr) {
		t.Errorf("got error %v, want %v", err, dev.outErr)
	}
	dev.outErr = nil
	if err := tm.render(scr, scr.rect(), false); err != nil {
		t.Fatal(err)
	}
	dev.check(t, "after a failed write", 15, "abcde", "fghij", "klmno")

	expectPanic(t, "a camera outside the screen", func() {
		tm.render(scr, NewRect(1, 0, scr.Dim()), false)
	})
	expectPanic(t, "an empty camera", func() { tm.render(scr, Rect{}, false) })
}

func BenchmarkTerminalRedraw(b *testing.B) {
	tm := newTerminal(discardDevice{&fakeDevice{w: 200, h: 50}}, ColorBlack)
	scr := newTestScreen(200, 50)
	for b.Loop() {
		tm.render(scr, scr.rect(), true)
	}
}

type discardDevice struct{ *fakeDevice }

func (discardDevice) Write(p []byte) (int, error) { return len(p), nil }
