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
	"slices"
	"time"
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

// BubbleOptions has the settings of a [BubbleSprite]. BgPx and Duration are required.
type BubbleOptions struct {
	// DX and DY return how far the sprite moves on the current frame. They can be nil, which is 0.
	DX, DY func(ctx SceneObjectContext) float32

	// BgPx is the background that the image fades out to. It must have a background color.
	BgPx Pixel

	// Duration of the effect. It must be longer than [FrameTime].
	Duration time.Duration

	// OnFinish is called on the last frame of the effect. Can be nil.
	OnFinish func(ctx SceneObjectContext)

	// Keep is whether the sprite stays in the scene when the effect is finished. Its image then has
	// its original colors again, and it still moves. By default the sprite is deleted.
	Keep bool
}

// BubbleSprite is an [ImageSprite] that moves and fades out, usually a speech bubble or the points
// that the player has just won. Add it with [SceneObjectContext.AddObject] when it is needed:
//
//	ctx.AddObject(ghostplay.NewBubbleSprite(img, ghostplay.BubbleOptions{
//		DY:       func(ghostplay.SceneObjectContext) float32 { return -0.3 },
//		BgPx:     bgPx,
//		Duration: time.Second,
//	}, ghostplay.SpriteOptions{X: x, Y: y}))
//
// If you embed it and define Update, call the one of BubbleSprite there.
type BubbleSprite struct {
	ImageSprite
	bubble       BubbleOptions
	fracX, fracY float32 // The exact position is this far from the one of the sprite.
}

// NewBubbleSprite returns a sprite that moves and fades out from the first frame on. The fade is
// called after the shaders in opts. It doesn't change pixels above the z-index of the sprite.
//
// It panics if the ID, BgPx or Duration is invalid. See [NewBaseSceneObject] and
// [NewDurationShader].
func NewBubbleSprite(img *Image, bubble BubbleOptions, opts SpriteOptions) *BubbleSprite {
	s := &BubbleSprite{bubble: bubble}
	fade := NewFadeOutShader(DurationShaderOptions{
		Duration:  bubble.Duration,
		BgPx:      bubble.BgPx,
		AutoStart: true,
		Skip:      func(zpx ZPixel, _, _ int) bool { return zpx.Z > s.Z() },
		OnFinish: func(ctx SceneObjectContext) {
			if !s.bubble.Keep {
				ctx.DeleteObject(s.ID())
			}
			if s.bubble.OnFinish != nil {
				s.bubble.OnFinish(ctx)
			}
		},
	})
	opts.Shaders = append(slices.Clone(opts.Shaders), fade)
	s.ImageSprite = *NewImageSprite(img, opts)
	return s
}

// SetOnFinish sets the function that is called on the last frame of the effect. It can be nil.
func (s *BubbleSprite) SetOnFinish(f func(ctx SceneObjectContext)) { s.bubble.OnFinish = f }

// Update implements [SceneObject]. It moves the sprite.
func (s *BubbleSprite) Update(ctx SceneObjectContext) {
	move := func(pos int, frac float32, delta func(SceneObjectContext) float32) (int, float32) {
		if delta != nil {
			frac += delta(ctx)
		}
		d := round32(frac)
		return pos + d, frac - float32(d)
	}
	s.x, s.fracX = move(s.x, s.fracX, s.bubble.DX)
	s.y, s.fracY = move(s.y, s.fracY, s.bubble.DY)
}
