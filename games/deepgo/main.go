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

package main

import (
	"flag"
	"fmt"
	"math/rand/v2"
	"os"

	gp "github.com/nivanov/ghostplay"
	"github.com/nivanov/ghostplay/games/deepgo/palette"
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

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "deepgo:", err)
		os.Exit(1)
	}
}

func run() error {
	first := flag.Int("round", 1, "the `number` of the first round")
	folder := flag.String("rounds", "", "a `folder` with rounds to play")
	seed := flag.Uint64("seed", 0, "the `seed` of the endless rounds, 0 for a random one")
	flag.Parse()
	rounds, err := chooseRounds(*folder, *first)
	if err != nil {
		return err
	}
	if *seed == 0 {
		*seed = rand.Uint64()
	}

	info := gp.NewGameInfo("DeepGo")
	info.MinDim = gp.MustDim(80, 24)
	eng, err := gp.NewEngine(info)
	if err != nil {
		return err
	}
	defer eng.Close()

	path, err := eng.HomeFile(progressName)
	if err != nil {
		progressLog().Warnf("no folder for the progress file: %v", err)
		path = ""
	}
	snd, err := loadAudio()
	if err != nil {
		return err
	}
	g := newGame(rounds, *first, *seed, snd, loadProgress(path))
	g.isCustom = *folder != ""
	defer g.record()

	title := newTitleScene(g)
	return eng.StartGame(
		scenes.NewFadeShimmerLogoScene("logo", scenes.FadeShimmerLogoOptions{
			BgPx:      gp.NewPixelBg(' ', gp.ColorBlack, gp.ColorBlack),
			Colors:    palette.Colors(),
			NextScene: title.ID(),
		}),
		title,
	)
}

// chooseRounds returns the rounds of the folder, or those of the game if it is empty, and checks the number of
// the first one.
func chooseRounds(folder string, first int) ([]*round, error) {
	var rounds []*round
	var err error
	if folder == "" {
		rounds, err = loadRounds()
	} else if rounds, err = loadRoundFolder(folder); err != nil {
		err = fmt.Errorf("-rounds: %w", err)
	}
	if err != nil {
		return nil, err
	}
	if len(rounds) == 0 {
		return nil, fmt.Errorf("-rounds: no rounds in %q", folder)
	}
	if first < 1 || first > len(rounds) {
		return nil, fmt.Errorf("-round must be from 1 to %d", len(rounds))
	}
	return rounds, nil
}

// newQuitSprite returns a sprite that ends the game when the player presses Q or Ctrl-C.
func newQuitSprite(g *game) gp.SceneObject {
	return gp.NewKeySprite(func(ctx gp.SceneObjectContext) {
		g.record()
		ctx.ExitGame()
	}, gp.KeyLoQ, gp.KeyUpQ, gp.KeyCtrlC)
}
