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
var sounds embed.FS

const fade = 500 * time.Millisecond

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "sound:", err)
		os.Exit(1)
	}
}

func run() error {
	eng, err := gp.NewEngine(gp.NewGameInfo("Sound Example"))
	if err != nil {
		return err
	}
	defer eng.Close()

	snd, err := gp.LoadSound(sounds, gp.Rand([]string{"sounds/bg1.flac", "sounds/bg2.flac", "sounds/bg3.flac"}))
	if err != nil {
		return err
	}

	green, black := gp.ColorGreenYellow, gp.ColorBlack
	panel := gp.NewTitlePanelSprite(gp.MustDim(77, 7), gp.TitlePanelOptions{
		Bg: black,
		Border: gp.NewBorder("-.|'-'|.", func(ch rune) gp.Pixel {
			return gp.NewPixelBg(ch, green, black)
		}),
		Title: slices.Concat(
			gp.StyledString("< ", green),
			gp.StyledString("Audio Player", gp.ColorDarkOrange3),
			gp.StyledString(" >", green),
		),
	}, gp.SpriteOptions{ID: "panel", X: 4, Y: 2})

	c1, c2 := gp.ColorSkyBlue1, gp.ColorLightCyan1
	help := gp.ImageFromPixels(slices.Concat(
		gp.StyledString("[SPACE]", c1), gp.StyledString(" Play/Pause", c2),
		gp.StyledString("    [UP]/[DOWN] ", c1), gp.StyledString("Volume Up/Down", c2),
		gp.StyledString("    [R] ", c1), gp.StyledString("Rewind", c2),
	)).TrimBg()

	ctrl := gp.NewUpdateSprite(func(ctx gp.SceneObjectContext) {
		if ctx.SceneFrame() == 0 {
			snd.Play(fade) // Auto-play on start.
		}
		e, ok := ctx.KeyboardEvent()
		if !ok {
			return
		}
		switch e.Key {
		case gp.KeySpace:
			snd.Toggle(fade)
		case gp.KeyUp:
			snd.AdjustVolume(0.1)
		case gp.KeyDown:
			snd.AdjustVolume(-0.1)
		case gp.KeyLoR:
			snd.Rewind()
		}
	})

	bgPx := gp.NewPixelBg('.', gp.ColorGray2, gp.ColorGray1)
	fadeIn := shaders.NewFadeInShader(gp.DurationShaderOptions{
		EntireFrame: true,
		Duration:    1500 * time.Millisecond,
		BgPx:        bgPx,
		AutoStart:   true,
	})
	return eng.StartGame(gp.NewScene("scene", gp.MustDim(85, 11), bgPx,
		panel,
		gp.NewImageSprite(help, gp.SpriteOptions{X: 12, Y: 5, Z: 1}),
		ctrl,
		gp.NewOffScreenSprite("", []gp.Shader{fadeIn}), // Only for the shader.
		gp.NewKeySprite(
			gp.SceneObjectContext.ExitGame, gp.KeyLoQ, gp.KeyUpQ, gp.KeyCtrlC,
		),
	))
}
