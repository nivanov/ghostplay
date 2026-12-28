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
	"fmt"
	"strings"
	"unicode"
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

// SceneObject is anything in a scene: a sprite, a label or an invisible object with game logic.
//
// To make a new kind, embed [BaseSceneObject] and define Rect, Z and the other methods that you
// need. This one draws a text in the top left corner:
//
//	type hello struct{ ghostplay.BaseSceneObject }
//
//	func (h *hello) Rect() ghostplay.Rect { return ghostplay.NewRect(0, 0, ghostplay.MustDim(5, 1)) }
//	func (h *hello) Z() int               { return 0 }
//	func (h *hello) Render(ctx ghostplay.SceneObjectContext) {
//		ctx.Canvas().DrawPixels(ghostplay.StyledString("Hello", ghostplay.ColorBlack), 0, 0, 0)
//	}
//
//	obj := &hello{ghostplay.NewBaseSceneObject("hello")}
//
// On each frame the engine calls Update of all objects, then Monitor of all objects, then Render
// of the objects that are visible and inside the camera frame, and then all shaders. Objects are
// called from the lowest to the highest z-index. Objects with the same z-index are called in the
// order they were added.
type SceneObject interface {
	lifecycleObject

	// ID returns the ID, which is unique in the scene.
	ID() string

	// Tags returns the tags, sorted and without duplicates.
	Tags() []string

	// HasAnyTag reports whether the object has at least one of the given tags.
	HasAnyTag(tags ...string) bool

	// IsVisible reports whether the object is visible. Render is not called for invisible objects,
	// but Update, Monitor and the shaders are.
	IsVisible() bool

	// SetVisible shows or hides the object, starting immediately.
	SetVisible(visible bool)

	// Rect returns the position and the size in the scene. It can be partly or fully outside the
	// scene.
	Rect() Rect

	// Z returns the z-index. Objects with a higher z-index are drawn over the others.
	Z() int

	// CollisionRect returns the collision shape, or false if the object can't collide. See
	// [SceneObjectContext.Collisions].
	CollisionRect() (Rect, bool)

	// Shaders returns the shaders that are attached to the object, in the order they are called.
	Shaders() []Shader

	// Update is called on each frame to change the state of the object. Don't draw here.
	Update(ctx SceneObjectContext)

	// Monitor is called on each frame after all objects are updated and before any is drawn. It is
	// for objects that depend on the new state of others, such as layouts. Don't draw here.
	Monitor(ctx SceneObjectContext)

	// Render draws the object. Don't change its state here.
	Render(ctx SceneObjectContext)
}

// BaseSceneObject has all methods of [SceneObject] except Rect and Z, and is embedded in the types
// of scene objects. By default an object is visible, has no shaders and no collision shape, and
// Update, Monitor and Render do nothing. Create it with [NewBaseSceneObject].
type BaseSceneObject struct {
	GameObject
	Lifecycle
	hidden bool
}

// NewBaseSceneObject returns an object with the given ID and tags. If id is empty, the object gets
// a random one. It panics if id has characters other than letters, digits, '-', '_' and '$'.
func NewBaseSceneObject(id string, tags ...string) BaseSceneObject {
	if strings.ContainsFunc(id, func(ch rune) bool {
		return !unicode.IsLetter(ch) && !unicode.IsDigit(ch) && !strings.ContainsRune("-_$", ch)
	}) {
		panic(fmt.Sprintf("ghostplay: scene object ID can have only letters, digits, '-', '_' and '$': %q", id))
	}
	return BaseSceneObject{GameObject: NewGameObject(id, tags...)}
}

// IsVisible implements [SceneObject].
func (o *BaseSceneObject) IsVisible() bool { return !o.hidden }

// SetVisible implements [SceneObject].
func (o *BaseSceneObject) SetVisible(visible bool) { o.hidden = !visible }

// CollisionRect returns false.
func (o *BaseSceneObject) CollisionRect() (Rect, bool) { return Rect{}, false }

// Shaders returns nil.
func (o *BaseSceneObject) Shaders() []Shader { return nil }

// Update does nothing.
func (o *BaseSceneObject) Update(SceneObjectContext) {}

// Monitor does nothing.
func (o *BaseSceneObject) Monitor(SceneObjectContext) {}

// Render does nothing.
func (o *BaseSceneObject) Render(SceneObjectContext) {}

// describeObject returns the main properties of o for the log.
func describeObject(o SceneObject) string {
	collision := "none"
	if r, ok := o.CollisionRect(); ok {
		collision = r.String()
	}
	return fmt.Sprintf("[id=%s, tags=%v, visible=%t, rect=%v, z=%d, collision=%s]",
		o.ID(), o.Tags(), o.IsVisible(), o.Rect(), o.Z(), collision)
}
