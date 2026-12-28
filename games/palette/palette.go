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

// Package palette has the colors that the built-in games share. They are picked at random from a list
// of palettes each time a game starts.
package palette

import "github.com/nivanov/ghostplay"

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

// palettes is from https://designs.ai/colors.
var palettes = [][5]int{
	{0xee3423, 0xfbce59, 0x72659e, 0xa8bbce, 0x443c64},
	{0xd9b54a, 0x369231, 0x25616c, 0x52318f, 0xff56a2},
	{0x754988, 0x4c1264, 0x5fb03c, 0xebbcff, 0x8dd271},
	{0xe6f18c, 0x72b37e, 0x437975, 0x555c78, 0xffefbc},
	{0xe97a7a, 0x8b4f80, 0x8b76a5, 0xb9c0d5, 0xb59bff},
	{0xf5cd54, 0x53cef5, 0x7d53f5, 0x95def5, 0xae95f5},
	{0x8ef560, 0x7153f5, 0xf552d6, 0xa795f5, 0xf594e4},
	{0x75f5ae, 0xed53f5, 0xf5545b, 0xf094f5, 0xf5959a},
	{0xf57cb0, 0x99f553, 0x5399f5, 0xbff595, 0x95bff5},
}

var picked = ghostplay.Rand(palettes)

// The colors of the picked palette.
var (
	C1 = ghostplay.ColorFromRGB(picked[0])
	C2 = ghostplay.ColorFromRGB(picked[1])
	C3 = ghostplay.ColorFromRGB(picked[2])
	C4 = ghostplay.ColorFromRGB(picked[3])
	C5 = ghostplay.ColorFromRGB(picked[4])
)

// Colors returns C1 to C5.
func Colors() []ghostplay.Color { return []ghostplay.Color{C1, C2, C3, C4, C5} }
