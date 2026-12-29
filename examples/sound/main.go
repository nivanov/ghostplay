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
// Command sound is a small audio player that plays one of three pieces of music. Run it in a
// terminal of at least 85x11. Space plays and pauses, the up and down arrow keys change the
// volume, R rewinds and Q exits:
//
//	go run ./examples/sound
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
var sounds embed.FS

const fade = 500 * time.Millisecond

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "sound:", err)
		os.Exit(1)
	}
}

func run() error {
	eng, err := ghostplay.NewEngine(ghostplay.NewGameInfo("Sound Example"))
	if err != nil {
		return err
	}
	defer eng.Close()

	snd, err := ghostplay.LoadSound(sounds, ghostplay.Rand([]string{"sounds/bg1.flac", "sounds/bg2.flac", "sounds/bg3.flac"}))
	if err != nil {
		return err
	}

	green, black := ghostplay.ColorGreenYellow, ghostplay.ColorBlack
	panel := ghostplay.NewTitlePanelSprite(ghostplay.MustDim(77, 7), ghostplay.TitlePanelOptions{
		Bg: black,
		Border: ghostplay.NewBorder("-.|'-'|.", func(ch rune) ghostplay.Pixel {
			return ghostplay.NewPixelBg(ch, green, black)
		}),
		Title: slices.Concat(
			ghostplay.StyledString("< ", green),
			ghostplay.StyledString("Audio Player", ghostplay.ColorDarkOrange3),
			ghostplay.StyledString(" >", green),
		),
	}, ghostplay.SpriteOptions{ID: "panel", X: 4, Y: 2})

	c1, c2 := ghostplay.ColorSkyBlue1, ghostplay.ColorLightCyan1
	help := ghostplay.ImageFromPixels(slices.Concat(
		ghostplay.StyledString("[SPACE]", c1), ghostplay.StyledString(" Play/Pause", c2),
		ghostplay.StyledString("    [UP]/[DOWN] ", c1), ghostplay.StyledString("Volume Up/Down", c2),
		ghostplay.StyledString("    [R] ", c1), ghostplay.StyledString("Rewind", c2),
	)).TrimBg()

	ctrl := ghostplay.NewUpdateSprite(func(ctx ghostplay.SceneObjectContext) {
		if ctx.SceneFrame() == 0 {
			snd.Play(fade) // Auto-play on start.
		}
		e, ok := ctx.KeyboardEvent()
		if !ok {
			return
		}
		switch e.Key {
		case ghostplay.KeySpace:
			snd.Toggle(fade)
		case ghostplay.KeyUp:
			snd.AdjustVolume(0.1)
		case ghostplay.KeyDown:
			snd.AdjustVolume(-0.1)
		case ghostplay.KeyLoR:
			snd.Rewind()
		}
	})

	bgPx := ghostplay.NewPixelBg('.', ghostplay.ColorGray2, ghostplay.ColorGray1)
	fadeIn := shaders.NewFadeInShader(ghostplay.DurationShaderOptions{
		EntireFrame: true,
		Duration:    1500 * time.Millisecond,
		BgPx:        bgPx,
		AutoStart:   true,
	})
	return eng.StartGame(ghostplay.NewScene("scene", ghostplay.MustDim(85, 11), bgPx,
		panel,
		ghostplay.NewImageSprite(help, ghostplay.SpriteOptions{X: 12, Y: 5, Z: 1}),
		ctrl,
		ghostplay.NewOffScreenSprite("", []ghostplay.Shader{fadeIn}), // Only for the shader.
		ghostplay.NewKeySprite(
			ghostplay.SceneObjectContext.ExitGame, ghostplay.KeyLoQ, ghostplay.KeyUpQ, ghostplay.KeyCtrlC,
		),
	))
}
