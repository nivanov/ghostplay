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

// TitlePanelSprite is a filled panel with a border and a title in the center of the top side:
//
//	.------Title-------.
//	|                  |
//	|                  |
//	'------------------'
//
// Create it with [NewTitlePanelSprite].
type TitlePanelSprite struct {
	DynamicSprite
	dim   Dim
	panel TitlePanelOptions
}

// TitlePanelOptions has the settings for the look of a [TitlePanelSprite].
type TitlePanelOptions struct {
	Bg     Color // Color of the area, which is drawn below the border too.
	Border Border
	Title  []Pixel // Can be empty.

	// BorderSkin is called for each pixel of the border and its position in the panel, and its
	// result is drawn. It is not called for the title. It can be nil.
	BorderSkin func(px Pixel, x, y int) Pixel
}

// NewTitlePanelSprite returns a panel with the given size, which includes the border. It panics if
// the ID is invalid. See [NewBaseSceneObject].
func NewTitlePanelSprite(dim Dim, panel TitlePanelOptions, opts SpriteOptions) *TitlePanelSprite {
	return &TitlePanelSprite{DynamicSprite: NewDynamicSprite(opts), dim: dim, panel: panel}
}

// Rect implements [SceneObject].
func (s *TitlePanelSprite) Rect() Rect { return NewRect(s.x, s.y, s.dim) }

// CollisionRect implements [SceneObject].
func (s *TitlePanelSprite) CollisionRect() (Rect, bool) { return s.Rect(), s.IsCollidable() }

// Render implements [SceneObject].
func (s *TitlePanelSprite) Render(ctx SceneObjectContext) {
	canv, r, p := ctx.Canvas(), s.Rect(), s.panel
	canv.FillRect(r, s.z, SolidPixel(NewPixelBg(' ', p.Bg, p.Bg)))
	var skin func(px Pixel, x, y int) Pixel
	if p.BorderSkin != nil {
		skin = func(px Pixel, x, y int) Pixel { return p.BorderSkin(px, x-r.X, y-r.Y) }
	}
	canv.DrawBorder(r, s.z, p.Border, skin)
	canv.DrawPixels(p.Title, r.X+(s.dim.w-len(p.Title))/2, r.Y, s.z)
}
