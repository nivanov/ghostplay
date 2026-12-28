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
	"strings"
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

// layoutContext is a [testContext] with scene objects.
type layoutContext struct {
	testContext
	objs []SceneObject
}

func (c *layoutContext) Object(id string) (SceneObject, bool) {
	for _, o := range c.objs {
		if o.ID() == id {
			return o, true
		}
	}
	return nil, false
}

func newTestLayout(t *testing.T, spec string) *LayoutSprite {
	t.Helper()
	s, err := NewLayoutSprite("layout", spec, nil)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestLayoutSprite(t *testing.T) {
	// The scene is 20x10, ref is 8x5 at (6, 2) and spr is 3x2.
	tests := []struct {
		spec string
		want Int2
	}{
		{"", Int2{100, 100}},
		{"spr = off: [0, 0];", Int2{1, 1}},
		{"spr = off: [2, -3];", Int2{3, -2}},
		{"spr = x: left(), y: top();", Int2{1, 1}},
		{"spr = x: right(), y: bottom();", Int2{16, 7}},
		{"spr = x: center(), y: center();", Int2{8, 4}},
		{"spr = x: same(), y: same();", Int2{0, 0}},
		{"spr = x: before(), y: above();", Int2{-3, -2}},
		{"spr = x: after(), y: below();", Int2{20, 10}},
		{"spr = x: left(ref), y: top(ref);", Int2{7, 3}},
		{"spr = x: right(ref), y: bottom(ref);", Int2{10, 4}},
		{"spr = x: center(ref), y: center(ref);", Int2{8, 3}},
		{"spr = x: same(ref), y: same(ref);", Int2{6, 2}},
		{"spr = x: before(ref), y: above(ref);", Int2{3, 0}},
		{"spr = x: after(ref), y: below(ref);", Int2{14, 7}},
		{"spr = off: [1, 1], x: before(ref), y: same();", Int2{4, 1}},
		{"spr = x: after(), y: same(ref);", Int2{20, 2}},
	}
	for _, tt := range tests {
		ref := newTestObject("ref")
		ref.rect = NewRect(6, 2, MustDim(8, 5))
		// The layout also works for types that embed a sprite.
		spr := centeredSprite{NewImageSprite(textImage("abc", "def"), SpriteOptions{ID: "spr", X: 100, Y: 100})}
		ctx := &layoutContext{testContext{canvas: newTestCanvas(20, 10)}, []SceneObject{ref, spr}}
		newTestLayout(t, tt.spec).Monitor(ctx)
		if got := (Int2{spr.X(), spr.Y()}); got != tt.want {
			t.Errorf("%s: position = %v, want %v", tt.spec, got, tt.want)
		}
	}
}

func TestLayoutSpriteChain(t *testing.T) {
	playTest(t, func(e *Engine, dev *gameDevice) error {
		sprite := func(s string) *ImageSprite { return NewImageSprite(textImage(s), SpriteOptions{ID: s}) }
		s := newTestLayout(t, `
			c = x: after(bb), y: same(bb);
			bb = x: after(a), y: below(a);
			a = off: [0, -1];`)
		change := newActor("change", func(ctx SceneObjectContext) {
			switch ctx.Frame() {
			case 1:
				dev.check(t, "first frame", 50,
					" a        ", "  bbc     ", "          ", "          ", "          ")
				if err := s.UpdateSpec("a = x: right(), y: bottom();"); err != nil {
					t.Error(err)
				}
				if err := s.UpdateSpec("a = x: up();"); err == nil || !strings.Contains(err.Error(), `layout "layout": 1:8`) {
					t.Errorf("got error %v for a wrong spec", err)
				}
			case 3:
				ctx.ExitGame()
			}
		})
		err := e.StartGame(newTestScene("s", s, change, sprite("c"), sprite("bb"), sprite("a")))
		dev.check(t, "after UpdateSpec", 0, // Nothing changed on the last frame.
			"          ", "  bbc     ", "          ", "        a ", "          ")
		return err
	})
}

func TestLayoutSpriteErrors(t *testing.T) {
	if s, err := NewLayoutSprite("", "a = x: left(a);", nil); s != nil || err == nil {
		t.Errorf("got %v, %v for a cycle, want an error", s, err)
	}
	ctx := &layoutContext{testContext{canvas: newTestCanvas(20, 10)}, []SceneObject{
		newTestObject("fixed"), NewImageSprite(textImage("a"), SpriteOptions{ID: "spr"}),
	}}
	for name, spec := range map[string]string{
		"unknown object":    "x = x: left();",
		"unknown reference": "spr = x: left(x);",
		"no SetXY":          "fixed = x: left();",
	} {
		s := newTestLayout(t, spec)
		expectPanic(t, name, func() { s.Monitor(ctx) })
	}
}
