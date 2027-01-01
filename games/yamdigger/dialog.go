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
	"strings"

	gp "github.com/nivanov/ghostplay"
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

const (
	dialogW       = 44
	dialogBorderW = 2 // At the sides. It is 1 row at the top and the bottom.
	dialogIndentW = 6 // From the side to the text.
)

var (
	textColor     = gp.ColorFromRGB(0xd0d0d0)
	keyColor      = gp.ColorFromRGB(0xffb040)
	hudLineColor  = gp.ColorFromRGB(0x5c3028) // Without the glow that runs along it.
	lostColor     = gp.ColorFromRGB(0xff6050)
	dialogColor   = gp.ColorFromRGB(0x141a30)
	dialogBorders = gp.ColorFromRGB(0xc08040)
)

// newDialog returns a hidden sprite for a dialog in the center.
func newDialog(img *gp.Image) *gp.CenteredImageSprite {
	s := gp.NewCenteredImageSprite(img, gp.CenterBoth, gp.SpriteOptions{
		Z:       dialogZ,
		Shaders: []gp.Shader{gp.ShaderFunc(shadeDialog)},
	})
	s.SetVisible(false)
	return s
}

// shadeDialog lets two lights run around the border of a dialog, and draws the shadow of the dialog.
func shadeDialog(ctx gp.SceneObjectContext, r gp.Rect, inCamera bool) {
	if !inCamera || !ctx.IsVisible() {
		return
	}
	c := ctx.Canvas()
	shadow := gp.NewRect(r.X+2, r.Y+1, r.Dim())
	for x, y := range shadow.Intersect(c.Rect()).Points() {
		if zpx := c.ZPixel(x, y); zpx.Z < dialogZ {
			c.DrawPixel(zpx.Px.WithDarkerFg(0.7).WithDarkerBg(0.7), x, y, zpx.Z)
		}
	}
	w, h := r.Width(), r.Height()
	length := 2 * (w + 2*h) // Around the border, in columns.
	start := int(ctx.Frame() * 2 % int64(length))
	for x, y := range r.Intersect(c.Rect()).Points() {
		zpx := c.ZPixel(x, y)
		if bg, _ := zpx.Px.Bg(); bg != dialogBorders {
			continue
		}
		dx, dy := x-r.X, y-r.Y
		pos := 0 // Clockwise from the top left corner.
		switch {
		case dy == 0:
			pos = dx
		case dx >= w-dialogBorderW:
			pos = w + 2*dy
		case dy == h-1:
			pos = w + 2*h + w - dx
		default:
			pos = 2*w + 2*h + 2*(h-dy)
		}
		behind := (start - pos + 2*length) % (length / 2) // The lights are on opposite sides.
		glow := max(0, 1-float32(behind)/30)
		c.DrawPixel(zpx.Px.WithBg(gp.MixColors(dialogBorders.Darker(0.35), yamPx.Fg, glow)), x, y, zpx.Z)
	}
}

// dialogImage returns a panel with a title and lines of text. Keys in the lines are in [brackets].
func dialogImage(title string, titleColor gp.Color, lines ...string) *gp.Image {
	rows := append([]string{"", title, strings.Repeat("-", len(title)), ""}, lines...)
	rows = append(rows, "")
	px := gp.NewArray2D[gp.Pixel](gp.MustDim(dialogW, len(rows)+2))
	for x, y := range px.Rect().Points() {
		bg := dialogColor
		if x < dialogBorderW || x >= dialogW-dialogBorderW || y == 0 || y == len(rows)+1 {
			bg = dialogBorders
		}
		px.Set(x, y, gp.NewPixelBg(' ', textColor, bg))
	}
	for i, row := range rows {
		isKey := false
		for j, ch := range []rune(row) {
			isKey = isKey || ch == '['
			fg := textColor
			switch {
			case i == 1 || i == 2:
				fg = titleColor
			case isKey:
				fg = keyColor
			}
			isKey = isKey && ch != ']'
			px.Set(dialogIndentW+j, i+1, gp.NewPixelBg(ch, fg, dialogColor))
		}
	}
	return gp.NewImage(px)
}
