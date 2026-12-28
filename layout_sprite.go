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

	"github.com/nivanov/ghostplay/internal/layout"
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

// LayoutSprite is an invisible object that moves other objects of the scene to the positions in a
// layout specification. It does this on each frame, after all objects are updated and before they are
// drawn. It never changes their size or z-index, and they can overlap.
//
// The objects have to be sprites with a SetXY method, such as those that embed [DynamicSprite].
//
// The specification is a list of positions, one for each object:
//
//	// The main panel is in the center of the scene.
//	panel = x: center(), y: center();
//
//	// Two buttons in the lower corners of the panel.
//	ok     = off: [1, 0], x: left(panel), y: bottom(panel);
//	cancel = off: [-1, 0], x: right(panel), y: bottom(panel);
//
//	// A label to the right of the panel, on the row of its top side.
//	help = off: [2, 0], x: after(panel), y: same(panel);
//
// A position starts with the ID of the object that is moved, and ends with a semicolon. It has one or
// more of these items, separated by commas:
//
//	off: [1, -2]    is added to the coordinates. The default is [0, 0].
//	x: left(id)     inside of the other object, one column from its left side. This is the default.
//	x: right(id)    inside of the other object, one column from its right side.
//	x: before(id)   to the left of the other object, next to it.
//	x: after(id)    to the right of the other object, next to it.
//	y: top(id)      inside of the other object, one row from its top side. This is the default.
//	y: bottom(id)   inside of the other object, one row from its bottom side.
//	y: above(id)    above the other object, next to it.
//	y: below(id)    below the other object, next to it.
//	x: center(id)   in the center of the other object, also for y.
//	x: same(id)     at the same coordinate as the other object, also for y.
//
// Without an ID, as in left(), the position is relative to the whole scene. The other object can be
// any object of the scene, also one that is not in the specification. The order of the positions
// doesn't matter. Comments are written as in Go.
type LayoutSprite struct {
	OffScreenSprite
	specs []layout.Spec
}

// NewLayoutSprite returns a sprite with the given specification. It returns an error if the
// specification has a syntax error or two positions for the same object, or if the position of an
// object depends on itself.
//
// If id is empty, the sprite gets a random one. NewLayoutSprite panics if the ID is invalid. See
// [NewBaseSceneObject].
//
// While the scene is played, all objects in the specification must be in the scene. The game panics
// if one is missing or can't be moved.
func NewLayoutSprite(id, spec string, shaders []Shader, tags ...string) (*LayoutSprite, error) {
	s := &LayoutSprite{OffScreenSprite: *NewOffScreenSprite(id, shaders, tags...)}
	if err := s.UpdateSpec(spec); err != nil {
		return nil, err
	}
	return s, nil
}

// UpdateSpec changes the specification. It is used from the next call of Monitor on, which is on the
// same frame if UpdateSpec is called in Update of a scene object. If it returns an error, the old
// specification is kept. See [NewLayoutSprite].
func (s *LayoutSprite) UpdateSpec(spec string) error {
	specs, err := layout.Compile(spec)
	if err != nil {
		return fmt.Errorf("layout %q: %w", s.ID(), err)
	}
	s.specs = specs
	return nil
}

// Monitor implements [SceneObject]. It moves the objects.
func (s *LayoutSprite) Monitor(ctx SceneObjectContext) {
	object := func(id string) SceneObject {
		obj, ok := ctx.Object(id)
		if !ok {
			panic(fmt.Sprintf("ghostplay: layout %q has an unknown scene object %q", s.ID(), id))
		}
		return obj
	}
	rect := func(id string) Rect {
		if id == "" {
			return ctx.Canvas().Rect()
		}
		return object(id).Rect()
	}
	for _, spec := range s.specs { // Each object comes after the ones that it refers to.
		obj, ok := object(spec.ID).(interface {
			SceneObject
			SetXY(x, y int)
		})
		if !ok {
			panic(fmt.Sprintf("ghostplay: layout %q can't move scene object %q, it has no SetXY method", s.ID(), spec.ID))
		}
		dim, xRef, yRef := obj.Rect().Dim(), rect(spec.X.Ref), rect(spec.Y.Ref)
		obj.SetXY(
			spec.OffX+layoutPos(spec.X.Dir, dim.w, xRef.X, xRef.Width()),
			spec.OffY+layoutPos(spec.Y.Dir, dim.h, yRef.Y, yRef.Height()),
		)
	}
}

// layoutPos returns the coordinate of an object with the given size on one axis. The other object
// starts at ref and has the size refSize.
func layoutPos(dir layout.Direction, size, ref, refSize int) int {
	switch dir {
	case layout.Left, layout.Top:
		return ref + 1
	case layout.Right, layout.Bottom:
		return ref + refSize - 1 - size
	case layout.Before, layout.Above:
		return ref - size
	case layout.After, layout.Below:
		return ref + refSize
	case layout.Center:
		return ref + (refSize-size)/2
	case layout.Same:
		return ref
	}
	panic(fmt.Sprintf("ghostplay: unknown layout direction %q", dir))
}
