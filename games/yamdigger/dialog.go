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

	"github.com/nivanov/ghostplay"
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
	textColor     = ghostplay.ColorFromRGB(0xd0d0d0)
	keyColor      = ghostplay.ColorFromRGB(0xffb040)
	lostColor     = ghostplay.ColorFromRGB(0xff6050)
	dialogColor   = ghostplay.ColorFromRGB(0x141a30)
	dialogBorders = ghostplay.ColorFromRGB(0xc08040)
)

// newDialog returns a hidden sprite for a dialog in the center.
func newDialog(img *ghostplay.Image) *ghostplay.CenteredImageSprite {
	s := ghostplay.NewCenteredImageSprite(img, ghostplay.CenterBoth, ghostplay.SpriteOptions{Z: dialogZ})
	s.SetVisible(false)
	return s
}

// dialogImage returns a panel with a title and lines of text. Keys in the lines are in [brackets].
func dialogImage(title string, titleColor ghostplay.Color, lines ...string) *ghostplay.Image {
	rows := append([]string{"", title, strings.Repeat("-", len(title)), ""}, lines...)
	rows = append(rows, "")
	px := ghostplay.NewArray2D[ghostplay.Pixel](ghostplay.MustDim(dialogW, len(rows)+2))
	for x, y := range px.Rect().Points() {
		bg := dialogColor
		if x < dialogBorderW || x >= dialogW-dialogBorderW || y == 0 || y == len(rows)+1 {
			bg = dialogBorders
		}
		px.Set(x, y, ghostplay.NewPixelBg(' ', textColor, bg))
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
			px.Set(dialogIndentW+j, i+1, ghostplay.NewPixelBg(ch, fg, dialogColor))
		}
	}
	return ghostplay.NewImage(px)
}
