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

// Package shaders has ready-made shaders. Attach them to scene objects, see
// [gp.SceneObject]. [gp.FadeOutShader] is in the engine package, because the engine
// uses it too.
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

// FadeInShader fades the colors of an object or of the entire camera frame from those of a
// background pixel to their own. To fade in the camera frame, attach it to a
// [gp.OffScreenSprite].
type FadeInShader struct {
	gp.DurationShader
}

// NewFadeInShader returns a fade in shader. It panics if the options are invalid. See
// [gp.NewDurationShader].
//
// To start with the scene, a fade in needs AutoStart.
func NewFadeInShader(opts gp.DurationShaderOptions) *FadeInShader {
	return &FadeInShader{gp.NewDurationShader(opts)}
}

// Render implements [gp.Shader].
func (s *FadeInShader) Render(ctx gp.SceneObjectContext, objRect gp.Rect, inCamera bool) {
	from := s.BgPx()
	fromBg, _ := from.Bg()
	s.RenderPixels(ctx, objRect, inCamera, func(zpx gp.ZPixel, _, _, frame, frames int) gp.Pixel {
		px, bal := zpx.Px, s.Balance(frame, frames)
		if bg, ok := px.Bg(); ok {
			px = px.WithBg(gp.MixColors(fromBg, bg, bal))
		}
		return px.WithFg(gp.MixColors(from.Fg, px.Fg, bal))
	})
}
