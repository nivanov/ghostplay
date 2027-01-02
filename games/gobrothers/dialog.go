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

// The pause: the picture gets darker, with a panel in the middle.

const (
	pauseW = 40
	pauseH = 9
)

func drawPause(p *painter) {
	p.darken(0, hudRows, p.w, p.h-hudRows, 0.55)
	x, y := (p.w-pauseW)/2, (p.h-pauseH)/2
	p.fill(x, y*2, pauseW, pauseH*2, colorHud)
	p.fill(x, y*2, pauseW, 1, colorGold)
	p.fill(x, (y+pauseH)*2-1, pauseW, 1, colorGold)
	p.center(y+1, "PAUSE", colorGold)
	p.center(y+3, "[P]   Continue", colorText)
	p.center(y+4, "[Esc] Title   ", colorText)
	p.center(y+5, "[Ctrl-A] Sound", colorText)
	p.center(y+6, "[Q]   Quit    ", colorText)
}
