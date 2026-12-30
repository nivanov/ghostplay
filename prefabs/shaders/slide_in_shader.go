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

// SlideInShader gradually reveals an object or the entire camera frame in a [SlideDirection]. Each
// pixel fades from the colors of a background pixel to its own. To use it for the camera frame,
// attach it to a [gp.OffScreenSprite].
type SlideInShader struct {
	slide
}

// NewSlideInShader returns a slide in shader. It panics if the options are invalid. See
// [gp.NewDurationShader].
//
// Balance in the options is called for each pixel, and frames is the frame on which the pixel is
// finished, see [SlideDirection.Matrix]. For a sharper edge use [gp.SigmoidBalance].
//
// To start with the scene, a slide in needs AutoStart.
func NewSlideInShader(dir SlideDirection, opts gp.DurationShaderOptions) *SlideInShader {
	return &SlideInShader{newSlide(dir, opts)}
}

// Render implements [gp.Shader].
func (s *SlideInShader) Render(ctx gp.SceneObjectContext, objRect gp.Rect, inCamera bool) {
	from := s.BgPx()
	fromBg, _ := from.Bg()
	s.render(ctx, objRect, inCamera, func(px gp.Pixel, bal float32) gp.Pixel {
		if bg, ok := px.Bg(); ok {
			px = px.WithBg(gp.MixColors(fromBg, bg, bal))
		}
		return px.WithFg(gp.MixColors(from.Fg, px.Fg, bal))
	})
}

// slide is the common part of [SlideInShader] and [SlideOutShader].
type slide struct {
	gp.DurationShader
	dir         SlideDirection
	entireFrame bool

	matrix *gp.Array2D[int] // For an area of the size of the array and the number of frames below.
	frames int
}

func newSlide(dir SlideDirection, opts gp.DurationShaderOptions) slide {
	if dir < 0 || dir >= numSlideDirections {
		panic("shaders: unknown slide direction: " + dir.String())
	}
	return slide{DurationShader: gp.NewDurationShader(opts), dir: dir, entireFrame: opts.EntireFrame}
}

// render replaces each pixel with the result of f, which gets the pixel and its balance.
func (s *slide) render(
	ctx gp.SceneObjectContext, rect gp.Rect, inCamera bool,
	f func(px gp.Pixel, bal float32) gp.Pixel,
) {
	if s.entireFrame {
		rect = ctx.CameraFrame()
	}
	s.RenderPixels(ctx, rect, inCamera, func(zpx gp.ZPixel, x, y, frame, frames int) gp.Pixel {
		if s.matrix == nil || s.matrix.Dim() != rect.Dim() || s.frames != frames {
			s.matrix, s.frames = s.dir.Matrix(rect.Dim(), frames), frames
		}
		bal := float32(1)
		if last := s.matrix.Get(x-rect.X, y-rect.Y); frame < last {
			bal = s.Balance(frame, last)
		}
		return f(zpx.Px, bal)
	})
}
