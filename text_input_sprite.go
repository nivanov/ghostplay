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

// TextInputSkin returns the pixel for one position of a [TextInputSprite]. ch is the character
// there, which is a space after the end of the text, pos is its index in the buffer, and isCursor
// reports whether the cursor is there.
type TextInputSkin func(ch rune, pos int, isCursor bool) Pixel

// TextInputOptions has the settings for the behavior of a [TextInputSprite]. All of them are
// optional.
type TextInputOptions struct {
	InitText string // Text at the start and after a cancel. It is cut to the size of the buffer.
	Next     string // ID of the object that gets the focus after a submit key.
	Prev     string // ID of the object that gets the focus after a cancel key.

	CancelKeys []KeyboardKey // If nil, it is KeyEsc.
	SubmitKeys []KeyboardKey // If nil, it is KeyEnter.

	// KeyFilter reports whether the key of the event can be typed. It is called only for keys that
	// print a character and are not cancel or submit keys. If nil, all of them can be typed.
	KeyFilter func(evt KeyboardEvent) bool
}

// TextInputSprite is a field for one line of text. The user types with the keyboard, moves the
// cursor with KeyLeft and KeyRight, and deletes with KeyBackspace and KeyDel. A submit key
// finishes the input, and a cancel key discards it and restores the initial text. Both make the
// result ready, see [TextInputSprite.Result], and release the focus.
//
// The sprite is drawn with the on skin while it has the keyboard focus, and with the off skin
// otherwise. It doesn't acquire the focus by itself. As all objects, it gets the keys while no
// object has the focus. Create it with [NewTextInputSprite].
type TextInputSprite struct {
	DynamicSprite
	input           TextInputOptions
	dim             Dim
	maxBuf          int
	onSkin, offSkin TextInputSkin

	buf    []rune
	cursor int
	start  int // Index of the first visible character.
	pxs    []Pixel

	ready     bool
	key       KeyboardKey
	result    string
	submitted bool
}

// NewTextInputSprite returns a field that shows visLen characters of a text with at most maxBuf
// characters. It panics if visLen isn't positive, if maxBuf is less than visLen, if a cancel or
// submit key is KeyLeft, KeyRight, KeyBackspace or KeyDel, or if the ID is invalid. See
// [NewBaseSceneObject].
func NewTextInputSprite(
	visLen, maxBuf int, onSkin, offSkin TextInputSkin, input TextInputOptions, opts SpriteOptions,
) *TextInputSprite {
	if visLen <= 0 {
		panic("ghostplay: visLen of a text input must be positive")
	}
	if maxBuf < visLen {
		panic("ghostplay: maxBuf of a text input must be at least visLen")
	}
	if input.CancelKeys == nil {
		input.CancelKeys = []KeyboardKey{KeyEsc}
	}
	if input.SubmitKeys == nil {
		input.SubmitKeys = []KeyboardKey{KeyEnter}
	}
	input.CancelKeys, input.SubmitKeys = slices.Clone(input.CancelKeys), slices.Clone(input.SubmitKeys)
	for _, k := range slices.Concat(input.CancelKeys, input.SubmitKeys) {
		if k == KeyLeft || k == KeyRight || k == KeyBackspace || k == KeyDel {
			panic("ghostplay: cancel and submit keys of a text input can't contain " + k.String())
		}
	}
	s := &TextInputSprite{
		DynamicSprite: NewDynamicSprite(opts),
		input:         input,
		dim:           MustDim(visLen, 1),
		maxBuf:        maxBuf,
		onSkin:        onSkin,
		offSkin:       offSkin,
	}
	s.reset()
	return s
}

// reset restores the initial text.
func (s *TextInputSprite) reset() {
	s.buf = []rune(s.input.InitText)
	s.buf = s.buf[:min(len(s.buf), s.maxBuf)]
	s.start = max(len(s.buf)-s.dim.Width(), 0)
	s.cursor = min(len(s.buf), s.maxBuf-1)
}

// Rect implements [SceneObject].
func (s *TextInputSprite) Rect() Rect { return NewRect(s.x, s.y, s.dim) }

// CollisionRect implements [SceneObject].
func (s *TextInputSprite) CollisionRect() (Rect, bool) { return s.Rect(), s.IsCollidable() }

// Render implements [SceneObject].
func (s *TextInputSprite) Render(ctx SceneObjectContext) {
	skin := s.offSkin
	if ctx.IsFocusOwner() {
		skin = s.onSkin
	}
	// Scroll by one character if the cursor left the visible part.
	if d := s.cursor - s.start; d < 0 {
		s.start--
	} else if d >= s.dim.Width() {
		s.start++
	}
	s.pxs = s.pxs[:0]
	for i := s.start; i < s.start+s.dim.Width(); i++ {
		ch := ' '
		if i < len(s.buf) {
			ch = s.buf[i]
		}
		s.pxs = append(s.pxs, skin(ch, i, i == s.cursor))
	}
	ctx.Canvas().DrawPixels(s.pxs, s.x, s.y, s.z)
}

// Update implements [SceneObject].
func (s *TextInputSprite) Update(ctx SceneObjectContext) {
	evt, ok := ctx.KeyboardEvent()
	if !ok {
		return
	}
	switch key := evt.Key; {
	case key == KeyLeft:
		s.cursor = max(s.cursor-1, 0)
	case key == KeyRight:
		s.cursor = min(s.cursor+1, len(s.buf))
	case key == KeyBackspace:
		if s.cursor > 0 {
			s.cursor--
			s.buf = slices.Delete(s.buf, s.cursor, s.cursor+1)
		}
	case key == KeyDel:
		if s.cursor < len(s.buf) {
			s.buf = slices.Delete(s.buf, s.cursor, s.cursor+1)
		}
	case slices.Contains(s.input.CancelKeys, key):
		s.done(ctx, key, "", false)
		s.reset()
		if s.input.Prev != "" {
			ctx.AcquireFocus(s.input.Prev)
		}
	case slices.Contains(s.input.SubmitKeys, key):
		s.done(ctx, key, string(s.buf), true)
		if s.input.Next != "" {
			ctx.AcquireFocus(s.input.Next)
		}
	default:
		ch, printable := key.Char()
		if printable && len(s.buf) < s.maxBuf && (s.input.KeyFilter == nil || s.input.KeyFilter(evt)) {
			s.buf = slices.Insert(s.buf, s.cursor, ch)
			s.cursor++
		}
	}
}

func (s *TextInputSprite) done(ctx SceneObjectContext, key KeyboardKey, result string, submitted bool) {
	s.ready, s.key, s.result, s.submitted = true, key, result, submitted
	ctx.ReleaseFocus(ctx.ID())
}

// Text returns the current text, which may not be submitted yet.
func (s *TextInputSprite) Text() string { return string(s.buf) }

// IsReady reports whether the input was submitted or cancelled since the last call of Result or
// Clear.
func (s *TextInputSprite) IsReady() bool { return s.ready }

// Result returns the outcome of the last submit or cancel and sets IsReady to false. key is the
// key that finished the input, or KeyUnknown if there was none. submitted is false if the input
// was cancelled or not finished, and then text is empty.
func (s *TextInputSprite) Result() (key KeyboardKey, text string, submitted bool) {
	s.ready = false
	return s.key, s.result, s.submitted
}

// Clear restores the initial text and discards the result.
func (s *TextInputSprite) Clear() {
	s.ready, s.key, s.result, s.submitted = false, KeyUnknown, "", false
	s.reset()
}

// InitText returns the initial text.
func (s *TextInputSprite) InitText() string { return s.input.InitText }

// SetInitText changes the initial text. The current text changes only on the next Clear or cancel.
func (s *TextInputSprite) SetInitText(text string) { s.input.InitText = text }

// Next returns the ID of the object that gets the focus after a submit key, or "" if there is none.
func (s *TextInputSprite) Next() string { return s.input.Next }

// SetNext changes the ID that Next returns.
func (s *TextInputSprite) SetNext(id string) { s.input.Next = id }

// Prev returns the ID of the object that gets the focus after a cancel key, or "" if there is none.
func (s *TextInputSprite) Prev() string { return s.input.Prev }

// SetPrev changes the ID that Prev returns.
func (s *TextInputSprite) SetPrev(id string) { s.input.Prev = id }
