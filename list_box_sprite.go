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

// ListBoxElement is one row of a [ListBoxSprite].
type ListBoxElement[T any] interface {
	// Line returns the pixels that show the element.
	Line() []Pixel

	// Value returns the value of the element.
	Value() T
}

// ListBoxModel is the data of a [ListBoxSprite]. A model that is not empty always has a selected
// element.
type ListBoxModel[T any] interface {
	// Size returns the number of elements.
	Size() int

	// Element returns the element with the index i, or false if there is none.
	Element(i int) (ListBoxElement[T], bool)

	// SelectionIndex returns the index of the selected element.
	SelectionIndex() int
}

// SelectedValue returns the value of the selected element of m, or false if there is none.
func SelectedValue[T any](m ListBoxModel[T]) (T, bool) {
	if e, ok := m.Element(m.SelectionIndex()); ok {
		return e.Value(), true
	}
	var zero T
	return zero, false
}

// ListBoxOptions has the settings of a [ListBoxSprite]. All of them are optional.
type ListBoxOptions[T any] struct {
	// OnKey is called for each key press while the sprite has the keyboard focus. It changes the
	// model, and the sprite shows the changes.
	OnKey func(ctx SceneObjectContext, model ListBoxModel[T], key KeyboardKey)

	// SelSkin is called for each pixel of the selected line and its position in the line, and its
	// result is drawn.
	SelSkin func(x int, px Pixel) Pixel
}

// ListBoxSprite is a list in which one element is selected. It scrolls up and down to keep the
// selected element visible. [KeyLeft] and [KeyRight] scroll lines that are wider than the sprite,
// and these keys are passed to OnKey too.
//
// The sprite gets key presses only while it has the keyboard focus, see
// [SceneObjectContext.AcquireFocus]. Create it with [NewListBoxSprite].
type ListBoxSprite[T any] struct {
	DynamicSprite
	model   ListBoxModel[T]
	dim     Dim
	list    ListBoxOptions[T]
	lastKey KeyboardKey // Key press of this frame, or KeyUnknown.
	xOff    int         // Number of columns scrolled to the right.
	start   int         // Index of the first visible element.
}

// NewListBoxSprite returns a list box with the given size that shows model. It panics if the width
// or the height is 0, or if the ID is invalid. See [NewBaseSceneObject].
func NewListBoxSprite[T any](
	model ListBoxModel[T], dim Dim, list ListBoxOptions[T], opts SpriteOptions,
) *ListBoxSprite[T] {
	if dim.Width() == 0 || dim.Height() == 0 {
		panic("ghostplay: list box with zero width or height")
	}
	return &ListBoxSprite[T]{DynamicSprite: NewDynamicSprite(opts), model: model, dim: dim, list: list}
}

// Rect implements [SceneObject].
func (s *ListBoxSprite[T]) Rect() Rect { return NewRect(s.x, s.y, s.dim) }

// CollisionRect implements [SceneObject].
func (s *ListBoxSprite[T]) CollisionRect() (Rect, bool) { return s.Rect(), s.IsCollidable() }

// Update implements [SceneObject].
func (s *ListBoxSprite[T]) Update(ctx SceneObjectContext) {
	s.lastKey = KeyUnknown
	if !ctx.IsFocusOwner() {
		return
	}
	if evt, ok := ctx.KeyboardEvent(); ok {
		s.lastKey = evt.Key
		if s.list.OnKey != nil {
			s.list.OnKey(ctx, s.model, evt.Key)
		}
	}
}

// Render implements [SceneObject].
func (s *ListBoxSprite[T]) Render(ctx SceneObjectContext) {
	w, h := s.dim.Width(), s.dim.Height()
	sel, size := s.model.SelectionIndex(), s.model.Size()
	if s.start >= size {
		s.start = max(size-h, 0)
	}
	if sel >= 0 {
		s.start = min(max(s.start, sel-h+1), sel)
	}
	end := min(s.start+h, size)

	switch s.lastKey {
	case KeyLeft:
		s.xOff = max(s.xOff-1, 0)
	case KeyRight:
		for i := s.start; i < end; i++ {
			if e, ok := s.model.Element(i); ok && len(e.Line())-s.xOff > w {
				s.xOff++
				break
			}
		}
	}

	for i := s.start; i < end; i++ {
		e, ok := s.model.Element(i)
		if !ok {
			continue
		}
		line := e.Line()
		if i == sel && s.list.SelSkin != nil {
			line = slices.Clone(line)
			for x, px := range line {
				line[x] = s.list.SelSkin(x, px)
			}
		}
		line = line[min(s.xOff, len(line)):min(s.xOff+w, len(line))]
		ctx.Canvas().DrawPixels(line, s.x, s.y+i-s.start, s.z)
	}
}
