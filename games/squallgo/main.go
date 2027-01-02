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
	logo "github.com/nivanov/ghostplay/games/squallgo/palette"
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

const saveName = "squallgo.json"

// options are the flags of a start.
type options struct {
	stage int // 0 without -stage.
	seed  uint64
	save  string
}

func parseOptions(args []string) (options, error) {
	var o options
	f := flag.NewFlagSet("squallgo", flag.ContinueOnError)
	f.IntVar(&o.stage, "stage", 0, "start at stage `N`, 1 to 30; the game is not saved")
	f.Uint64Var(&o.seed, "seed", 0, "the `seed` of the game, 0 for a random one")
	f.StringVar(&o.save, "save", "", "the save `FILE`")
	if err := f.Parse(args); err != nil {
		return o, err
	}
	if o.stage < 0 || o.stage > lastStage {
		return o, fmt.Errorf("-stage must be from 1 to %d", lastStage)
	}
	return o, nil
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "squallgo:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	o, err := parseOptions(args)
	if err != nil {
		return err
	}
	if o.seed == 0 {
		o.seed = rand.Uint64()
	}
	if o.stage > 0 {
		if _, err := loadStage(o.stage); err != nil {
			return err
		}
	}

	info := gp.NewGameInfo("SquallGo")
	info.MinDim = gp.MustDim(fieldW, fieldRows+statusRows)
	info.KeyReleases = true
	eng, err := gp.NewEngine(info)
	if err != nil {
		return err
	}
	defer eng.Close()

	log := gp.RootLog().Sub("squallgo")
	path := o.save
	if path == "" {
		if path, err = eng.HomeFile(saveName); err != nil {
			log.Warnf("no folder for the save file: %v", err)
			path = ""
		}
	}
	save := loadSave(path, log)
	snd, err := newAudio(save.Sound)
	if err != nil {
		return err
	}
	defer snd.stop()

	g := newGame(save, snd, o.seed, log)
	if o.stage > 0 {
		g.startAt(o.stage)
	}
	defer g.quit()

	title := newTitleScene(g)
	return eng.StartGame(
		scenes.NewFadeShimmerLogoScene("logo", scenes.FadeShimmerLogoOptions{
			BgPx:      gp.NewPixelBg(' ', gp.ColorBlack, gp.ColorBlack),
			Colors:    logo.Colors(),
			NextScene: title.ID(),
		}),
		title,
	)
}
