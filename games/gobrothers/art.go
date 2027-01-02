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

// Simple flat pictures of the player, the items, the shots and the lifts.

// brotherColors returns the colors of Pip in the first quest and of Tam in the
// second one.
func brotherColors(quest int, f form) map[rune]gp.Color {
	hair, scarf, apron := hex(0x5b3a29), hex(0xe4572e), hex(0xf3e3c3)
	if quest == 2 {
		hair, scarf, apron = hex(0xb5651d), hex(0x2ec4b6), hex(0xd9c7a7)
	}
	if f == formTinder {
		apron = colorGlow
	}
	return map[rune]gp.Color{'h': hair, 's': colorSkin, 'e': colorDark, 'f': scarf, 'a': apron, 'b': colorBoot}
}

// playerPose is what the brother is doing.
type playerPose uint8

const (
	poseStand playerPose = iota
	poseRun
	poseJump
	poseSkid
	poseDuck
	poseLost
)

var (
	smallHead = []string{" hhhh ", "hhssse", " ffff "}
	smallBody = map[playerPose][]string{
		poseStand: {"ffaaa ", " aaaa ", " b  b "},
		poseRun:   {"ffaaas", " aaaa ", "b    b"},
		poseJump:  {"fsaaas", " aaaab", "b     "},
		poseSkid:  {" aaaff", " aaaa ", "  bb b"},
		poseDuck:  {"ffaaa ", " aaaa ", " bbbb "},
		poseLost:  {"saaaas", " aaaa ", "b    b"},
	}
	bigHead  = []string{"  hh  ", " hhhh ", "hhssse", "hhsss ", "  ss  ", " ffff "}
	bigChest = []string{"ffaaa ", "f aaas", "  aaas", "  aaaa"}
	bigLegs  = map[playerPose][]string{
		poseStand: {"  bb  ", " b  b "},
		poseRun:   {" b  b ", "b    b"},
		poseJump:  {" b  bb", "bb    "},
		poseSkid:  {"   b b", "   b b"},
		poseLost:  {"b    b", "b    b"},
		poseDuck:  {"  bb  ", " b  b "},
	}
)

// drawBrother draws a brother with the feet on dot row feet. x is the left
// edge of the picture, which is 6 dots wide, and big says if it is 12 or 6
// dots high. step chooses the picture of a run.
func drawBrother(p *painter, x, feet int, pose playerPose, big, left bool, step int, colors map[rune]gp.Color) {
	if pose == poseRun && step%2 == 1 {
		pose = poseStand
	}
	var art []string
	if big && pose != poseDuck {
		art = append(append(append(art, bigHead...), bigChest...), bigLegs[pose]...)
	} else {
		art = append(append(art, smallHead...), smallBody[pose]...)
	}
	p.sprite(x, feet-len(art), art, colors, left, false)
}

// drawItem draws a thing to collect with the feet on dot row feet.
func drawItem(p *painter, kind itemKind, x, feet, ticks int) {
	var art []string
	var colors map[rune]gp.Color
	switch kind {
	case itemLoaf:
		art = []string{"      ", " cccc ", "cdccdc", "cccccc", "bbbbbb", " bbbb "}
		colors = map[rune]gp.Color{'c': hex(0xe0a458), 'd': hex(0xffe0a8), 'b': hex(0x9c5f28)}
	case itemTinder:
		art = []string{"  ff  ", " ffff ", "  yy  ", " jjjj ", " jjjj ", " jjjj "}
		colors = map[rune]gp.Color{'f': hex(0xff5a1f), 'y': colorCore, 'j': hex(0x5a8fa8)}
	case itemComet:
		art = []string{"  w   ", " www  ", "wwwww ", " www t", "  w tt", "   ttt"}
		colors = map[rune]gp.Color{'w': colorWhite, 't': colorGold}
		if ticks/4%2 == 1 {
			colors['w'] = colorCore
		}
	case itemHeart:
		art = []string{" r  r ", "rrrrrr", "rrrrrr", " rrrr ", "rrrrrr", "  dd  "}
		colors = map[rune]gp.Color{'r': hex(0xff3b6b), 'd': colorGold}
	case itemGone:
		return
	}
	p.sprite(x, feet-len(art), art, colors, false, false)
}

// drawShot draws a spark, a spanner or a ring of silence. x and y are the upper
// left dot of its box, which is w by h dots.
func drawShot(p *painter, kind shotKind, x, y, w, h, ticks int) {
	switch kind {
	case shotSpark:
		p.fill(x, y, max(w, 2), max(h, 2), colorGlow)
		p.dot(x+ticks/4%2, y+ticks/8%2, colorWhite)
	case shotSpanner:
		p.fill(x, y+h/2, max(w, 3), 1, colorStone)
		p.dot(x+ticks/6%3, y+ticks/6%2, colorWhite)
	case shotRing:
		p.fill(x, y, w, 1, colorWhite)
		p.fill(x, y+h-1, w, 1, colorWhite)
		p.fill(x, y, 1, h, colorDim)
		p.fill(x+w-1, y, 1, h, colorDim)
	case shotGone:
	}
}

// drawLift draws a platform that is w dots wide with its upper edge on row y.
func drawLift(p *painter, x, y, w int, th theme) {
	h := max(dotOf(liftHeight), 2)
	p.fill(x, y, w, h, th.accent.Darker(0.15))
	p.fill(x, y, w, 1, th.accent.Lighter(0.3))
	for i := 1; i < w; i += tileCols {
		p.dot(x+i, y+1, colorDark)
	}
}
