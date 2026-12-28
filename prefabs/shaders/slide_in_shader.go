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

import "github.com/nivanov/ghostplay"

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
// attach it to a [ghostplay.OffScreenSprite].
type SlideInShader struct {
	slide
}

// NewSlideInShader returns a slide in shader. It panics if the options are invalid. See
// [ghostplay.NewDurationShader].
//
// Balance in the options is called for each pixel, and frames is the frame on which the pixel is
// finished, see [SlideDirection.Matrix]. For a sharper edge use [ghostplay.SigmoidBalance].
//
// To start with the scene, a slide in needs AutoStart.
func NewSlideInShader(dir SlideDirection, opts ghostplay.DurationShaderOptions) *SlideInShader {
	return &SlideInShader{newSlide(dir, opts)}
}

// Render implements [ghostplay.Shader].
func (s *SlideInShader) Render(ctx ghostplay.SceneObjectContext, objRect ghostplay.Rect, inCamera bool) {
	from := s.BgPx()
	fromBg, _ := from.Bg()
	s.render(ctx, objRect, inCamera, func(px ghostplay.Pixel, bal float32) ghostplay.Pixel {
		if bg, ok := px.Bg(); ok {
			px = px.WithBg(ghostplay.MixColors(fromBg, bg, bal))
		}
		return px.WithFg(ghostplay.MixColors(from.Fg, px.Fg, bal))
	})
}

// slide is the common part of [SlideInShader] and [SlideOutShader].
type slide struct {
	ghostplay.DurationShader
	dir         SlideDirection
	entireFrame bool

	matrix *ghostplay.Array2D[int] // For an area of the size of the array and the number of frames below.
	frames int
}

func newSlide(dir SlideDirection, opts ghostplay.DurationShaderOptions) slide {
	if dir < 0 || dir >= numSlideDirections {
		panic("shaders: unknown slide direction: " + dir.String())
	}
	return slide{DurationShader: ghostplay.NewDurationShader(opts), dir: dir, entireFrame: opts.EntireFrame}
}

// render replaces each pixel with the result of f, which gets the pixel and its balance.
func (s *slide) render(
	ctx ghostplay.SceneObjectContext, rect ghostplay.Rect, inCamera bool,
	f func(px ghostplay.Pixel, bal float32) ghostplay.Pixel,
) {
	if s.entireFrame {
		rect = ctx.CameraFrame()
	}
	s.RenderPixels(ctx, rect, inCamera, func(zpx ghostplay.ZPixel, x, y, frame, frames int) ghostplay.Pixel {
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
