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

var (
	hudBack  = rgbHex(0x0A0F1E)
	hudLabel = rgbHex(0x8A93B0)
	hudValue = rgbHex(0xF2EBDD)
)

// hudValues is what the status line shows.
type hudValues struct {
	score, high int
	stage       int
	endless     bool
	sparks      int
	lives       int
	soundOff    bool
}

// hudSpan is a piece of the status line in one color. A label can be left out.
type hudSpan struct {
	text  string
	fg    gp.Color
	label bool
}

// sparkMeter returns 12 marks, with a line after the 4th and the 9th: from the
// 4th spark there is a bolt, and from the 9th an overload.
func sparkMeter(sparks int) []hudSpan {
	var spans []hudSpan
	for i := range maxSparks {
		if i == boltSparks || i == overloadSparks {
			spans = append(spans, hudSpan{text: "|", fg: hudLabel})
		}
		mark, fg := "·", hudLabel
		if i < sparks {
			mark, fg = "◆", colSpark
			if sparks >= overloadSparks {
				fg = colWhite
			} else if sparks < boltSparks {
				fg = colSparkEdge
			}
		}
		spans = append(spans, hudSpan{text: mark, fg: fg})
	}
	return spans
}

// hudLine returns the status line for a screen of the given width. If it doesn't
// fit, the labels are left out first.
func hudLine(v hudValues, width int) []hudSpan {
	gap := hudSpan{text: "   ", fg: hudLabel}
	label := func(s string) hudSpan { return hudSpan{s, hudLabel, true} }
	value := func(s string, fg gp.Color) hudSpan { return hudSpan{text: s, fg: fg} }
	name := "STAGE "
	if v.endless {
		name = "ENDLESS "
	}
	stageNumber := fmt.Sprint(v.stage)
	spans := []hudSpan{
		label("SCORE "), value(fmt.Sprintf("%06d", v.score), hudValue), gap,
		label("HIGH "), value(fmt.Sprintf("%06d", v.high), colBrass), gap,
	}
	// The number of a stage needs its label, or it says nothing.
	if v.endless {
		spans = append(spans, label(name), value("E"+stageNumber, hudValue), gap)
	} else {
		spans = append(spans, value(name+stageNumber, hudValue), gap)
	}
	spans = append(spans, label("SPARKS "))
	spans = append(spans, sparkMeter(v.sparks)...)
	spans = append(spans, gap, value(strings.Repeat("┻", v.lives), colSkiff))
	if v.soundOff {
		spans = append(spans, gap, value("Sound off", hudLabel))
	}
	if hudWidth(spans) <= width {
		return spans
	}
	short := spans[:0:0]
	for _, s := range spans {
		if !s.label {
			short = append(short, s)
		}
	}
	return short
}

func hudWidth(spans []hudSpan) (n int) {
	for _, s := range spans {
		n += len([]rune(s.text))
	}
	return n
}

// drawStatus draws the 2 status rows below the field, the first one at row y. It
// has the health of a boss in it, and the second one the status line.
func drawStatus(c *gp.Canvas, y int, v hudValues, w *world) {
	for row := range statusRows {
		for x := range c.Width() {
			c.DrawPixel(gp.NewPixelBg(' ', hudLabel, hudBack), x, y+row, zHUD)
		}
	}
	put := func(x, y int, spans []hudSpan) int {
		for _, s := range spans {
			for _, r := range s.text {
				c.DrawPixel(gp.NewPixelBg(r, s.fg, hudBack), x, y, zHUD)
				x++
			}
		}
		return x
	}
	spans := hudLine(v, min(c.Width(), fieldW))
	put(max((c.Width()-hudWidth(spans))/2, 0), y+1, spans)
	if w == nil || w.boss == bossNone {
		return
	}
	bars := bossBar(w)
	put((c.Width()-hudWidth(bars))/2, y, bars)
}

// bossBar returns the name of the boss and its health, one bar for each part of
// Coil and Coda.
func bossBar(w *world) []hudSpan {
	spans := []hudSpan{{text: strings.ToUpper(bossNames[w.boss]) + " ", fg: hudValue}}
	const cells = 40
	n := 1
	if w.healthAll[1] > 0 {
		n = 2
	}
	for i := range n {
		full, all := cells/n, max(w.healthAll[i], 1)
		left := (max(w.health[i], 0)*full + all - 1) / all
		spans = append(spans,
			hudSpan{text: strings.Repeat("█", left), fg: colKettle},
			hudSpan{text: strings.Repeat("░", full-left) + " ", fg: hudLabel})
	}
	return spans
}
