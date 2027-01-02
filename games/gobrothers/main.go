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
	"os"

	gp "github.com/nivanov/ghostplay"
	"github.com/nivanov/ghostplay/games/gobrothers/palette"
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
	if err := start(); err != nil { // Close has restored the terminal before this prints.
		fmt.Fprintln(os.Stderr, "gobrothers:", err)
		os.Exit(1)
	}
}

// options are the flags.
type options struct {
	at    stage // The zero stage to start at the title.
	quest int
	save  string // Empty for the normal place.
}

// parseOptions reads the flags.
func parseOptions(args []string) (options, error) {
	fs := flag.NewFlagSet("gobrothers", flag.ContinueOnError)
	lv := fs.String("level", "", "start at this `level`, such as 3-2; such a game is not saved")
	quest := fs.Int("quest", 1, "the quest, 1 or 2")
	save := fs.String("save", "", "the save `file`")
	if err := fs.Parse(args); err != nil {
		return options{}, err
	}
	o := options{quest: *quest, save: *save}
	if o.quest != 1 && o.quest != 2 {
		return o, fmt.Errorf("-quest must be 1 or 2, not %d", o.quest)
	}
	if *lv != "" {
		at, err := parseStage(*lv)
		if err != nil {
			return o, fmt.Errorf("-level: %w", err)
		}
		if !levelExists(at) {
			return o, fmt.Errorf("-level: there is no level %s yet", *lv)
		}
		o.at = at
	}
	return o, nil
}

func start() error {
	o, err := parseOptions(os.Args[1:])
	if err != nil {
		return err
	}
	// All levels have to load before the engine takes the terminal.
	for s, ok := (stage{1, 1}), true; ok; s, ok = s.after() {
		if levelExists(s) {
			if _, err := loadLevel(s.id()); err != nil {
				return err
			}
		}
	}

	// All sounds too, because decoding them takes longer than a frame.
	sounds, err := loadSounds()
	if err != nil {
		return err
	}

	info := gp.NewGameInfo("GoBrothers")
	info.MinDim = gp.MustDim(logicalW, levelH+hudRows)
	info.KeyReleases = true
	eng, err := gp.NewEngine(info)
	if err != nil {
		return err
	}
	defer eng.Close()

	path := o.save
	if path == "" {
		if path, err = eng.HomeFile(saveName); err != nil {
			saveLog().Warnf("no folder for the save file: %v", err)
			path = ""
		}
	}
	save := openSave(path)
	g := newGame(save, sounds)
	g.quest, g.second = o.quest, o.quest == 2
	defer g.record()
	defer g.quiet()
	saveLog().Infof("start: level %v, quest %d, save file %q", o.at, o.quest, path)

	if o.at != (stage{}) {
		save.readOnly = true
		if !g.begin(o.quest, o.at) {
			return fmt.Errorf("no level from %s on", o.at.id())
		}
		return eng.StartGame(g.play.BaseScene, g.title.BaseScene, g.over.BaseScene, g.ending.BaseScene)
	}
	return eng.StartGame(g.newLogo(), g.title.BaseScene, g.play.BaseScene, g.over.BaseScene, g.ending.BaseScene)
}

// logoOptions are the settings of the first scene.
func (g *game) logoOptions() scenes.FadeShimmerLogoOptions {
	return scenes.FadeShimmerLogoOptions{
		BgPx:      gp.NewPixelBg(' ', gp.ColorBlack, gp.ColorBlack),
		Colors:    palette.Colors(),
		NextScene: g.title.ID(),
	}
}

// newLogo returns the scene with the logo. Q quits and Ctrl-A turns the sound
// on and off, as in all scenes.
func (g *game) newLogo() *gp.BaseScene {
	logo := scenes.NewFadeShimmerLogoScene("logo", g.logoOptions())
	logo.AddObjects(
		gp.NewKeySprite(gp.SceneObjectContext.ExitGame, gp.KeyLoQ, gp.KeyUpQ, gp.KeyCtrlC),
		gp.NewKeySprite(func(gp.SceneObjectContext) { g.toggleSound() }, gp.KeyCtrlA),
	)
	return logo
}
