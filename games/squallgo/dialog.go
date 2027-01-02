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

import gp "github.com/nivanov/ghostplay"

var (
	dialogBack = rgbHex(0x121A30)
	dialogEdge = rgbHex(0x7FA8FF)
	dialogText = rgbHex(0xE8ECF8)
)

// scText writes text with its first character at (x, y). Without a background
// color it keeps the one that is there.
func scText(c *gp.Canvas, x, y, z int, text string, fg gp.Color) {
	for _, r := range text {
		if r != ' ' {
			putChar(c, x, y, z, r, fg)
		}
		x++
	}
}

// scCentered writes text centered at column cx. A shadow of blanks of one column
// on each side keeps it apart from what is behind it.
func scCentered(c *gp.Canvas, cx, y, z int, text string, fg gp.Color) {
	n := len([]rune(text))
	x := cx - n/2
	for i := -1; i <= n; i++ {
		ch := ' '
		if i >= 0 && i < n {
			ch = []rune(text)[i]
		}
		c.DrawPixel(gp.NewPixelBg(ch, fg, dialogBack), x+i, y, z)
	}
}

// drawDialog draws a panel with a title and lines in the middle of the canvas.
func drawDialog(c *gp.Canvas, title string, lines []string) {
	widest := 0
	for _, l := range lines {
		widest = max(widest, len([]rune(l)))
	}
	w := max(widest, len([]rune(title))) + 8
	rows := append(append([]string{"", title, ""}, lines...), "")
	x0, y0 := (c.Width()-w)/2, max((c.Height()-len(rows)-2)/2, 0)
	put := func(x, y int, ch rune, fg gp.Color) {
		c.DrawPixel(gp.NewPixelBg(ch, fg, dialogBack), x0+x, y0+y, zDialog)
	}
	last := len(rows) + 1
	for y := 0; y <= last; y++ {
		for x := range w {
			ch := ' '
			switch {
			case y == 0 && x == 0:
				ch = '╭'
			case y == 0 && x == w-1:
				ch = '╮'
			case y == last && x == 0:
				ch = '╰'
			case y == last && x == w-1:
				ch = '╯'
			case y == 0 || y == last:
				ch = '─'
			case x == 0 || x == w-1:
				ch = '│'
			}
			put(x, y, ch, dialogEdge)
		}
	}
	for i, row := range rows {
		fg := dialogText
		if i == 1 {
			fg = colSpark
		}
		r := []rune(row)
		left := (w - len(r)) / 2
		if i > 1 { // The lines start in the same column.
			left = (w - widest) / 2
		}
		for j, ch := range r {
			put(left+j, i+1, ch, fg)
		}
	}
}
