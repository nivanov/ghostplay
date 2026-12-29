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

package scenes

import (
	"cmp"

	"github.com/nivanov/ghostplay"
	"github.com/nivanov/ghostplay/prefabs/shaders"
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

// newLogo returns a sprite with the logo in the center. It shimmers with the given colors, which
// change every keyFrame frames, or every 2.5 frames on average if keyFrame is 0.
func newLogo(
	bgPx ghostplay.Pixel, colors []ghostplay.Color, keyFrame int, in, out ghostplay.Shader,
) *ghostplay.CenteredImageSprite {
	shader := shaders.NewShimmerShader(shaders.ShimmerOptions{
		Colors:    colors,
		KeyFrame:  cmp.Or(keyFrame, 5),
		AutoStart: true,
		Skip: func(zpx ghostplay.ZPixel, _, _ int) bool {
			return zpx.Px.Char == ' ' || zpx.Px == bgPx
		},
	})
	var shimmer ghostplay.Shader = shader
	if keyFrame == 0 {
		shimmer = defaultShimmer{shader}
	}
	return ghostplay.NewCenteredImageSprite(logoImage(bgPx), ghostplay.CenterBoth, ghostplay.SpriteOptions{
		ID:      "logo",
		Shaders: []ghostplay.Shader{shimmer, in, out},
	})
}

// defaultShimmer is a shimmer shader with a key frame of 5 that also changes the colors in between,
// so they change after 3 and 2 frames in turn. A key frame of 2 is too fast, and 3 is too slow.
type defaultShimmer struct{ *shaders.ShimmerShader }

func (s defaultShimmer) Render(ctx ghostplay.SceneObjectContext, objRect ghostplay.Rect, inCamera bool) {
	if ctx.Frame()%5 == 3 {
		s.Start() // Picks new colors.
	}
	s.ShimmerShader.Render(ctx, objRect, inCamera)
}

// logoImage returns the logo in the background color of bgPx, so it is invisible without a shader.
func logoImage(bgPx ghostplay.Pixel) *ghostplay.Image {
	fg, _ := bgPx.Bg()
	return ghostplay.ImageFromLines(ghostplay.ArtLines(`
	|POWERED BY
	|
	|______________              ___________________
	|__  ____/__  /________________  /___  __ \__  /_____ _____  __
	|_  / __ __  __ \  __ \_  ___/  __/_  /_/ /_  /_  __ `+"`"+`/_  / / /
	|/ /_/ / _  / / / /_/ /(__  )/ /_ _  ____/_  / / /_/ /_  /_/ /
	|\____/  /_/ /_/\____//____/ \__/ /_/     /_/  \__,_/ _\__, /
	|                                                     /____/
`), func(ch rune, _, _ int) ghostplay.Pixel {
		return ghostplay.NewPixel(ch, fg)
	}).ReplaceBg(func(px ghostplay.Pixel) bool { return px.Char == ' ' }, bgPx)
}
