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

// LabelSprite is a sprite that shows one line of text. The text and the position can be changed at
// any time, and the size of the sprite changes with the text. Create it with [NewLabelSprite] or
// [NewLabelSpriteBg].
type LabelSprite struct {
	DynamicSprite
	text   string
	img    *Image
	render func(s string) *Image
}

// LabelOptions has the settings for the look of a [LabelSprite]. All of them are optional.
type LabelOptions struct {
	Font Font // If nil, it is [SystemFont].

	// Skin is called for each pixel of the text and its position in the label, and its result is
	// drawn. It is called once for each text. Spaces around the text are transparent pixels.
	Skin func(px Pixel, x, y int) Pixel
}

// NewLabelSprite returns a sprite that shows text without a background color. It panics if the ID
// is invalid. See [NewBaseSceneObject].
func NewLabelSprite(text string, fg Color, label LabelOptions, opts SpriteOptions) *LabelSprite {
	return newLabelSprite(text, label, opts, func(f Font, s string) *Image { return f.Render(s, fg) })
}

// NewLabelSpriteBg is like [NewLabelSprite] with a background color.
func NewLabelSpriteBg(text string, fg, bg Color, label LabelOptions, opts SpriteOptions) *LabelSprite {
	return newLabelSprite(text, label, opts, func(f Font, s string) *Image { return f.RenderBg(s, fg, bg) })
}

func newLabelSprite(
	text string, label LabelOptions, opts SpriteOptions, render func(f Font, s string) *Image,
) *LabelSprite {
	font := label.Font
	if font == nil {
		font = SystemFont
	}
	s := &LabelSprite{DynamicSprite: NewDynamicSprite(opts)}
	s.render = func(text string) *Image {
		img := render(font, text).TrimBg()
		if label.Skin != nil {
			img = img.Skin(label.Skin)
		}
		return img
	}
	s.SetText(text)
	return s
}

// Text returns the current text.
func (s *LabelSprite) Text() string { return s.text }

// SetText changes the text. It panics if the font doesn't have one of the characters.
func (s *LabelSprite) SetText(text string) { s.text, s.img = text, s.render(text) }

// Rect implements [SceneObject].
func (s *LabelSprite) Rect() Rect { return NewRect(s.x, s.y, s.img.Dim()) }

// CollisionRect implements [SceneObject].
func (s *LabelSprite) CollisionRect() (Rect, bool) { return s.Rect(), s.IsCollidable() }

// Render implements [SceneObject].
func (s *LabelSprite) Render(ctx SceneObjectContext) { ctx.Canvas().DrawImage(s.img, s.x, s.y, s.z) }
