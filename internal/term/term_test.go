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

package term

import (
	"errors"
	"io"
	"os"
	"reflect"
	"strings"
	"testing"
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

// TestOpen needs a real terminal, which "go test" doesn't have. To run it:
//
//	go test -c -o term.test ./internal/term && ./term.test -test.v
func TestOpen(t *testing.T) {
	if !term.IsTerminal(int(os.Stdin.Fd())) || !term.IsTerminal(int(os.Stdout.Fd())) {
		t.Skip("not a terminal")
	}
	before, err := term.GetState(int(os.Stdin.Fd()))
	if err != nil {
		t.Fatal(err)
	}
	tm, err := Open(true)
	if err != nil {
		t.Fatal(err)
	}
	raw, rawErr := term.GetState(int(os.Stdin.Fd()))
	titleErr := tm.SetTitle("Test")
	_, readErr := tm.ReadChar(time.Millisecond)
	closeErr := errors.Join(tm.Close(), tm.Close())
	after, afterErr := term.GetState(int(os.Stdin.Fd()))

	if err := errors.Join(rawErr, titleErr, closeErr, afterErr); err != nil {
		t.Error(err)
	}
	if readErr != ErrTimeout {
		t.Errorf("ReadChar returned %v, want ErrTimeout", readErr)
	}
	if reflect.DeepEqual(before, raw) {
		t.Error("Open didn't change the terminal mode")
	}
	if !reflect.DeepEqual(before, after) {
		t.Error("Close didn't restore the terminal mode")
	}
	if _, err := tm.Write([]byte("x")); err != os.ErrClosed {
		t.Errorf("Write after Close returned %v, want os.ErrClosed", err)
	}
	if _, err := tm.ReadChar(0); err != io.EOF {
		t.Errorf("ReadChar after Close returned %v, want io.EOF", err)
	}
}

func TestOpenNotTerminal(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	defer w.Close()
	if _, err := open(r, w, false); err == nil {
		t.Error("open should fail if the files are not a terminal")
	}
}

// Close turns synchronized output off. Restoring the mode fails, because pipes are not a
// terminal.
func TestCloseEndsSynchronizedOutput(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	tm := newTerminal(w, w)
	tm.state = &term.State{}
	tm.restore = func() error { return nil }
	tm.Close()
	w.Close()
	out, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(out), ansi.SyncOutputOff) {
		t.Errorf("Close wrote %q", out)
	}
}

func TestReadChar(t *testing.T) {
	r, w := io.Pipe()
	tm := newTerminal(nil, nil)
	go tm.readKeys(r)

	if _, err := tm.ReadChar(time.Millisecond); err != ErrTimeout {
		t.Errorf("got error %v, want ErrTimeout", err)
	}
	const keys = "a\x03\x1b[Aя"
	if _, err := io.WriteString(w, keys); err != nil {
		t.Fatal(err)
	}
	for _, want := range keys {
		if got, err := tm.ReadChar(0); err != nil || got != want {
			t.Errorf("got %q and error %v, want %q", got, err, want)
		}
	}
	w.Close()
	if _, err := tm.ReadChar(0); err != io.EOF {
		t.Errorf("got error %v, want io.EOF", err)
	}
}
