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

// Command fonts shows multi-line text in the system font with three alignments and a FIGlet font
// with three layouts. It needs a terminal of at least 100x36. Press Q or Ctrl-C to exit:
//
//	go run ./examples/fonts
package main

import (
	"fmt"
	"os"
	"time"

	"github.com/nivanov/ghostplay"
	"github.com/nivanov/ghostplay/prefabs/fonts"
	"github.com/nivanov/ghostplay/prefabs/scenes"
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

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "fonts:", err)
		os.Exit(1)
	}
}

func run() error {
	eng, err := ghostplay.NewEngine(ghostplay.NewGameInfo("Fonts Example"))
	if err != nil {
		return err
	}
	defer eng.Close()

	dim := ghostplay.MustDim(100, 36)
	bgPx := ghostplay.NewPixelBg('.', ghostplay.ColorGray2, ghostplay.ColorGray1)
	image := func(x, y int, img *ghostplay.Image) ghostplay.SceneObject {
		return ghostplay.NewImageSprite(img, ghostplay.SpriteOptions{X: x, Y: y, Z: 4})
	}
	// text returns a sprite with multi-line text in the system font, centered in the scene.
	text := func(y int, s string, align ghostplay.Align) ghostplay.SceneObject {
		img := ghostplay.RenderText(ghostplay.SystemFont, s, ghostplay.ColorWhite, align).TrimBg()
		return image((dim.Width()-img.Width())/2, y, img)
	}
	figlet := func(y int, font *ghostplay.FIGletFont, color ghostplay.Color) ghostplay.SceneObject {
		return image(30, y, font.Render("GhostPlay", color).TrimBg())
	}
	fadeIn := shaders.NewFadeInShader(ghostplay.DurationShaderOptions{
		EntireFrame: true,
		Duration:    500 * time.Millisecond,
		BgPx:        bgPx,
		AutoStart:   true,
	})

	return eng.StartGame(
		scenes.NewFadeShimmerLogoScene("logo", scenes.FadeShimmerLogoOptions{
			Dim:  dim,
			BgPx: bgPx,
			Colors: []ghostplay.Color{
				ghostplay.ColorWhite, ghostplay.ColorLightSteelBlue, ghostplay.ColorDarkOrange3,
			},
			NextScene: "scene",
		}),
		ghostplay.NewScene("scene", dim, bgPx,
			// The same text with different alignments.
			text(1, "Rendering multi-line text\nusing system font with CENTER (0) alignment (default).",
				ghostplay.AlignCenter),
			text(5, "Rendering multi-line text\nusing system font with LEFT (-1) alignment.", ghostplay.AlignLeft),
			text(9, "Rendering multi-line text\nusing system font with RIGHT (1) alignment.", ghostplay.AlignRight),

			// The same font with different spacing.
			figlet(14, fonts.Ogre(), ghostplay.ColorWhite),
			figlet(20, fonts.Ogre().WithKerning(), ghostplay.ColorLightSteelBlue),
			figlet(27, fonts.Ogre().WithFullWidth(), ghostplay.ColorLightCoral),

			ghostplay.NewOffScreenSprite("", []ghostplay.Shader{fadeIn}), // Only for the shader.
			ghostplay.NewKeySprite(
				ghostplay.SceneObjectContext.ExitGame, ghostplay.KeyLoQ, ghostplay.KeyUpQ, ghostplay.KeyCtrlC,
			),
		),
	)
}
