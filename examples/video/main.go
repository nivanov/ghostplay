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
	*ghostplay.OffScreenSprite
	start func()
}

func (s startSprite) OnStart() { s.start() }

func run() error {
	eng, err := ghostplay.NewEngine(ghostplay.NewGameInfo("Video Example"))
	if err != nil {
		return err
	}
	defer eng.Close()

	music, err := ghostplay.LoadSound(assets, "sounds/bg3.flac")
	if err != nil {
		return err
	}
	defer music.Close()

	bgPx := ghostplay.NewPixelBg('.', ghostplay.ColorGray2, ghostplay.ColorGray1)
	help := func(key, text string) []ghostplay.Pixel {
		return slices.Concat(
			ghostplay.StyledString(key, ghostplay.ColorLightGreen),
			ghostplay.StyledString(text, ghostplay.ColorOrange1),
		)
	}
	ctrlImg := ghostplay.ImageFromPixels(slices.Concat(
		help("[SPACE]", " Play|Pause    "),
		help("[R]", " Rewind    "),
		help("[Q]", " Quit    "),
		help("[CTRL-Q]", " FPS Overlay"),
	)).TrimBg()

	vidDim := tunnel.FrameDim()
	dim := ghostplay.MustDim(max(vidDim.Width()+8, ctrlImg.Width()+4), vidDim.Height()+8)
	beat := shaders.NewBeatShader(music, shaders.BeatOptions{Smoothing: shaders.BeatSmoothUp})
	vid := ghostplay.NewVideoSprite(tunnel,
		ghostplay.VideoOptions{FPS: 30, AutoPlay: true, Loop: true},
		ghostplay.SpriteOptions{X: 4, Y: 2, Shaders: []ghostplay.Shader{beat}},
	)
	fadeIn := shaders.NewFadeInShader(ghostplay.DurationShaderOptions{
		EntireFrame: true,
		Duration:    1500 * time.Millisecond,
		BgPx:        bgPx,
		AutoStart:   true,
	})
	return eng.StartGame(ghostplay.NewScene("scene", dim, bgPx,
		vid,
		ghostplay.NewKeyboardSprite(func(_ ghostplay.SceneObjectContext, key ghostplay.KeyboardKey) {
			switch key {
			case ghostplay.KeyLoR:
				vid.Rewind()
			case ghostplay.KeySpace:
				vid.Toggle()
			}
		}),
		ghostplay.NewImageSprite(ctrlImg, ghostplay.SpriteOptions{X: (dim.Width() - ctrlImg.Width()) / 2, Y: dim.Height() - 4}),
		startSprite{
			ghostplay.NewOffScreenSprite("", []ghostplay.Shader{fadeIn}),
			func() {
				music.Loop(1500 * time.Millisecond) // Play with a fade in.
				beat.Start()
			},
		},
		ghostplay.NewKeySprite(
			ghostplay.SceneObjectContext.ExitGame, ghostplay.KeyLoQ, ghostplay.KeyUpQ, ghostplay.KeyCtrlC,
		),
	))
}
