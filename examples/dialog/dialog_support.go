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
	"fmt"
	"strings"
	"unicode"

	"github.com/nivanov/ghostplay"
	"github.com/nivanov/ghostplay/prefabs/fonts"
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
	bg     = ghostplay.ColorBlack
	fg     = ghostplay.ColorGreen
	liteFg = fg.Lighter(0.5)
	liteBg = fg.Darker(0.6)
	darkBg = fg.Darker(0.8)

	markup = ghostplay.NewMarkupBg(fg, bg,
		markupElement("<%", "%>", liteFg, bg), // Light.
		markupElement("<@", "@>", bg, liteFg), // Dark.
	)
)

func markupElement(open, closeTag string, fg, bg ghostplay.Color) ghostplay.MarkupElement {
	return ghostplay.MarkupElement{OpenTag: open, CloseTag: closeTag, Skin: func(ch rune) ghostplay.Pixel {
		return ghostplay.NewPixelBg(ch, fg, bg)
	}}
}

// sprite is a scene object of a dialog, which the layout can move.
type sprite interface {
	ghostplay.SceneObject
	SetXY(x, y int)
}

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

func imageSprite(img *ghostplay.Image) *ghostplay.ImageSprite {
	// The layout sets the position.
	return ghostplay.NewImageSprite(img, ghostplay.SpriteOptions{})
}

func markupSprite(s string) *ghostplay.ImageSprite {
	return imageSprite(ghostplay.ImageFromPixels(markup.Process(s)))
}

func titleSprite(text string) *ghostplay.LabelSprite {
	return ghostplay.NewLabelSprite(text, fg, ghostplay.LabelOptions{
		Font: fonts.Rectangles(),
		Skin: func(px ghostplay.Pixel, _, y int) ghostplay.Pixel {
			switch y {
			case 0:
				return px.WithDarkerFg(0.5)
			case 1:
				return px.WithDarkerFg(0.3)
			case 2:
				return px.WithDarkerFg(0.2)
			}
			return px
		},
	}, ghostplay.SpriteOptions{})
}

func dashSprite(width int) *ghostplay.ImageSprite {
	return imageSprite(ghostplay.SystemFont.Render(strings.Repeat("-", width), fg.Darker(0.5)))
}

func panelSprite(w, h int) *ghostplay.TitlePanelSprite {
	return ghostplay.NewTitlePanelSprite(ghostplay.MustDim(w, h), ghostplay.TitlePanelOptions{
		Bg: bg,
		Border: ghostplay.NewBorder("-.|'-'|.", func(ch rune) ghostplay.Pixel {
			return ghostplay.NewPixelBg(ch, ghostplay.ColorGreenYellow, bg)
		}),
		// Border darkening gradient.
		BorderSkin: func(px ghostplay.Pixel, _, y int) ghostplay.Pixel {
			return px.WithDarkerFg(0.8 - float32(min(y, 6))/20)
		},
	}, ghostplay.SpriteOptions{Z: -1})
}

// layoutSprite returns a layout sprite. The specification is built from the code, so an error in
// it is a bug.
func layoutSprite(spec ...string) *ghostplay.LayoutSprite {
	l, err := ghostplay.NewLayoutSprite("", strings.Join(spec, "\n"), nil)
	if err != nil {
		panic(err)
	}
	return l
}

// place returns the layout of obj below the object above, in the column of title.
func place(obj, title, above ghostplay.SceneObject, offY int) string {
	return fmt.Sprintf("%s = x: same(%s), y: below(%s), off: [0, %d];", obj.ID(), title.ID(), above.ID(), offY)
}

// header returns the layout of the panel, the title and the line below the title.
func header(panel, title, dash ghostplay.SceneObject) string {
	return fmt.Sprintf("%s = x: center(), y: center();\n%s = x: left(%[1]s), y: top(%[1]s), off: [4, 1];\n%[3]s",
		panel.ID(), title.ID(), place(dash, title, title, 0))
}

// dialogParts returns the objects of a dialog with a title, lines of text and a line of buttons.
func dialogParts(title string, msgs []sprite, buttons string) []ghostplay.SceneObject {
	titleSpr := titleSprite(title)
	width := titleSpr.Rect().Width()
	dashSpr := dashSprite(width)
	btnSpr := markupSprite(buttons)
	width = max(width, btnSpr.Rect().Width())
	for _, msg := range msgs {
		width = max(width, msg.Rect().Width())
	}
	panel := panelSprite(
		width+
			4+ // Left padding.
			4+ // Right padding.
			2, // Left and right borders.
		titleSpr.Rect().Height()+
			1+ // Dash.
			1+ // Empty line between the dash and the message.
			len(msgs)+
			3+ // Empty lines between the message and the buttons.
			1+ // Buttons.
			3+ // Top and bottom padding.
			2, // Top and bottom borders.
	)
	spacer := ghostplay.NewSpacerSprite(ghostplay.MustDim(1, 1), ghostplay.SpriteOptions{})

	objs := []ghostplay.SceneObject{panel, titleSpr, dashSpr, btnSpr, spacer}
	spec := []string{header(panel, titleSpr, dashSpr), place(spacer, titleSpr, dashSpr, 0)}
	var last ghostplay.SceneObject = spacer
	for _, msg := range msgs {
		spec = append(spec, place(msg, titleSpr, last, 0))
		objs = append(objs, msg)
		last = msg
	}
	spec = append(spec, place(btnSpr, titleSpr, last, 3))
	return append(objs, layoutSprite(spec...))
}

// showLogin shows a form with a username and a password. It calls onOK if the user submits the
// form and onCancel if the user cancels it.
func showLogin(
	ctx ghostplay.SceneObjectContext,
	onOK func(ctx ghostplay.SceneObjectContext, username, password string),
	onCancel func(ctx ghostplay.SceneObjectContext),
) {
	// skin returns the look of an active or inactive field.
	skin := func(active, password bool) ghostplay.TextInputSkin {
		return func(ch rune, _ int, isCursor bool) ghostplay.Pixel {
			if password && !unicode.IsSpace(ch) {
				ch = '*'
			}
			switch {
			case !active:
				return ghostplay.NewPixelBg(ch, liteFg, darkBg)
			case isCursor:
				return ghostplay.NewPixelBg(ch, bg, fg)
			}
			return ghostplay.NewPixelBg(ch, liteFg, liteBg)
		}
	}
	textInput := func(password bool) input {
		return input{ghostplay.NewTextInputSprite(40, 40, skin(true, password), skin(false, password),
			ghostplay.TextInputOptions{
				SubmitKeys: []ghostplay.KeyboardKey{ghostplay.KeyEnter, ghostplay.KeyTab, ghostplay.KeyCtrlA},
			},
			ghostplay.SpriteOptions{Z: 1},
		)}
	}
	label := func(text string) *ghostplay.LabelSprite {
		return ghostplay.NewLabelSprite(text, fg, ghostplay.LabelOptions{}, ghostplay.SpriteOptions{Z: 1})
	}

	titleSpr := titleSprite("Login")
	dashSpr := dashSprite(titleSpr.Rect().Width())
	usr, pwd := textInput(false), textInput(true)
	usr.SetNext(pwd.ID())
	pwd.SetNext(usr.ID())
	usrLbl, pwdLbl := label("Username:"), label("Password:")
	btnSpr := markupSprite("<%[ESC]%> Cancel    <%[Ctrl-A]%> Submit")
	panel := panelSprite(
		usr.Rect().Width()+
			4+ // Left padding.
			4+ // Right padding.
			2, // Left and right borders.
		titleSpr.Rect().Height()+
			1+ // Dash.
			1+ // Empty line between the dash and the fields.
			5+ // Two text fields with labels.
			3+ // Empty lines between the fields and the buttons.
			1+ // Buttons.
			3+ // Top and bottom padding.
			2, // Top and bottom borders.
	)
	layout := layoutSprite(
		header(panel, titleSpr, dashSpr),
		place(usrLbl, titleSpr, dashSpr, 1),
		place(usr, titleSpr, usrLbl, 0),
		place(pwdLbl, titleSpr, usr, 1),
		place(pwd, titleSpr, pwdLbl, 0),
		place(btnSpr, titleSpr, pwd, 3),
	)
	focus := ghostplay.NewSingletonSprite(func(ctx ghostplay.SceneObjectContext) {
		ctx.AcquireFocus(usr.ID())
	}, ghostplay.SingletonOptions{})

	ok := false
	showDialog(ctx,
		[]ghostplay.SceneObject{panel, titleSpr, dashSpr, usrLbl, usr, pwdLbl, pwd, btnSpr, layout, focus},
		func(ctx ghostplay.SceneObjectContext) {
			if !ok {
				onCancel(ctx)
				return
			}
			_, username, _ := usr.Result()
			_, password, _ := pwd.Result()
			onOK(ctx, username, password)
		},
		func(key ghostplay.KeyboardKey) bool {
			ok = key == ghostplay.KeyCtrlA
			return ok || key == ghostplay.KeyEsc
		},
	)
}

// showYesNo shows a question. It calls onYes if the user presses Y and onNo if the user presses N
// or Esc.
func showYesNo(
	ctx ghostplay.SceneObjectContext, title string, msgs []string, onYes, onNo func(ctx ghostplay.SceneObjectContext),
) {
	var sprites []sprite
	for _, msg := range msgs {
		sprites = append(sprites, imageSprite(ghostplay.SystemFont.RenderBg(msg, fg, bg)))
	}
	yes := false
	showDialog(ctx, dialogParts(title, sprites, "<%[N]%> No    <%[Y]%> Yes"),
		func(ctx ghostplay.SceneObjectContext) {
			if yes {
				onYes(ctx)
			} else {
				onNo(ctx)
			}
		},
		func(key ghostplay.KeyboardKey) bool {
			yes = key == ghostplay.KeyLoY || key == ghostplay.KeyUpY
			return yes || key == ghostplay.KeyEsc || key == ghostplay.KeyLoN || key == ghostplay.KeyUpN
		},
	)
}

// showConfirm shows a message with markup and calls onEnd when the user presses Enter or Esc.
func showConfirm(
	ctx ghostplay.SceneObjectContext, title string, msgs []string, onEnd func(ctx ghostplay.SceneObjectContext),
) {
	var sprites []sprite
	for _, msg := range msgs {
		sprites = append(sprites, markupSprite(msg))
	}
	showDialog(ctx, dialogParts(title, sprites, "<%[Enter]%> Continue"), onEnd,
		func(key ghostplay.KeyboardKey) bool { return key == ghostplay.KeyEsc || key == ghostplay.KeyEnter },
	)
}

// showDialog adds objs to the scene. When onKey returns true for a key, it removes them and calls
// onEnd.
func showDialog(
	ctx ghostplay.SceneObjectContext,
	objs []ghostplay.SceneObject,
	onEnd func(ctx ghostplay.SceneObjectContext),
	onKey func(key ghostplay.KeyboardKey) bool,
) {
	for _, obj := range objs {
		ctx.AddObject(obj)
	}
	// The controller is added last, so it is updated after the text inputs.
	ctx.AddObject(ghostplay.NewUpdateSprite(func(ctx ghostplay.SceneObjectContext) {
		key, pressed := ghostplay.KeyUnknown, false
		// A text input with the focus is the only object that gets the key.
		for _, obj := range objs {
			if in, ok := obj.(input); ok && !pressed && in.IsReady() {
				key, _, _ = in.Result()
				pressed = true
			}
		}
		if !pressed {
			var evt ghostplay.KeyboardEvent
			evt, pressed = ctx.KeyboardEvent()
			key = evt.Key
		}
		if pressed && onKey(key) {
			for _, obj := range objs {
				ctx.DeleteObject(obj.ID())
			}
			ctx.DeleteObject(ctx.ID())
			onEnd(ctx)
		}
	}))
}
