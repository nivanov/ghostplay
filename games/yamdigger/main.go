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

// Command yamdigger is a game in which the player collects yams, shoots holes in brick walls and runs
// from guards. It starts with 3 warm-up maps, and the others are from LAND, 1986. Run it in a terminal of at least 100x34:
//
//	go run ./games/yamdigger
//
// Press Enter on the title screen to start. The arrow keys or W, A, S and D move the player, who keeps
// running until another key is pressed. C stops. Z and X shoot left and right, R gives up the level,
// P pauses, + and - change the speed, Ctrl-A turns the sound on and off, Space goes back to the title
// screen, and Q exits. On the title screen, Enter continues the game and N starts a new one.
//
// The flag -level starts at another level, and -levels loads all .map files of a folder:
//
//	go run ./games/yamdigger -levels ~/maps -level 3
package main

import (
	"flag"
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

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "yamdigger:", err)
		os.Exit(1)
	}
}

func run() error {
	first := flag.Int("level", 1, "the `number` of the first level")
	folder := flag.String("levels", "", "a `folder` with .map files to play, sorted by name")
	flag.Parse()
	levels, err := chooseLevels(*folder, *first)
	if err != nil {
		return err
	}
	snd, err := loadAudio()
	if err != nil {
		return err
	}

	info := ghostplay.NewGameInfo("Yam Digger")
	info.MinDim = ghostplay.MustDim(fieldW, fieldH+hudH)
	eng, err := ghostplay.NewEngine(info)
	if err != nil {
		return err
	}
	defer eng.Close()

	title := newTitleScene(levels, *first-1, snd)
	return eng.StartGame(
		scenes.NewFadeShimmerLogoScene("logo", scenes.FadeShimmerLogoOptions{
			BgPx:      bgPx,
			Colors:    palette.Colors(),
			NextScene: title.ID(),
		}),
		title,
	)
}

// chooseLevels returns the maps in the folder, or those of the game if it is empty. It also checks the
// number of the first level.
func chooseLevels(folder string, first int) ([]*level, error) {
	load := embeddedLevels
	if folder != "" {
		load = func() ([]*level, error) { return folderLevels(folder) }
	}
	levels, err := load()
	if err != nil {
		return nil, err
	}
	if first < 1 || first > len(levels) {
		return nil, fmt.Errorf("-level must be from 1 to %d", len(levels))
	}
	return levels, nil
}

func folderLevels(folder string) ([]*level, error) {
	// The errors of os.DirFS don't have the name of the folder.
	if _, err := os.ReadDir(folder); err != nil {
		return nil, fmt.Errorf("-levels: %w", err)
	}
	levels, err := loadLevels(os.DirFS(folder))
	if err != nil {
		return nil, fmt.Errorf("-levels %s: %w", folder, err)
	}
	return levels, nil
}

// newQuitSprite returns a sprite that ends the game when the player presses Q or Ctrl-C.
func newQuitSprite() ghostplay.SceneObject {
	return ghostplay.NewKeySprite(
		ghostplay.SceneObjectContext.ExitGame, ghostplay.KeyLoQ, ghostplay.KeyUpQ, ghostplay.KeyCtrlC,
	)
}
