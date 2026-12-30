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

// Command slideshader slides an image in and out in all directions, one after another. The name of
// the direction is below the image. Run it in a terminal of at least 80x40 to see everything, and
// press Q to exit:
//
//	go run ./examples/slideshader
package main

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"time"

	gp "github.com/nivanov/ghostplay"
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

var (
	bgColor = gp.NewColor(0, 0, 15)
	bgPx    = gp.NewPixelBg(' ', bgColor, bgColor)
	colors  = []gp.Color{gp.ColorSteelBlue1, gp.ColorLime, gp.ColorOrange1}

	// img is a rectangle of random characters in random colors.
	img = gp.ImageFromLines(
		slices.Repeat([]string{strings.Repeat("*", 54)}, 30),
		func(_ rune, _, _ int) gp.Pixel {
			return gp.NewPixel(gp.RandSymbol(), gp.Rand(colors))
		},
	)
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "slideshader:", err)
		os.Exit(1)
	}
}

func run() error {
	eng, err := gp.NewEngine(gp.NewGameInfo("Slide Shaders Demo"))
	if err != nil {
		return err
	}
	defer eng.Close()

	dim := gp.MustDim(80, 40)
	var label *gp.ImageSprite
	label = gp.NewImageSpriteFunc(labelImage(""), func(c *gp.Canvas) (x, y int) {
		return (c.Width() - label.Image().Width()) / 2, c.Height() - 3
	}, gp.SpriteOptions{ID: "label"})

	return eng.StartGame(
		scenes.NewFadeShimmerLogoScene("logo", scenes.FadeShimmerLogoOptions{
			Dim:       dim,
			BgPx:      bgPx,
			Colors:    colors,
			NextScene: "scene",
		}),
		gp.NewScene("scene", dim, bgPx,
			gp.NewCenteredImageSprite(img, gp.CenterBoth, gp.SpriteOptions{
				ID:      "image",
				Shaders: slideShaders(label),
			}),
			label,
			gp.NewKeySprite(
				gp.SceneObjectContext.ExitGame, gp.KeyLoQ, gp.KeyUpQ, gp.KeyCtrlC,
			),
		),
	)
}

func labelImage(s string) *gp.Image {
	return gp.SystemFont.Render(s, gp.ColorOrange1)
}

// slideShaders returns a slide in and a slide out shader for each direction. The first one starts with
// the scene, and each one starts the next one when it is finished. They show the name of the current
// direction in label, and reset it at the end.
func slideShaders(label *gp.ImageSprite) []gp.Shader {
	var shs []gp.Shader
	var last *shaders.SlideOutShader
	for _, dir := range shaders.SlideDirections() {
		opts := gp.DurationShaderOptions{
			Duration: 1500 * time.Millisecond,
			BgPx:     bgPx,
			Balance:  gp.SigmoidBalance,
		}
		out := shaders.NewSlideOutShader(dir, opts)
		opts.OnFinish = func(gp.SceneObjectContext) { out.Start() }
		in := shaders.NewSlideInShader(dir, opts)
		start := func(gp.SceneObjectContext) {
			label.SetImage(labelImage(dir.String()))
			in.Start()
		}
		if last == nil {
			start(nil)
		} else {
			last.SetOnFinish(start)
		}
		shs = append(shs, in, out)
		last = out
	}
	last.SetOnFinish(func(gp.SceneObjectContext) { label.Reset() })
	return shs
}
