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
	"fmt"
	"io"
	"time"

	"github.com/nivanov/ghostplay/internal/ansi"
	"github.com/nivanov/ghostplay/internal/term"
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

// terminalDevice is the part of [term.Terminal] that the engine uses. Tests replace it,
// because they have no real terminal.
type terminalDevice interface {
	io.WriteCloser
	Size() (w, h int, err error)
	SetTitle(title string) error
	ReadChar(timeout time.Duration) (rune, error)
}

// terminal renders screens on the terminal. Only one goroutine can render, but
// SetTitle, ReadChar and Close can be called from others.
type terminal struct {
	terminalDevice
	bgPx Pixel           // For the area around the camera frame.
	last *Array2D[Pixel] // What is on the terminal now, or nil if that is not known.
	buf  bytes.Buffer
}

// openTerminal opens the terminal of the process. The background color is for the area
// around the camera frame, if the terminal is bigger. If keyReleases
// is true, the terminal is asked to report key releases. Call Close to restore the terminal.
func openTerminal(bg Color, keyReleases bool) (*terminal, error) {
	dev, err := term.Open(keyReleases)
	if err != nil {
		return nil, err
	}
	return newTerminal(dev, bg), nil
}

func newTerminal(dev terminalDevice, bg Color) *terminal {
	return &terminal{terminalDevice: dev, bgPx: NewPixelBg(' ', ColorBlack, bg)}
}

// dim returns the current dimension of the terminal.
func (t *terminal) dim() (Dim, error) {
	w, h, err := t.Size()
	if err != nil {
		return Dim{}, err
	}
	return NewDim(w, h)
}

// render draws the part of the screen inside camera. If the terminal is bigger, the part is
// centered. If the terminal is smaller, the right and bottom sides are cut off.
//
// Only the pixels that are different from the last call are written, except if redraw is
// true or the size of the terminal has changed. A frame with changes is written as
// synchronized output. It panics if camera is empty or not fully
// inside the screen.
func (t *terminal) render(scr *screen, camera Rect, redraw bool) error {
	if !scr.rect().ContainsRect(camera) {
		panic(fmt.Sprintf("ghostplay: camera %v is outside the screen %v", camera, scr.Dim()))
	}
	dim, err := t.dim()
	if err != nil {
		return err
	}
	if t.last == nil || t.last.Dim() != dim {
		t.last = NewArray2D[Pixel](dim)
		redraw = true
	}

	// The camera frame on the terminal.
	frame := Rect{
		max(dim.w-camera.dim.w, 0) / 2,
		max(dim.h-camera.dim.h, 0) / 2,
		Dim{min(dim.w, camera.dim.w), min(dim.h, camera.dim.h)},
	}
	t.buf.Reset()
	t.buf.WriteString(ansi.SyncOutputOn)
	t.buf.WriteString(ansi.CursorHide)

	// The position of the cursor and the colors on the terminal are not known at the start
	// of a frame, because others can write to the terminal between frames.
	var (
		last         Pixel // The last written pixel, if drawn is true.
		drawn        bool
		nextX, nextY int  // Where the cursor is, if cursorKnown is true.
		cursorKnown  bool // Whether the last character was 1 column wide.
	)
	for x, y := range t.last.Rect().Points() {
		px := t.bgPx
		if frame.Contains(x, y) {
			px = scr.ZPixel(x-frame.X+camera.X, y-frame.Y+camera.Y).Px
		}
		if redraw || px != t.last.Get(x, y) {
			// The position is also written before a character of another width, so that
			// it can't combine with the one before it.
			narrow := isOneColumn(px.Char)
			if !narrow || !cursorKnown || x != nextX || y != nextY {
				t.buf.WriteString(ansi.CursorPos(x, y))
			}
			t.writeColors(px, last, drawn)
			t.buf.WriteRune(px.Char)
			t.last.Set(x, y, px)
			last, drawn = px, true
			// After the last column the cursor doesn't move, but then no pixel has
			// the position nextX.
			nextX, nextY, cursorKnown = x+1, y, narrow
		}
	}
	out := t.buf.Bytes()
	if drawn {
		t.buf.WriteString(ansi.SyncOutputOff)
		out = t.buf.Bytes()
	} else {
		out = out[len(ansi.SyncOutputOn):] // Nothing to synchronize.
	}
	if _, err := t.Write(out); err != nil {
		t.last = nil
		return fmt.Errorf("terminal: %w", err)
	}
	return nil
}

// writeColors writes what changes the colors of last into the colors of px. If known is
// false, the colors on the terminal are not known.
func (t *terminal) writeColors(px, last Pixel, known bool) {
	if !known {
		t.buf.WriteString(ansi.ResetAll)
	}
	if !known || px.Fg != last.Fg {
		t.buf.WriteString(px.Fg.FgANSI())
	}
	switch {
	case px.hasBg:
		if !known || !last.hasBg || px.bg != last.bg {
			t.buf.WriteString(px.bg.BgANSI())
		}
	case known && last.hasBg:
		t.buf.WriteString(ansi.ResetBg)
	}
}

// isOneColumn reports whether ch is sure to take 1 column on all terminals. It is true only
// for printable ASCII. Other characters can be wide, have no width, or have a width that
// depends on the terminal, as most box drawing and block characters do.
func isOneColumn(ch rune) bool { return ch >= ' ' && ch <= '~' }
