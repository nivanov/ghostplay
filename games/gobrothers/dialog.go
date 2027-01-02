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

import gp "github.com/nivanov/ghostplay"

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

// The pause: the picture gets darker, with a panel of the keys in the middle.

const pauseW = 52

// pauseKeys are the keys of the mode that is active.
func pauseKeys(releases bool) [][2]string {
	keys := [][2]string{{"[P]", "Continue"}, {"[Esc]", "Title"}, {"[Ctrl-A]", "Sound on and off"}, {"[Q]", "Quit"}}
	if releases {
		return append(keys,
			[2]string{"[Left/Right]", "Move"}, [2]string{"[Z/K/Space]", "Jump, swim"},
			[2]string{"[X/J]", "Run, spark"}, [2]string{"[Down] [Up]", "Duck or enter, climb"})
	}
	return append(keys,
		[2]string{"[Left/Right]", "Walk on"}, [2]string{"[Space] [C]", "Jump, short jump"},
		[2]string{"[X]", "Run on and off, spark"}, [2]string{"[Down] [Up]", "Stop or duck, climb"})
}

// drawPause darkens the level and shows the keys. scarf, if it is not nil, draws
// what still moves in the wind over the dark picture.
func drawPause(p *painter, releases bool, scarf func(*painter)) {
	p.darken(0, hudRows, p.w, p.h-hudRows, 0.55)
	if scarf != nil {
		scarf(p)
	}
	keys := pauseKeys(releases)
	h := len(keys) + 7
	x, y := (p.w-pauseW)/2, max((p.h-h)/2-6, hudRows)
	p.fill(x, y*2, pauseW, h*2, colorHud)
	frame := func(c gp.Color) {
		p.fill(x, y*2, pauseW, 1, c)
		p.fill(x, (y+h)*2-1, pauseW, 1, c)
	}
	frame(colorGold)
	p.big((p.w-bigWidth(1, "PAUSE"))/2, y*2+3, 1, "PAUSE", colorGold)
	row := y + 5
	for i, k := range keys {
		if i == 4 {
			row++
		}
		p.text(p.w/2-3-len(k[0]), row, k[0], colorGold)
		p.text(p.w/2-1, row, k[1], colorText)
		row++
	}
}
