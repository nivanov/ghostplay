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

package shaders

import gp "github.com/nivanov/ghostplay"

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

// SlideOutShader gradually hides an object or the entire camera frame in a [SlideDirection]. Each
// pixel fades from its own colors to those of a background pixel. To use it for the camera frame,
// attach it to a [gp.OffScreenSprite].
//
// After the last frame of the effect the shader doesn't change anything, so the original colors are
// back. Use OnFinish to hide the object, switch the scene or end the game.
type SlideOutShader struct {
	slide
}

// NewSlideOutShader returns a slide out shader. It panics if the options are invalid. See
// [gp.NewDurationShader].
//
// Balance in the options is called for each pixel, and frames is the frame on which the pixel is
// finished, see [SlideDirection.Matrix]. For a sharper edge use [gp.SigmoidBalance].
func NewSlideOutShader(dir SlideDirection, opts gp.DurationShaderOptions) *SlideOutShader {
	return &SlideOutShader{newSlide(dir, opts)}
}

// Render implements [gp.Shader].
func (s *SlideOutShader) Render(ctx gp.SceneObjectContext, objRect gp.Rect, inCamera bool) {
	to := s.BgPx()
	toBg, _ := to.Bg()
	s.render(ctx, objRect, inCamera, func(px gp.Pixel, bal float32) gp.Pixel {
		if bg, ok := px.Bg(); ok {
			px = px.WithBg(gp.MixColors(bg, toBg, bal))
		}
		return px.WithFg(gp.MixColors(px.Fg, to.Fg, bal))
	})
}
