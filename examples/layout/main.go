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

// Command layout shows how the layout sprite places panels and an image relative to each other. It
// needs a terminal of at least 100x40. Press Q or Ctrl-C to exit:
//
//	go run ./examples/layout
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
		fmt.Fprintln(os.Stderr, "layout:", err)
		os.Exit(1)
	}
}

func run() error {
	layout, err := gp.NewLayoutSprite("layout", `
		// This is the main panel centered on the screen.
		Panel-1 = x: center(), y: center();

		// These panels are placed in the 4 corners of the panel 1.
		Panel-2 = off: [1, 0], x: left(Panel-1), y: top(Panel-1);
		Panel-3 = off: [-1, 0], x: right(Panel-1), y: top(Panel-1);
		Panel-4 = off: [1, 0], x: left(Panel-1), y: bottom(Panel-1);
		Panel-5 = off: [-1, 0], x: right(Panel-1), y: bottom(Panel-1);

		// Panels 6 and 7 go after each other.
		Panel-6 = x: after(Panel-2), y: below(Panel-2);
		Panel-7 = x: after(Panel-6), y: same(Panel-6);

		// Centered image with 2-row offset.
		img = off: [0, 2], x: center(Panel-1), y: center(Panel-1);
	`, nil)
	if err != nil {
		return err
	}

	eng, err := gp.NewEngine(gp.NewGameInfo("Layout Example - [Q] to Exit"))
	if err != nil {
		return err
	}
	defer eng.Close()

	dim := gp.MustDim(100, 40)
	bgPx := gp.NewPixelBg(' ', gp.ColorGray2, gp.ColorBlack)
	fadeIn := shaders.NewFadeInShader(gp.DurationShaderOptions{
		EntireFrame: true,
		Duration:    1500 * time.Millisecond,
		BgPx:        bgPx,
		AutoStart:   true,
	})
	img := fonts.Ogre().Render("GhostPlay", gp.ColorWhite).TrimBg()
	return eng.StartGame(
		scenes.NewFadeShimmerLogoScene("logo", scenes.FadeShimmerLogoOptions{
			Dim:       dim,
			BgPx:      bgPx,
			Colors:    []gp.Color{gp.ColorSteelBlue1, gp.ColorLime, gp.ColorOrange1},
			NextScene: "scene",
		}),
		gp.NewScene("scene", dim, bgPx,
			gp.NewOffScreenSprite("", []gp.Shader{fadeIn}), // Only for the shader.
			gp.NewKeySprite(
				gp.SceneObjectContext.ExitGame, gp.KeyLoQ, gp.KeyUpQ, gp.KeyCtrlC,
			),
			panel("Panel-1", 60, 30, 0),
			panel("Panel-2", 15, 5, 1),
			panel("Panel-3", 15, 5, 1),
			panel("Panel-4", 15, 5, 1),
			panel("Panel-5", 15, 5, 1),
			panel("Panel-6", 15, 5, 1),
			panel("Panel-7", 10, 5, 1),
			gp.NewImageSprite(img, gp.SpriteOptions{ID: "img", Z: 1}),
			layout,
		),
	)
}

// panel returns a panel whose title is its ID. Its border gets darker towards the bottom.
func panel(name string, w, h, z int) *gp.TitlePanelSprite {
	return gp.NewTitlePanelSprite(gp.MustDim(w, h), gp.TitlePanelOptions{
		Bg: gp.ColorBlack,
		Border: gp.NewBorder("-.|'-'|.", func(ch rune) gp.Pixel {
			return gp.NewPixelBg(ch, gp.ColorGreenYellow, gp.ColorBlack)
		}),
		Title: gp.StyledString(name, gp.ColorDarkOrange3),
		BorderSkin: func(px gp.Pixel, _, y int) gp.Pixel {
			return px.WithDarkerFg(0.8 - float32(min(y, 6))/20)
		},
	}, gp.SpriteOptions{ID: name, Z: z})
}
