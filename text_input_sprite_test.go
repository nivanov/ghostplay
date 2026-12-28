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

import "testing"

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

// inputContext adds the focus to testContext.
type inputContext struct {
	testContext
	focus string
}

func (c *inputContext) ID() string             { return "in" }
func (c *inputContext) IsFocusOwner() bool     { return c.focus == "in" }
func (c *inputContext) AcquireFocus(id string) { c.focus = id }
func (c *inputContext) ReleaseFocus(id string) {
	if c.focus == id {
		c.focus = ""
	}
}

func newTestInput(visLen, maxBuf int, input TextInputOptions) *TextInputSprite {
	skin := func(fg Color) TextInputSkin {
		return func(ch rune, _ int, isCursor bool) Pixel {
			if isCursor {
				return NewPixel('#', fg)
			}
			return NewPixel(ch, fg)
		}
	}
	return NewTextInputSprite(visLen, maxBuf, skin(ColorRed), skin(ColorBlue), input, SpriteOptions{})
}

func press(s *TextInputSprite, ctx *inputContext, keys ...KeyboardKey) {
	for _, k := range keys {
		ctx.key, ctx.hasKey = k, true
		s.Update(ctx)
		ctx.hasKey = false
		s.Render(ctx)
	}
}

func inputLine(s *TextInputSprite, ctx *inputContext) string {
	s.Render(ctx)
	return imageLines(ctx.canvas.Capture(s.Rect()))[0]
}

func TestTextInputSpriteEdit(t *testing.T) {
	s := newTestInput(3, 5, TextInputOptions{})
	ctx := &inputContext{testContext: testContext{canvas: NewCanvas(MustDim(3, 1), testBgPx)}, focus: "in"}
	press(s, ctx, KeyLoA, KeyLoB, KeyLoC, KeyLoD)
	if got := inputLine(s, ctx); s.Text() != "abcd" || got != "cd#" {
		t.Errorf("Text = %q, line = %q", s.Text(), got)
	}
	press(s, ctx, KeyLeft, KeyLeft, KeyLeft)
	if got := inputLine(s, ctx); got != "#cd" {
		t.Errorf("after moving left, line = %q", got)
	}
	press(s, ctx, KeyDel, KeyBackspace, KeyRight, KeySpace)
	if s.Text() != "c d" {
		t.Errorf("after deleting, Text = %q", s.Text())
	}
	press(s, ctx, KeyLoE, KeyLoF, KeyLoG)
	press(s, ctx, KeyLeft, KeyLoH)
	if s.Text() != "c efd" {
		t.Errorf("full buffer: Text = %q", s.Text())
	}
}

func TestTextInputSpriteSubmitAndCancel(t *testing.T) {
	s := newTestInput(5, 5, TextInputOptions{
		InitText:  "init-long",
		Next:      "next",
		Prev:      "prev",
		KeyFilter: func(e KeyboardEvent) bool { return e.Key != KeyLoX },
	})
	ctx := &inputContext{testContext: testContext{canvas: NewCanvas(MustDim(5, 1), testBgPx)}, focus: "in"}
	if s.Text() != "init-" {
		t.Errorf("Text = %q", s.Text())
	}
	press(s, ctx, KeyBackspace, KeyLoX, KeyLoY)
	press(s, ctx, KeyEnter)
	if ctx.focus != "next" || !s.IsReady() {
		t.Errorf("focus = %q, IsReady = %t", ctx.focus, s.IsReady())
	}
	want := s.Text()
	if key, text, ok := s.Result(); key != KeyEnter || text != want || !ok || s.IsReady() {
		t.Errorf("Result = %v, %q, %t", key, text, ok)
	}
	ctx.focus = "in"
	press(s, ctx, KeyEsc)
	if key, text, ok := s.Result(); key != KeyEsc || text != "" || ok || ctx.focus != "prev" || s.Text() != "init-" {
		t.Errorf("Result = %v, %q, %t, focus = %q, Text = %q", key, text, ok, ctx.focus, s.Text())
	}
}

func TestTextInputSpritePanics(t *testing.T) {
	expectPanic(t, "small buffer", func() { newTestInput(3, 2, TextInputOptions{}) })
	expectPanic(t, "reserved key", func() {
		newTestInput(3, 3, TextInputOptions{SubmitKeys: []KeyboardKey{KeyDel}})
	})
}
