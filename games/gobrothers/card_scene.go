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

import "fmt"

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

// The card at the start of a level: the world, a small map of its 4 levels,
// lives and name.

func drawCard(p *painter, c *campaign, w *world) {
	th := worldThemes[c.at.world-1]
	p.fill(0, 0, p.w, p.h*2, colorHud)
	top := max(p.h/2-14, 0)
	title := fmt.Sprintf("WORLD %s", c.at.id())
	p.big((p.w-bigWidth(2, title))/2, top*2, 2, title, th.accent)
	p.center(top+7, w.lv.name, colorText)
	if c.quest == 2 {
		p.center(top+8, "Second quest", colorDim)
	}

	// The map: 4 places on a path.
	const step, boxW = 14, 6
	x0 := (p.w - (3*step + boxW)) / 2
	y := (top + 11) * 2
	p.fill(x0, y+3, 3*step+boxW, 2, th.ground)
	for i := range numLevels {
		x := x0 + i*step
		col, edge := colorDim, colorHud
		switch {
		case i+1 < c.at.number:
			col = th.hillNear
		case i+1 == c.at.number:
			col, edge = th.accent, colorWhite
		}
		p.fill(x-1, y-1, boxW+2, 10, edge)
		p.fill(x, y, boxW, 8, col)
		if i == numLevels-1 { // The castle.
			p.fill(x, y-3, 2, 3, col)
			p.fill(x+4, y-3, 2, 3, col)
		}
		p.text(x+1, (y+4)/2, fmt.Sprintf("%d-%d", c.at.world, i+1), colorDark)
	}

	mid := (top + 20) * 2
	drawBrother(p, p.w/2-9, mid+6, poseStand, w.ps.form != formSmall, false, 0, brotherColors(c.quest, w.ps.form))
	p.text(p.w/2, (mid+3)/2, fmt.Sprintf("x %d", w.ps.lives), colorText)
}
