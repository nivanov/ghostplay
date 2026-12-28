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

type testListElement string

func (e testListElement) Line() []Pixel { return StyledString(string(e), ColorRed) }
func (e testListElement) Value() string { return string(e) }

type testListModel struct {
	items []testListElement
	sel   int
}

func (m *testListModel) Size() int           { return len(m.items) }
func (m *testListModel) SelectionIndex() int { return m.sel }
func (m *testListModel) Element(i int) (ListBoxElement[string], bool) {
	if i < 0 || i >= len(m.items) {
		return nil, false
	}
	return m.items[i], true
}

type testListContext struct {
	testContext
	focused bool
}

func (c *testListContext) IsFocusOwner() bool { return c.focused }

func TestListBoxSprite(t *testing.T) {
	m := &testListModel{items: []testListElement{"one", "two", "three", "four"}}
	var keys []KeyboardKey
	s := NewListBoxSprite(m, MustDim(3, 2), ListBoxOptions[string]{
		OnKey: func(_ SceneObjectContext, _ ListBoxModel[string], key KeyboardKey) { keys = append(keys, key) },
		SelSkin: func(x int, px Pixel) Pixel {
			if x == 0 {
				px.Char = '>'
			}
			return px
		},
	}, SpriteOptions{})

	ctx := &testListContext{}
	check := func(want ...string) {
		t.Helper()
		ctx.canvas = NewCanvas(MustDim(3, 2), testBgPx)
		s.Update(ctx)
		s.Render(ctx)
		got := imageLines(ctx.canvas.Capture(s.Rect()))
		if !slices.Equal(got, want) {
			t.Errorf("got %q, want %q", got, want)
		}
	}

	ctx.key, ctx.hasKey = KeyRight, true
	check(">ne", "two") // No focus, so no scrolling and no OnKey.
	ctx.focused, ctx.hasKey = true, false
	m.sel = 2
	check("two", ">hr")
	ctx.key, ctx.hasKey = KeyRight, true
	check("wo ", "hre")
	check("o  ", "ree")
	check("o  ", "ree") // The longest line already fits.
	ctx.key = KeyLeft
	check("wo ", "hre")
	if want := []KeyboardKey{KeyRight, KeyRight, KeyRight, KeyLeft}; !slices.Equal(keys, want) {
		t.Errorf("keys = %v, want %v", keys, want)
	}

	ctx.hasKey = false
	m.items, m.sel = m.items[:1], 0 // The model got smaller.
	check("ne ", "   ")

	if v, ok := SelectedValue[string](m); !ok || v != "one" {
		t.Errorf("SelectedValue = %q, %t", v, ok)
	}
	if _, ok := SelectedValue[string](&testListModel{}); ok {
		t.Error("SelectedValue of an empty model is ok")
	}
}
