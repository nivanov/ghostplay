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
	"io"
	"testing"
	"testing/synctest"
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

func TestReadKey(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		press := newKeyPress
		unknown := press(KeyUnknown)
		tests := []struct {
			codes string
			want  []keyEvent
		}{
			{"a", []keyEvent{press(KeyLoA)}},
			{"A?", []keyEvent{press(KeyUpA), press(KeyQuestion)}},
			{"\x1b", []keyEvent{press(KeyEsc)}},
			{"\x1b[A\x1bOB", []keyEvent{press(KeyUp), press(KeyDown)}},
			{"\x1b[1;5Cq", []keyEvent{press(KeyCtrlRight), press(KeyLoQ)}},
			{"\x1b[24~", []keyEvent{press(KeyF12)}},
			{"\x1b[", []keyEvent{unknown}},
			{"\x1b[Zq", []keyEvent{unknown, press(KeyLoQ)}},
			{"\x1b[[A", []keyEvent{unknown}},
			{"ж", []keyEvent{unknown}},

			// Kitty keyboard protocol.
			{"\x1b[?31u", []keyEvent{{kind: keyMode, hasReleases: true}}},
			{"\x1b[?1u", []keyEvent{{kind: keyMode}}},
			{"\x1b[97;;97u\x1b[97;1:2;97u\x1b[97;1:3u", []keyEvent{
				press(KeyLoA), {kind: keyRepeat, key: KeyLoA, held: KeyLoA}, {kind: keyRelease, key: KeyLoA, held: KeyLoA},
			}},
			{"\x1b[1;1:2D\x1b[1;1:3D", []keyEvent{
				{kind: keyRepeat, key: KeyLeft, held: KeyLeft}, {kind: keyRelease, key: KeyLeft, held: KeyLeft},
			}},
			{"\x1b[97:65;2;65u", []keyEvent{{keyPress, KeyUpA, KeyLoA, false}}},
			{"\x1b[97;65u", []keyEvent{{keyPress, KeyUpA, KeyLoA, false}}},        // Caps Lock, no text.
			{"\x1b[49:33;2;33u", []keyEvent{{keyPress, KeyExcl, Key1, false}}},    // Shift-1.
			{"\x1b[49:33;2u", []keyEvent{{keyPress, KeyExcl, Key1, false}}},       // The same without text.
			{"\x1b[99;5u", []keyEvent{{keyPress, KeyCtrlC, KeyLoC, false}}},       // Ctrl-C.
			{"\x1b[99;133u", []keyEvent{{keyPress, KeyCtrlC, KeyLoC, false}}},     // With Num Lock.
			{"\x1b[1089::99;5u", []keyEvent{{keyPress, KeyCtrlC, KeyLoC, false}}}, // On a Cyrillic keyboard.
			{"\x1b[1092::97;;1092u", []keyEvent{{keyPress, KeyUnknown, KeyLoA, false}}},
			{"\x1b[1;129A", []keyEvent{press(KeyUp)}},
			{"\x1b[1;5:3D", []keyEvent{{keyRelease, KeyCtrlLeft, KeyLeft, false}}},
			{"\x1b[1;2D", []keyEvent{{keyPress, KeyUnknown, KeyLeft, false}}},
			{"\x1b[97;3u", []keyEvent{{keyPress, KeyUnknown, KeyLoA, false}}}, // Alt-A.
			{"\x1b[13u\x1b[9u\x1b[127u\x1b[27u\x1b[32;;32u", []keyEvent{
				press(KeyEnter), press(KeyTab), press(KeyBackspace), press(KeyEsc), press(KeySpace),
			}},
			{"\x1b[24;1:3~\x1b[13~\x1b[P", []keyEvent{{keyRelease, KeyF12, KeyF12, false}, press(KeyF3), press(KeyF1)}},
			{"\x1b[57417u\x1b[57404;129;53u", []keyEvent{press(KeyLeft), press(Key5)}}, // Number pad.
			{"\x1b[57441;2uq", []keyEvent{{}, press(KeyLoQ)}},                          // Shift alone.
			{"\x1b[57441;1:3u", []keyEvent{{kind: keyRelease}}},
			{"\x1b[57444;1:3u", []keyEvent{{kind: keyReset}}}, // Cmd.
			{"\x1b[I\x1b[O", []keyEvent{{}, {kind: keyReset}}},
		}
		for _, tt := range tests {
			dev := newGameDevice(1, 1)
			dev.press(tt.codes)
			for _, want := range tt.want {
				if got, err := readKey(dev); err != nil || got != want {
					t.Errorf("%q: got %+v and error %v, want %+v", tt.codes, got, err, want)
				}
			}
			if len(dev.keys) != 0 {
				t.Errorf("%q: %d characters are left", tt.codes, len(dev.keys))
			}
			dev.Close()
			if _, err := readKey(dev); err != io.EOF {
				t.Errorf("got error %v, want io.EOF", err)
			}
		}
	})
}

func TestKeyCodes(t *testing.T) {
	for key := range KeyboardKey(numKeyboardKeys) {
		for _, code := range key.info().codes {
			if n := len([]rune(code)); n > maxKeyCode {
				t.Errorf("the code of %v has %d characters, more than maxKeyCode", key, n)
			}
		}
	}
}

func TestKeysDown(t *testing.T) {
	const (
		on        = "\x1b[?31u"
		enterUp   = "\x1b[13;1:3u"
		left      = "\x1b[D"
		leftAgain = "\x1b[1;1:2D"
		leftUp    = "\x1b[1;1:3D"
		right     = "\x1b[C"
		rightUp   = "\x1b[1;1:3C"
		space     = "\x1b[32;;32u"
		shiftA    = "\x1b[97:65;2;65u"
		aUp       = "\x1b[97;1:3u"
		focusLost = "\x1b[O"
	)
	playTest(t, func(e *Engine, dev *gameDevice) error {
		// The codes that arrive before each frame, and what the game sees on it.
		frames := []struct {
			codes   string
			last    KeyboardKey // Of Left and Right.
			pressed KeyboardKey
		}{
			{left, KeyUnknown, KeyLeft}, // The terminal has not answered yet.
			{on + enterUp + left, KeyLeft, KeyLeft},
			{"", KeyLeft, KeyUnknown},
			{right, KeyRight, KeyRight}, // Both are down, the last one wins.
			{leftAgain, KeyRight, KeyLeft},
			{rightUp, KeyLeft, KeyUnknown},        // Left is still down.
			{right + rightUp, KeyRight, KeyRight}, // A tap between two frames.
			{"", KeyLeft, KeyUnknown},
			{space + leftAgain, KeyLeft, KeySpace}, // The repeat doesn't hide the press.
			{leftUp, KeyUnknown, KeyUnknown},
			{space, KeyUnknown, KeySpace},
			{left + focusLost, KeyUnknown, KeyLeft},
			{leftAgain, KeyLeft, KeyLeft}, // The window has the focus again.
			{shiftA, KeyLeft, KeyUpA},
			{aUp, KeyLeft, KeyUnknown},
			{"", KeyLeft, KeyUnknown},
		}
		a := newActor("a", func(ctx SceneObjectContext) {
			i := int(ctx.Frame())
			if has := ctx.HasKeyReleases(); has != (i > 0) {
				t.Errorf("frame %d: HasKeyReleases = %t", i, has)
			}
			if got, ok := ctx.LastKeyDown(KeyLeft, KeyRight); got != frames[i].last || ok != (got != KeyUnknown) {
				t.Errorf("frame %d: LastKeyDown = %v, %t, want %v", i, got, ok, frames[i].last)
			}
			if evt, _ := ctx.KeyboardEvent(); evt.Key != frames[i].pressed {
				t.Errorf("frame %d: the key event has %v, want %v", i, evt.Key, frames[i].pressed)
			}
			isA := i == 13
			if ctx.IsKeyDown(KeyLoA) != isA || ctx.IsKeyDown(KeyUpA) != isA {
				t.Errorf("frame %d: IsKeyDown is wrong for A", i)
			}
			if i++; i == len(frames) {
				ctx.ExitGame()
			} else {
				dev.press(frames[i].codes)
			}
		})
		dev.press(frames[0].codes)
		synctest.Wait()
		return e.StartGame(newTestScene("s", a))
	})
}

func TestKeysDownFocus(t *testing.T) {
	playTest(t, func(e *Engine, dev *gameDevice) error {
		dev.press("\x1b[?31u\x1b[13;1:3u\x1b[D")
		synctest.Wait()
		check := func(want bool) func(SceneObjectContext) {
			return func(ctx SceneObjectContext) {
				if ctx.IsKeyDown(KeyLeft) != want {
					t.Errorf("frame %d: IsKeyDown of %q = %t, want %t", ctx.Frame(), ctx.ID(), !want, want)
				}
			}
		}
		a := newActor("a", step(
			func(ctx SceneObjectContext) { check(true)(ctx); ctx.AcquireFocus("b") }, check(false),
		))
		return e.StartGame(newTestScene("s", a, newActor("b", check(true))))
	})
}

// In iTerm2 the user can turn off other key codes. Then the terminal still says that it reports
// releases, but doesn't do it.
func TestNoKeyReleases(t *testing.T) {
	playTest(t, func(e *Engine, dev *gameDevice) error {
		dev.press("\x1b[?31u\x1b[D")
		synctest.Wait()
		check := func(ctx SceneObjectContext) {
			if ctx.HasKeyReleases() || ctx.IsKeyDown(KeyLeft) {
				t.Errorf("frame %d: there should be no key releases", ctx.Frame())
			}
		}
		return e.StartGame(newTestScene("s", newActor("a", step(check, check))))
	})
}
