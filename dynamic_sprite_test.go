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

// testContext is a context with a canvas and a key press. Its other methods panic.
type testContext struct {
	SceneObjectContext
	canvas *Canvas
	key    KeyboardKey
	hasKey bool
	exited bool
}

func (c *testContext) Canvas() *Canvas { return c.canvas }
func (c *testContext) ExitGame()       { c.exited = true }
func (c *testContext) KeyboardEvent() (KeyboardEvent, bool) {
	return KeyboardEvent{Key: c.key}, c.hasKey
}

func TestDynamicSprite(t *testing.T) {
	sh := ShaderFunc(func(SceneObjectContext, Rect, bool) {})
	s := NewDynamicSprite(SpriteOptions{
		ID: "bird", X: 1, Y: 2, Z: 3, Collidable: true, Shaders: []Shader{sh}, Tags: []string{"b", "a"},
	})
	check := func(x, y, z int) {
		t.Helper()
		if s.X() != x || s.Y() != y || s.Z() != z {
			t.Errorf("got (%d, %d, %d), want (%d, %d, %d)", s.X(), s.Y(), s.Z(), x, y, z)
		}
	}
	check(1, 2, 3)
	s.SetX(-4)
	check(-4, 2, 3)
	s.SetY(5)
	check(-4, 5, 3)
	s.SetXY(6, 7)
	s.SetZ(-1)
	check(6, 7, -1)
	s.Reset()
	check(1, 2, 3)

	if s.ID() != "bird" || !slices.Equal(s.Tags(), []string{"a", "b"}) {
		t.Errorf("ID = %q, Tags = %q", s.ID(), s.Tags())
	}
	if !s.IsCollidable() || len(s.Shaders()) != 1 || !s.IsVisible() {
		t.Errorf("IsCollidable = %t, %d shaders, IsVisible = %t", s.IsCollidable(), len(s.Shaders()), s.IsVisible())
	}
}

func TestDynamicSpriteDefaults(t *testing.T) {
	a, b := NewDynamicSprite(SpriteOptions{}), NewDynamicSprite(SpriteOptions{})
	if a.ID() == "" || a.ID() == b.ID() {
		t.Errorf("random IDs are %q and %q", a.ID(), b.ID())
	}
	if a.IsCollidable() || len(a.Shaders()) != 0 {
		t.Errorf("IsCollidable = %t, Shaders = %v", a.IsCollidable(), a.Shaders())
	}
	expectPanic(t, "invalid ID", func() { NewDynamicSprite(SpriteOptions{ID: "a b"}) })
}

func TestDynamicSpriteInit(t *testing.T) {
	s := NewDynamicSprite(SpriteOptions{X: 1, Y: 2, Z: 3})
	s.SetXY(4, 5)
	s.SetZ(6)
	if s.InitX() != 1 || s.InitY() != 2 || s.InitZ() != 3 {
		t.Errorf("initial position = (%d, %d, %d)", s.InitX(), s.InitY(), s.InitZ())
	}
	s.ResetXY()
	if s.X() != 1 || s.Y() != 2 || s.Z() != 6 {
		t.Errorf("position after ResetXY = (%d, %d, %d)", s.X(), s.Y(), s.Z())
	}
}
