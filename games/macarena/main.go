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

// Command macarena shows five stick figures that dance the Macarena in a club. Run it in a terminal of at
// least 100x23:
//
//	go run ./games/macarena
//
// The keys 1 to 5 make a figure start and stop dancing, and there is a party when all of them dance. Ctrl-A
// turns the sound on and off, and Q exits.
package main

import (
	"embed"
	"fmt"
	"os"
	"slices"

	gp "github.com/nivanov/ghostplay"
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

//go:embed sounds/macarena.wav
var assets embed.FS

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "macarena:", err)
		os.Exit(1)
	}
}

func run() error {
	// The sound is loaded before the game starts, because that takes longer than a frame.
	music, err := gp.LoadSound(assets, "sounds/macarena.wav") // https://freesound.org
	if err != nil {
		return err
	}
	dance, err := newDanceScene(music)
	if err != nil {
		return err
	}

	info := gp.NewGameInfo("ASCII Macarena")
	info.MinDim = gp.MustDim(100, 23)
	eng, err := gp.NewEngine(info)
	if err != nil {
		return err
	}
	defer eng.Close()

	return eng.StartGame(
		scenes.NewSlideShimmerLogoScene("logo", scenes.SlideShimmerLogoOptions{
			BgPx:      bgPx,
			Colors:    slices.Concat(gp.ColorsX11Oranges, gp.ColorsX11Blues),
			NextScene: dance.ID(),
		}),
		dance,
	)
}
