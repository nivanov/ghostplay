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

// The colored doors of a loop with notes (8-4).

// noteColors are the colors of the notes 1 to 8, from low to high.
var noteColors = [loopNoteCount]gp.Color{
	hex(0xe5484d), hex(0xf28c28), hex(0xf2d02c), hex(0x52c267),
	hex(0x2fc1c1), hex(0x4c7df0), hex(0x9b6cf0), hex(0xf07ac0),
}

// drawDoors draws a door frame in the color of its note around each way of the
// loops with notes, where the way is chosen.
func drawDoors(p *painter, v view, w *world) {
	for _, l := range w.here().def.loops {
		if l.notes == nil {
			continue
		}
		x := v.x0 + l.check*tileCols - v.left
		if x <= v.x0-2*tileCols || x >= v.x0+v.cols {
			continue
		}
		for i, r := range l.ways {
			c := noteColors[l.notes[i]-1]
			y, h := v.top*2+r[0]*tileDots, (r[1]-r[0]+1)*tileDots
			left, right := max(x-2, v.x0), min(x+tileCols+2, v.x0+v.cols)
			if right <= left {
				continue
			}
			// A dim opening with a bright frame.
			for dy := range h {
				for sx := left; sx < right; sx++ {
					if q := y + dy; q >= 0 && q < p.h*2 && sx < p.w {
						p.dots[q*p.w+sx] = gp.MixColors(p.dots[q*p.w+sx], c, 0.25)
					}
				}
			}
			p.fill(left, y, right-left, 2, c)
			for _, jamb := range [2]int{x - 2, x + tileCols} {
				if jamb >= v.x0 && jamb+2 <= v.x0+v.cols {
					p.fill(jamb, y, 2, h, c)
				}
			}
		}
	}
}
