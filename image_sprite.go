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

// ImageSprite is a sprite that shows an image. The image and the position can be changed at any
// time. Create it with [NewImageSprite]. For an image in the center there is [CenteredImageSprite].
//
// To move the sprite or change it in other ways during the game, embed it and define Update. This
// one is always in the bottom right corner, also when the size of the scene changes:
//
//	type logo struct{ *ghostplay.ImageSprite }
//
//	func (l logo) Update(ctx ghostplay.SceneObjectContext) {
//		canv, img := ctx.Canvas(), l.Image()
//		l.SetXY(canv.Width()-img.Width(), canv.Height()-img.Height())
//	}
//
//	obj := logo{ghostplay.NewImageSprite(img, ghostplay.SpriteOptions{ID: "logo"})}
type ImageSprite struct {
	DynamicSprite
	img, initImg *Image
}

// NewImageSprite returns a sprite that shows img. It panics if the ID is invalid. See
// [NewBaseSceneObject].
func NewImageSprite(img *Image, opts SpriteOptions) *ImageSprite {
	return &ImageSprite{DynamicSprite: NewDynamicSprite(opts), img: img, initImg: img}
}

// Image returns the current image.
func (s *ImageSprite) Image() *Image { return s.img }

// SetImage changes the image. The size of the sprite changes with it.
func (s *ImageSprite) SetImage(img *Image) { s.img = img }

// Reset sets the image, the position and the z-index back to their initial values.
func (s *ImageSprite) Reset() {
	s.DynamicSprite.Reset()
	s.img = s.initImg
}

// Rect implements [SceneObject].
func (s *ImageSprite) Rect() Rect { return NewRect(s.x, s.y, s.img.Dim()) }

// CollisionRect implements [SceneObject].
func (s *ImageSprite) CollisionRect() (Rect, bool) { return s.Rect(), s.IsCollidable() }

// Render implements [SceneObject].
func (s *ImageSprite) Render(ctx SceneObjectContext) { ctx.Canvas().DrawImage(s.img, s.x, s.y, s.z) }
