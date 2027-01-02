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
	"fmt"
	"math"

	gp "github.com/nivanov/ghostplay"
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

// Game over and the ending.

type overScene struct{ *screen }

func newOverScene(g *game) *overScene {
	s := &overScene{}
	s.screen = newScreen(g, "gameover", s.update, s.draw)
	return s
}

func (s *overScene) update(ctx gp.SceneObjectContext, key gp.KeyboardKey) {
	g := s.g
	if g.c == nil || !s.menuKeys() {
		return
	}
	switch key {
	case gp.KeyEnter:
		g.audio.playEvents([]event{{kind: evMenuChoose}}, 0)
		g.c.continueGame(g.exists)
		g.play.start()
		switchTo(ctx, g.play.screen)
	case gp.KeyEsc:
		g.world, g.quest = g.c.at.world, g.c.quest
		g.c = nil
		switchTo(ctx, g.title.screen)
	}
}

var dimWindow = hex(0x201c28)

// silentBell is the bell without a voice that the player sits on, 30 dots wide.
var silentBell = []string{
	"             iiii             ",
	"           llmmmmss           ",
	"         llmmmmmmmmss         ",
	"        lmmmmmmmmmmmss        ",
	"       llmmmmmmmmmmmmss       ",
	"       lmmmmmmmmmmmmmss       ",
	"       lmmmmmmmmmmmmmss       ",
	"      llmmmmmmmmmmmmmmss      ",
	"      lmmmmmmmmmmmmmmmss      ",
	"     llllllllllllllllllll     ",
	"    lmmmmmmmmmmmmmmmmmmmss    ",
	"  llmmmmmmmmmmmmmmmmmmmmmsss  ",
	" llllllllllllllllllllllllllll ",
	"             dddd             ",
}

// sitting is a brother who sits on the edge of something, with the feet hanging.
var sitting = []string{
	"  h h h    ",
	" hhhhhhh   ",
	" hhsssss   ",
	" hhsesse   ",
	"  sssss    ",
	" ffffff    ",
	" ffaaaas   ",
	" f aaaaas  ",
	" f aaaasss ",
	"   aaaaaaa ",
	"   aaaaabb ",
}

// sittingColors are the colors of a brother of the quest.
func sittingColors(quest int) map[rune]gp.Color {
	return brotherColors(quest, formSmall)
}

func (s *overScene) draw(_ gp.SceneObjectContext, p *painter) {
	g := s.g
	if g.c == nil {
		return
	}
	drawOverSky(p)
	top := max(p.h/2-20, 0)
	x := (p.w - bigWidth(2, "GAME OVER")) / 2
	p.big(x, (top+3)*2, 2, "GAME OVER", colorDim)

	// The bell lies on the ground, and the player sits on it.
	bx, by := (p.w-30)/2, (top+16)*2
	ground := by + len(silentBell)
	p.fill(0, ground, p.w, p.h*2-ground, hex(0x221c2c))
	p.fill(0, ground, p.w, 1, hex(0x3a3248))
	p.sprite(bx, by, silentBell, map[rune]gp.Color{
		'i': colorDim, 'l': hex(0x7d8496), 'm': colorIron, 's': hex(0x3b414e), 'd': hex(0x3b414e),
	}, false, false)
	p.sprite(bx+11, by-7, sitting, sittingColors(g.c.quest), false, false)

	y := ground/2 + 3
	p.center(y, fmt.Sprintf("Points %d", g.c.ps.points), colorText)
	p.center(y+1, fmt.Sprintf("Level %s", g.c.at.id()), colorText)
	p.center(y+2, fmt.Sprintf("High score %d", g.save.HighScore), colorText)
	if s.menuKeys() {
		p.center(y+5, "[Enter] Continue     [Esc] Title", colorGold)
	}
}

// drawOverSky is a dull sky without a color, as in the silent world.
func drawOverSky(p *painter) {
	th := worldThemes[numWorlds-1]
	for y := 0; y < p.h*2; y += 2 {
		p.fill(0, y, p.w, 2, mix(th.skyTop, th.skyLow, y*skyBands/(p.h*2), skyBands*2))
	}
}

type endScene struct{ *screen }

func newEndScene(g *game) *endScene {
	s := &endScene{}
	s.screen = newScreen(g, "ending", s.update, s.draw)
	return s
}

// The bells are hung up in time with the ending track, where each one comes in
// after two bars.
const (
	bellEvery = 144 // Frames from one bell to the next.
	hoistTime = 45  // Frames in which a bell goes up.
	allHung   = (numWorlds-1)*bellEvery + hoistTime
)

// hungAt is the frame in which bell i reaches its place.
func hungAt(i int) int { return max(i*bellEvery, hoistTime) }

func (s *endScene) update(ctx gp.SceneObjectContext, key gp.KeyboardKey) {
	g := s.g
	if g.c == nil || !s.menuKeys() {
		return
	}
	done := s.age >= allHung
	switch key {
	case gp.KeyEnter:
		if !done {
			s.age = allHung // Skips to the end of the picture.
			return
		}
		g.audio.playEvents([]event{{kind: evMenuChoose}}, 0)
		if g.c.quest == 1 {
			// The second quest starts at once.
			g.quest = 2
			g.audio.jingle("") // Before begin, which starts the jingle of the card.
			if g.begin(2, stage{1, 1}) {
				switchTo(ctx, g.play.screen)
				return
			}
		}
		fallthrough
	case gp.KeyEsc:
		g.audio.jingle("")
		g.c = nil
		switchTo(ctx, g.title.screen)
	}
}

// endingLines are the text of the ending after each quest.
var endingLines = [2][2]string{
	{"Eight bells hang in the tower, and the land can hear itself again.", "Only the hush of the evening is left, and that one may stay."},
	{"This time both brothers pull the same rope.", "The sound reaches every corner of the land."},
}

var endBell = []string{
	"    y    ",
	"   lgg   ",
	"  lgggs  ",
	"  lgggs  ",
	"  lgggs  ",
	" lgggggs ",
	"lllllllls",
	"    d    ",
}

func (s *endScene) draw(_ gp.SceneObjectContext, p *painter) {
	g := s.g
	if g.c == nil {
		return
	}
	both := g.c.quest == 2
	age := s.age
	drawNight(p, p.h*2)
	top := max((p.h-titleRows)/2, 0)

	// The tower.
	const towerW, slot = 56, 12
	x, roof := (p.w-towerW)/2, top*2+1
	base := roof + 46 // Ground of the tower.
	wood, dark := hex(0x8a6a4a), hex(0x4a3526)
	for i := range 7 {
		half := 4 + i*4
		p.fill(p.w/2-half, roof+i, 2*half, 1, hex(0xb5593a))
	}
	p.fill(x, roof+7, towerW, 2, wood)
	p.fill(x+2, roof+9, towerW-4, base-roof-9, hex(0x1c1626))
	for _, px := range []int{x + 1, x + towerW - 4} {
		p.fill(px, roof+9, 3, base-roof-9, colorStone)
		p.fill(px+2, roof+9, 1, base-roof-9, colorStone.Darker(0.3))
	}
	for _, y := range []int{roof + 20, roof + 31} {
		p.fill(x+1, y, towerW-2, 2, wood)
		p.fill(x+1, y+1, towerW-2, 1, dark)
	}
	p.fill(x-4, base, towerW+8, 2, colorStone)

	// The brothers pull while a bell goes up, and in the second quest ring
	// together in the end.
	pulls := both && age >= allHung
	for i := range numWorlds {
		if at := hungAt(i); age >= at-hoistTime && age < at {
			pulls = true
		}
	}
	bob, pose := 0, poseStand
	if pulls && age/8%2 == 0 {
		bob, pose = 2, poseSkid
	}
	rope := hex(0xc9a36a)
	if pulls { // Behind the bells.
		p.fill(p.w/2, roof+9, 1, base-roof-15+bob, rope)
		p.fill(p.w/2-4, base-6+bob, 9, 1, rope)
	}

	// The bells, from the upper floor to the lower one.
	slotPos := func(i int) (int, int) { return x + 4 + i%4*slot + 1, roof + 10 + i/4*12 }
	for i := range numWorlds {
		at := hungAt(i)
		if age < at-hoistTime {
			break
		}
		bx, by := slotPos(i)
		metal := worldThemes[i].accent
		swing := 0
		if t := age - at; t >= 0 && t < 60 {
			swing = int(math.Round(2 * math.Sin(float64(t)*0.3) * (1 - float64(t)/60)))
		}
		if both && age >= allHung { // Both ring together.
			swing = int(math.Round(2 * math.Sin(float64(age)*0.2)))
		}
		if age < at { // On its way up.
			from := base - len(endBell)
			by = from - (from-by)*(age-at+hoistTime)/hoistTime
			p.fill(bx+4, roof+9, 1, by-roof-9, rope)
		}
		p.sprite(bx+swing, by, endBell, map[rune]gp.Color{
			'y': colorDim, 'l': metal.Lighter(0.35), 'g': metal, 's': metal.Darker(0.25), 'd': colorDim,
		}, false, false)
	}

	drawBrother(p, p.w/2-10, base+bob/2, pose, true, false, 0, brotherColors(1, formBig))
	drawBrother(p, p.w/2+5, base+bob/2, pose, true, true, 0, brotherColors(2, formBig))

	land := base + 4
	drawLand(p, land, age)
	if age < allHung {
		return
	}
	y := (land+landH)/2 + 1
	text := endingLines[g.c.quest-1]
	p.center(y, text[0], colorText)
	p.center(y+1, text[1], colorText)
	p.center(y+3, fmt.Sprintf("Points %d     High score %d", g.c.ps.points, g.save.HighScore), colorDim)
	enter := "[Enter] Second quest     [Esc] Title"
	if both {
		enter = "[Enter] Title"
	}
	p.center(y+5, enter, colorGold)
}

const landH = 16 // Dots of the pictures of the worlds.

// drawLand draws a small picture of each of the eight worlds, side by side, with
// the upper edge on dot row y. A world is gray until its bell hangs, and then
// gets its light.
func drawLand(p *painter, y, age int) {
	const width, step = 10, 11
	total := numWorlds*step - 1
	// An extra column in the middle keeps both margins the same.
	odd := (p.w - total) & 1
	gray := hex(0x3a3842)
	x0 := (p.w - total - odd) / 2
	for i := range numWorlds {
		th := worldThemes[i]
		x := x0 + i*step
		if i >= numWorlds/2 {
			x += odd
		}
		// Eight steps, so that little changes from frame to frame.
		light := float32(min(max(age-hungAt(i), 0)/6, 8)) / 8
		col := func(c gp.Color) gp.Color { return gp.MixColors(gray, c, light) }
		p.fill(x, y, width, landH, gp.MixColors(colorDark, th.skyLow, 0.15+0.85*light))
		for dx := range width {
			far := 8 + int(math.Round(2*math.Sin(float64(i*7+dx)*0.45)))
			near := 5 + int(math.Round(1.5*math.Sin(float64(i*3+dx)*0.6+2)))
			p.fill(x+dx, y+landH-far, 1, far, col(th.hillFar))
			p.fill(x+dx, y+landH-near, 1, near, col(th.hillNear))
		}
		p.fill(x, y+landH-3, width, 3, col(th.ground))
		// A house with a window that lights up.
		p.fill(x+2, y+landH-7, 6, 4, col(hex(0xd8d0c0)).Darker(0.15))
		p.fill(x+1, y+landH-8, 8, 1, col(th.accent))
		p.fill(x+2, y+landH-9, 6, 1, col(th.accent))
		window := dimWindow
		if light == 1 {
			window = colorCore
		}
		p.fill(x+4, y+landH-6, 2, 2, window)
	}
}
