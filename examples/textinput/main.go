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

// Command textinput shows a login panel with a username and a password field. Run it in a terminal
// of at least 100x40. Type to edit a field and use Left, Right, Backspace and Del. Enter or Tab goes
// to the other field, Esc clears the field and releases the focus, and Ctrl-C exits:
//
//	go run ./examples/textinput
package main

import (
	"fmt"
	"os"
	"slices"
	"time"
	"unicode"

	"github.com/nivanov/ghostplay"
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

var (
	darkerBg = ghostplay.ColorWhite.Darker(0.3)
	bgPx     = ghostplay.NewPixelBg('.', ghostplay.ColorGray2, ghostplay.ColorGray1)
)

// input is a text input that exits the game on Ctrl-C. Other objects don't get keys while it has
// the focus.
type input struct{ *ghostplay.TextInputSprite }

func (in input) Update(ctx ghostplay.SceneObjectContext) {
	if ctx.IsKeyPressed(ghostplay.KeyCtrlC) {
		ctx.ExitGame()
		return
	}
	in.TextInputSprite.Update(ctx)
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "textinput:", err)
		os.Exit(1)
	}
}

func run() error {
	layout, err := ghostplay.NewLayoutSprite("layout", `
		// Centered dialog panel.
		panel = x: center(), y: center();

		// Username.
		usrLbl = off: [3, 1], x: left(panel), y: top(panel);
		usrTin = x: same(usrLbl), y: below(usrLbl);

		// Password.
		pwdLbl = off: [3, 1], x: left(panel), y: below(usrTin);
		pwdTin = x: same(pwdLbl), y: below(pwdLbl);
	`, nil)
	if err != nil {
		return err
	}

	dim := ghostplay.MustDim(100, 40)
	eng, err := ghostplay.NewEngine(ghostplay.NewGameInfo("Text Input Example"))
	if err != nil {
		return err
	}
	defer eng.Close()

	fadeIn := shaders.NewFadeInShader(ghostplay.DurationShaderOptions{
		EntireFrame: true,
		Duration:    1500 * time.Millisecond,
		BgPx:        bgPx,
		AutoStart:   true,
	})
	return eng.StartGame(ghostplay.NewScene("scene", dim, bgPx,
		ghostplay.NewOffScreenSprite("", []ghostplay.Shader{fadeIn}), // Only for the shader.
		label("usrLbl", "Username:"),
		label("pwdLbl", "Password:"),
		textInput("usrTin", "pwdTin", false),
		textInput("pwdTin", "usrTin", true),
		panel(),
		// The username field has the focus at the beginning.
		ghostplay.NewSingletonSprite(func(ctx ghostplay.SceneObjectContext) {
			ctx.AcquireFocus("usrTin")
		}, ghostplay.SingletonOptions{}),
		layout,
	))
}

func label(id, text string) *ghostplay.LabelSprite {
	return ghostplay.NewLabelSprite(
		text, ghostplay.ColorLightSteelBlue, ghostplay.LabelOptions{}, ghostplay.SpriteOptions{ID: id, Z: 1},
	)
}

func textInput(id, next string, password bool) input {
	return input{ghostplay.NewTextInputSprite(15, 20, skin(true, password), skin(false, password),
		ghostplay.TextInputOptions{
			Next:       next,
			SubmitKeys: []ghostplay.KeyboardKey{ghostplay.KeyEnter, ghostplay.KeyTab},
		},
		ghostplay.SpriteOptions{ID: id, Z: 1},
	)}
}

// skin returns the look of an active or inactive field.
func skin(active, password bool) ghostplay.TextInputSkin {
	return func(ch rune, _ int, isCursor bool) ghostplay.Pixel {
		if password && !unicode.IsSpace(ch) {
			ch = '*'
		}
		switch {
		case !active:
			return ghostplay.NewPixelBg(ch, ghostplay.ColorBlack, darkerBg)
		case isCursor:
			return ghostplay.NewPixelBg(ch, ghostplay.ColorWhite, ghostplay.ColorSlateBlue3)
		}
		return ghostplay.NewPixelBg(ch, ghostplay.ColorBlack, ghostplay.ColorWhite)
	}
}

func panel() *ghostplay.TitlePanelSprite {
	border := ghostplay.ColorGreenYellow
	return ghostplay.NewTitlePanelSprite(ghostplay.MustDim(23, 9), ghostplay.TitlePanelOptions{
		Bg: ghostplay.ColorBlack,
		Border: ghostplay.NewBorder("-.|'-'|.", func(ch rune) ghostplay.Pixel {
			return ghostplay.NewPixelBg(ch, border, ghostplay.ColorBlack)
		}),
		Title: slices.Concat(
			ghostplay.StyledString("< ", border),
			ghostplay.StyledString("Login", ghostplay.ColorDarkOrange3),
			ghostplay.StyledString(" >", border),
		),
		BorderSkin: func(px ghostplay.Pixel, _, _ int) ghostplay.Pixel { return px.WithDarkerFg(0.5) },
	}, ghostplay.SpriteOptions{ID: "panel", Z: -1})
}
