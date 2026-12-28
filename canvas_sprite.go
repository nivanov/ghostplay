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

// CanvasSprite is a sprite for drawing anywhere on the screen. Its Rect is the camera frame, so it
// is always in view. Create it with [NewCanvasSprite].
//
// Shaders get the same Rect, so for a shader that works on the area of its object, this is the
// whole camera frame.
//
// If the sprite has its own state, embed it and define Update, Render or both. Update has to call
// the one of CanvasSprite:
//
//	type pipe struct {
//		*ghostplay.CanvasSprite
//		x int
//	}
//
//	func (p *pipe) Update(ctx ghostplay.SceneObjectContext) {
//		p.CanvasSprite.Update(ctx)
//		p.x--
//	}
//
//	func (p *pipe) Render(ctx ghostplay.SceneObjectContext) {
//		canv := ctx.Canvas()
//		px := ghostplay.NewPixel('#', ghostplay.ColorGreen)
//		canv.DrawLine(ghostplay.Int2{X: p.x}, ghostplay.Int2{X: p.x, Y: canv.Height() - 1}, 0, ghostplay.SolidPixel(px))
//	}
//
//	obj := &pipe{ghostplay.NewCanvasSprite("pipe", nil, nil), 80}
type CanvasSprite struct {
	BaseSceneObject
	draw    func(ctx SceneObjectContext) // Can be nil.
	shaders []Shader
	rect    Rect
}

// NewCanvasSprite returns a sprite that calls draw on each frame to draw on [SceneObjectContext.Canvas].
// Both draw and shaders can be nil. If id is empty, the sprite gets a random one. It panics if the
// ID is invalid. See [NewBaseSceneObject].
func NewCanvasSprite(id string, draw func(ctx SceneObjectContext), shaders []Shader, tags ...string) *CanvasSprite {
	return &CanvasSprite{BaseSceneObject: NewBaseSceneObject(id, tags...), draw: draw, shaders: shaders}
}

// Rect returns the camera frame at the time of the last Update. It is empty before the first one.
func (s *CanvasSprite) Rect() Rect { return s.rect }

// Z returns 0. It has no effect on the z-indexes that are used for drawing.
func (s *CanvasSprite) Z() int { return 0 }

// Shaders implements [SceneObject].
func (s *CanvasSprite) Shaders() []Shader { return s.shaders }

// Update sets Rect to the camera frame.
func (s *CanvasSprite) Update(ctx SceneObjectContext) { s.rect = ctx.CameraFrame() }

// Render implements [SceneObject].
func (s *CanvasSprite) Render(ctx SceneObjectContext) {
	if s.draw != nil {
		s.draw(ctx)
	}
}
