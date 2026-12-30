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

// Command dialog shows a chain of modal dialogs: a yes/no question, a login form and a
// confirmation. Run it in a terminal of at least 100x40. Answer the question with Y or N (Esc is
// no). In the form, type, use Enter or Tab to go to the other field, Ctrl-A to submit and Esc to
// cancel. Enter or Esc closes the last dialog and exits, and Ctrl-C always exits:
//
//	go run ./examples/dialog
package main

import (
	"fmt"
	"os"
	"time"

	gp "github.com/nivanov/ghostplay"
	"github.com/nivanov/ghostplay/prefabs/scenes"
	"github.com/nivanov/ghostplay/prefabs/shaders"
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

var bgPx = gp.NewPixelBg(' ', gp.ColorGray2, gp.ColorBlack)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "dialog:", err)
		os.Exit(1)
	}
}

func run() error {
	dim := gp.MustDim(100, 40)
	eng, err := gp.NewEngine(gp.NewGameInfo("Dialog Example"))
	if err != nil {
		return err
	}
	defer eng.Close()

	fadeIn := shaders.NewFadeInShader(gp.DurationShaderOptions{
		EntireFrame: true,
		Duration:    1500 * time.Millisecond,
		BgPx:        bgPx,
		AutoStart:   true,
	})
	return eng.StartGame(
		scenes.NewFadeShimmerLogoScene("logo", scenes.FadeShimmerLogoOptions{
			Dim:       dim,
			BgPx:      bgPx,
			Colors:    []gp.Color{gp.ColorSteelBlue1, gp.ColorLime, gp.ColorOrange1},
			NextScene: "scene",
		}),
		gp.NewScene("scene", dim, bgPx,
			gp.NewOffScreenSprite("", []gp.Shader{fadeIn}), // Only for the shader.
			// Start the dialogs.
			gp.NewSingletonSprite(start, gp.SingletonOptions{}),
			// The text inputs handle Ctrl-C while they have the focus.
			gp.NewKeySprite(gp.SceneObjectContext.ExitGame, gp.KeyCtrlC),
		),
	)
}

// start shows the first dialog, which leads to the other ones.
func start(ctx gp.SceneObjectContext) {
	exit := gp.SceneObjectContext.ExitGame
	showYesNo(ctx, "Login", []string{"Do you want to start login demo?"}, func(ctx gp.SceneObjectContext) {
		showLogin(ctx,
			func(ctx gp.SceneObjectContext, username, password string) {
				showConfirm(ctx, "Login", []string{
					fmt.Sprintf("User entered <@%s@> username and <@%s@> password. ", username, password),
					"You can click <%[ESC]%> or <%[Enter]%> to exit this example.",
				}, exit)
			},
			func(ctx gp.SceneObjectContext) {
				showConfirm(ctx, "Login", []string{
					"Login dialog was cancelled by the user.",
					"You can click <%[ESC]%> or <%[Enter]%> to exit this example.",
				}, exit)
			},
		)
	}, exit)
}
