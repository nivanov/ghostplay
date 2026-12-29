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

// Command bird is an ASCII remake of the classic "Flappy Bird" game by Dong Nguyen. Fly between
// the pipes without touching them. Run it in a terminal of at least 120x40:
//
//	go run ./games/bird
//
// Press Space on the title screen to start. Space, W or the up arrow flap the wings, Enter starts
// again after a crash, Ctrl-A turns the sound on and off, and Q exits.
package main

import (
	"embed"
	"fmt"
	"os"

	"github.com/nivanov/ghostplay"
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
	blueBlack = ghostplay.ColorFromRGB(0x00000F)
	origBlue  = ghostplay.ColorFromRGB(0x003040)

	c1 = ghostplay.ColorFromRGB(0xFF8000) // Orange.
	c2 = ghostplay.ColorFromRGB(0x33FF33) // Green (bright).
	c3 = ghostplay.ColorFromRGB(0x008C46) // Green (dark).
	c4 = ghostplay.ColorFromRGB(0xFFFFFF) // White.
	c5 = ghostplay.ColorFromRGB(0x66B2FF) // Light blue.
	c6 = ghostplay.ColorFromRGB(0x66FFB2) // Light olive.

	logoBgPx = ghostplay.NewPixelBg(' ', blueBlack, blueBlack)
	gameBgPx = ghostplay.NewPixelBg(' ', origBlue, origBlue)
)

// sceneColors returns the colors of the stars and the confetti.
func sceneColors() []ghostplay.Color { return []ghostplay.Color{c1, c2, c3, c4, c5} }

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "bird:", err)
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
	play, err := newGameScene(snd)
	if err != nil {
		return err
	}

	info := ghostplay.NewGameInfo("Ascii Bird")
	info.MinDim = ghostplay.MustDim(120, 40)
	eng, err := ghostplay.NewEngine(info)
	if err != nil {
		return err
	}
	defer eng.Close()

	return eng.StartGame(
		scenes.NewFadeShimmerLogoScene("logo", scenes.FadeShimmerLogoOptions{
			BgPx:      logoBgPx,
			Colors:    append(sceneColors(), c6),
			NextScene: title.ID(),
		}),
		title,
		play,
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
	on bool // Whether the player wants to hear them.
	// The two scenes have their own background sound, so that one can fade out while the other
	// fades in.
	titleBg, playBg, pass, hit, fall, lost *ghostplay.Sound
}

// loadAudio loads all sounds before the game starts, because that takes longer than a frame.
func loadAudio() (*audio, error) {
	a := &audio{on: true}
	for _, s := range []struct {
		snd    **ghostplay.Sound
		name   string
		volume float64
	}{
		{&a.titleBg, "bg.wav", 1},
		{&a.playBg, "bg.wav", 1},
		{&a.pass, "pass_pipe.wav", 1},
		{&a.hit, "hit_pipe.wav", 0.3},
		{&a.fall, "fall.wav", 0.7},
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
