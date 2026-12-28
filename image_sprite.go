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
	pos          func(c *Canvas) (x, y int) // Can be nil.
}

// NewImageSprite returns a sprite that shows img. It panics if the ID is invalid. See
// [NewBaseSceneObject].
func NewImageSprite(img *Image, opts SpriteOptions) *ImageSprite {
	return &ImageSprite{DynamicSprite: NewDynamicSprite(opts), img: img, initImg: img}
}

// NewImageSpriteFunc is like [NewImageSprite], but on each frame the sprite moves to the position
// that pos returns for the current canvas. Use it when the size of the scene can change:
//
//	// Always in the bottom right corner.
//	logo := ghostplay.NewImageSpriteFunc(img, func(c *ghostplay.Canvas) (x, y int) {
//		return c.Width() - img.Width(), c.Height() - img.Height()
//	}, ghostplay.SpriteOptions{ID: "logo"})
//
// The position in opts is used only until the first Update. If you embed the sprite and define
// Update, call the one of ImageSprite there.
func NewImageSpriteFunc(img *Image, pos func(c *Canvas) (x, y int), opts SpriteOptions) *ImageSprite {
	s := NewImageSprite(img, opts)
	s.pos = pos
	return s
}

// Image returns the current image.
func (s *ImageSprite) Image() *Image { return s.img }

// InitImage returns the initial image.
func (s *ImageSprite) InitImage() *Image { return s.initImg }

// SetImage changes the image. The size of the sprite changes with it.
func (s *ImageSprite) SetImage(img *Image) { s.img = img }

// Reset sets the image, the position and the z-index back to their initial values.
func (s *ImageSprite) Reset() {
	s.DynamicSprite.Reset()
	s.img = s.initImg
}

// Update implements [SceneObject]. It moves a sprite that was created with [NewImageSpriteFunc].
func (s *ImageSprite) Update(ctx SceneObjectContext) {
	if s.pos != nil {
		s.SetXY(s.pos(ctx.Canvas()))
	}
}

// Rect implements [SceneObject].
func (s *ImageSprite) Rect() Rect { return NewRect(s.x, s.y, s.img.Dim()) }

// CollisionRect implements [SceneObject].
func (s *ImageSprite) CollisionRect() (Rect, bool) { return s.Rect(), s.IsCollidable() }

// Render implements [SceneObject].
func (s *ImageSprite) Render(ctx SceneObjectContext) { ctx.Canvas().DrawImage(s.img, s.x, s.y, s.z) }
