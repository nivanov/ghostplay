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

	gp "github.com/nivanov/ghostplay"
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
	darkerBg = gp.ColorWhite.Darker(0.3)
	bgPx     = gp.NewPixelBg('.', gp.ColorGray2, gp.ColorGray1)
)

// input is a text input that exits the game on Ctrl-C. Other objects don't get keys while it has
// the focus.
type input struct{ *gp.TextInputSprite }

func (in input) Update(ctx gp.SceneObjectContext) {
	if ctx.IsKeyPressed(gp.KeyCtrlC) {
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
	layout, err := gp.NewLayoutSprite("layout", `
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

	dim := gp.MustDim(100, 40)
	eng, err := gp.NewEngine(gp.NewGameInfo("Text Input Example"))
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
	return eng.StartGame(gp.NewScene("scene", dim, bgPx,
		gp.NewOffScreenSprite("", []gp.Shader{fadeIn}), // Only for the shader.
		label("usrLbl", "Username:"),
		label("pwdLbl", "Password:"),
		textInput("usrTin", "pwdTin", false),
		textInput("pwdTin", "usrTin", true),
		panel(),
		// The username field has the focus at the beginning.
		gp.NewSingletonSprite(func(ctx gp.SceneObjectContext) {
			ctx.AcquireFocus("usrTin")
		}, gp.SingletonOptions{}),
		layout,
	))
}

func label(id, text string) *gp.LabelSprite {
	return gp.NewLabelSprite(
		text, gp.ColorLightSteelBlue, gp.LabelOptions{}, gp.SpriteOptions{ID: id, Z: 1},
	)
}

func textInput(id, next string, password bool) input {
	return input{gp.NewTextInputSprite(15, 20, skin(true, password), skin(false, password),
		gp.TextInputOptions{
			Next:       next,
			SubmitKeys: []gp.KeyboardKey{gp.KeyEnter, gp.KeyTab},
		},
		gp.SpriteOptions{ID: id, Z: 1},
	)}
}

// skin returns the look of an active or inactive field.
func skin(active, password bool) gp.TextInputSkin {
	return func(ch rune, _ int, isCursor bool) gp.Pixel {
		if password && !unicode.IsSpace(ch) {
			ch = '*'
		}
		switch {
		case !active:
			return gp.NewPixelBg(ch, gp.ColorBlack, darkerBg)
		case isCursor:
			return gp.NewPixelBg(ch, gp.ColorWhite, gp.ColorSlateBlue3)
		}
		return gp.NewPixelBg(ch, gp.ColorBlack, gp.ColorWhite)
	}
}

func panel() *gp.TitlePanelSprite {
	border := gp.ColorGreenYellow
	return gp.NewTitlePanelSprite(gp.MustDim(23, 9), gp.TitlePanelOptions{
		Bg: gp.ColorBlack,
		Border: gp.NewBorder("-.|'-'|.", func(ch rune) gp.Pixel {
			return gp.NewPixelBg(ch, border, gp.ColorBlack)
		}),
		Title: slices.Concat(
			gp.StyledString("< ", border),
			gp.StyledString("Login", gp.ColorDarkOrange3),
			gp.StyledString(" >", border),
		),
		BorderSkin: func(px gp.Pixel, _, _ int) gp.Pixel { return px.WithDarkerFg(0.5) },
	}, gp.SpriteOptions{ID: "panel", Z: -1})
}
