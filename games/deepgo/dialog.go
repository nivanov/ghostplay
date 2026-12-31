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

const dialogIndent = 4 // From the side of a dialog to its text.

// dialogSprite shows a panel with a title and lines of text in the center of the camera frame. It is not
// drawn while the title is empty.
type dialogSprite struct {
	*gp.CanvasSprite
	content func() (title string, lines []string)
}

func newDialog(id string, content func() (string, []string)) *dialogSprite {
	return &dialogSprite{CanvasSprite: gp.NewCanvasSprite(id, nil, nil), content: content}
}

// Render implements [gp.SceneObject].
func (s *dialogSprite) Render(ctx gp.SceneObjectContext) {
	title, lines := s.content()
	if title == "" {
		return
	}
	w := len([]rune(title))
	for _, l := range lines {
		w = max(w, len([]rune(l)))
	}
	w += 2 * dialogIndent
	// The lines of a table of keys start in the same column.
	table := 0
	for _, l := range lines {
		if isKeyRow(l) {
			table = max(table, len([]rune(l)))
		}
	}
	rows := append([]string{"", title, ""}, lines...)
	rows = append(rows, "")
	c, frame := ctx.Canvas(), ctx.CameraFrame()
	x0 := frame.X + (frame.Width()-w)/2
	y0 := frame.Y + max((frame.Height()-len(rows))/2, 0)
	edge := mix(dialogColor, lanternColor, 0.55)
	put := func(ch rune, x, y int) { c.DrawPixel(gp.NewPixelBg(ch, edge, dialogColor), x, y, dialogZ) }
	for y, row := range rows {
		for x := range w {
			c.DrawPixel(gp.NewPixelBg(' ', textColor, dialogColor), x0+x, y0+y, dialogZ)
		}
		ch := '│'
		switch y {
		case 0:
			ch = ' '
			for x := 1; x < w-1; x++ {
				put('─', x0+x, y0)
			}
			put('╭', x0, y0)
			put('╮', x0+w-1, y0)
		case len(rows) - 1:
			ch = ' '
			for x := 1; x < w-1; x++ {
				put('─', x0+x, y0+y)
			}
			put('╰', x0, y0+y)
			put('╯', x0+w-1, y0+y)
		}
		if ch != ' ' {
			put(ch, x0, y0+y)
			put(ch, x0+w-1, y0+y)
		}
		fg := textColor
		if y == 1 {
			fg = lanternColor
		}
		n := len([]rune(row))
		if isKeyRow(row) {
			n = table
		}
		c.DrawPixels(gp.StyledStringBg(row, fg, dialogColor), x0+(w-n)/2, y0+y, dialogZ)
	}
}

// isKeyRow reports whether a line of a dialog is a row of a table of keys.
func isKeyRow(line string) bool {
	return strings.HasPrefix(line, "[") && !strings.Contains(line, "    [")
}
