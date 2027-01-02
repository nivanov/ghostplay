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
	"github.com/nivanov/ghostplay/games/pong/palette"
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
	courtZ = iota
	scoreZ
	trailZ
	paddleZ
	ballZ
	logoZ
	fxZ
	hudZ
	dialogZ
)

// lightTicks is how often lights change, in frames. The ball is fast, and its light has to keep up.
const lightTicks = 1

var (
	nightColor = gp.NewColor(0, 0, 15)
	bgPx       = gp.NewPixelBg('.', gp.ColorGray18, nightColor)

	white       = hex(0xffffff)
	textColor   = hex(0xe4e8f4)
	dimColor    = hex(0x8088a8)
	lampColor   = hex(0xffd76a)
	winColor    = hex(0x6fe06a)
	lostColor   = hex(0xff3b4e)
	dialogColor = shaders.Mix(hex(0x0a0c1e), palette.C5, 0.1)
	borderColor = shaders.Mix(hex(0x141428), playerColor, 0.35)

	fireColors = []gp.Color{white, hex(0xffe08a), hex(0xff9a2e), hex(0xe0401a), hex(0x5a1410)}

	// The palette is picked at random, and some of its colors are too dark for the things on the court.
	playerColor = vivid(palette.C5)
	npcColor    = pickNPCColor()
	ballColor   = shaders.Mix(vivid(palette.C1), white, 0.25)
	lineColor   = vivid(palette.C2)
	logoColors  = []gp.Color{shaders.Mix(playerColor, white, 0.4), playerColor, npcColor}
)

// pickNPCColor returns a color of the palette that is easy to tell from the one of the player.
func pickNPCColor() gp.Color {
	player, _, _ := palette.C5.HSB()
	for _, c := range []gp.Color{palette.C3, palette.C2, palette.C4, palette.C1} {
		hue, _, _ := c.HSB()
		if d := max(hue-player, player-hue); min(d, 1-d) > 0.12 {
			return vivid(c)
		}
	}
	return vivid(palette.C3)
}

func hex(rgb int) gp.Color { return gp.ColorFromRGB(rgb) }

// vivid returns a bright and saturated version of a color.
func vivid(c gp.Color) gp.Color {
	h, s, b := c.HSB()
	return gp.ColorFromHSB(h, max(s, 0.5), max(b, 0.88))
}
