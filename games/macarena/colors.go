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

// The layers of the screen. Lights and waves don't change the texts.
const (
	clubZ = iota // Also of the dancers.
	logoZ
	fxZ
	hudZ
)

// lightTicks is how often lights change, in frames.
const lightTicks = 2

var (
	nightColor = gp.NewColor(0, 0, 15)
	bgPx       = gp.NewPixelBg(' ', nightColor, nightColor)

	white     = hex(0xffffff)
	textColor = hex(0xe4e8f4)
	lampColor = hex(0xffd76a)
	skinColor = hex(0xffd9b0)
	idleColor = hex(0x8a8aac)

	wallColors = []gp.Color{hex(0x05040f), hex(0x0e0a24), hex(0x1c1038)}
	barColors  = []gp.Color{hex(0x3a1f8f), hex(0x8a2be0), hex(0xff3d9a), hex(0xffa03c)}
	tileColors = []gp.Color{hex(0xff2d78), hex(0xff8a1e), hex(0xb02cff), hex(0x2a6bff), hex(0x12c8d8)}
	logoColors = []gp.Color{hex(0xffb02e), hex(0xff5a3c), hex(0xff3d9a), hex(0xa050ff), hex(0x3c9cff)}

	// dancerColors are the colors of the clothes and the spotlights.
	dancerColors = [numDancers]gp.Color{hex(0xff4f6e), hex(0xffa22e), hex(0x5fe06a), hex(0x38c8ff), hex(0xc070ff)}
)

func hex(rgb int) gp.Color { return gp.ColorFromRGB(rgb) }

// vivid returns a bright color with a hue from 0 to 1.
func vivid(hue float32) gp.Color { return gp.ColorFromHSB(hue, 0.75, 1) }
