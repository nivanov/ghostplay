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

// BomberGo is a remake of a game from 1985. Blow up bricks and enemies, find the exit that is hidden under a
// brick, and get through 50 stages in 5 worlds.
//
//	go run ./games/bombergo
//
// The arrow keys or W, A, S and D start a run that goes on until the way is blocked, and C stops it. Space
// places a bomb, X is the Detonator, and Z throws a bomb. P pauses, R gives up the stage, Ctrl-A turns the
// sound on and off, Esc goes back to the title screen, and Q exits.
//
// Classic is the game from 1985 with other looks. Normal has bosses, hazards, kicks, throws and combos too.
//
//	go run ./games/bombergo -stage 12 -mode classic
//
// The game is saved at the start of each stage, but not when it was started with -stage. The flag -save chooses
// another file, and -calm turns off shaking and flashes.
package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	gp "github.com/nivanov/ghostplay"
	"github.com/nivanov/ghostplay/games/bombergo/palette"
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
		fmt.Fprintln(os.Stderr, "bombergo:", err)
		os.Exit(1)
	}
}

func run() error {
	stage := flag.Int("stage", 0, "start at this stage, from 1 to 50, with the power-ups from before. The game isn't saved")
	mode := flag.String("mode", "", "the `mode`, classic or normal")
	path := flag.String("save", "", "the save `file`")
	isCalm := flag.Bool("calm", false, "no shaking, white flashes or stops")
	flag.Parse()
	first, err := chooseStart(*mode, *stage)
	if err != nil {
		return err
	}
	save := openSave("")
	if *stage == 0 {
		if *path == "" {
			if *path, err = defaultSavePath(); err != nil {
				return err
			}
		}
		save = openSave(*path)
	}

	snd, err := loadAudio()
	if err != nil {
		return err
	}

	info := gp.NewGameInfo("BomberGo")
	info.MinDim = gp.MustDim(96, 32)
	eng, err := gp.NewEngine(info)
	if err != nil {
		return err
	}
	defer eng.Close()

	title := newTitleScene(first, snd, save, *isCalm)
	return eng.StartGame(
		scenes.NewFadeShimmerLogoScene("logo", scenes.FadeShimmerLogoOptions{
			BgPx:      bgPx,
			Colors:    palette.Colors(),
			NextScene: title.ID(),
		}),
		title,
	)
}

// start is what the player has chosen with the flags.
type start struct {
	rules *rules
	stage int // 0 if it wasn't chosen.
}

func chooseStart(mode string, stage int) (start, error) {
	if stage < 0 || stage > numStages {
		return start{}, fmt.Errorf("-stage must be from 1 to %d", numStages)
	}
	switch strings.ToLower(mode) {
	case "", "normal":
		return start{normalRules, stage}, nil
	case "classic":
		return start{classicRules, stage}, nil
	default:
		return start{}, fmt.Errorf("-mode must be classic or normal")
	}
}

// newQuitSprite returns a sprite that ends the game when the player presses Q or Ctrl-C.
func newQuitSprite() gp.SceneObject {
	return gp.NewKeySprite(
		gp.SceneObjectContext.ExitGame, gp.KeyLoQ, gp.KeyUpQ, gp.KeyCtrlC,
	)
}
