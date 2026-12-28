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

import "testing"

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

// The expected results of lines, circles and Fill are the same as in Scala.

func newTestCanvas(w, h int) *Canvas {
	return NewCanvas(MustDim(w, h), NewPixelBg('.', ColorWhite, ColorBlack))
}

func checkCanvas(t *testing.T, name string, c *Canvas, want ...string) {
	t.Helper()
	checkImage(t, name, c.Capture(c.Rect()), want...)
}

func solid(ch rune) PixelFunc { return SolidPixel(NewPixel(ch, ColorWhite)) }

func keepPixel(p PosPixel) Pixel { return p.Px }

func TestCanvasDrawPixel(t *testing.T) {
	c := newTestCanvas(3, 1)
	c.DrawPixel(NewPixelBg('a', ColorWhite, ColorRed), 0, 0, 5)
	c.DrawPixel(NewPixel('b', ColorWhite), 0, 0, 4)
	checkCanvas(t, "smaller z", c, "a..")
	c.DrawPixel(NewPixel('c', ColorWhite), 0, 0, 5)
	if got, want := c.ZPixel(0, 0), (ZPixel{NewPixelBg('c', ColorWhite, ColorRed), 5}); got != want {
		t.Errorf("got %v, want %v with the old background color", got, want)
	}
	c.DrawPixel(XRayPixel, 0, 0, 9)
	c.DrawPixel(NewPixel('d', ColorWhite), 3, 0, 9)
	c.DrawPixel(NewPixel('d', ColorWhite), 0, -1, 9)
	checkCanvas(t, "ignored pixels", c, "c..")
}

func TestCanvasClip(t *testing.T) {
	bgPx := NewPixel('.', ColorWhite)
	pane := newArrayPane(NewFilledArray2D(MustDim(4, 3), ZPixel{Px: bgPx}), bgPx)
	c := newCanvas(pane, NewRect(1, 1, MustDim(10, 10)))
	if got, want := c.ClipRect(), NewRect(1, 1, MustDim(3, 2)); got != want {
		t.Errorf("ClipRect = %v, want %v", got, want)
	}
	c.DrawImage(textImage("abcd", "efgh", "ijkl"), 0, 0, 0)
	checkCanvas(t, "clip", c, "....", ".fgh", ".jkl")
}

func TestCanvasDrawImage(t *testing.T) {
	c := newTestCanvas(3, 2)
	c.DrawImage(textImage("ab", "?d"), -1, 0, 0)
	c.DrawImage(textImage("ef"), 2, 1, 0)
	checkCanvas(t, "DrawImage", c, "b..", "d.e")
}

func TestCanvasDrawLine(t *testing.T) {
	c := newTestCanvas(6, 4)
	c.DrawLine(Int2{0, 0}, Int2{5, 2}, 0, CyclePixels(StyledString("abc", ColorWhite)...))
	c.DrawLine(Int2{5, 3}, Int2{5, 3}, 0, solid('x'))
	c.DrawLine(Int2{-5, 3}, Int2{1, 3}, 0, solid('y'))
	checkCanvas(t, "DrawLine", c, "ab....", "..ca..", "....bc", "yy...x")
}

func TestCanvasDrawArtLine(t *testing.T) {
	tests := []struct {
		name  string
		a, b  Int2
		style ArtStyle
		want  []string
	}{
		{"block up", Int2{0, 3}, Int2{11, 0}, ArtBlock,
			[]string{"..........__", "......___/..", "..___/......", "_/.........."}},
		{"smooth up", Int2{0, 3}, Int2{11, 0}, ArtSmooth,
			[]string{"..........__", "......_,-'..", ".._,-'......", "_/.........."}},
		{"smooth down", Int2{0, 0}, Int2{11, 3}, ArtSmooth,
			[]string{"__..........", "..`-._......", "......`-._..", "..........\\_"}},
		{"vertical", Int2{0, 9}, Int2{0, -9}, ArtSmooth,
			[]string{"|...........", "|...........", "|...........", "|..........."}},
	}
	for _, tt := range tests {
		c := newTestCanvas(12, 4)
		c.DrawArtLine(tt.a, tt.b, 0, tt.style, keepPixel)
		checkCanvas(t, tt.name, c, tt.want...)
	}

	c := NewCanvas(MustDim(1, 1), NewPixelBg('x', ColorWhite, ColorBlack))
	c.DrawArtLine(Int2{}, Int2{}, 0, ArtSmooth, func(p PosPixel) Pixel { return p.Px.WithFg(ColorRed) })
	if got, want := c.ZPixel(0, 0).Px, NewPixelBg('.', ColorRed, ColorBlack); got != want {
		t.Errorf("single point: got %v, want %v", got, want)
	}
}

func TestVectorEnd(t *testing.T) {
	for deg, want := range map[float32]Int2{0: {30, 5}, 90: {10, 15}, 180: {-10, 5}, 270: {10, -5}, 45: {24, 12}} {
		if got := VectorEnd(Int2{10, 5}, deg, 10, 2, 1); got != want {
			t.Errorf("VectorEnd(%v) = %v, want %v", deg, got, want)
		}
	}
}

func TestCanvasDrawCircle(t *testing.T) {
	c := newTestCanvas(15, 7)
	r := c.DrawCircle(Int2{7, 3}, 3, 0, DefaultCircle, solid('x'))
	if want := NewRect(2, 0, MustDim(11, 7)); r != want {
		t.Errorf("bounds = %v, want %v", r, want)
	}
	checkCanvas(t, "DrawCircle", c,
		"....xxxxxxx....",
		"..xx.......xx..",
		"..x.........x..",
		"..x.........x..",
		"..x.........x..",
		"..xx.......xx..",
		"....xxxxxxx....",
	)
	if r := c.DrawCircle(Int2{-50, 0}, 3, 0, DefaultCircle, solid('x')); !r.IsEmpty() {
		t.Errorf("bounds outside the canvas = %v, want an empty rectangle", r)
	}
	if r := c.DrawCircle(Int2{7, 3}, 0, 0, DefaultCircle, solid('x')); !r.IsEmpty() {
		t.Errorf("bounds with radius 0 = %v, want an empty rectangle", r)
	}
}

// TestCanvasAntialias checks that all four corners are treated in the same way. In Scala
// they are not, because the canvas is changed while its pixels are checked.
func TestCanvasAntialias(t *testing.T) {
	c := newTestCanvas(6, 5)
	c.DrawImage(textImage("?xx?", "xxxx", "xxxx", "?xx?"), 1, 0, 3)
	c.Antialias(NewRect(-5, -5, MustDim(50, 50)), func(px Pixel) bool { return px.Char != 'x' })
	checkCanvas(t, "Antialias", c, "..db..", ".dxxb.", ".YxxF.", "..YF..", "......")
	if z := c.ZPixel(2, 0).Z; z != 3 {
		t.Errorf("Z = %d, want 3", z)
	}
}

func TestCanvasDrawBorder(t *testing.T) {
	c := newTestCanvas(6, 4)
	b := NewBorder("12345678", func(ch rune) Pixel { return NewPixel(ch, ColorWhite) })
	c.DrawBorder(NewRect(1, 0, MustDim(4, 3)), 0, b, nil)
	c.DrawPixels(StyledString("ab", ColorWhite), 2, 0, 0)
	checkCanvas(t, "DrawBorder", c, ".2ab8.", ".3..7.", ".4556.", "......")

	c = newTestCanvas(3, 3)
	px := func(ch rune) Pixel { return NewPixel(ch, ColorWhite) }
	c.DrawBorder(c.Rect(), 0, SimpleBorder(px('|'), px('-'), px('+')), func(px Pixel, x, y int) Pixel {
		if x == 1 && y == 2 {
			return px.WithChar('=')
		}
		return px
	})
	checkCanvas(t, "SimpleBorder with skin", c, "+-+", "|.|", "+=+")

	c.DrawRect(Rect{X: 1, Y: 1}, 9, solid('x'))
	checkCanvas(t, "empty rectangle", c, "+-+", "|.|", "+=+")
}

func TestCanvasFill(t *testing.T) {
	c := newTestCanvas(6, 5)
	c.DrawRect(NewRect(0, 0, MustDim(5, 4)), 7, solid('*'))
	isBorder := func(zpx ZPixel) bool { return zpx.Px.Char == '*' }
	calls := 0
	c.Fill(2, 2, isBorder, func(_, _ int) Pixel {
		calls++
		return NewPixel('x', ColorWhite)
	})
	checkCanvas(t, "inside", c, "*****.", "*xxx*.", "*xxx*.", "*****.", "......")
	if calls != 6 {
		t.Errorf("the pixel function was called %d times, want once for each of 6 pixels", calls)
	}
	c.Fill(5, 0, isBorder, solid('y'))
	c.Fill(-1, 0, isBorder, solid('z'))
	checkCanvas(t, "outside", c, "*****y", "*xxx*y", "*xxx*y", "*****y", "yyyyyy")
}

func TestCanvasCapture(t *testing.T) {
	c := newTestCanvas(3, 2)
	c.DrawPixels(StyledString("ab", ColorWhite), 0, 0, 1)
	c.DrawPixels(StyledString("cd", ColorWhite), 0, 1, 2)
	checkImage(t, "partly outside", c.Capture(NewRect(1, -1, MustDim(3, 3))), "???", "b.?", "d.?")
	checkImage(t, "one z-index", c.Capture(c.Rect(), 2), "???", "cd?")
	checkImage(t, "two z-indexes", c.Capture(c.Rect(), 1, 2), "ab?", "cd?")
}

func TestCanvasInversePixel(t *testing.T) {
	c := newTestCanvas(2, 1)
	c.DrawPixel(NewPixelBg('a', ColorRed, ColorBlue), 1, 0, 7)
	c.InversePixel(1, 0)
	if got, want := c.ZPixel(1, 0), (ZPixel{NewPixelBg('a', ColorBlue, ColorRed), 7}); got != want {
		t.Errorf("got %v, want %v", got, want)
	}
	c.InversePixel(2, 0) // Outside, does nothing.
}

func TestCanvasCopyRect(t *testing.T) {
	draw := func() *Canvas {
		c := newTestCanvas(5, 3)
		c.DrawImage(textImage("abc", "def"), 0, 0, 1)
		return c
	}
	c := draw()
	c.CopyRect(testRect(1, 0, 2, 2), 3, 1)
	checkCanvas(t, "separate", c, "abc..", "defbc", "...ef")
	c = draw()
	c.CopyRect(testRect(0, 0, 3, 2), 1, 1)
	checkCanvas(t, "overlapping", c, "abc..", "dabc.", ".def.")
	c = draw()
	c.CopyRect(testRect(-1, 0, 3, 1), 2, 2)
	checkCanvas(t, "partly outside", c, "abc..", "def..", "...ab")
	c = draw()
	c.DrawPixel(NewPixel('x', ColorWhite), 3, 0, 2)
	c.CopyRect(testRect(0, 0, 2, 1), 3, 0)
	checkCanvas(t, "larger z", c, "abcxb", "def..", ".....")
}

func TestEndPixels(t *testing.T) {
	c := newTestCanvas(5, 2)
	px := func(ch rune) Pixel { return NewPixel(ch, ColorWhite) }
	a, b := Int2{0, 0}, Int2{3, 0}
	c.DrawLine(a, b, 0, EndPixels(a, b, px('<'), px('-'), px('>')))
	c.DrawLine(Int2{4, 1}, Int2{4, 1}, 0, EndPixels(Int2{4, 1}, Int2{4, 1}, px('<'), px('-'), px('>')))
	checkCanvas(t, "EndPixels", c, "<-->.", "....<")
}

// TestPixelsOfShapes checks that drawing the returned pixels gives the same result as drawing the
// shape.
func TestPixelsOfShapes(t *testing.T) {
	a, b := Int2{0, 5}, Int2{12, 1}
	pts := []Int2{a, b, {14, 6}}
	pxf := solid('x')
	tests := []struct {
		name string
		draw func(c *Canvas)
		pxs  []PosPixel
	}{
		{"LinePixels", func(c *Canvas) { c.DrawLine(a, b, 0, pxf) }, LinePixels(a, b, pxf)},
		{"PolylinePixels", func(c *Canvas) { c.DrawPolyline(pts, 0, pxf) }, PolylinePixels(pts, pxf)},
		{"CirclePixels", func(c *Canvas) { c.DrawCircle(Int2{7, 3}, 3, 0, DefaultCircle, pxf) },
			CirclePixels(Int2{7, 3}, 3, DefaultCircle, pxf)},
		{"ArtLinePixels", func(c *Canvas) { c.DrawArtLine(a, b, 0, ArtSmooth, keepPixel) },
			newTestCanvas(15, 7).ArtLinePixels(a, b, ArtSmooth, keepPixel)},
	}
	for _, tt := range tests {
		want, got := newTestCanvas(15, 7), newTestCanvas(15, 7)
		tt.draw(want)
		for _, p := range tt.pxs {
			got.DrawPixel(p.Px, p.X, p.Y, 0)
		}
		checkCanvas(t, tt.name, got, imageLines(want.Capture(want.Rect()))...)
	}
	line := LinePixels(a, b, pxf)
	if line[0].Pos() != a || line[len(line)-1].Pos() != b {
		t.Errorf("line goes from %v to %v", line[0].Pos(), line[len(line)-1].Pos())
	}
	if n, want := len(PolylinePixels(pts, pxf)), 13+6; n != want {
		t.Errorf("the polyline has %d pixels, want %d", n, want)
	}
	if pxs := PolylinePixels(pts[:1], pxf); len(pxs) != 0 {
		t.Errorf("a polyline with one point has pixels: %v", pxs)
	}
}
