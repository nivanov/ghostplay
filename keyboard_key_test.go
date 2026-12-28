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

func TestKeyboardKeys(t *testing.T) {
	tests := []struct {
		key   KeyboardKey
		id    string
		char  rune
		codes []string
	}{
		{KeyUnknown, "Unknown", 0, nil},
		{KeySpace, "Space", ' ', []string{" "}},
		{KeyBackspace, "Backspace", 0, []string{"\b", "\x7f"}},
		{KeyF1, "F1", 0, []string{"\x1bOP"}},
		{KeyF12, "F12", 0, []string{"\x1b[24~"}},
		{KeyLeft, "Left", 0, []string{"\x1b[D", "\x1bOD"}},
		{KeyCtrlRight, "Ctrl-Right", 0, []string{"\x1b[1;5C"}},
		{KeyUpA, "A", 'A', []string{"A"}},
		{KeyUpZ, "Z", 'Z', []string{"Z"}},
		{KeyCtrlA, "Ctrl-a", 0, []string{"\x01"}},
		{KeyCtrlZ, "Ctrl-z", 0, []string{"\x1a"}},
		{KeyLoA, "a", 'a', []string{"a"}},
		{KeyLoZ, "z", 'z', []string{"z"}},
		{Key0, "0", '0', []string{"0"}},
		{Key9, "9", '9', []string{"9"}},
		{KeyTilde, "~", '~', []string{"~"}},
		{KeySQuote, "'", '\'', []string{"'"}},
		{KeyBackSlash, "\\", '\\', []string{"\\"}},
		{KeyQuestion, "?", '?', []string{"?"}},
		{-1, "Unknown", 0, nil},
		{numKeyboardKeys, "Unknown", 0, nil},
	}
	for _, tt := range tests {
		ch, ok := tt.key.Char()
		if tt.key.ID() != tt.id || ch != tt.char || ok != (tt.char != 0) || !slices.Equal(tt.key.info().codes, tt.codes) {
			t.Errorf("key %d is %+v, want %+v", int(tt.key), tt.key.info(), tt)
		}
	}
	if s := KeyEsc.String(); s != "'Esc'" {
		t.Errorf("String() = %s", s)
	}
}

// Only the keys that games never get can have the same code as another key.
func TestKeyboardKeysUnique(t *testing.T) {
	remapped := map[KeyboardKey]KeyboardKey{KeyCtrlH: KeyBackspace, KeyCtrlI: KeyTab, KeyCtrlM: KeyEnter}
	ids, codes := map[string]KeyboardKey{}, map[string]KeyboardKey{}
	for k := range numKeyboardKeys {
		if other, ok := ids[k.ID()]; ok || k.ID() == "" {
			t.Errorf("keys %d and %d have the ID %q", int(other), int(k), k.ID())
		}
		ids[k.ID()] = k
		for _, code := range k.info().codes {
			if other, ok := codes[code]; ok && remapped[k] != other {
				t.Errorf("%v and %v have the code %q", other, k, code)
			}
			codes[code] = k
		}
	}
	for ch := rune(' '); ch <= '~'; ch++ {
		if got, ok := codes[string(ch)].Char(); !ok || got != ch {
			t.Errorf("no key for %q", ch)
		}
	}
}

func TestKeyFromID(t *testing.T) {
	for k := range KeyboardKey(numKeyboardKeys) {
		if got, ok := KeyFromID(k.ID()); !ok || got != k {
			t.Errorf("KeyFromID(%q) = %v, %t", k.ID(), got, ok)
		}
	}
	if got, ok := KeyFromID("up"); ok || got != KeyUnknown {
		t.Errorf("KeyFromID(up) = %v, %t", got, ok)
	}
}
