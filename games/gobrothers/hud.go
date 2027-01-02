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

// The status line, 2 rows at the top: labels and values.

type hudInfo struct {
	points, chimes int
	level          string
	time, lives    int
	form           form
	fallback       bool // Keys latch: the run is shown.
	running        bool
	soundOff       bool
	frame          int
}

var formNames = [...]string{formSmall: "small", formBig: "big", formTinder: "tinder"}

// drawHUD draws the status line over the width of the picture.
func drawHUD(p *painter, v view, h hudInfo) {
	p.fill(v.x0, 0, v.cols, hudRows*2, colorHud)
	x := v.x0 + 2
	field := func(label, value string, fg gp.Color) {
		p.text(x, 0, label, colorDim)
		p.text(x, 1, value, fg)
		x += max(len(label), len(value)) + 4
	}
	timeColor := colorText
	if h.time < hurryTime {
		timeColor = hex(0xff5a4f)
	}
	field("POINTS", fmt.Sprintf("%07d", h.points), colorText)
	field("CHIMES", fmt.Sprintf("%02d", h.chimes), colorGold)
	field("LEVEL", h.level, colorText)
	// Below hurryTime the timer beats twice a second, like a heart.
	if t := h.frame % 30; h.time < hurryTime && (t < 5 || t >= 9 && t < 14) {
		p.fill(x-1, 0, 6, hudRows*2, hex(0xa3202a))
		timeColor = colorWhite
	}
	field("TIME", fmt.Sprintf("%3d", h.time), timeColor)
	field("LIVES", fmt.Sprintf("%2d", h.lives), colorText)
	field("FORM", formNames[h.form], colorText)
	if h.fallback {
		run := "off"
		if h.running {
			run = "on"
		}
		field("RUN [X]", run, colorText)
	}
	if h.soundOff {
		p.text(x, 1, "Sound off", colorDim)
	}
}
