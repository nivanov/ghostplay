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

const popTime = 20 // Frames for which a number in the status line glows after a change.

// hudSprite draws the status line. It is always in the last 2 rows of the camera frame.
type hudSprite struct {
	*gp.CanvasSprite
	scene *playScene

	shown                       hudValues
	scorePop, livesPop, gemsPop int // Frames for which the number still glows.
	lifeGlow                    int // The same for the whole line after a new life.
}

// hudValues are the numbers that glow when they change.
type hudValues struct{ score, lives, gems int }

const lifeGlowTime = 2 * gp.FPS

// Update implements [gp.SceneObject].
func (s *hudSprite) Update(ctx gp.SceneObjectContext) {
	s.CanvasSprite.Update(ctx)
	s.scorePop, s.livesPop, s.gemsPop = max(s.scorePop-1, 0), max(s.livesPop-1, 0), max(s.gemsPop-1, 0)
	s.lifeGlow = max(s.lifeGlow-1, 0)
	now := s.scene.hudValues()
	if now.score != s.shown.score {
		s.scorePop = popTime
	}
	if now.gems != s.shown.gems {
		s.gemsPop = popTime
	}
	if now.lives != s.shown.lives {
		s.livesPop = popTime
		if now.lives > s.shown.lives {
			s.lifeGlow = lifeGlowTime
			s.scene.game.snd.play(s.scene.game.snd.life)
		}
	}
	s.shown = now
}

// hudPart is one value of the status line, with a label in front of it.
type hudPart struct {
	label, value string
	color        gp.Color
}

func (s *playScene) hudParts() []hudPart {
	w, k, h := s.world, s.skin, s.hud
	pop := func(c gp.Color, left int) gp.Color { return gp.MixColors(c, white, float32(left)/popTime) }
	seconds := s.secondsShown()
	timeColor := k.restFg
	if s.isUrgent() && s.sprite.tick/8%2 == 0 {
		timeColor = gp.ColorFromRGB(0xff4030)
	}
	mode := "Step"
	if s.game.keys.isRun {
		mode = "Run"
	}
	gems := k.needFg
	if w.isOpen {
		gems = exitColor
	}
	parts := []hudPart{
		{"<> ", fmt.Sprintf("%d/%d", w.collected, w.needed), pop(gems, h.gemsPop)},
		{"+", fmt.Sprintf("%d", w.diamondValue), k.restFg},
		{"Time ", fmt.Sprintf("%03d", seconds), timeColor},
		{"", fmt.Sprintf("%06d", s.game.round.score), pop(k.restFg, h.scorePop)},
		{"Lives ", fmt.Sprintf("%d", s.game.round.lives), pop(k.needFg, h.livesPop)},
		{"Cave ", fmt.Sprintf("%s/%d", s.label, w.level+1), k.restFg},
		{"", mode, k.restFg},
	}
	if !s.game.snd.isOn() {
		parts = append(parts, hudPart{"", "Sound off", dimColor})
	}
	return append(parts, hudPart{"", "[Space] - Menu", dimColor})
}

// Render implements [gp.SceneObject].
func (s *hudSprite) Render(ctx gp.SceneObjectContext) {
	c, sc, tick := ctx.Canvas(), s.scene, s.scene.sprite.tick/lightTicks
	r := hudRect(ctx.CameraFrame())
	glow := float32(s.lifeGlow) / lifeGlowTime
	bg := gp.MixColors(gp.ColorBlack, sc.skin.c2, 0.6*glow)
	for x := range r.Width() {
		light := 0.5 + 0.5*sin(float32(x)*0.12-float32(tick)*0.25) // It runs along the line.
		line := gp.MixColors(sc.skin.c2.Darker(0.5), sc.skin.c3, max(light*light, glow))
		c.DrawPixel(gp.NewPixelBg('-', line, bg), r.X+x, r.Y, hudZ)
		c.DrawPixel(gp.NewPixelBg(' ', line, bg), r.X+x, r.Y+1, hudZ)
	}
	parts := sc.hudParts()
	w := 0
	for _, p := range parts {
		w += len(p.label) + len(p.value)
	}
	gap := min(max((r.Width()-2-w)/(len(parts)-1), 1), 6)
	x := r.X + (r.Width()-w-gap*(len(parts)-1))/2
	for _, p := range parts {
		labelColor := readable(sc.skin.c3.Darker(0.35), gp.ColorBlack)
		if p.label == "<> " {
			labelColor = sc.skin.c3.Lighter(0.4)
		}
		c.DrawPixels(gp.StyledStringBg(p.label, labelColor, bg), x, r.Y+1, hudZ)
		x += len(p.label)
		c.DrawPixels(gp.StyledStringBg(p.value, p.color, bg), x, r.Y+1, hudZ)
		x += len(p.value) + gap
	}
	if ax, ay, text, ok := sc.exitArrow(ctx.CameraFrame()); ok && s.scene.sprite.tick/8%3 != 0 {
		c.DrawPixels(gp.StyledStringBg(text, gp.ColorBlack, exitColor), ax, ay, hudZ)
	}
	if text, color := sc.message(); text != "" {
		text = " " + text + " "
		c.DrawPixels(gp.StyledStringBg(text, color, bg), r.X+(r.Width()-len(text))/2, r.Y, hudZ)
	}
}
