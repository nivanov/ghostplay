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

// OffScreenSprite is an invisible scene object without a size. Use it for full-screen shaders and
// for game logic that doesn't belong to a visible object. Its Render is never called.
//
// Create it with [NewOffScreenSprite], [NewUpdateSprite] or [NewKeyboardSprite]. To add fields or
// lifecycle callbacks, embed the result.
type OffScreenSprite struct {
	BaseSceneObject
	shaders []Shader
	update  func(ctx SceneObjectContext) // Can be nil.
}

// NewOffScreenSprite returns a sprite with the given shaders, which can be nil. If id is empty, the
// sprite gets a random one. It panics if the ID is invalid. See [NewBaseSceneObject].
func NewOffScreenSprite(id string, shaders []Shader, tags ...string) *OffScreenSprite {
	s := &OffScreenSprite{BaseSceneObject: NewBaseSceneObject(id, tags...), shaders: shaders}
	s.SetVisible(false)
	return s
}

// NewUpdateSprite returns a sprite with a random ID that calls f on each frame.
func NewUpdateSprite(f func(ctx SceneObjectContext), tags ...string) *OffScreenSprite {
	s := NewOffScreenSprite("", nil, tags...)
	s.update = f
	return s
}

// Rect returns an empty rectangle at (0, 0).
func (s *OffScreenSprite) Rect() Rect { return Rect{} }

// Z returns 0.
func (s *OffScreenSprite) Z() int { return 0 }

// Shaders implements [SceneObject].
func (s *OffScreenSprite) Shaders() []Shader { return s.shaders }

// Update implements [SceneObject].
func (s *OffScreenSprite) Update(ctx SceneObjectContext) {
	if s.update != nil {
		s.update(ctx)
	}
}
