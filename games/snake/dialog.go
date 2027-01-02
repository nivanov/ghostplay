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

const (
	dialogBorderW  = 2 // At the sides. It is 1 row at the top and the bottom.
	dialogIndentW  = 5 // From the side to the text.
	dialogOpenTime = 9 // In frames.
)

// dialogSprite shows an image in the center of the screen. It opens from its middle row.
type dialogSprite struct {
	*gp.CanvasSprite
	img *gp.Image
	age int // Frames since it is visible.
}

// newDialog returns a hidden dialog.
func newDialog(img *gp.Image) *dialogSprite {
	d := &dialogSprite{CanvasSprite: gp.NewCanvasSprite("", nil, nil), img: img}
	d.SetVisible(false)
	return d
}

// show does nothing if the dialog is already visible.
func (d *dialogSprite) show() {
	if !d.IsVisible() {
		d.age = 0
		d.SetVisible(true)
	}
}

// Update implements [gp.SceneObject].
func (d *dialogSprite) Update(ctx gp.SceneObjectContext) {
	d.CanvasSprite.Update(ctx)
	d.age++
}

// Render implements [gp.SceneObject]. It also draws a shadow, and two lights that run around the border.
func (d *dialogSprite) Render(ctx gp.SceneObjectContext) {
	c, frame := ctx.Canvas(), ctx.CameraFrame()
	w, h := d.img.Width(), d.img.Height()
	part := 1 - min(float32(d.age)/dialogOpenTime, 1)
	hidden := floor(part * part * float32(h) / 2) // Rows at the top and at the bottom.
	x0, y0 := frame.X+(frame.Width()-w)/2, frame.Y+max((frame.Height()-h)/2, 0)
	for x, y := range gp.NewRect(x0+2, y0+1+hidden, gp.MustDim(w, max(h-2*hidden, 1))).Intersect(frame).Points() {
		zpx := c.ZPixel(x, y)
		c.DrawPixel(zpx.Px.WithDarkerFg(0.6).WithDarkerBg(0.6), x, y, zpx.Z)
	}
	length := 2 * (w + 2*h) // Around the border, in columns.
	start := d.age * 2 % length
	for dx, dy := range gp.NewRect(0, 0, d.img.Dim()).Points() {
		if dy < hidden || dy >= h-hidden {
			continue
		}
		px := d.img.Pixel(dx, dy)
		if dx < dialogBorderW || dx >= w-dialogBorderW || dy == 0 || dy == h-1 {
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
			px = px.WithBg(shaders.Mix(borderColor, lampColor, 1-float32(behind)/26))
		}
		c.DrawPixel(px, x0+dx, y0+dy, dialogZ)
	}
}

// dialogImage returns a panel with a title and lines of text. Keys in the lines are in [brackets].
func dialogImage(title string, titleColor gp.Color, lines ...string) *gp.Image {
	rows := append([]string{"", title, strings.Repeat("-", len(title)), ""}, lines...)
	rows = append(rows, "")
	w := 0
	for _, r := range rows {
		w = max(w, len([]rune(r))+2*dialogIndentW)
	}
	px := gp.NewArray2D[gp.Pixel](gp.MustDim(w, len(rows)+2))
	for x, y := range px.Rect().Points() {
		px.Set(x, y, gp.NewPixelBg(' ', textColor, dialogColor))
	}
	for i, row := range rows {
		drawKeys(row, func(j int, ch rune, fg gp.Color) {
			if 0 < i && i < 3 {
				fg = titleColor
			}
			px.Set(dialogIndentW+j, i+1, gp.NewPixelBg(ch, fg, dialogColor))
		})
	}
	return gp.NewImage(px)
}

// drawKeys calls draw for each character of a text. Keys in [brackets] have another color.
func drawKeys(text string, draw func(i int, ch rune, fg gp.Color)) {
	isKey := false
	for i, ch := range []rune(text) {
		isKey = isKey || ch == '['
		fg := textColor
		if isKey {
			fg = lampColor
		}
		isKey = isKey && ch != ']'
		draw(i, ch, fg)
	}
}

// drawCentered draws a text with keys in the middle of a row, over whatever is there.
func drawCentered(c *gp.Canvas, text string, y int, brightness float32) {
	x0 := (c.Width() - len([]rune(text))) / 2
	drawKeys(text, func(i int, ch rune, fg gp.Color) {
		c.DrawPixel(gp.NewPixel(ch, shaders.ToRGB(fg).Scale(brightness).Color()), x0+i, y, hudZ)
	})
}
