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

	gp "github.com/nivanov/ghostplay"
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
	eng, err := gp.NewEngine(gp.NewGameInfo("Fonts Example"))
	if err != nil {
		return err
	}
	defer eng.Close()

	dim := gp.MustDim(100, 36)
	bgPx := gp.NewPixelBg('.', gp.ColorGray2, gp.ColorGray1)
	image := func(x, y int, img *gp.Image) gp.SceneObject {
		return gp.NewImageSprite(img, gp.SpriteOptions{X: x, Y: y, Z: 4})
	}
	// text returns a sprite with multi-line text in the system font, centered in the scene.
	text := func(y int, s string, align gp.Align) gp.SceneObject {
		img := gp.RenderText(gp.SystemFont, s, gp.ColorWhite, align).TrimBg()
		return image((dim.Width()-img.Width())/2, y, img)
	}
	figlet := func(y int, font *gp.FIGletFont, color gp.Color) gp.SceneObject {
		return image(30, y, font.Render("GhostPlay", color).TrimBg())
	}
	fadeIn := shaders.NewFadeInShader(gp.DurationShaderOptions{
		EntireFrame: true,
		Duration:    500 * time.Millisecond,
		BgPx:        bgPx,
		AutoStart:   true,
	})

	return eng.StartGame(
		scenes.NewFadeShimmerLogoScene("logo", scenes.FadeShimmerLogoOptions{
			Dim:  dim,
			BgPx: bgPx,
			Colors: []gp.Color{
				gp.ColorWhite, gp.ColorLightSteelBlue, gp.ColorDarkOrange3,
			},
			NextScene: "scene",
		}),
		gp.NewScene("scene", dim, bgPx,
			// The same text with different alignments.
			text(1, "Rendering multi-line text\nusing system font with CENTER (0) alignment (default).",
				gp.AlignCenter),
			text(5, "Rendering multi-line text\nusing system font with LEFT (-1) alignment.", gp.AlignLeft),
			text(9, "Rendering multi-line text\nusing system font with RIGHT (1) alignment.", gp.AlignRight),

			// The same font with different spacing.
			figlet(14, fonts.Ogre(), gp.ColorWhite),
			figlet(20, fonts.Ogre().WithKerning(), gp.ColorLightSteelBlue),
			figlet(27, fonts.Ogre().WithFullWidth(), gp.ColorLightCoral),

			gp.NewOffScreenSprite("", []gp.Shader{fadeIn}), // Only for the shader.
			gp.NewKeySprite(
				gp.SceneObjectContext.ExitGame, gp.KeyLoQ, gp.KeyUpQ, gp.KeyCtrlC,
			),
		),
	)
}
