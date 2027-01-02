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

// Game over and the ending, in simple pictures.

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
		g.c.continueGame(g.exists)
		g.play.start()
		switchTo(ctx, g.play.screen)
	case gp.KeyEsc:
		g.world, g.quest = g.c.at.world, g.c.quest
		g.c = nil
		switchTo(ctx, g.title.screen)
	}
}

func (s *overScene) draw(_ gp.SceneObjectContext, p *painter) {
	g := s.g
	if g.c == nil {
		return
	}
	mid := p.h / 2
	p.big((p.w-bigWidth(2, "GAME OVER"))/2, (mid-14)*2, 2, "GAME OVER", colorDim)
	// The player sits on a silent bell.
	x, y := p.w/2-12, (mid-7)*2
	p.sprite(x, y+6, []string{
		"        iiiiiiii        ",
		"      iiiiiiiiiiii      ",
		"     iiiiiiiiiiiiii     ",
		"     iiiiiiiiiiiiii     ",
		"    iiiiiiiiiiiiiiii    ",
		"  iiiiiiiiiiiiiiiiiiii  ",
		"iiiiiiiiiiiiiiiiiiiiiiii",
		"          dddd          ",
	}, map[rune]gp.Color{'i': colorIron, 'd': colorDim}, false, false)
	drawBrother(p, p.w/2-3, y+6, poseDuck, false, false, 0, brotherColors(g.c.quest, formSmall))

	p.center(mid+3, fmt.Sprintf("Points %d", g.c.ps.points), colorText)
	p.center(mid+4, fmt.Sprintf("Level %s", g.c.at.id()), colorText)
	p.center(mid+5, fmt.Sprintf("High score %d", g.save.HighScore), colorText)
	p.center(mid+8, "[Enter] Continue    [Esc] Title", colorGold)
}

type endScene struct{ *screen }

func newEndScene(g *game) *endScene {
	s := &endScene{}
	s.screen = newScreen(g, "ending", s.update, s.draw)
	return s
}

func (s *endScene) update(ctx gp.SceneObjectContext, key gp.KeyboardKey) {
	g := s.g
	if g.c == nil || !s.menuKeys() {
		return
	}
	switch key {
	case gp.KeyEnter:
		if g.c.quest == 1 {
			// The second quest starts at once.
			g.quest = 2
			if g.begin(2, stage{1, 1}) {
				switchTo(ctx, g.play.screen)
				return
			}
		}
		fallthrough
	case gp.KeyEsc:
		g.c = nil
		switchTo(ctx, g.title.screen)
	}
}

func (s *endScene) draw(_ gp.SceneObjectContext, p *painter) {
	g := s.g
	if g.c == nil {
		return
	}
	both := g.c.quest == 2
	mid := p.h / 2
	// The tower: one world gets its bell after the other.
	const towerW = 8*8 + 4
	x, top := (p.w-towerW)/2, (mid-15)*2
	p.fill(x, top, towerW, 3, colorStone)
	p.fill(x, top, 2, 30, colorStone)
	p.fill(x+towerW-2, top, 2, 30, colorStone)
	p.fill(x, top+30, towerW, 3, colorStone)
	for i := range numWorlds {
		if s.age < i*8 {
			break
		}
		bx := x + 3 + i*8
		p.fill(bx+2, top+3, 1, 5, colorDim)
		p.sprite(bx, top+8, []string{
			"  gg  ", " gggg ", " gggg ", " gggg ", "gggggg", "  dd  ",
		}, map[rune]gp.Color{'g': worldThemes[i].accent, 'd': colorDim}, false, false)
		p.fill(bx, top+24, 6, 6, worldThemes[i].hillNear)
	}
	drawBrother(p, p.w/2-10, top+44, poseStand, true, false, 0, brotherColors(1, formBig))
	drawBrother(p, p.w/2+4, top+44, poseStand, true, true, 0, brotherColors(2, formBig))

	lines := [2]string{"Eight bells hang in the tower, and the land can hear again.", "Only the quiet of the evening is left, and that one may stay."}
	enter := "[Enter] Second quest    [Esc] Title"
	if both {
		lines = [2]string{"This time both brothers pull the same rope.", "The sound reaches every corner of the land."}
		enter = "[Enter] Title"
	}
	p.center(mid+9, lines[0], colorText)
	p.center(mid+10, lines[1], colorText)
	p.center(mid+12, fmt.Sprintf("Points %d    High score %d", g.c.ps.points, g.save.HighScore), colorDim)
	if s.menuKeys() {
		p.center(mid+15, enter, colorGold)
	}
}
