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

// SpriteOptions has the settings that most sprites have in common. All of them are optional.
type SpriteOptions struct {
	ID         string // Unique ID. If empty, the sprite gets a random one.
	X, Y       int    // Initial position of the top left corner.
	Z          int    // Initial z-index.
	Collidable bool   // Whether the sprite has a collision shape, which is its Rect.
	Shaders    []Shader
	Tags       []string
}

// DynamicSprite is a [BaseSceneObject] with a position and a z-index that can be changed. It is
// embedded in the types of sprites. Such a type has to define Rect. If it can collide, it also has
// to define CollisionRect, because the one of DynamicSprite always returns false:
//
//	type box struct {
//		ghostplay.DynamicSprite
//		dim ghostplay.Dim
//	}
//
//	func (b *box) Rect() ghostplay.Rect { return ghostplay.NewRect(b.X(), b.Y(), b.dim) }
//	func (b *box) CollisionRect() (ghostplay.Rect, bool) { return b.Rect(), b.IsCollidable() }
//
// Create it with [NewDynamicSprite].
type DynamicSprite struct {
	BaseSceneObject
	x, y, z int
	opts    SpriteOptions
}

// NewDynamicSprite returns a sprite with the given options. It panics if the ID is invalid. See
// [NewBaseSceneObject].
func NewDynamicSprite(opts SpriteOptions) DynamicSprite {
	return DynamicSprite{
		BaseSceneObject: NewBaseSceneObject(opts.ID, opts.Tags...),
		x:               opts.X,
		y:               opts.Y,
		z:               opts.Z,
		opts:            opts,
	}
}

// X returns the x-coordinate of the left side.
func (s *DynamicSprite) X() int { return s.x }

// Y returns the y-coordinate of the top side.
func (s *DynamicSprite) Y() int { return s.y }

// Z implements [SceneObject].
func (s *DynamicSprite) Z() int { return s.z }

// InitX returns the initial x-coordinate, which is the X option.
func (s *DynamicSprite) InitX() int { return s.opts.X }

// InitY returns the initial y-coordinate, which is the Y option.
func (s *DynamicSprite) InitY() int { return s.opts.Y }

// InitZ returns the initial z-index, which is the Z option.
func (s *DynamicSprite) InitZ() int { return s.opts.Z }

// SetX sets the x-coordinate of the left side.
func (s *DynamicSprite) SetX(x int) { s.x = x }

// SetY sets the y-coordinate of the top side.
func (s *DynamicSprite) SetY(y int) { s.y = y }

// SetXY sets the position of the top left corner.
func (s *DynamicSprite) SetXY(x, y int) { s.x, s.y = x, y }

// SetZ sets the z-index.
func (s *DynamicSprite) SetZ(z int) { s.z = z }

// ResetXY sets the position back to its initial value. The z-index is not changed.
func (s *DynamicSprite) ResetXY() { s.x, s.y = s.opts.X, s.opts.Y }

// Reset sets the position and the z-index back to their initial values.
func (s *DynamicSprite) Reset() { s.x, s.y, s.z = s.opts.X, s.opts.Y, s.opts.Z }

// IsCollidable returns the Collidable option.
func (s *DynamicSprite) IsCollidable() bool { return s.opts.Collidable }

// Shaders implements [SceneObject].
func (s *DynamicSprite) Shaders() []Shader { return s.opts.Shaders }
