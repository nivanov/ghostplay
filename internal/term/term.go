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

// Package term controls the terminal that the game runs in.
package term

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"runtime"
	"sync"
	"syscall"
	"time"

	"github.com/nivanov/ghostplay/internal/ansi"

	"golang.org/x/term"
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

// ErrTimeout is returned by [Terminal.ReadChar] if no key was pressed in time.
var ErrTimeout = errors.New("timeout")

// Terminal is the terminal of the process, in raw mode and on the alternate screen.
type Terminal struct {
	in, out *os.File
	state   *term.State  // Mode of the terminal before Open.
	restore func() error // Restores the output mode, see enableEscapes.
	signals chan os.Signal
	keys    chan rune
	done    chan struct{} // Closed by Close.

	keyReleases bool // Whether Open asked for key releases.

	mu     sync.Mutex // Guards closed and writing to out.
	closed bool
}

// Open puts the terminal into raw mode, saves the window title and the cursor position,
// and switches to an empty alternate screen with a hidden cursor. It returns an error if
// stdin or stdout is not a terminal.
//
// Call Close to restore the terminal. If the process gets an interrupt, SIGTERM or SIGHUP
// before that, the terminal is restored and the process exits. In raw mode Ctrl-C is an
// ordinary key and doesn't send an interrupt.
//
// If keyReleases is true, Open also asks the terminal to report key releases with the Kitty
// keyboard protocol, and to report when its window gets and loses the focus. A terminal without
// the protocol ignores it. One with the protocol sends its mode, and then other codes for the keys.
func Open(keyReleases bool) (*Terminal, error) { return open(os.Stdin, os.Stdout, keyReleases) }

func open(in, out *os.File, keyReleases bool) (*Terminal, error) {
	if !term.IsTerminal(int(in.Fd())) || !term.IsTerminal(int(out.Fd())) {
		return nil, errors.New("stdin and stdout must be a terminal")
	}
	t := newTerminal(in, out)
	t.keyReleases = keyReleases
	if _, _, err := t.Size(); err != nil {
		return nil, err
	}

	// Handle signals first, so that there is no moment when a signal ends the process
	// and leaves the terminal in raw mode.
	signal.Notify(t.signals, os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	state, err := term.MakeRaw(int(in.Fd()))
	if err != nil {
		signal.Stop(t.signals)
		return nil, fmt.Errorf("terminal raw mode: %w", err)
	}
	t.state = state
	if t.restore, err = enableEscapes(out); err != nil {
		signal.Stop(t.signals)
		return nil, errors.Join(err, term.Restore(int(in.Fd()), state))
	}
	go t.exitOnSignal()

	seq := ansi.WindowTitleSave + ansi.CursorSave + ansi.UseAltScreen + ansi.CursorHide + ansi.ClearScreen
	if keyReleases { // After the switch, because each screen has its own keyboard mode.
		seq += ansi.KeyboardModePush + ansi.KeyboardModeQuery + ansi.FocusEventsOn
	}
	if _, err := io.WriteString(t, seq); err != nil {
		t.Close()
		return nil, err
	}
	go t.readKeys(in)
	return t, nil
}

func newTerminal(in, out *os.File) *Terminal {
	return &Terminal{
		in:      in,
		out:     out,
		signals: make(chan os.Signal, 1),
		keys:    make(chan rune, 64),
		done:    make(chan struct{}),
	}
}

// Size returns the current width and height in characters.
func (t *Terminal) Size() (w, h int, err error) {
	w, h, err = term.GetSize(int(t.out.Fd()))
	if err != nil {
		return 0, 0, fmt.Errorf("terminal size: %w", err)
	}
	if w == 0 || h == 0 {
		return 0, 0, fmt.Errorf("terminal size is %dx%d", w, h)
	}
	return w, h, nil
}

// Write writes p to the terminal. In raw mode a newline doesn't return the cursor to the
// first column. After Close it returns [os.ErrClosed].
func (t *Terminal) Write(p []byte) (int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.closed {
		return 0, os.ErrClosed
	}
	return t.out.Write(p)
}

// SetTitle sets the window title. Close restores the original one.
func (t *Terminal) SetTitle(title string) error {
	_, err := io.WriteString(t, ansi.WindowTitle(title))
	return err
}

// ReadChar returns the next character from the keyboard. Keys such as arrows are several
// characters, starting with an escape. If there is no character within the timeout, it
// returns [ErrTimeout]. A timeout of 0 means no limit. After Close, or if stdin ends, it
// returns [io.EOF].
func (t *Terminal) ReadChar(timeout time.Duration) (rune, error) {
	var expired <-chan time.Time
	if timeout > 0 {
		expired = time.After(timeout)
	}
	select {
	case r, ok := <-t.keys:
		if !ok {
			return 0, io.EOF
		}
		return r, nil
	case <-t.done:
		return 0, io.EOF
	case <-expired:
		return 0, ErrTimeout
	}
}

// closeDelay is how long Close waits for the last key releases. Without it the release of the key
// that ended the game could end up as text in the shell.
const closeDelay = 50 * time.Millisecond

// Close restores the screen, the window title, the cursor and the mode of the terminal.
// Calling it again does nothing.
//
// A read from stdin can't be canceled, so if the process goes on after Close, the next
// key press is lost.
func (t *Terminal) Close() error {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.closed {
		return nil
	}
	t.closed = true
	var keysErr error
	if t.keyReleases { // Before the switch to the primary screen.
		_, keysErr = t.out.WriteString(ansi.FocusEventsOff + ansi.KeyboardModePop)
		time.Sleep(closeDelay)
	}
	close(t.done)

	// A frame that was only partly written may have left synchronized output on.
	seq := ansi.SyncOutputOff + ansi.WindowTitleRestore + ansi.UsePrimaryScreen + ansi.ResetAll + ansi.CursorRestore + ansi.CursorShow
	if runtime.GOOS == "windows" {
		seq += ansi.WindowsTermReset
	}
	_, writeErr := t.out.WriteString(seq)
	restoreErr := errors.Join(t.restore(), term.Restore(int(t.in.Fd()), t.state))
	signal.Stop(t.signals)
	return errors.Join(keysErr, writeErr, restoreErr)
}

func (t *Terminal) readKeys(in io.Reader) {
	defer close(t.keys)
	r := bufio.NewReader(in)
	for {
		c, _, err := r.ReadRune()
		if err != nil {
			return
		}
		select {
		case t.keys <- c:
		case <-t.done:
			return
		}
	}
}

func (t *Terminal) exitOnSignal() {
	select {
	case s := <-t.signals:
		t.Close()
		code := 1
		if n, ok := s.(syscall.Signal); ok {
			code = 128 + int(n) // The exit code that shells use for signals.
		}
		os.Exit(code)
	case <-t.done:
	}
}
