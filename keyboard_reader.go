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
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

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

type keyEventKind uint8

const (
	keyNone    keyEventKind = iota // Nothing that the game needs to know.
	keyPress                       // Without key releases, this can also be a repeat.
	keyRepeat                      // Only with key releases.
	keyRelease                     // Only with key releases.
	keyMode                        // The terminal has sent its keyboard mode.
	keyReset                       // Releases may have been missed, so no key counts as down.
)

// keyEvent is what the terminal has sent.
type keyEvent struct {
	kind        keyEventKind
	key         KeyboardKey // What the key means with Shift, Ctrl and so on.
	held        KeyboardKey // The same key without them, or KeyUnknown.
	hasReleases bool        // For keyMode: whether the mode includes releases.
}

// keyState collects the keys between two frames. The goroutine that reads the keyboard writes it, and
// the game loop takes them.
type keyState struct {
	mu         sync.Mutex
	pressed    KeyboardKey // Last key press since the previous frame.
	hasPressed bool
	modeOK     bool      // Whether the terminal says that it reports releases.
	sawEvents  bool      // Whether it has sent a repeat or a release. In iTerm2 a setting can prevent it.
	held       []heldKey // In the order they were pressed.
}

type heldKey struct {
	key      KeyboardKey
	seen     bool // Whether a frame had the key.
	released bool // Released before a frame had it.
}

func (s *keyState) handle(evt keyEvent) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if evt.kind == keyRepeat || evt.kind == keyRelease {
		s.sawEvents = true
	}
	switch evt.kind {
	case keyPress:
		s.pressed, s.hasPressed = evt.key, true
		s.hold(evt.held, true)
	case keyRepeat:
		// The repeats of one key must not hide the press of another one.
		if !s.hasPressed {
			s.pressed, s.hasPressed = evt.key, true
		}
		s.hold(evt.held, false)
	case keyRelease:
		if i := s.index(evt.held); i >= 0 {
			if s.held[i].seen {
				s.held = slices.Delete(s.held, i, i+1)
			} else {
				s.held[i].released = true
			}
		}
	case keyMode:
		s.modeOK = evt.hasReleases
	case keyReset:
		s.held = nil
	}
}

// hold adds a key that is down. A new press also moves it to the end.
func (s *keyState) hold(key KeyboardKey, isPress bool) {
	if !s.modeOK || key == KeyUnknown {
		return
	}
	if i := s.index(key); i >= 0 {
		if !isPress {
			return
		}
		s.held = slices.Delete(s.held, i, i+1)
	}
	s.held = append(s.held, heldKey{key: key})
}

func (s *keyState) index(key KeyboardKey) int {
	return slices.IndexFunc(s.held, func(h heldKey) bool { return h.key == key })
}

// take returns the last key press since the previous call, or false if there was none, and the keys
// that are down. A key that was pressed and released since then is also down.
func (s *keyState) take() (pressed KeyboardKey, ok bool, held []KeyboardKey, hasReleases bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	pressed, ok = s.pressed, s.hasPressed
	s.pressed, s.hasPressed = KeyUnknown, false
	if !s.modeOK || !s.sawEvents {
		return pressed, ok, nil, false
	}
	for i := range s.held {
		held = append(held, s.held[i].key)
		s.held[i].seen = true
	}
	s.held = slices.DeleteFunc(s.held, func(h heldKey) bool { return h.released })
	return pressed, ok, held, true
}

// keyCodeTimeout is how long to wait for the next character of a key with several characters.
// They are sent together, so a longer pause after an escape means that Esc was pressed.
const keyCodeTimeout = 10 * time.Millisecond

const (
	maxKeyCode = 6  // Characters in the longest code of a key, such as "\x1b[1;5A".
	maxCSICode = 64 // Characters in the longest code that starts with "\x1b[".
)

var keysByCode = newKeysByCode()

func newKeysByCode() map[string]KeyboardKey {
	m := map[string]KeyboardKey{}
	for key := range KeyboardKey(numKeyboardKeys) {
		for _, code := range key.info().codes {
			m[code] = key
		}
	}
	return m
}

// readKey waits for a key. The key is [KeyUnknown] if it is not in the list.
func readKey(dev terminalDevice) (keyEvent, error) {
	const esc = '\x1b'
	ch, err := dev.ReadChar(0)
	if err != nil {
		return keyEvent{}, err
	}
	if ch != esc {
		return newKeyPress(keysByCode[string(ch)]), nil
	}
	code := []rune{esc}
	for !isKeyCodeEnd(code) {
		ch, err := dev.ReadChar(keyCodeTimeout)
		if errors.Is(err, term.ErrTimeout) {
			break
		}
		if err != nil {
			return keyEvent{}, err
		}
		code = append(code, ch)
		if key, ok := keysByCode[string(code)]; ok {
			return newKeyPress(key), nil
		}
	}
	if len(code) == 1 {
		return newKeyPress(KeyEsc), nil
	}
	if csi, ok := strings.CutPrefix(string(code), "\x1b["); ok && csi != "" {
		return parseCSI(csi), nil
	}
	return newKeyPress(KeyUnknown), nil
}

func newKeyPress(key KeyboardKey) keyEvent {
	return keyEvent{kind: keyPress, key: key, held: key.withoutModifiers()}
}

// isKeyCodeEnd reports whether a code that starts with an escape is complete.
func isKeyCodeEnd(code []rune) bool {
	if len(code) < 2 || code[1] != '[' {
		return len(code) >= maxKeyCode
	}
	// The Linux console has codes such as "\x1b[[A".
	last := code[len(code)-1]
	return len(code) > 2 && last >= '@' && last <= '~' && (last != '[' || len(code) > 3) ||
		len(code) >= maxCSICode
}

// Bits of the modifiers in the Kitty keyboard protocol.
const (
	modShift = 1 << iota
	modAlt
	modCtrl
	modSuper
	modHyper
	modMeta
	modCapsLock
	modNumLock
)

// Bits of the mode in the Kitty keyboard protocol.
const (
	modeEvents  = 2 // Repeats and releases are reported.
	modeAllKeys = 8 // Also those of keys that print characters.
)

// parseCSI parses the part after "\x1b[" of a code that is not in the list of keys. This is the
// format of the Kitty keyboard protocol, where all parts except for the first can be left out:
//
//	key:shifted key:key on a US keyboard ; modifiers:event ; characters u
//	number ; modifiers:event ~
//	1 ; modifiers:event A
//
// See https://sw.kovidgoyal.net/kitty/keyboard-protocol/.
func parseCSI(csi string) keyEvent {
	last := len(csi) - 1
	params, final := csi[:last], csi[last]
	if mode, ok := strings.CutPrefix(params, "?"); ok {
		if n, err := strconv.Atoi(mode); err == nil && final == 'u' {
			return keyEvent{kind: keyMode, hasReleases: n&modeEvents != 0 && n&modeAllKeys != 0}
		}
		return keyEvent{}
	}
	if params == "" {
		switch final {
		case 'I':
			return keyEvent{} // The window got the focus.
		case 'O':
			return keyEvent{kind: keyReset}
		}
	}

	if strings.Trim(params, "0123456789:;") != "" {
		return newKeyPress(KeyUnknown)
	}

	parts := strings.Split(params, ";")
	part := func(i, j int) int { // Returns 0 if there is none.
		if i >= len(parts) {
			return 0
		}
		subs := strings.Split(parts[i], ":")
		if j >= len(subs) {
			return 0
		}
		n, _ := strconv.Atoi(subs[j])
		return n
	}

	code := part(0, 0)
	evt := keyEvent{kind: keyPress}
	switch part(1, 1) {
	case 2:
		evt.kind = keyRepeat
	case 3:
		evt.kind = keyRelease
	}
	mods := max(part(1, 0)-1, 0)

	switch {
	case final == 'u':
		if isModifierKey(code) {
			// Nobody has to see the modifier itself, but it can prove that releases are reported.
			if isSuperKey(code) {
				return keyEvent{kind: keyReset}
			}
			if evt.kind == keyRelease {
				return evt
			}
			return keyEvent{}
		}
		evt.held = kittyKey(code)
		if evt.held == KeyUnknown {
			evt.held = kittyKey(part(0, 2)) // Such as a letter on a Cyrillic keyboard.
		}
		text := part(2, 0)
		if text == 0 && mods&^(modCapsLock|modNumLock) == modShift {
			text = part(0, 1) // For terminals that don't send the characters.
		}
		if text >= ' ' && text != 0x7f {
			evt.key = keysByCode[string(rune(text))]
			return evt
		}
		if mods&modCtrl == 0 && kittyKey(code) == KeyUnknown {
			return evt
		}
	case final == '~':
		evt.held = kittyTildeKeys[code]
		if evt.held == KeyUnknown {
			evt.held = keysByCode["\x1b["+strconv.Itoa(code)+"~"]
		}
	default:
		evt.held = kittyLetterKeys[final]
	}
	evt.key = evt.held.withModifiers(mods)
	return evt
}

// Functional keys of the Kitty keyboard protocol that have other codes than in keyboardKeys.
var (
	kittyKeys = map[int]KeyboardKey{
		9: KeyTab, 13: KeyEnter, 27: KeyEsc, 127: KeyBackspace,

		// Number pad.
		57399: Key0, 57400: Key1, 57401: Key2, 57402: Key3, 57403: Key4,
		57404: Key5, 57405: Key6, 57406: Key7, 57407: Key8, 57408: Key9,
		57409: KeyPeriod, 57410: KeySlash, 57411: KeyMultiply, 57412: KeyMinus, 57413: KeyPlus,
		57414: KeyEnter, 57415: KeyEqual, 57416: KeyComma,
		57417: KeyLeft, 57418: KeyRight, 57419: KeyUp, 57420: KeyDown,
		57421: KeyPgUp, 57422: KeyPgDn, 57423: KeyHome, 57424: KeyEnd, 57425: KeyIns, 57426: KeyDel,
	}
	kittyTildeKeys  = map[int]KeyboardKey{7: KeyHome, 8: KeyEnd, 11: KeyF1, 12: KeyF2, 13: KeyF3, 14: KeyF4}
	kittyLetterKeys = map[byte]KeyboardKey{
		'A': KeyUp, 'B': KeyDown, 'C': KeyRight, 'D': KeyLeft, 'F': KeyEnd, 'H': KeyHome,
		'P': KeyF1, 'Q': KeyF2, 'S': KeyF4,
	}
)

// kittyKey returns the key with the given number, or [KeyUnknown].
func kittyKey(code int) KeyboardKey {
	if key, ok := kittyKeys[code]; ok {
		return key
	}
	if code < ' ' {
		return KeyUnknown
	}
	return keysByCode[string(rune(code))]
}

// isModifierKey reports whether the number is that of Shift, Ctrl, Caps Lock and so on. Without the
// protocol, the terminal sends nothing for them.
func isModifierKey(code int) bool {
	return code >= 57358 && code <= 57360 || code >= 57441 && code <= 57454
}

// isSuperKey reports whether the number is that of the Cmd or Windows key. macOS and iTerm2 don't
// report the release of other keys while Cmd is down.
func isSuperKey(code int) bool { return code == 57444 || code == 57450 }

// withModifiers returns what the terminal would send for the key with the modifiers if it had no
// Kitty keyboard protocol.
func (k KeyboardKey) withModifiers(mods int) KeyboardKey {
	isLetter := k >= KeyLoA && k <= KeyLoZ
	if isLetter && mods&modCapsLock != 0 {
		mods ^= modShift
	}
	mods &^= modCapsLock | modNumLock
	switch {
	case mods == 0:
		return k
	case mods&^(modShift|modCtrl) != 0:
		return KeyUnknown
	case k == KeyEsc || k == KeyEnter || k == KeyBackspace || k == KeySpace && mods == modShift:
		return k
	case isLetter && mods == modShift:
		return k - KeyLoA + KeyUpA
	case isLetter:
		return k - KeyLoA + KeyCtrlA
	case k >= KeyUp && k <= KeyRight && mods == modCtrl:
		return k - KeyUp + KeyCtrlUp
	}
	return KeyUnknown
}

// withoutModifiers returns the key without Shift and Ctrl.
func (k KeyboardKey) withoutModifiers() KeyboardKey {
	switch {
	case k >= KeyUpA && k <= KeyUpZ:
		return k - KeyUpA + KeyLoA
	case k >= KeyCtrlA && k <= KeyCtrlZ:
		return k - KeyCtrlA + KeyLoA
	case k >= KeyCtrlUp && k <= KeyCtrlRight:
		return k - KeyCtrlUp + KeyUp
	}
	return k
}
