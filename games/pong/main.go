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

// Command pong is the classic pong game against the computer. The first one with 10 points wins. If
// you hit the ball with the edge of your paddle, it gets a boost. Run it in a terminal of at least
// 80x24. To see the whole title screen, it needs 37 rows:
//
//	go run ./games/pong
//
// Press Enter on the title screen to start, and Space to serve the ball. The up and down arrow keys or
// W and S move the paddle, Ctrl-A turns the sound on and off, and Q exits. The ball is faster in a
// wide and low terminal.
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

var bgPx = ghostplay.NewPixelBg('.', ghostplay.ColorGray18, ghostplay.NewColor(0, 0, 15))

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "pong:", err)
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

	info := ghostplay.NewGameInfo("Ascii Pong")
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
		newPlayScene(snd),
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
	on                                                 bool // Whether the player wants to hear them.
	intro, music, paddle, wall, miss, boost, won, lost *ghostplay.Sound
}

// loadAudio loads all sounds before the game starts, because that takes longer than a frame.
func loadAudio() (*audio, error) {
	a := &audio{on: true}
	for _, s := range []struct {
		snd    **ghostplay.Sound
		name   string
		volume float64
	}{
		{&a.intro, "intro.wav", 0.3},
		{&a.music, "bg.wav", 0.02},
		{&a.paddle, "bounce1.wav", 0.2},
		{&a.wall, "bounce2.wav", 0.6},
		{&a.miss, "miss.wav", 0.3},
		{&a.boost, "boost.wav", 0.2},
		{&a.won, "you_won.wav", 0.5},
		{&a.lost, "you_lost.wav", 0.5},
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

// play plays an effect from the start, if the sound is on.
func (a *audio) play(snd *ghostplay.Sound) {
	if a.on {
		snd.Replay(0)
	}
}
