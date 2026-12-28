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

import "slices"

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

// KeyboardKey is a key or a key combination, such as [KeyLoA], [KeyUp] or [KeyCtrlA]. Keys
// can be compared with ==.
//
// Some keys have the same code in a terminal, so games always get [KeyBackspace] for Ctrl-H,
// [KeyTab] for Ctrl-I and [KeyEnter] for Ctrl-M.
//
// The engine uses two keys itself, and games don't need to handle them: Ctrl-Q shows or
// hides the FPS overlay, and F12 saves a screenshot.
type KeyboardKey int

// Keys that don't print a character, except for [KeySpace].
const (
	KeyUnknown KeyboardKey = iota // Any key that is not in this list.

	KeyEsc
	KeyTab
	KeySpace
	KeyEnter
	KeyBackspace

	KeyF1
	KeyF2
	KeyF3
	KeyF4
	KeyF5
	KeyF6
	KeyF7
	KeyF8
	KeyF9
	KeyF10
	KeyF11
	KeyF12

	KeyIns
	KeyDel
	KeyPgUp
	KeyPgDn
	KeyHome
	KeyEnd

	KeyUp
	KeyDown
	KeyLeft
	KeyRight

	KeyCtrlUp
	KeyCtrlDown
	KeyCtrlLeft
	KeyCtrlRight

	numSpecialKeys = iota
)

// Upper case letters.
const (
	KeyUpA KeyboardKey = iota + numSpecialKeys
	KeyUpB
	KeyUpC
	KeyUpD
	KeyUpE
	KeyUpF
	KeyUpG
	KeyUpH
	KeyUpI
	KeyUpJ
	KeyUpK
	KeyUpL
	KeyUpM
	KeyUpN
	KeyUpO
	KeyUpP
	KeyUpQ
	KeyUpR
	KeyUpS
	KeyUpT
	KeyUpU
	KeyUpV
	KeyUpW
	KeyUpX
	KeyUpY
	KeyUpZ
)

// Letters with Ctrl.
const (
	KeyCtrlA KeyboardKey = iota + KeyUpZ + 1
	KeyCtrlB
	KeyCtrlC
	KeyCtrlD
	KeyCtrlE
	KeyCtrlF
	KeyCtrlG
	KeyCtrlH
	KeyCtrlI
	KeyCtrlJ
	KeyCtrlK
	KeyCtrlL
	KeyCtrlM
	KeyCtrlN
	KeyCtrlO
	KeyCtrlP
	KeyCtrlQ
	KeyCtrlR
	KeyCtrlS
	KeyCtrlT
	KeyCtrlU
	KeyCtrlV
	KeyCtrlW
	KeyCtrlX
	KeyCtrlY
	KeyCtrlZ
)

// Lower case letters.
const (
	KeyLoA KeyboardKey = iota + KeyCtrlZ + 1
	KeyLoB
	KeyLoC
	KeyLoD
	KeyLoE
	KeyLoF
	KeyLoG
	KeyLoH
	KeyLoI
	KeyLoJ
	KeyLoK
	KeyLoL
	KeyLoM
	KeyLoN
	KeyLoO
	KeyLoP
	KeyLoQ
	KeyLoR
	KeyLoS
	KeyLoT
	KeyLoU
	KeyLoV
	KeyLoW
	KeyLoX
	KeyLoY
	KeyLoZ
)

// Digits.
const (
	Key0 KeyboardKey = iota + KeyLoZ + 1
	Key1
	Key2
	Key3
	Key4
	Key5
	Key6
	Key7
	Key8
	Key9
)

// Other characters.
const (
	KeyTilde      KeyboardKey = iota + Key9 + 1 // ~
	KeyBackQuote                                // `
	KeyExcl                                     // !
	KeyAt                                       // @
	KeyNumberSign                               // #
	KeyDollar                                   // $
	KeyPercent                                  // %
	KeyCircumflex                               // ^
	KeyAmpersand                                // &
	KeyMultiply                                 // *
	KeyLPar                                     // (
	KeyRPar                                     // )
	KeyMinus                                    // -
	KeyUnderscore                               // _
	KeyEqual                                    // =
	KeyPlus                                     // +
	KeyLBrkt                                    // [
	KeyRBrkt                                    // ]
	KeyLCBrkt                                   // {
	KeyRCBrkt                                   // }
	KeySemicolon                                // ;
	KeyColon                                    // :
	KeySQuote                                   // '
	KeyDQuote                                   // "
	KeyPeriod                                   // .
	KeyComma                                    // ,
	KeyLT                                       // <
	KeyGT                                       // >
	KeySlash                                    // /
	KeyBackSlash                                // \
	KeyVert                                     // |
	KeyQuestion                                 // ?

	numKeyboardKeys = iota + Key9 + 1
)

// keyInfo describes a key.
type keyInfo struct {
	id    string
	char  rune     // 0 if the key doesn't print a character.
	codes []string // What the terminal sends for the key.
}

var keyboardKeys = newKeyInfos()

func newKeyInfos() [numKeyboardKeys]keyInfo {
	keys := [numKeyboardKeys]keyInfo{
		KeyUnknown: {id: "Unknown"},

		KeyEsc:       {"Esc", 0, []string{"\x1b"}},
		KeyTab:       {"Tab", 0, []string{"\t"}},
		KeySpace:     {"Space", ' ', []string{" "}},
		KeyEnter:     {"Enter", 0, []string{"\r"}},
		KeyBackspace: {"Backspace", 0, []string{"\b", "\x7f"}},

		KeyF1:  {"F1", 0, []string{"\x1bOP"}},
		KeyF2:  {"F2", 0, []string{"\x1bOQ"}},
		KeyF3:  {"F3", 0, []string{"\x1bOR"}},
		KeyF4:  {"F4", 0, []string{"\x1bOS"}},
		KeyF5:  {"F5", 0, []string{"\x1b[15~"}},
		KeyF6:  {"F6", 0, []string{"\x1b[17~"}},
		KeyF7:  {"F7", 0, []string{"\x1b[18~"}},
		KeyF8:  {"F8", 0, []string{"\x1b[19~"}},
		KeyF9:  {"F9", 0, []string{"\x1b[20~"}},
		KeyF10: {"F10", 0, []string{"\x1b[21~"}},
		KeyF11: {"F11", 0, []string{"\x1b[23~"}},
		KeyF12: {"F12", 0, []string{"\x1b[24~"}},

		KeyIns:  {"Ins", 0, []string{"\x1b[2~"}},
		KeyDel:  {"Del", 0, []string{"\x1b[3~"}},
		KeyPgUp: {"PageUp", 0, []string{"\x1b[5~"}},
		KeyPgDn: {"PageDown", 0, []string{"\x1b[6~"}},
		KeyHome: {"Home", 0, []string{"\x1b[H"}},
		KeyEnd:  {"End", 0, []string{"\x1b[F", "\x1b[4~"}},

		// The codes with O are for terminals in application mode.
		KeyUp:    {"Up", 0, []string{"\x1b[A", "\x1bOA"}},
		KeyDown:  {"Down", 0, []string{"\x1b[B", "\x1bOB"}},
		KeyLeft:  {"Left", 0, []string{"\x1b[D", "\x1bOD"}},
		KeyRight: {"Right", 0, []string{"\x1b[C", "\x1bOC"}},

		KeyCtrlUp:    {"Ctrl-Up", 0, []string{"\x1b[1;5A"}},
		KeyCtrlDown:  {"Ctrl-Down", 0, []string{"\x1b[1;5B"}},
		KeyCtrlLeft:  {"Ctrl-Left", 0, []string{"\x1b[1;5D"}},
		KeyCtrlRight: {"Ctrl-Right", 0, []string{"\x1b[1;5C"}},
	}
	// The characters are in the same order as the constants.
	addChars := func(first KeyboardKey, chars string) {
		for i, ch := range chars {
			keys[first+KeyboardKey(i)] = keyInfo{string(ch), ch, []string{string(ch)}}
		}
	}
	addChars(KeyUpA, "ABCDEFGHIJKLMNOPQRSTUVWXYZ")
	addChars(KeyLoA, "abcdefghijklmnopqrstuvwxyz")
	addChars(Key0, "0123456789")
	addChars(KeyTilde, "~`!@#$%^&*()-_=+[]{};:'\".,<>/\\|?")
	for i := range KeyCtrlZ - KeyCtrlA + 1 {
		keys[KeyCtrlA+i] = keyInfo{"Ctrl-" + string(rune('a'+i)), 0, []string{string(rune(1 + i))}}
	}
	return keys
}

func (k KeyboardKey) info() keyInfo {
	if k < 0 || k >= numKeyboardKeys {
		k = KeyUnknown
	}
	return keyboardKeys[k]
}

// KeyFromID returns the key with the given [KeyboardKey.ID], or false if there is none. It is
// useful for key bindings in a settings file.
func KeyFromID(id string) (KeyboardKey, bool) {
	i := slices.IndexFunc(keyboardKeys[:], func(k keyInfo) bool { return k.id == id })
	if i < 0 {
		return KeyUnknown, false
	}
	return KeyboardKey(i), true
}

// ID returns the unique name of the key, such as "a", "Up" or "Ctrl-a".
func (k KeyboardKey) ID() string { return k.info().id }

// Char returns the character that the key prints, or false if it doesn't print one.
func (k KeyboardKey) Char() (rune, bool) {
	ch := k.info().char
	return ch, ch != 0
}

// String returns the ID in single quotes.
func (k KeyboardKey) String() string { return "'" + k.ID() + "'" }
