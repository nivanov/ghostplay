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

	gp "github.com/nivanov/ghostplay"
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
	bg     = gp.ColorBlack
	fg     = gp.ColorGreen
	liteFg = fg.Lighter(0.5)
	liteBg = fg.Darker(0.6)
	darkBg = fg.Darker(0.8)

	markup = gp.NewMarkupBg(fg, bg,
		markupElement("<%", "%>", liteFg, bg), // Light.
		markupElement("<@", "@>", bg, liteFg), // Dark.
	)
)

func markupElement(open, closeTag string, fg, bg gp.Color) gp.MarkupElement {
	return gp.MarkupElement{OpenTag: open, CloseTag: closeTag, Skin: func(ch rune) gp.Pixel {
		return gp.NewPixelBg(ch, fg, bg)
	}}
}

// sprite is a scene object of a dialog, which the layout can move.
type sprite interface {
	gp.SceneObject
	SetXY(x, y int)
}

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

func imageSprite(img *gp.Image) *gp.ImageSprite {
	// The layout sets the position.
	return gp.NewImageSprite(img, gp.SpriteOptions{})
}

func markupSprite(s string) *gp.ImageSprite {
	return imageSprite(gp.ImageFromPixels(markup.Process(s)))
}

func titleSprite(text string) *gp.LabelSprite {
	return gp.NewLabelSprite(text, fg, gp.LabelOptions{
		Font: fonts.Rectangles(),
		Skin: func(px gp.Pixel, _, y int) gp.Pixel {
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
	}, gp.SpriteOptions{})
}

func dashSprite(width int) *gp.ImageSprite {
	return imageSprite(gp.SystemFont.Render(strings.Repeat("-", width), fg.Darker(0.5)))
}

func panelSprite(w, h int) *gp.TitlePanelSprite {
	return gp.NewTitlePanelSprite(gp.MustDim(w, h), gp.TitlePanelOptions{
		Bg: bg,
		Border: gp.NewBorder("-.|'-'|.", func(ch rune) gp.Pixel {
			return gp.NewPixelBg(ch, gp.ColorGreenYellow, bg)
		}),
		// Border darkening gradient.
		BorderSkin: func(px gp.Pixel, _, y int) gp.Pixel {
			return px.WithDarkerFg(0.8 - float32(min(y, 6))/20)
		},
	}, gp.SpriteOptions{Z: -1})
}

// layoutSprite returns a layout sprite. The specification is built from the code, so an error in
// it is a bug.
func layoutSprite(spec ...string) *gp.LayoutSprite {
	l, err := gp.NewLayoutSprite("", strings.Join(spec, "\n"), nil)
	if err != nil {
		panic(err)
	}
	return l
}

// place returns the layout of obj below the object above, in the column of title.
func place(obj, title, above gp.SceneObject, offY int) string {
	return fmt.Sprintf("%s = x: same(%s), y: below(%s), off: [0, %d];", obj.ID(), title.ID(), above.ID(), offY)
}

// header returns the layout of the panel, the title and the line below the title.
func header(panel, title, dash gp.SceneObject) string {
	return fmt.Sprintf("%s = x: center(), y: center();\n%s = x: left(%[1]s), y: top(%[1]s), off: [4, 1];\n%[3]s",
		panel.ID(), title.ID(), place(dash, title, title, 0))
}

// dialogParts returns the objects of a dialog with a title, lines of text and a line of buttons.
func dialogParts(title string, msgs []sprite, buttons string) []gp.SceneObject {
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
	spacer := gp.NewSpacerSprite(gp.MustDim(1, 1), gp.SpriteOptions{})

	objs := []gp.SceneObject{panel, titleSpr, dashSpr, btnSpr, spacer}
	spec := []string{header(panel, titleSpr, dashSpr), place(spacer, titleSpr, dashSpr, 0)}
	var last gp.SceneObject = spacer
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
	ctx gp.SceneObjectContext,
	onOK func(ctx gp.SceneObjectContext, username, password string),
	onCancel func(ctx gp.SceneObjectContext),
) {
	// skin returns the look of an active or inactive field.
	skin := func(active, password bool) gp.TextInputSkin {
		return func(ch rune, _ int, isCursor bool) gp.Pixel {
			if password && !unicode.IsSpace(ch) {
				ch = '*'
			}
			switch {
			case !active:
				return gp.NewPixelBg(ch, liteFg, darkBg)
			case isCursor:
				return gp.NewPixelBg(ch, bg, fg)
			}
			return gp.NewPixelBg(ch, liteFg, liteBg)
		}
	}
	textInput := func(password bool) input {
		return input{gp.NewTextInputSprite(40, 40, skin(true, password), skin(false, password),
			gp.TextInputOptions{
				SubmitKeys: []gp.KeyboardKey{gp.KeyEnter, gp.KeyTab, gp.KeyCtrlA},
			},
			gp.SpriteOptions{Z: 1},
		)}
	}
	label := func(text string) *gp.LabelSprite {
		return gp.NewLabelSprite(text, fg, gp.LabelOptions{}, gp.SpriteOptions{Z: 1})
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
	focus := gp.NewSingletonSprite(func(ctx gp.SceneObjectContext) {
		ctx.AcquireFocus(usr.ID())
	}, gp.SingletonOptions{})

	ok := false
	showDialog(ctx,
		[]gp.SceneObject{panel, titleSpr, dashSpr, usrLbl, usr, pwdLbl, pwd, btnSpr, layout, focus},
		func(ctx gp.SceneObjectContext) {
			if !ok {
				onCancel(ctx)
				return
			}
			_, username, _ := usr.Result()
			_, password, _ := pwd.Result()
			onOK(ctx, username, password)
		},
		func(key gp.KeyboardKey) bool {
			ok = key == gp.KeyCtrlA
			return ok || key == gp.KeyEsc
		},
	)
}

// showYesNo shows a question. It calls onYes if the user presses Y and onNo if the user presses N
// or Esc.
func showYesNo(
	ctx gp.SceneObjectContext, title string, msgs []string, onYes, onNo func(ctx gp.SceneObjectContext),
) {
	var sprites []sprite
	for _, msg := range msgs {
		sprites = append(sprites, imageSprite(gp.SystemFont.RenderBg(msg, fg, bg)))
	}
	yes := false
	showDialog(ctx, dialogParts(title, sprites, "<%[N]%> No    <%[Y]%> Yes"),
		func(ctx gp.SceneObjectContext) {
			if yes {
				onYes(ctx)
			} else {
				onNo(ctx)
			}
		},
		func(key gp.KeyboardKey) bool {
			yes = key == gp.KeyLoY || key == gp.KeyUpY
			return yes || key == gp.KeyEsc || key == gp.KeyLoN || key == gp.KeyUpN
		},
	)
}

// showConfirm shows a message with markup and calls onEnd when the user presses Enter or Esc.
func showConfirm(
	ctx gp.SceneObjectContext, title string, msgs []string, onEnd func(ctx gp.SceneObjectContext),
) {
	var sprites []sprite
	for _, msg := range msgs {
		sprites = append(sprites, markupSprite(msg))
	}
	showDialog(ctx, dialogParts(title, sprites, "<%[Enter]%> Continue"), onEnd,
		func(key gp.KeyboardKey) bool { return key == gp.KeyEsc || key == gp.KeyEnter },
	)
}

// showDialog adds objs to the scene. When onKey returns true for a key, it removes them and calls
// onEnd.
func showDialog(
	ctx gp.SceneObjectContext,
	objs []gp.SceneObject,
	onEnd func(ctx gp.SceneObjectContext),
	onKey func(key gp.KeyboardKey) bool,
) {
	for _, obj := range objs {
		ctx.AddObject(obj)
	}
	// The controller is added last, so it is updated after the text inputs.
	ctx.AddObject(gp.NewUpdateSprite(func(ctx gp.SceneObjectContext) {
		key, pressed := gp.KeyUnknown, false
		// A text input with the focus is the only object that gets the key.
		for _, obj := range objs {
			if in, ok := obj.(input); ok && !pressed && in.IsReady() {
				key, _, _ = in.Result()
				pressed = true
			}
		}
		if !pressed {
			var evt gp.KeyboardEvent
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
