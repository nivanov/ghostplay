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

// GoDash is a game in the style of Boulder Dash (1984). Dig through a cave, collect diamonds, stay clear of
// boulders and flies, and get to the exit before the time is over.
//
//	go run ./games/godash
//
// The arrow keys or W, A, S and D move the player by one step, or longer while a key is held. With Shift
// and W, A, S or D, or with X before an arrow key, the player takes what is there without moving. Tab
// switches to a mode in which the player runs until the way is blocked, and C stops. P pauses, R gives up the cave,
// Ctrl-A turns the sound on and off, Space goes back to the title screen, and Q exits. On the title screen,
// the arrow keys choose the cave, Enter starts or continues a game, and N starts a new one.
//
// The flags -cave and -level choose the first cave, and -caves loads another file in the BDCFF format:
//
//	go run ./games/godash -cave C -level 2
//	go run ./games/godash -caves ~/caves/more.bd
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	gp "github.com/nivanov/ghostplay"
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
		fmt.Fprintln(os.Stderr, "godash:", err)
		os.Exit(1)
	}
}

func run() error {
	file := flag.String("caves", "", "a cave `file` in the BDCFF format to play")
	cave := flag.String("cave", "A", "the `letter` of the first cave")
	level := flag.Int("level", 1, "the first level, from 1 to 5")
	flag.Parse()
	first, err := chooseStart(*file, *cave, *level)
	if err != nil {
		return err
	}

	snd, err := loadAudio()
	if err != nil {
		return err
	}

	info := gp.NewGameInfo("GoDash")
	info.MinDim = gp.MustDim(80, 24)
	eng, err := gp.NewEngine(info)
	if err != nil {
		return err
	}
	defer eng.Close()

	title := newTitleScene(first, snd)
	return eng.StartGame(
		scenes.NewFadeShimmerLogoScene("logo", scenes.FadeShimmerLogoOptions{
			BgPx:      bgPx,
			Colors:    palette.Colors(),
			NextScene: title.ID(),
		}),
		title,
	)
}

// chooseStart returns the caves of the file, or those of the game if it is empty, and the start that was
// chosen with the other flags.
func chooseStart(file, cave string, level int) (choice, error) {
	if level < 1 || level > numLevels {
		return choice{}, fmt.Errorf("-level must be from 1 to %d", numLevels)
	}
	sets, err := embeddedCaves()
	if file != "" {
		sets, err = fileCaves(file)
	}
	if err != nil {
		return choice{}, err
	}
	index, err := sets[0].find(strings.ToUpper(cave))
	if err != nil {
		return choice{}, fmt.Errorf("-cave: %w", err)
	}
	return choice{sets: sets, cave: slices.Index(sets[0].starts(), index), level: level - 1}, nil
}

func fileCaves(file string) ([]*caveSet, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return nil, fmt.Errorf("-caves: %w", err)
	}
	set, err := parseCaves(filepath.Base(file), string(data))
	if err != nil {
		return nil, fmt.Errorf("-caves: %w", err)
	}
	return []*caveSet{set}, nil
}

// newQuitSprite returns a sprite that ends the game when the player presses Q or Ctrl-C.
func newQuitSprite() gp.SceneObject {
	return gp.NewKeySprite(
		gp.SceneObjectContext.ExitGame, gp.KeyLoQ, gp.KeyUpQ, gp.KeyCtrlC,
	)
}
