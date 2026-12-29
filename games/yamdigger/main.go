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
// from guards. The maps are from LAND, 1986. Run it in a terminal of at least 100x34:
//
//	go run ./games/yamdigger
//
// Press Enter on the title screen to start. The arrow keys or W, A, S and D move the player, who keeps
// running until another key is pressed. Space stops. Z and X shoot left and right, R gives up the level,
// P pauses, + and - change the speed, and Q exits.
package main

import (
	"flag"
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

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "yamdigger:", err)
		os.Exit(1)
	}
}

func run() error {
	first := flag.Int("level", 1, "the `number` of the first level")
	flag.Parse()
	levels, err := embeddedLevels()
	if err != nil {
		return err
	}
	if *first < 1 || *first > len(levels) {
		return fmt.Errorf("-level must be from 1 to %d", len(levels))
	}

	info := ghostplay.NewGameInfo("Yam Digger")
	info.MinDim = ghostplay.MustDim(fieldW, fieldH+hudH)
	eng, err := ghostplay.NewEngine(info)
	if err != nil {
		return err
	}
	defer eng.Close()

	title := newTitleScene(levels, *first-1)
	return eng.StartGame(
		scenes.NewFadeShimmerLogoScene("logo", scenes.FadeShimmerLogoOptions{
			BgPx:      bgPx,
			Colors:    []ghostplay.Color{yamPx.Fg, keyColor, brickPx.Fg},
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
