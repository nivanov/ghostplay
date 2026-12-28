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

// Centering is the direction in which a [CenteredImageSprite] is centered.
type Centering int

const (
	CenterBoth Centering = iota // Horizontally and vertically.
	CenterHor                   // Only horizontally. The y-coordinate is not changed.
	CenterVert                  // Only vertically. The x-coordinate is not changed.
)

// CenteredImageSprite is an [ImageSprite] that moves to the center of the canvas on each frame,
// also when the image or the size of the scene changes. Create it with [NewCenteredImageSprite].
//
// If you embed it and define Update, call the one of CenteredImageSprite there.
type CenteredImageSprite struct {
	ImageSprite
	centering Centering
}

// NewCenteredImageSprite returns a sprite that shows img in the center. With [CenterHor] or
// [CenterVert], the other coordinate is the one in opts until it is changed with SetX or SetY. It
// panics if the ID is invalid. See [NewBaseSceneObject].
func NewCenteredImageSprite(img *Image, centering Centering, opts SpriteOptions) *CenteredImageSprite {
	return &CenteredImageSprite{*NewImageSprite(img, opts), centering}
}

// Update moves the sprite to the center.
func (s *CenteredImageSprite) Update(ctx SceneObjectContext) {
	canv := ctx.Canvas()
	if s.centering != CenterVert {
		s.SetX((canv.Width() - s.img.Width()) / 2)
	}
	if s.centering != CenterHor {
		s.SetY((canv.Height() - s.img.Height()) / 2)
	}
}
