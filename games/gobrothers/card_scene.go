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
	"math"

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

// The card at the start of a level: the world, a small map of its 4 levels with
// the place of the player, lives and the name of the level.

var worldNames = [numWorlds]string{
	"Clover Downs", "Saltmarsh", "The Night Market", "High Orchard",
	"Frostwork", "Copper Yards", "Storm Coast", "The Silent City",
}

func drawCard(p *painter, c *campaign, w *world) {
	th := worldThemes[c.at.world-1]
	top := max(p.h/2-18, 0)
	drawNight(p, p.h*2)

	title := fmt.Sprintf("WORLD %s", c.at.id())
	x := (p.w - bigWidth(2, title)) / 2
	p.big(x+1, (top+4)*2+1, 2, title, colorDark)
	p.big(x, (top+4)*2, 2, title, th.accent)
	p.center(top+11, worldNames[c.at.world-1], colorText)
	p.center(top+13, w.lv.name, colorWhite)
	if c.quest == 2 {
		p.center(top+14, "Second quest", colorDim)
	}

	// The map: 4 places on a path across a strip of the world.
	const step, mapW = 18, 80
	x0, y0 := (p.w-mapW)/2, (top+17)*2
	const first = 14 // Of the first place from the left edge of the map.
	p.fill(x0, y0, mapW, 24, th.skyLow)
	for i := range mapW { // Hills.
		h := 8 + int(math.Round(3*math.Sin(float64(i)*0.16)+2*math.Sin(float64(i)*0.41)))
		p.fill(x0+i, y0+17-h, 1, h, th.hillFar)
	}
	p.fill(x0, y0+17, mapW, 7, th.ground)
	p.fill(x0, y0+17, mapW, 1, th.hillNear)
	for i := range numLevels {
		cx := x0 + first + i*step
		if i > 0 {
			for d := cx - step + 5; d < cx-4; d += 3 {
				p.fill(d, y0+20, 2, 1, colorText)
			}
		}
		wall, roof := hex(0xe8e0cf), th.accent
		if i+1 > c.at.number {
			wall, roof = hex(0x9a96a6), hex(0x55516a)
		}
		if i == numLevels-1 { // The castle.
			p.fill(cx-4, y0+11, 9, 7, colorStone)
			for _, k := range []int{-4, -2, 0, 2, 4} {
				p.fill(cx+k, y0+9, 1, 2, colorStone)
			}
			p.fill(cx-1, y0+14, 3, 4, colorDark)
		} else { // A house with a little bell tower.
			p.fill(cx-3, y0+13, 7, 5, wall)
			p.fill(cx-4, y0+12, 9, 1, roof)
			p.fill(cx-3, y0+11, 7, 1, roof)
			p.fill(cx-1, y0+10, 3, 1, roof)
			p.fill(cx, y0+15, 1, 3, colorDark)
		}
		if i+1 < c.at.number { // Done: a gold bell above it.
			p.sprite(cx-1, y0+4, []string{" g ", "ggg", "ggg"}, map[rune]gp.Color{'g': colorGold}, false, false)
		}
		label, fg := fmt.Sprintf("%d-%d", c.at.world, i+1), colorText
		if i+1 == c.at.number {
			label, fg = "["+label+"]", colorGold
			// On the path, at the door of the place.
			drawBrother(p, cx-11, y0+19, poseStand, w.ps.form != formSmall, false, 0, brotherColors(c.quest, w.ps.form))
		}
		p.text(cx-len(label)/2, (y0+24)/2+1, label, fg)
	}

	y := top + 32
	drawBrother(p, p.w/2-9, y*2+6, poseStand, false, false, 0, brotherColors(c.quest, w.ps.form))
	p.text(p.w/2+1, y+1, fmt.Sprintf("x %d", w.ps.lives), colorText)
}
