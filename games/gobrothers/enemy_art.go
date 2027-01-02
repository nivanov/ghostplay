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

// The pictures of the enemies, two for each kind. In the art '#' is the main
// color, '+' the second one, 'd' a dark shade of the main one, 'w' an eye with
// 'p' its pupil, 'b' boots and legs and 'g' a glow. The art looks to the left.

type enemyPicture struct {
	main, second int
	frames       [2][]string
}

var enemyPictures = [enemyKindCount]enemyPicture{
	enemyClod: {0xeab676, 0xb07c48, [2][]string{
		{"  ##  ", " ##+# ", "pw#pw#", "+#####", "bb##bb", "bb  bb"},
		{"  ##  ", " ##+# ", "pw#pw#", "#####+", " b##b ", " bb bb"},
	}},
	enemyRolySlate: {0xb4c4ee, 0x7486b4, [2][]string{
		{"  #+# ", " +#+#+", "pw+#+#", "##+#+#", " b b b"},
		{"  #+# ", " +#+#+", "pw+#+#", "##+#+#", "b b b "},
	}},
	// The amber one has a feeler.
	enemyRolyAmber: {0xffbe3c, 0xc47a1a, [2][]string{
		{"# #+# ", " ##+#+", "pw+#+#", "##+#+#", " b b b"},
		{" ##+# ", " ##+#+", "pw+#+#", "##+#+#", "b b b "},
	}},
	enemySkipSlate: {0xb4c4ee, 0x7486b4, [2][]string{
		{"  #+# ", " +#+#+", "pw+#+#", "##+#+#", "  b  b", " b  bb", "bb b  "},
		{"  #+# ", " +#+#+", "pw+#+#", "##+#+#", " b   b", " bb  b", "    bb"},
	}},
	enemySkipAmber: {0xffbe3c, 0xc47a1a, [2][]string{
		{"# #+# ", " ##+#+", "pw+#+#", "##+#+#", "  b  b", " b  bb", "bb b  "},
		{" ##+# ", " ##+#+", "pw+#+#", "##+#+#", " b   b", " bb  b", "    bb"},
	}},
	enemyBeetle: {0xc0c8d8, 0xff8a3a, [2][]string{
		{"######", "#d++d#", "pw++##", "##++##", "######", "b b  b"},
		{"######", "#d+gd#", "pwg+##", "##+g##", "######", " b  bb"},
	}},
	enemyEel: {0x86e4bc, 0xffe08a, [2][]string{
		{"gg    ", " ###  ", "pw### ", "++####", "  +## ", "  +## ", "  ##+ ", " ##+  ", "  ##+ "},
		{"gg    ", " #### ", "pw####", "   ###", "++### ", "  +## ", "  ##+ ", "  ##+ ", " ##+  "},
	}},
	enemyTinker: {0xdcb8ee, 0xffd166, [2][]string{
		{"  ##  ", " #### ", "pw+pw+", " ###  ", "  ##  ", " #### ", "++b++b", "  ##  ", " b  b "},
		{"  ##  ", " #### ", "pw+pw+", " ###  ", "  ##  ", " #### ", "++b++b", " #  # ", "bb  bb"},
	}},
	enemyMagpie: {0xeef0ff, 0x8890d8, [2][]string{
		{"    ++  ", " ## ++  ", "gpw#++##", " ###+###", "  bbbb  ", "  bbbb  "},
		{"        ", " ##     ", "gpw#####", " ##++###", "  b++b+ ", "  bbbb  "},
	}},
	enemyBurr: {0xaae464, 0x5c9a34, [2][]string{
		{"# ## #", " #### ", "#pwpw#", "##++##", " #### ", "# ## #"},
		{" #  # ", "######", " pwpw ", "##++##", "######", " #  # "},
	}},
	enemyMortar: {0xc0c4d0, 0x767e94, [2][]string{
		{"      ", " #### ", "##pp##", "#pppp#", "##pp##", "++++++"},
		{"      ", " #### ", "##gg##", "#gppg#", "##gg##", "++++++"},
	}},
	enemyKettle: {0xf4b484, 0xffe0c0, [2][]string{
		{"  +++  ", " +   + ", "+##### ", " +pw## ", "  #####", "  #### "},
		{"w +++  ", " +   + ", "+##### ", " +pw## ", "  #####", "  #### "},
	}},
	enemyJelly: {0xe2bcff, 0xfff0a0, [2][]string{
		{" #### ", "#++++#", "#pwpw#", "######", "# ## #", "#  # #"},
		{"  ##  ", " #++# ", "#pwpw#", "######", " #### ", " # # #"},
	}},
	enemyDartSlate: {0xbcd4ec, 0xeef4ff, [2][]string{
		{" ###  +", "pw###++", " ###  +"},
		{" ###   ", "pw#####", " ###  +"},
	}},
	// The amber one has a fin.
	enemyDartAmber: {0xffc050, 0xffe4a8, [2][]string{
		{"  ++   ", " ###  +", "pw###++", " ###  +"},
		{"   ++  ", " ###   ", "pw#####", " ###  +"},
	}},
	enemyEmber: {0xffaa3c, 0xffe08a, [2][]string{
		{"  +   ", "  ##  ", " #### ", "#pwpw#", "##++##", " #### "},
		{"   +  ", "  ##  ", " #### ", "#pwpw#", "#++++#", " #### "},
	}},
	// A wheel is one spark of the chain; drawWheel puts them together.
	enemyWheel: {0xffc040, 0xffe8a0, [2][]string{
		{"#+", "##"},
		{"##", "+#"},
	}},
	enemyWheelLong: {0xff9c70, 0xffe8a0, [2][]string{
		{"+#", "##"},
		{"##", "#+"},
	}},
	// The Warden is drawn by warden_art.go.
}

// The pictures of curled up Rolys and of the beetle: still, about to uncurl,
// and the two of a kicked shell.
var (
	rolyShell = [4][]string{
		{"  ##  ", " #+#+ ", "#+#+#+", "#+#+#+", " #+#+ "},
		{"  ##  ", " #+#+ ", "#+#+#+", "pw#+#+", "b b b "},
		{" ++## ", "#++##+", "##++##", " ##++ "},
		{" ##++ ", "+##++#", "++##++", " ++## "},
	}
	beetleShell = [4][]string{
		{"      ", "######", "##++##", "#++++#", "######"},
		{"######", "##++##", "#++++#", "pw####", "b b  b"},
		{"######", "#++###", "###++#", "######"},
		{"######", "###++#", "#++###", "######"},
	}
)

// eyeColor is the color of an open eye.
var eyeColor = hex(0xffffff)

// enemyColors returns the colors of the art of a kind.
func enemyColors(kind enemyKind) map[rune]gp.Color {
	pict := &enemyPictures[kind]
	main := hex(pict.main)
	m := map[rune]gp.Color{
		'#': main, '+': hex(pict.second), 'd': main.Darker(0.45),
		'w': eyeColor, 'p': colorDark, 'b': hex(0x9a6a48), 'g': colorCore,
	}
	if kind == enemyMagpie || kind == enemyKettle {
		m['g'] = colorGold
	}
	return m
}

// enemyFrame is the picture of an enemy in its state. It is nil if there is
// nothing to draw.
func enemyFrame(e *enemy, ticks int) []string {
	pict := &enemyPictures[e.kind]
	art := pict.frames[ticks/10%2]
	switch e.state {
	case stateAsleep, stateFlipped:
		return pict.frames[0]
	case stateSquashed:
		return []string{"bb  bb", "bbb bb"} // Only the boots stay.
	case stateShell, stateKicked:
		shell := &rolyShell
		if e.kind == enemyBeetle {
			shell = &beetleShell
		}
		switch {
		case e.state == stateKicked:
			return shell[2+ticks/4%2]
		case e.timer > shellCurlTicks-shellWakeTicks:
			return shell[1]
		}
		return shell[0]
	case stateGone, stateAway:
		return nil
	case stateWalking:
	}
	switch e.kind {
	case enemyTinker:
		if e.timer < 15 {
			// The arm is up for the throw.
			art = append([]string{"#   ##", "#" + art[1][1:]}, art[2:]...)
		}
	case enemyMortar:
		art = pict.frames[0]
		if e.clock < 30 {
			art = pict.frames[1]
		}
	}
	return art
}

// drawEnemy draws an enemy. x is the left edge of its box in dots, w its width
// and feet the dot row under it.
func drawEnemy(p *painter, e *enemy, x, feet, w int, ticks int) {
	switch {
	case e.state == stateGone || e.state == stateAway:
		return
	case e.kind == enemyWarden:
		drawWarden(p, e, x, feet, w, ticks)
		return
	case e.kind == enemyWheel || e.kind == enemyWheelLong:
		drawWheel(p, e, x, feet, ticks)
		return
	}
	art := enemyFrame(e, ticks)
	if e.kind == enemyEel && e.lying {
		art = lyingEel[ticks/10%2]
	}
	if art == nil {
		return
	}
	colors := enemyColors(e.kind)
	if e.state == stateAsleep {
		colors['w'], colors['p'] = colors['d'], colors['d'] // Closed eyes.
	}
	if e.state == stateSquashed {
		colors['b'] = hex(0x9a6a48)
	}
	if !(e.kind == enemyEel && e.lying) {
		x += floorDiv(w-len(art[0]), 2) // Centered on the box.
	}
	if e.state == stateShell && e.timer > shellCurlTicks-shellWakeTicks {
		x += ticks / 4 % 2 // It wiggles before it uncurls.
	}
	p.actor(x, feet-len(art), art, colors, e.dir > 0 && !e.lying, e.state == stateFlipped)
}

// lyingEel is an eel that comes out of a lying flue.
var lyingEel = [2][]string{
	{"gg       ", " ####  ++", "pw#######", "++###### ", "  ++  ## "},
	{"gg       ", " ####    ", "pw#####++", "   ######", "++##  ## "},
}

// drawWheel draws the chain of a Sparkwheel with all its sparks. x and feet are
// the left edge and the lower edge of the hub.
func drawWheel(p *painter, e *enemy, x, feet, ticks int) {
	colors := enemyColors(e.kind)
	pict := &enemyPictures[e.kind]
	for i := range e.sparkCount() {
		s := e.wheelSpark(i)
		// The difference of two rounded places is what the view does, too.
		sx, sy := x+dotOf(s.x)-dotOf(e.x), feet+dotOf(s.y)-dotOf(e.y)
		p.actor(sx, sy-2, pict.frames[(ticks/4+i)%2], colors, false, false)
	}
	// The iron hub under the chain.
	hx, hy := x+dotOf(e.x+e.w/2)-dotOf(e.x)-1, feet-dotOf(e.h/2)-1
	p.fill(hx, hy, 2, 2, colorStone)
	p.dot(hx+ticks/6%2, hy, colorWhite)
}
