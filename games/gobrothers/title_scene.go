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

// A simple title: the name, the eight bells, the choice of a world and a quest,
// and the keys of the mode that is active.

const gameName = "GOBROTHERS"

type titleScene struct {
	*screen
	frames int
}

func newTitleScene(g *game) *titleScene {
	s := &titleScene{}
	s.screen = newScreen(g, "title", s.update, s.draw)
	return s
}

// quests is the number of quests that can be chosen.
func (g *game) quests() int {
	if g.save.Won || g.second {
		return 2
	}
	return 1
}

// reached is the highest world that can be chosen.
func (g *game) reached() int { return g.save.Worlds[g.quest-1] }

func (s *titleScene) update(ctx gp.SceneObjectContext, key gp.KeyboardKey) {
	g := s.g
	if s.age == 0 {
		g.audio.startMusic("title")
		g.world = min(max(g.world, 1), g.reached())
	}
	s.frames++
	move := func(d int) {
		if w := min(max(g.world+d, 1), g.reached()); w != g.world {
			g.world = w
			g.audio.playEvents([]event{{kind: evMenuMove}})
		}
	}
	start := false
	switch key {
	case gp.KeyLeft, gp.KeyLoA, gp.KeyUpA:
		move(-1)
	case gp.KeyRight, gp.KeyLoD, gp.KeyUpD:
		move(1)
	case gp.KeyLoT, gp.KeyUpT:
		if g.quests() == 2 {
			g.quest = 3 - g.quest
			g.world = min(g.world, g.reached())
			g.audio.playEvents([]event{{kind: evMenuMove}})
		}
	case gp.KeyEnter:
		if !s.menuKeys() {
			break
		}
		g.audio.playEvents([]event{{kind: evMenuChoose}})
		if g.c != nil {
			g.play.resume()
			switchTo(ctx, g.play.screen)
			return
		}
		start = true
	case gp.KeyLoN, gp.KeyUpN:
		start = s.menuKeys() && g.c != nil
	}
	if start && g.begin(g.quest, stage{g.world, 1}) {
		switchTo(ctx, g.play.screen)
	}
}

func (s *titleScene) draw(ctx gp.SceneObjectContext, p *painter) {
	g, th := s.g, worldThemes[0]
	drawSky(p, view{top: p.h - levelH - 4}, th)
	ground := (p.h - 4) * 2
	p.fill(0, ground, p.w, 2, th.hillNear)
	p.fill(0, ground+2, p.w, p.h*2-ground-2, th.ground)

	top := max((p.h-41)/2, 0)
	x := (p.w - bigWidth(2, gameName)) / 2
	p.big(x+1, (top+1)*2+1, 2, gameName, colorDark)
	p.big(x, (top+1)*2, 2, gameName, colorGold)

	// The eight bells: free ones are gold.
	free := g.save.Worlds[0] - 1
	if g.save.Won {
		free = numWorlds
	}
	for i := range numWorlds {
		c := colorIron
		if i < free {
			c = colorGold
		}
		p.sprite(p.w/2-40+i*10+2, (top+8)*2, []string{
			"  gg  ", " gggg ", " gggg ", " gggg ", "gggggg", "  dd  ",
		}, map[rune]gp.Color{'g': c, 'd': colorDark}, false, false)
	}

	// The panel with the choice and the keys.
	const panelW, panelH = 92, 18
	px, py := (p.w-panelW)/2, top+12
	p.fill(px, py*2, panelW, panelH*2, colorHud)
	world := fmt.Sprintf("World   < %d >", g.world)
	p.center(py+1, world, colorText)
	if g.quests() == 2 {
		name := "first"
		if g.quest == 2 {
			name = "second"
		}
		p.center(py+2, fmt.Sprintf("[T] Quest: %s", name), colorText)
	}
	enter := "[Enter] Start"
	if g.c != nil {
		enter = fmt.Sprintf("[Enter] Continue %s   [N] New game", g.c.at.id())
	}
	if s.frames/20%4 != 3 {
		p.center(py+4, enter, colorGold)
	}
	p.center(py+6, fmt.Sprintf("High score %d", g.save.HighScore), colorText)

	var lines []string
	if ctx.HasKeyReleases() {
		lines = []string{
			"[Left/Right] or [A/D] Move    [Z/K/Space] Jump, swim    [X/J] Run, spark",
			"[Down/S] Duck, enter a flue    [Up/W] Climb",
		}
	} else {
		lines = []string{
			"[Left/Right] Walk on    [Down] Stop, then duck or enter    [Up] Climb",
			"[Space/Z/K] Jump    [C] Short jump    [X] Run on and off, spark",
			"To hold keys down, use kitty, Ghostty, WezTerm or iTerm2.",
		}
	}
	lines = append(lines, "[P] Pause    [Esc] Title    [Ctrl-A] Sound    [Q] Quit")
	for i, l := range lines {
		p.center(py+8+i*2, l, colorText)
	}
	p.center(py+16, "Inspired by Super Mario Bros. (1985)", colorDim)

	drawBrother(p, p.w/2-46, ground, poseStand, true, false, 0, brotherColors(1, formBig))
	if g.quests() == 2 {
		drawBrother(p, p.w/2+40, ground, poseStand, true, true, 0, brotherColors(2, formBig))
	}
}
