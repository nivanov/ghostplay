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

import (
	"fmt"

	"github.com/nivanov/ghostplay"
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

// RandomFadeInOptions has the settings of a [RandomFadeInShader]. Duration, BgPx and KeyFrame are
// required.
type RandomFadeInOptions struct {
	ghostplay.DurationShaderOptions

	// KeyFrame is how often the random characters change. If it is 3, they change on each 3rd frame.
	KeyFrame int

	// SkipSpaces is whether spaces stay spaces. Their colors still fade in.
	SkipSpaces bool
}

// RandomFadeInShader is like [FadeInShader], but also shows random characters, which turn into the
// real ones during the effect. The further the effect is, the fewer characters are random. To fade
// in the camera frame, attach it to a [ghostplay.OffScreenSprite].
//
// A pixel whose foreground color is already the final one has its real character. This is always so
// if it is the same as the foreground color of the background pixel.
type RandomFadeInShader struct {
	ghostplay.DurationShader
	entireFrame bool
	keyFrame    int
	skipSpaces  bool

	chars *ghostplay.Array2D[rune] // By position in the area. 0 is for the real character.
}

// NewRandomFadeInShader returns a fade in shader with random characters. It panics if the options
// are invalid. See [ghostplay.NewDurationShader].
//
// To start with the scene, a fade in needs AutoStart.
func NewRandomFadeInShader(opts RandomFadeInOptions) *RandomFadeInShader {
	if opts.KeyFrame <= 0 {
		panic(fmt.Sprintf("shaders: key frame of a random fade in shader must be > 0: %d", opts.KeyFrame))
	}
	return &RandomFadeInShader{
		DurationShader: ghostplay.NewDurationShader(opts.DurationShaderOptions),
		entireFrame:    opts.EntireFrame,
		keyFrame:       opts.KeyFrame,
		skipSpaces:     opts.SkipSpaces,
	}
}

// Render implements [ghostplay.Shader].
func (s *RandomFadeInShader) Render(ctx ghostplay.SceneObjectContext, objRect ghostplay.Rect, inCamera bool) {
	rect := objRect
	if s.entireFrame {
		rect = ctx.CameraFrame()
	}
	from := s.BgPx()
	fromBg, _ := from.Bg()
	first := true // First pixel of this frame.
	var bal float32
	s.RenderPixels(ctx, rect, inCamera, func(zpx ghostplay.ZPixel, x, y, frame, frames int) ghostplay.Pixel {
		if first {
			first = false
			bal = s.Balance(frame, frames)
			if frame == 0 || s.chars == nil || s.chars.Dim() != rect.Dim() || ctx.Frame()%int64(s.keyFrame) == 0 {
				s.chars = randomChars(rect.Dim(), bal)
			}
		}
		px := zpx.Px
		if bg, ok := px.Bg(); ok {
			px = px.WithBg(ghostplay.MixColors(fromBg, bg, bal))
		}
		fg := ghostplay.MixColors(from.Fg, px.Fg, bal)
		ch := s.chars.Get(x-rect.X, y-rect.Y)
		if ch != 0 && fg != px.Fg && !(s.skipSpaces && px.Char == ' ') {
			px = px.WithChar(ch)
		}
		return px.WithFg(fg)
	})
}

var fadeInChars = []rune("xXzZwWmMkKfFdDsS1234567890{}[]@#$%^&*()_+<>?")

// randomChars returns an array of random characters. The part of them that is 0 is bal on average.
func randomChars(dim ghostplay.Dim, bal float32) *ghostplay.Array2D[rune] {
	arr := ghostplay.NewArray2D[rune](dim)
	for x, y := range arr.Rect().Points() {
		if ghostplay.RandFloat(0, 1) > bal {
			arr.Set(x, y, ghostplay.Rand(fadeInChars))
		}
	}
	return arr
}
