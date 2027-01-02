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
	gp "github.com/nivanov/ghostplay"
	"github.com/nivanov/ghostplay/games/snake/palette"
	"github.com/nivanov/ghostplay/prefabs/shaders"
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

// The layers of the screen. Lights and waves don't change the status line and dialogs.
const (
	floorZ = iota
	borderZ
	snakeZ
	yamZ
	logoZ
	fxZ
	hudZ
	dialogZ
)

// lightTicks is how often lights change, in frames.
const lightTicks = 2

var (
	blueBlack = gp.NewColor(0, 0, 15)
	bgPx      = gp.NewPixelBg(' ', blueBlack, blueBlack)

	white       = hex(0xffffff)
	textColor   = hex(0xe4e8f4)
	dimColor    = hex(0x8088a8)
	lampColor   = hex(0xffd76a)
	leafColor   = hex(0x6fe06a)
	tongueColor = hex(0xff3b4e)
	dialogColor = shaders.Mix(hex(0x0a0c1e), palette.C5, 0.1)
	borderColor = shaders.Mix(hex(0x141428), vivid(palette.C1), 0.35)

	fireColors = []gp.Color{white, hex(0xffe08a), hex(0xff9a2e), hex(0xe0401a), hex(0x5a1410)}

	// The palette is picked at random, and some of its colors are too dark for the things in the field.
	yamColor   = vivid(palette.C1)
	headColor  = shaders.Mix(vivid(palette.C4), white, 0.25)
	bodyColors = []gp.Color{vivid(palette.C4), vivid(palette.C3), vivid(palette.C2)}
	logoColors = []gp.Color{shaders.Mix(vivid(palette.C4), white, 0.35), vivid(palette.C1), vivid(palette.C2)}
	yelpColors = []gp.Color{vivid(palette.C1), vivid(palette.C2), vivid(palette.C4), vivid(palette.C5)}
)

func hex(rgb int) gp.Color { return gp.ColorFromRGB(rgb) }

// vivid returns a bright and saturated version of a color.
func vivid(c gp.Color) gp.Color {
	h, s, b := c.HSB()
	return gp.ColorFromHSB(h, max(s, 0.5), max(b, 0.88))
}
