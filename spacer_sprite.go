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

// SpacerSprite is a sprite that has a size but draws nothing. Use it to add space between other
// sprites in a [LayoutSprite]. Create it with [NewSpacerSprite].
type SpacerSprite struct {
	DynamicSprite
	dim Dim
}

// NewSpacerSprite returns a spacer with the given size. It panics if the ID is invalid. See
// [NewBaseSceneObject].
func NewSpacerSprite(dim Dim, opts SpriteOptions) *SpacerSprite {
	return &SpacerSprite{DynamicSprite: NewDynamicSprite(opts), dim: dim}
}

// SetDim changes the size.
func (s *SpacerSprite) SetDim(dim Dim) { s.dim = dim }

// SetWidth changes the width. It panics if w is negative.
func (s *SpacerSprite) SetWidth(w int) { s.dim = MustDim(w, s.dim.h) }

// SetHeight changes the height. It panics if h is negative.
func (s *SpacerSprite) SetHeight(h int) { s.dim = MustDim(s.dim.w, h) }

// Rect implements [SceneObject].
func (s *SpacerSprite) Rect() Rect { return NewRect(s.x, s.y, s.dim) }

// CollisionRect implements [SceneObject].
func (s *SpacerSprite) CollisionRect() (Rect, bool) { return s.Rect(), s.IsCollidable() }
