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

func TestOffScreenSprite(t *testing.T) {
	sh := ShaderFunc(func(SceneObjectContext, Rect, bool) {})
	var o SceneObject = NewOffScreenSprite("fade", []Shader{sh}, "b", "a")
	if o.ID() != "fade" || !slices.Equal(o.Tags(), []string{"a", "b"}) || len(o.Shaders()) != 1 {
		t.Errorf("ID = %q, Tags = %q, %d shaders", o.ID(), o.Tags(), len(o.Shaders()))
	}
	if o.IsVisible() || o.Rect() != (Rect{}) || o.Z() != 0 {
		t.Errorf("IsVisible = %t, Rect = %v, Z = %d", o.IsVisible(), o.Rect(), o.Z())
	}
	if _, ok := o.CollisionRect(); ok {
		t.Error("an off-screen sprite should have no collision shape")
	}
	o.Update(nil) // Does nothing.

	if a, b := NewOffScreenSprite("", nil), NewOffScreenSprite("", nil); a.ID() == b.ID() {
		t.Errorf("both random IDs are %q", a.ID())
	}
}

func TestUpdateSprite(t *testing.T) {
	want := &testContext{}
	var got []SceneObjectContext
	s := NewUpdateSprite(func(ctx SceneObjectContext) { got = append(got, ctx) }, "ctrl")
	s.Update(want)
	s.Update(want)
	if !slices.Equal(got, []SceneObjectContext{want, want}) {
		t.Errorf("f got %v", got)
	}
	if s.IsVisible() || !s.HasAnyTag("ctrl") {
		t.Errorf("IsVisible = %t, Tags = %q", s.IsVisible(), s.Tags())
	}
}
