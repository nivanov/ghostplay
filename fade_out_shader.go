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

// FadeOutShader fades the colors of an object or of the entire camera frame to those of a
// background pixel. To fade out the camera frame, attach it to an [OffScreenSprite].
//
// After the last frame of the effect the shader doesn't change anything, so the original colors are
// back. Use OnFinish to hide the object, switch the scene or end the game.
type FadeOutShader struct {
	DurationShader
}

// NewFadeOutShader returns a fade out shader. It panics if the options are invalid. See
// [NewDurationShader].
func NewFadeOutShader(opts DurationShaderOptions) *FadeOutShader {
	return &FadeOutShader{NewDurationShader(opts)}
}

// Render implements [Shader].
func (s *FadeOutShader) Render(ctx SceneObjectContext, objRect Rect, inCamera bool) {
	to := s.BgPx()
	toBg, _ := to.Bg()
	s.RenderPixels(ctx, objRect, inCamera, func(zpx ZPixel, _, _, frame, frames int) Pixel {
		px, bal := zpx.Px, s.Balance(frame, frames)
		if bg, ok := px.Bg(); ok {
			px = px.WithBg(MixColors(bg, toBg, bal))
		}
		return px.WithFg(MixColors(px.Fg, to.Fg, bal))
	})
}
