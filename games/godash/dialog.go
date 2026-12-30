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
	dialogW       = 56
	dialogBorderW = 2 // At the sides. It is 1 row at the top and the bottom.
	dialogIndentW = 6 // From the side to the text.
)

var (
	bgPx = gp.NewPixelBg(' ', gp.ColorBlack, gp.ColorBlack)

	textColor   = gp.ColorFromRGB(0xe8eef0)
	dimColor    = gp.ColorFromRGB(0x7c98a4)
	dialogColor = gp.ColorFromRGB(0x05222f)
	borderColor = gp.ColorFromRGB(0x7a1810)
)

// dialogSprite shows an image in the center of the camera frame. It stays there while the camera moves,
// which [gp.CenteredImageSprite] doesn't do, because that is in the center of the scene.
type dialogSprite struct {
	*gp.CanvasSprite
	img *gp.Image
}

// newDialog returns a hidden dialog.
func newDialog(id string, img *gp.Image) *dialogSprite {
	s := &dialogSprite{CanvasSprite: gp.NewCanvasSprite(id, nil, nil), img: img}
	s.SetVisible(false)
	return s
}

// Render implements [gp.SceneObject]. It also draws a shadow, and two lights that run around the border.
func (s *dialogSprite) Render(ctx gp.SceneObjectContext) {
	c, frame := ctx.Canvas(), ctx.CameraFrame()
	w, h := s.img.Width(), s.img.Height()
	x0, y0 := frame.X+(frame.Width()-w)/2, frame.Y+max((frame.Height()-h)/2, 0)
	for x, y := range gp.NewRect(x0+2, y0+1, s.img.Dim()).Intersect(frame).Points() {
		zpx := c.ZPixel(x, y)
		c.DrawPixel(zpx.Px.WithDarkerFg(0.7).WithDarkerBg(0.7), x, y, zpx.Z)
	}
	length := 2 * (w + 2*h) // Around the border, in columns.
	start := int(ctx.Frame() * 2 % int64(length))
	for dx, dy := range gp.NewRect(0, 0, s.img.Dim()).Points() {
		px := s.img.Pixel(dx, dy)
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
			px = px.WithBg(gp.MixColors(borderColor, lampColor, max(0, 1-float32(behind)/30)))
		}
		c.DrawPixel(px, x0+dx, y0+dy, dialogZ)
	}
}

// dialogImage returns a panel with a title and lines of text. Keys in the lines are in [brackets].
func dialogImage(title string, titleColor gp.Color, lines ...string) *gp.Image {
	rows := []string{"", title, strings.Repeat("-", len(title)), ""}
	if title == "" {
		rows = rows[:1]
	}
	numTitle := len(rows)
	rows = append(append(rows, lines...), "")
	px := gp.NewArray2D[gp.Pixel](gp.MustDim(dialogW, len(rows)+2))
	for x, y := range px.Rect().Points() {
		px.Set(x, y, gp.NewPixelBg(' ', textColor, dialogColor))
	}
	for i, row := range rows {
		isKey := false
		for j, ch := range []rune(row) {
			isKey = isKey || ch == '['
			fg := textColor
			switch {
			case i < numTitle:
				fg = titleColor
			case isKey:
				fg = lampColor
			}
			isKey = isKey && ch != ']'
			px.Set(dialogIndentW+j, i+1, gp.NewPixelBg(ch, fg, dialogColor))
		}
	}
	return gp.NewImage(px)
}
