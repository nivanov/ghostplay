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

// Simple flat pictures of the enemies: one shape for each kind, and two
// pictures of it for the walk. In the art '#' is the main color, '+' the second
// one, 'o' the eyes and 'b' the boots. Enemies look to the left in the art.

type enemyPicture struct {
	main, second int
	frames       [2][]string
}

// pic is a picture whose second frame differs in the last line.
func pic(main, second int, step string, lines ...string) enemyPicture {
	other := append(append([]string{}, lines[:len(lines)-1]...), step)
	return enemyPicture{main, second, [2][]string{lines, other}}
}

var enemyPictures = [enemyKindCount]enemyPicture{
	enemyClod: pic(0x9a6232, 0x6b4020, "  bbbb",
		"  ##  ", " #### ", "o##o# ", "######", " #### ", "bb  bb"),
	enemyRolySlate: pic(0x5b6b8c, 0xaab6d0, " b  b ",
		"      ", "  ##+ ", " +##+#", "o+##+#", "#+##+#", "b  b b"),
	enemyRolyAmber: pic(0xd98a1f, 0xffd98a, " b  b ",
		"      ", "  ##+ ", " +##+#", "o+##+#", "#+##+#", "b  b b"),
	enemySkipSlate: pic(0x5b6b8c, 0xaab6d0, "  b  b",
		"  ##+ ", " +##+#", "o+##+#", "#+##+#", "   b b", " bb  b"),
	enemySkipAmber: pic(0xd98a1f, 0xffd98a, "  b  b",
		"  ##+ ", " +##+#", "o+##+#", "#+##+#", "   b b", " bb  b"),
	enemyBeetle: pic(0x3b4252, 0xff7b3a, " b  b ",
		"      ", "######", "o#++##", "##++##", "######", "b b  b"),
	enemyEel: pic(0x3f9f7f, 0xffe08a, "  ##  ",
		"  ++  ", " #### ", "o##o# ", "###### ", " #### ", "  ##  ", "   ## ", "  ##  ", " ##   "),
	enemyTinker: pic(0x8a5a9e, 0xffd166, " b  b ",
		" #### ", "o++o+#", " #### ", "  ##  ", " ###+ ", "#+##+#", "  ##  ", " #  # ", " b  b "),
	enemyMagpie: pic(0x22222e, 0xffffff, " +bbb+",
		"   ##  ", "o### #", " ####++", "  ++## ", " bbbbb", "  bbb "),
	enemyBurr: pic(0x6fae3f, 0x2f5f1f, "+ ## +",
		" +  + ", "+####+", " o##o ", "+####+", " #### ", " +  + "),
	enemyMortar: pic(0x585f6e, 0x303442, " #### ",
		"      ", "      ", "++++++", " #### ", " #### ", " #### "),
	enemyKettle: pic(0xc07a4a, 0xffe0c0, " ##### ",
		"  ++  ", " ####+", "o####+", "+#####", " #### ", "      "),
	enemyJelly: pic(0xc48cf0, 0xfff0a0, "# # # ",
		"  ##  ", " #++# ", "#o##o#", "######", "# ## #", " #  # "),
	enemyDartSlate: pic(0x8aa6c1, 0xdde8f5, " ##   ",
		"  ##  +", "o#####+", "######+", "  ##  +"),
	enemyDartAmber: pic(0xe8a23a, 0xffe0a0, " ##   ",
		"  ##  +", "o#####+", "######+", "  ##  +"),
	enemyEmber: pic(0xff6a1f, 0xffe08a, " #### ",
		"  #   ", "  ##  ", " #++# ", "#o++o#", "##++##", " #### "),
	enemyWheel: pic(0x8d8a99, 0xffe08a, " +##+ ",
		"  ##  ", " #++# ", "##++##", "##++##", " #++# ", "  ##  "),
	enemyWheelLong: pic(0x585f6e, 0xffb000, "+ ## +",
		"+ ## +", " #++# ", "##++##", "##++##", " #++# ", "+ ## +"),
	// The Warden is drawn by warden_art.go.
}

// eyeColor is the color of an open eye. Closed eyes have the body color.
var eyeColor = hex(0xffffff)

// drawEnemy draws an enemy. x is the left edge of its box in dots, w its width
// and feet the dot row under it.
func drawEnemy(p *painter, e *enemy, x, feet, w int, ticks int) {
	if e.kind == enemyWarden {
		drawWarden(p, e, x, feet, w, ticks)
		return
	}
	pict := &enemyPictures[e.kind]
	art := pict.frames[ticks/10%2]
	x += floorDiv(w-6, 2) // The picture is centered on the box.
	if e.kind == enemyWheel || e.kind == enemyWheelLong {
		feet += 3 - dotOf(e.h)/2 // The box is the hub: centered on it.
	}
	colors := map[rune]gp.Color{'#': hex(pict.main), '+': hex(pict.second), 'o': eyeColor, 'b': colorBoot}
	switch e.state {
	case stateAsleep:
		colors['o'] = colors['#'] // Closed eyes.
		art = pict.frames[0]
	case stateSquashed:
		p.fill(x, feet-2, 6, 1, colors['#'])
		p.sprite(x, feet-1, []string{"bb  bb"}, colors, false, false)
		return
	case stateShell, stateKicked:
		art = []string{" #++# ", "#+##+#", "#+##+#", " #### "}
		if e.state == stateShell && e.timer > shellCurlTicks-shellWakeTicks {
			x += ticks / 4 % 2 // It wiggles before it uncurls.
		}
		if e.state == stateKicked {
			art = [][]string{art, {" +##+ ", "+#++#+", "+#++#+", " ++++ "}}[ticks/4%2]
		}
	case stateWalking, stateFlipped, stateGone:
	}
	p.sprite(x, feet-len(art), art, colors, e.dir > 0, e.state == stateFlipped)
}
