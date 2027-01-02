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

// The eight Wardens, 12x12 dots: a huge mole with a stolen bell as a helmet,
// each with a face of its own. The Hush is a shadow with all eight faces, and
// an empty bell once it is found out.

// wardenLook is what the picture of a Warden needs besides the enemy.
type wardenLook struct {
	world           int
	mouth, revealed bool
}

// The helmet, which all of them wear.
var wardenHelmet = []string{
	"    yyyy    ",
	"   yyyyyy   ",
	"  yyyyyyyy  ",
	" yYYYYYYYYy ",
}

// wardenFaces are the 5 rows below the helmet, one set for each world. '#' is
// the fur, '+' the snout, 'n' its nose, 'k' the dark, 'o' the eyes, 'x' the own feature.
var wardenFaces = [numWorlds - 1][]string{
	{ // Dimmer: heavy lids.
		" #kk####kk# ",
		"##oo####oo##",
		"############",
		"####+nn+####",
		"###++nn++###",
	},
	{ // Brine: whiskers like waves.
		" ########## ",
		"##oo####oo##",
		"x###+nn+###x",
		" x#x+nn+x#x ",
		"x###+nn+###x",
	},
	{ // Gloam: large round eyes that stand out.
		"#ooo####ooo#",
		"##oko##oko##",
		"##ooo##ooo##",
		"  ##+nn+##  ",
		"###++nn++###",
	},
	{ // Thresher: straw and a grin with teeth.
		"x#x######x#x",
		"##ok####ko##",
		"############",
		"##xkxkxkxk##",
		"###kxkxkx###",
	},
	{ // Rime: a beard of icicles.
		" #xx####xx# ",
		"##oo####oo##",
		"####+nn+####",
		"xxxx+nn+xxxx",
		"x x x  x x x",
	},
	{ // Slagg: one goggle and soot.
		" ##kkkxooxkk",
		"##oo##xxxx##",
		"############",
		"#k##+nn+##k#",
		"## ++nn++ k#",
	},
	{ // Gale: windblown fur.
		"  ##########",
		"#oo###oo##xx",
		"###########x",
		" ##+nn+##xx ",
		"##++nn++####",
	},
}

// The lower rows: the body with shut or open mouth, and the feet of two steps.
var (
	wardenShut = []string{"############", " ##kkkkkk## "}
	wardenOpen = []string{"##kkkkkkkk##", " #kxxxxxxk# "}
	wardenFeet = [2]string{" bbb    bbb ", "bbb      bbb"}
)

var (
	// The eyes of the Hush are in the colors of the eight faces, 1 to 8.
	hushArt = [2][]string{
		{
			"    ####    ",
			"  ########  ",
			" #11####22# ",
			"############",
			"#33######44#",
			"############",
			"###55##66###",
			"############",
			"#77######88#",
			"############",
			"## ##  ## ##",
			"#   #  #   #",
		},
		{
			"    ####    ",
			"  ########  ",
			" #11####22# ",
			"############",
			"#33######44#",
			"############",
			"###55##66###",
			"############",
			"#77######88#",
			"############",
			" ## #### ## ",
			" #  #  #  # ",
		},
	}
	emptyBell = []string{
		"     yy     ",
		"    y  y    ",
		"    yyyy    ",
		"   yyyyyy   ",
		"  yyyyyyyy  ",
		"  yYyyyyyy  ",
		"  yYyyyyyy  ",
		"  yYyyyyyy  ",
		" yyyyyyyyyy ",
		"yyyyyyyyyyyy",
		"kkkkkkkkkkkk",
		" kk  yy  kk ",
	}
)

// wardenColors is the fur of each Warden.
var wardenColors = [numWorlds]int{
	0xd0b8f0, 0x90e4dc, 0xc4b4ff, 0xecd078, 0xd4ecff, 0xffb070, 0xbcec8c, 0x4c4862,
}

// wardenArt returns the picture of a Warden.
func wardenArt(e *enemy, look wardenLook, ticks int) []string {
	world := min(max(look.world, 1), numWorlds)
	step := ticks / 12 % 2
	if world == numWorlds {
		if look.revealed {
			return emptyBell
		}
		art := hushArt[step]
		if look.mouth {
			art = append(append(append([]string{}, art[:9]...), "###kkkkkk###", "###kkkkkk###"), art[11])
		}
		return art
	}
	art := append(append([]string{}, wardenHelmet...), wardenFaces[world-1]...)
	body := wardenShut
	if look.mouth || e.state == stateFlipped {
		body = wardenOpen
	}
	art = append(append(art, body...), wardenFeet[step])
	switch {
	case e.state == stateFlipped:
		// Falling: the helmet flies off, and the eyes are crosses.
		art[0], art[1] = " o        o ", "  o      o  "
		art[2], art[3] = "#   yyyy   #", "##  ####  ##"
	case e.timer > 0:
		// Hit: the helmet is pushed down over the eyes.
		art = append(append([]string{"            "}, art[:4]...), art[5:]...)
	}
	return art
}

// drawWardenLook draws a Warden. x is the left edge of its box, w its width and
// feet the dot row under it.
func drawWardenLook(p *painter, e *enemy, x, feet, w, ticks int, look wardenLook) {
	world := min(max(look.world, 1), numWorlds)
	fur := hex(wardenColors[world-1])
	colors := map[rune]gp.Color{
		'#': fur, '+': gp.MixColors(fur, colorWhite, 0.55), 'k': colorDark, 'o': colorCore,
		'x': colorWhite, 'b': hex(0xc08860), 'y': colorGold, 'Y': colorCore, 'n': hex(0xff6f98),
	}
	for i := range numWorlds {
		eye := hex(wardenColors[i])
		switch {
		case i == numWorlds-1:
			eye = colorWhite // Its own face.
		case e.state == stateAsleep:
			eye = eye.Darker(0.55)
		}
		colors[rune('1'+i)] = eye
	}
	if e.timer > 0 && ticks/3%2 == 0 {
		colors['#'] = colorWhite
	}
	if e.state == stateAsleep {
		colors['o'] = fur.Darker(0.45)
	}
	art := wardenArt(e, look, ticks)
	x += floorDiv(w-len(art[0]), 2)
	// The art looks at the reader; the mirror turns its feature with it.
	// The shadow falls head first; the others have a picture for it.
	flip := e.state == stateFlipped && world == numWorlds && !look.revealed
	p.actor(x, feet-len(art), art, colors, e.dir > 0, flip)
}

// drawWarden draws the Warden of world 1, for a caller without a world.
func drawWarden(p *painter, e *enemy, x, feet, w, ticks int) {
	drawWardenLook(p, e, x, feet, w, ticks, wardenLook{world: 1})
}
