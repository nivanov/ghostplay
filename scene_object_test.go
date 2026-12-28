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

// testObject is a scene object that overrides only some of the methods.
type testObject struct {
	BaseSceneObject
	rect       Rect
	z          int
	collidable bool
}

func (o *testObject) Rect() Rect                  { return o.rect }
func (o *testObject) Z() int                      { return o.z }
func (o *testObject) CollisionRect() (Rect, bool) { return o.rect, o.collidable }

func newTestObject(id string, tags ...string) *testObject {
	return &testObject{BaseSceneObject: NewBaseSceneObject(id, tags...)}
}

func TestBaseSceneObject(t *testing.T) {
	var o SceneObject = newTestObject("bird-1_$ж", "b", "a")
	if o.ID() != "bird-1_$ж" || !slices.Equal(o.Tags(), []string{"a", "b"}) {
		t.Errorf("ID = %q, Tags = %q", o.ID(), o.Tags())
	}
	if !o.IsVisible() {
		t.Error("a new object should be visible")
	}
	o.SetVisible(false)
	if o.IsVisible() {
		t.Error("the object should be hidden")
	}
	o.SetVisible(true)
	if !o.IsVisible() {
		t.Error("the object should be visible again")
	}
	if o.State() != StateInit || len(o.Shaders()) != 0 {
		t.Errorf("State = %d, Shaders = %v", o.State(), o.Shaders())
	}
	// The defaults do nothing with the context.
	o.Update(nil)
	o.Monitor(nil)
	o.Render(nil)

	b := NewBaseSceneObject("b")
	if _, ok := b.CollisionRect(); ok {
		t.Error("an object should have no collision shape by default")
	}
}

func TestBaseSceneObjectID(t *testing.T) {
	a, b := newTestObject(""), newTestObject("")
	if a.ID() == "" || a.ID() == b.ID() {
		t.Errorf("random IDs are %q and %q", a.ID(), b.ID())
	}
	for _, id := range []string{"a b", "a.b", "a/b", " ", "a\n"} {
		expectPanic(t, "ID "+id, func() { NewBaseSceneObject(id) })
	}
}

func TestDescribeObject(t *testing.T) {
	o := newTestObject("bird", "b", "a")
	o.rect, o.z = NewRect(1, -2, MustDim(3, 4)), 5
	if got, want := describeObject(o), "[id=bird, tags=[a b], visible=true, rect=[x=1,y=-2,w=3,h=4], z=5, collision=none]"; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
	o.collidable = true
	o.SetVisible(false)
	if got, want := describeObject(o), "[id=bird, tags=[a b], visible=false, rect=[x=1,y=-2,w=3,h=4], z=5, collision=[x=1,y=-2,w=3,h=4]]"; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestShaderFunc(t *testing.T) {
	var got Rect
	var s Shader = ShaderFunc(func(_ SceneObjectContext, objRect Rect, inCamera bool) {
		if inCamera {
			got = objRect
		}
	})
	want := NewRect(1, 2, MustDim(3, 4))
	s.Render(nil, want, true)
	if got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}
