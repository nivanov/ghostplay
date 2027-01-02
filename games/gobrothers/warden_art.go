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

// A simple flat picture of a Warden, 12x12 dots.

var wardenPicture = []string{
	"    yyyy    ",
	"   ####    ",
	"  ######    ",
	" #oo##oo#   ",
	" ########## ",
	"############",
	"##++++++++##",
	"##+##++##+##",
	"############",
	" ########## ",
	"  ##    ##  ",
	" bbb    bbb ",
}

// drawWarden draws a Warden like an enemy.
func drawWarden(p *painter, e *enemy, x, feet, w, ticks int) {
	colors := map[rune]gp.Color{
		'#': hex(0x6a3f8f), '+': hex(0x3a2358), 'o': colorCore, 'b': colorBoot, 'y': colorGold,
	}
	if e.state == stateAsleep {
		colors['o'] = colors['#']
	}
	x += floorDiv(w-12, 2)
	p.sprite(x, feet-len(wardenPicture), wardenPicture, colors, e.dir > 0, e.state == stateFlipped)
}
