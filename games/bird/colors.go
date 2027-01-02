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
	skyZ = iota
	buildingZ
	pipeZ
	groundZ
	birdZ
	logoZ
	fxZ
	hudZ
	dialogZ
)

// lightTicks is how often lights change, in frames.
const lightTicks = 1

var (
	blueBlack = hex(0x00000f)
	logoBgPx  = gp.NewPixelBg(' ', blueBlack, blueBlack)
	gameBgPx  = gp.NewPixelBg(' ', hex(0x060a1e), hex(0x060a1e))

	white       = hex(0xffffff)
	textColor   = hex(0xe8eef4)
	lampColor   = hex(0xffc24a)
	dialogColor = hex(0x0e1430)
	borderColor = hex(0x5a2a5e)
	titleColor  = hex(0xff6a7a)

	fireColors    = []gp.Color{white, hex(0xffe08a), hex(0xff9a2e), hex(0xe0401a), hex(0x5a1410)}
	featherColors = []gp.Color{white, hex(0xffe98a), hex(0xffc933), hex(0xc98a1e)}
	dustColors    = []gp.Color{hex(0xe8c890), hex(0xa87848), hex(0x5a3c28)}
	logoColors    = []gp.Color{hex(0xfff2a8), hex(0xffc933), hex(0xff7a2e), hex(0xe0405a)}
	shimmerColors = []gp.Color{hex(0xff8000), hex(0x33ff33), hex(0x66b2ff), hex(0x66ffb2), white}

	pipeColors = []gp.Color{hex(0x3fb84a), hex(0x2fae8e), hex(0x8a5cd6), hex(0xd6703a), hex(0x3f86d6), hex(0xc9485f)}

	// The grays from 3 to 7 with more blue.
	buildColors = []gp.Color{
		gp.NewColor(51, 51, 86),
		gp.NewColor(68, 68, 103),
		gp.NewColor(85, 85, 120),
		gp.NewColor(102, 102, 137),
		gp.NewColor(119, 119, 154),
	}
)

// daytime has the colors of the world at a time of the day.
type daytime struct {
	top, middle, low gp.Color // Of the sky.
	cloud            gp.Color
	disc             gp.Color // Of the moon or the sun.
	discY            float32  // Its height from 0 at the top to 1 at the ground.
	night            float32  // How much stars and windows shine, from 0 to 1.
	light            gp.Color // Everything on the ground is mixed with it a bit.
}

// pointsPerDaytime is how many points it takes until the time of the day changes. The pipes get harder at
// the same time at first.
const pointsPerDaytime = 5

// daytimes come one after the other, and then start again.
var daytimes = []daytime{
	{hex(0x050818), hex(0x10183c), hex(0x2c2c5e), hex(0x4a5484), hex(0xf4f0d8), 0.24, 1, hex(0x10143a)},
	{hex(0x1c1c4e), hex(0x6a3a72), hex(0xf08a5e), hex(0xe89a9a), hex(0xffd08a), 0.52, 0.5, hex(0x7a3a5e)},
	{hex(0x2a78c8), hex(0x5aa8e4), hex(0xb4dcf0), hex(0xffffff), hex(0xfff2a0), 0.20, 0, hex(0xb0d0f0)},
	{hex(0x3a2466), hex(0xb0446a), hex(0xff9a4a), hex(0xf0a07a), hex(0xff7a3a), 0.58, 0.6, hex(0x8a3a4a)},
}

// daytimeAt returns the colors at a time, where 0.5 is in the middle between the first two.
func daytimeAt(t float32) daytime {
	i := floor(t)
	a, b, part := daytimes[i%len(daytimes)], daytimes[(i+1)%len(daytimes)], t-float32(i)
	if part == 0 {
		return a
	}
	num := func(a, b float32) float32 { return a + (b-a)*part }
	return daytime{
		top: shaders.Mix(a.top, b.top, part), middle: shaders.Mix(a.middle, b.middle, part), low: shaders.Mix(a.low, b.low, part),
		cloud: shaders.Mix(a.cloud, b.cloud, part), disc: shaders.Mix(a.disc, b.disc, part), discY: num(a.discY, b.discY),
		night: num(a.night, b.night), light: shaders.Mix(a.light, b.light, part),
	}
}

func hex(rgb int) gp.Color { return gp.ColorFromRGB(rgb) }
