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
	"bytes"
	"errors"
	"fmt"
	"math/rand/v2"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/nivanov/ghostplay/internal/ansi"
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
	screen  *emulator
	drawn   int // Number of characters in the last write.
	sizeErr error
	outErr  error
}

func (d *fakeDevice) Size() (int, int, error)              { return d.w, d.h, d.sizeErr }
func (d *fakeDevice) SetTitle(string) error                { return nil }
func (d *fakeDevice) ReadChar(time.Duration) (rune, error) { return 0, nil }
func (d *fakeDevice) Close() error                         { return nil }

func (d *fakeDevice) Write(p []byte) (int, error) {
	if d.outErr != nil {
		return 0, d.outErr
	}
	if d.screen == nil || d.chars.Dim() != MustDim(d.w, d.h) {
		d.screen = newEmulator(d.w, d.h, 1)
		d.chars = NewFilledArray2D(MustDim(d.w, d.h), '?')
	}
	d.drawn = d.screen.write(p)
	for i, c := range d.screen.cells {
		if c.ch != "" {
			ch, _ := utf8.DecodeRuneInString(c.ch)
			d.chars.Set(i%d.w, i/d.w, ch)
		}
	}
	return len(p), nil
}

// cell is one column of a row of the [emulator].
type cell struct {
	ch     string // The character and the ones that combine with it, or "" for the right half of a wide one.
	fg, bg string // The parameters of the color sequences, "" for the default.
}

// emulator is the part of a terminal that the engine needs: cursor positions, colors,
// synchronized output, characters of 0, 1 and 2 columns, and wrapping at the end of a row.
type emulator struct {
	w, h      int
	ambiguous int // Columns of the characters whose width depends on the terminal.
	cells     []cell
	x, y      int
	wrap      bool // Whether the next character goes to the next row.
	fg, bg    string
	sync      bool
	errs      []string // Sequences that it doesn't know.
}

func newEmulator(w, h, ambiguous int) *emulator {
	e := &emulator{w: w, h: h, ambiguous: ambiguous, cells: make([]cell, w*h)}
	for i := range e.cells {
		e.cells[i].ch = "?"
	}
	return e
}

var csiSequence = regexp.MustCompile(`^\x1b\[(\??)([\d;]*)([a-zA-Z])`)

func (e *emulator) width(ch rune) int {
	switch {
	case ch < ' ' || ch == 0x7f || ch >= 0x300 && ch <= 0x36f || ch == 0x200d || ch == 0xfe0f:
		return 0
	case ch >= 0x2e80 && ch <= 0x9fff || ch >= 0x1f300 && ch <= 0x1f9ff:
		return 2
	case ch >= 0x2500 && ch <= 0x25a1:
		return e.ambiguous
	default:
		return 1
	}
}

// write handles the output of a program and returns the number of characters in it.
func (e *emulator) write(p []byte) (chars int) {
	for s := string(p); s != ""; {
		if s[0] == '\x1b' {
			m := csiSequence.FindStringSubmatch(s)
			if m == nil {
				e.errs = append(e.errs, fmt.Sprintf("%q", s[:min(len(s), 12)]))
				s = s[1:]
				continue
			}
			s = s[len(m[0]):]
			e.control(m[1]+m[3], m[2])
			continue
		}
		ch, n := utf8.DecodeRuneInString(s)
		s = s[n:]
		chars++
		e.print(ch)
	}
	return chars
}

func (e *emulator) control(kind, params string) {
	switch {
	case kind == "H":
		var row, col int
		fmt.Sscanf(params, "%d;%d", &row, &col)
		e.x, e.y = min(col, e.w)-1, min(row, e.h)-1
		e.wrap = false
	case kind == "m" && params == "0":
		e.fg, e.bg = "", ""
	case kind == "m" && params == "49":
		e.bg = ""
	case kind == "m" && strings.HasPrefix(params, "38;"):
		e.fg = params
	case kind == "m" && strings.HasPrefix(params, "48;"):
		e.bg = params
	case kind == "?h" && params == "2026":
		e.sync = true
	case kind == "?l" && params == "2026":
		e.sync = false
	case kind == "?l" && params == "25":
	default:
		e.errs = append(e.errs, kind+" "+params)
	}
}

func (e *emulator) print(ch rune) {
	w := e.width(ch)
	if w == 0 { // It combines with the character before the cursor.
		x := e.x - 1
		if e.wrap {
			x = e.x
		}
		for x > 0 && e.cells[e.y*e.w+x].ch == "" {
			x--
		}
		if x >= 0 && ch >= ' ' {
			e.cells[e.y*e.w+x].ch += string(ch)
		}
		return
	}
	if e.wrap || e.x+w > e.w {
		e.x, e.wrap = 0, false
		if e.y++; e.y == e.h { // Scroll.
			e.y--
			e.cells = append(e.cells[e.w:], make([]cell, e.w)...)
		}
	}
	if w > e.w {
		return
	}
	row := e.cells[e.y*e.w : (e.y+1)*e.w]
	// The other half of a wide character that is overwritten becomes empty.
	if row[e.x].ch == "" && e.x > 0 {
		row[e.x-1].ch = " "
	}
	if end := e.x + w; end < e.w && row[end].ch == "" {
		row[end].ch = " "
	}
	row[e.x] = cell{string(ch), e.fg, e.bg}
	if w == 2 {
		row[e.x+1] = cell{"", e.fg, e.bg}
	}
	if e.x+w == e.w {
		e.x, e.wrap = e.w-1, true
	} else {
		e.x += w
	}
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
	if got, want := tm.buf.String(), "\x1b[?2026h\x1b[?25l\x1b[1;1H"+scr.BgPixel().ANSI()+"\x1b[?2026l"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	dev.check(t, "one pixel", 1, ".")
}

// A frame without changes has no synchronized output.
func TestTerminalRenderNoChanges(t *testing.T) {
	tm, dev := newTestTerminal(5, 3)
	rec := &recorder{fakeDevice: dev}
	tm.terminalDevice = rec
	scr := newLetterScreen()
	for range 2 {
		if err := tm.render(scr, scr.rect(), false); err != nil {
			t.Fatal(err)
		}
	}
	if got, want := string(rec.last), "\x1b[?25l"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// recorder is a [fakeDevice] that keeps the last write.
type recorder struct {
	*fakeDevice
	last []byte
}

func (r *recorder) Write(p []byte) (int, error) {
	r.last = append(r.last[:0], p...)
	return r.fakeDevice.Write(p)
}

func TestTerminalRenderRuns(t *testing.T) {
	red, blue := ColorRed, ColorBlue
	fg, bg, bg2 := ColorWhite.FgANSI(), blue.BgANSI(), red.BgANSI()
	tests := []struct {
		name string
		row  []Pixel
		want string
	}{
		{"equal colors", []Pixel{
			NewPixelBg('a', ColorWhite, blue), NewPixelBg('b', ColorWhite, blue), NewPixelBg('c', ColorWhite, blue),
		}, "\x1b[1;1H\x1b[0m" + fg + bg + "abc"},
		{"new background", []Pixel{
			NewPixelBg('a', ColorWhite, blue), NewPixelBg('b', ColorWhite, red), NewPixelBg('c', red, red),
		}, "\x1b[1;1H\x1b[0m" + fg + bg + "a" + bg2 + "b" + red.FgANSI() + "c"},
		{"without background", []Pixel{
			NewPixel('a', ColorWhite), NewPixelBg('b', ColorWhite, ColorBlack), NewPixel('c', ColorWhite), NewPixel('d', ColorWhite),
		}, "\x1b[1;1H\x1b[0m" + fg + "a" + ColorBlack.BgANSI() + "b\x1b[49mcd"},
		{"other widths", []Pixel{
			NewPixel('a', ColorWhite), NewPixel('▀', ColorWhite), NewPixel('b', ColorWhite), NewPixel('c', ColorWhite),
		}, "\x1b[1;1H\x1b[0m" + fg + "a\x1b[1;2H▀\x1b[1;3Hbc"},
	}
	for _, tt := range tests {
		tm, _ := newTestTerminal(len(tt.row), 1)
		scr := newTestScreen(len(tt.row), 1)
		for x, px := range tt.row {
			scr.SetZPixel(x, 0, ZPixel{Px: px})
		}
		if err := tm.render(scr, scr.rect(), false); err != nil {
			t.Fatal(err)
		}
		want := "\x1b[?2026h\x1b[?25l" + tt.want + "\x1b[?2026l"
		if got := tm.buf.String(); got != want {
			t.Errorf("%s: got %q, want %q", tt.name, got, want)
		}
	}
}

// oldWriter writes the position and both colors for each changed pixel, as the terminal
// did before. Its output is the reference for the shorter one.
type oldWriter struct {
	last *Array2D[Pixel]
	buf  bytes.Buffer
}

func (o *oldWriter) render(scr *screen) []byte {
	redraw := o.last == nil
	if redraw {
		o.last = NewArray2D[Pixel](scr.Dim())
	}
	o.buf.Reset()
	o.buf.WriteString(ansi.CursorHide)
	for x, y := range o.last.Rect().Points() {
		if px := scr.ZPixel(x, y).Px; redraw || px != o.last.Get(x, y) {
			o.buf.WriteString(ansi.CursorPos(x, y))
			o.buf.WriteString(px.ANSI())
			o.last.Set(x, y, px)
		}
	}
	return o.buf.Bytes()
}

func TestTerminalRenderSameAsOld(t *testing.T) {
	for _, mode := range []struct {
		name      string
		eightBit  bool
		ambiguous int
	}{{"24-bit", false, 1}, {"8-bit", true, 1}, {"wide ambiguous characters", false, 2}} {
		t.Run(mode.name, func(t *testing.T) {
			defer func(v bool) { force8BitColor = v }(force8BitColor)
			force8BitColor = mode.eightBit

			rnd := rand.New(rand.NewPCG(1, 2))
			chars := []rune{'a', 'b', ' ', '#', '~', '▀', '░', '│', 'é', '漢', '🙂', 0x301, 0x200d, 0}
			colors := []Color{ColorBlack, ColorWhite, ColorRed, NewColor(1, 2, 3)}
			pixel := func() Pixel {
				ch := chars[rnd.IntN(len(chars))]
				if rnd.IntN(2) == 0 {
					ch = 'x' // Longer runs.
				}
				fg := colors[rnd.IntN(len(colors))]
				if rnd.IntN(4) == 0 {
					return NewPixel(ch, fg)
				}
				return NewPixelBg(ch, fg, colors[rnd.IntN(len(colors))])
			}
			for pair := range 1000 {
				w, h := 1+rnd.IntN(12), 1+rnd.IntN(5)
				scr := newTestScreen(w, h)
				tm, _ := newTestTerminal(w, h)
				rec := &recorder{fakeDevice: tm.terminalDevice.(*fakeDevice)}
				tm.terminalDevice = rec
				old := &oldWriter{}
				want, got := newEmulator(w, h, mode.ambiguous), newEmulator(w, h, mode.ambiguous)
				for frame := range 2 {
					changes := 1 + rnd.IntN(10) // Out of 10.
					for x, y := range scr.rect().Points() {
						if frame == 0 || rnd.IntN(10) < changes {
							scr.SetZPixel(x, y, ZPixel{Px: pixel()})
						}
					}
					if err := tm.render(scr, scr.rect(), false); err != nil {
						t.Fatal(err)
					}
					want.write(old.render(scr))
					got.write(rec.last)
					if !slices.Equal(got.cells, want.cells) {
						t.Fatalf("pair %d, frame %d, %dx%d:\ngot  %v\nwant %v\noutput %q",
							pair, frame, w, h, got.cells, want.cells, rec.last)
					}
					if got.sync || len(got.errs) > 0 {
						t.Fatalf("pair %d: synchronized %v, unknown sequences %v", pair, got.sync, got.errs)
					}
					// Another writer moves the cursor and changes the colors.
					const other = "\x1b[2;3H\x1b[38;2;9;9;9m\x1b[48;2;8;8;8m"
					want.write([]byte(other))
					got.write([]byte(other))
				}
			}
		})
	}
}

// TestTerminalRenderScrollingBytes logs the bytes per frame of a picture that scrolls by 2
// columns per frame. Run it with -v to see them.
func TestTerminalRenderScrollingBytes(t *testing.T) {
	const w, h = 96, 41
	shade := func(n int) Color { return NewColor(uint8(100+n%97), uint8(60+n%89), uint8(20+n%83)) }
	// Flat sky in bands, and below it tiles of 6x3 with one color and a pattern on the edges.
	tiles := func(x, y int) Pixel {
		if y < 20 || (x/6+y/3)%4 == 0 && y < 32 {
			return NewPixelBg(' ', ColorWhite, NewColor(100, 150, uint8(200+y/8)))
		}
		base, edge := NewColor(180, 100, 40), NewColor(100, 50, 20)
		switch {
		case y%3 == 0:
			return NewPixelBg('▀', edge, base)
		case x%6 == 0:
			return NewPixelBg('|', edge, base)
		case x%6 == 3 && y%3 == 1:
			return NewPixelBg('.', edge, base)
		}
		return NewPixelBg(' ', edge, base)
	}
	textured := func(x, y int) Pixel {
		return NewPixelBg([]rune{'░', '▒', '.', ':'}[(x*7+y*3)%4], shade(x*31+y*17), shade(x*13+y*41))
	}
	for _, pic := range []struct {
		name string
		px   func(x, y int) Pixel
	}{{"flat areas and textured tiles", tiles}, {"texture in each character", textured}} {
		tm, _ := newTestTerminal(w, h)
		tm.terminalDevice = discardDevice{tm.terminalDevice.(*fakeDevice)}
		scr := newTestScreen(w, h)
		old := &oldWriter{}
		var before, after int
		const frames = 60
		for frame := range frames + 1 {
			scr.canvas().FillRect(scr.rect(), 0, func(x, y int) Pixel { return pic.px(x+2*frame, y) })
			n := len(old.render(scr))
			if err := tm.render(scr, scr.rect(), false); err != nil {
				t.Fatal(err)
			}
			if frame > 0 { // The first frame writes everything.
				before += n
				after += tm.buf.Len()
			}
		}
		t.Logf("%s: %d bytes per frame before, %d after", pic.name, before/frames, after/frames)
		if after >= before {
			t.Errorf("%s: the output is not shorter", pic.name)
		}
	}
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
