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

// Command video plays a video of a tunnel with music, and the colors of the video follow the beat. Run
// it in a terminal of at least 100x50. Press Space to pause or play the video, R to rewind it and Q to
// exit:
//
//	go run ./examples/video
package main

import (
	"embed"
	"fmt"
	"os"
	"slices"
	"time"

	gp "github.com/nivanov/ghostplay"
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

//go:embed sounds/*.flac
var assets embed.FS

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "video:", err)
		os.Exit(1)
	}
}

// startSprite is an off-screen sprite that calls a function when its scene starts.
type startSprite struct {
	*gp.OffScreenSprite
	start func()
}

func (s startSprite) OnStart() { s.start() }

func run() error {
	eng, err := gp.NewEngine(gp.NewGameInfo("Video Example"))
	if err != nil {
		return err
	}
	defer eng.Close()

	music, err := gp.LoadSound(assets, "sounds/bg3.flac")
	if err != nil {
		return err
	}
	defer music.Close()

	bgPx := gp.NewPixelBg('.', gp.ColorGray2, gp.ColorGray1)
	help := func(key, text string) []gp.Pixel {
		return slices.Concat(
			gp.StyledString(key, gp.ColorLightGreen),
			gp.StyledString(text, gp.ColorOrange1),
		)
	}
	ctrlImg := gp.ImageFromPixels(slices.Concat(
		help("[SPACE]", " Play|Pause    "),
		help("[R]", " Rewind    "),
		help("[Q]", " Quit    "),
		help("[CTRL-Q]", " FPS Overlay"),
	)).TrimBg()

	vidDim := tunnel.FrameDim()
	dim := gp.MustDim(max(vidDim.Width()+8, ctrlImg.Width()+4), vidDim.Height()+8)
	beat := shaders.NewBeatShader(music, shaders.BeatOptions{Smoothing: shaders.BeatSmoothUp})
	vid := gp.NewVideoSprite(tunnel,
		gp.VideoOptions{FPS: 30, AutoPlay: true, Loop: true},
		gp.SpriteOptions{X: 4, Y: 2, Shaders: []gp.Shader{beat}},
	)
	fadeIn := shaders.NewFadeInShader(gp.DurationShaderOptions{
		EntireFrame: true,
		Duration:    1500 * time.Millisecond,
		BgPx:        bgPx,
		AutoStart:   true,
	})
	return eng.StartGame(gp.NewScene("scene", dim, bgPx,
		vid,
		gp.NewKeyboardSprite(func(_ gp.SceneObjectContext, key gp.KeyboardKey) {
			switch key {
			case gp.KeyLoR:
				vid.Rewind()
			case gp.KeySpace:
				vid.Toggle()
			}
		}),
		gp.NewImageSprite(ctrlImg, gp.SpriteOptions{X: (dim.Width() - ctrlImg.Width()) / 2, Y: dim.Height() - 4}),
		startSprite{
			gp.NewOffScreenSprite("", []gp.Shader{fadeIn}),
			func() {
				music.Loop(1500 * time.Millisecond) // Play with a fade in.
				beat.Start()
			},
		},
		gp.NewKeySprite(
			gp.SceneObjectContext.ExitGame, gp.KeyLoQ, gp.KeyUpQ, gp.KeyCtrlC,
		),
	))
}
