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

// Command snake is the classic snake game. Eat 100 yams to win, and don't bite yourself or the
// border. Run it in a terminal of at least 80x24:
//
//	go run ./games/snake
//
// Press Enter on the title screen to start. The arrow keys or W, A, S and D turn the snake, Ctrl-A
// turns the sound on and off, and Q exits.
package main

import (
	"embed"
	"fmt"
	"os"

	"github.com/nivanov/ghostplay"
	"github.com/nivanov/ghostplay/games/palette"
	"github.com/nivanov/ghostplay/prefabs/scenes"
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

//go:embed sounds/*.wav *.xp
var assets embed.FS

var (
	blueBlack = ghostplay.NewColor(0, 0, 15)
	bgPx      = ghostplay.NewPixelBg(' ', blueBlack, blueBlack)
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "snake:", err)
		os.Exit(1)
	}
}

func run() error {
	snd, err := loadAudio()
	if err != nil {
		return err
	}
	title, err := newTitleScene(snd)
	if err != nil {
		return err
	}

	info := ghostplay.NewGameInfo("Ascii Snake")
	info.MinDim = ghostplay.MustDim(80, 24)
	eng, err := ghostplay.NewEngine(info)
	if err != nil {
		return err
	}
	defer eng.Close()

	return eng.StartGame(
		scenes.NewFadeShimmerLogoScene("logo", scenes.FadeShimmerLogoOptions{
			BgPx:      bgPx,
			Colors:    palette.Colors(),
			NextScene: title.ID(),
		}),
		title,
	)
}

// newQuitSprite returns a sprite that ends the game when the player presses Q or Ctrl-C.
func newQuitSprite() ghostplay.SceneObject {
	return ghostplay.NewKeySprite(
		ghostplay.SceneObjectContext.ExitGame, ghostplay.KeyLoQ, ghostplay.KeyUpQ, ghostplay.KeyCtrlC,
	)
}

// audio has the sounds of all scenes.
type audio struct {
	on                           bool // Whether the player wants to hear them.
	intro, music, yam, won, lost *ghostplay.Sound
}

// loadAudio loads all sounds before the game starts, because that takes longer than a frame.
func loadAudio() (*audio, error) {
	a := &audio{on: true}
	for _, s := range []struct {
		snd    **ghostplay.Sound
		name   string
		volume float64
	}{
		{&a.intro, "intro.wav", 0.5},
		{&a.music, "snake.wav", 0.7},
		{&a.yam, "yam.wav", 1},
		{&a.won, "you_won.wav", 1},
		{&a.lost, "you_lost.wav", 1},
	} {
		snd, err := ghostplay.LoadSound(assets, "sounds/"+s.name)
		if err != nil {
			return nil, err
		}
		snd.SetVolume(s.volume)
		*s.snd = snd
	}
	return a, nil
}
