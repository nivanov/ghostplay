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

	shown map[string]string // The values by their labels.
	pops  map[string]int    // Frames for which a value still glows.
	power int               // The same for a new power-up.
	last  powers
}

func newHUD(s *playScene) *hudSprite {
	return &hudSprite{
		CanvasSprite: gp.NewCanvasSprite("hud", nil, nil), scene: s,
		shown: map[string]string{}, pops: map[string]int{}, last: s.world.powers,
	}
}

// hudPart is one value of the status line, with a label in front of it.
type hudPart struct {
	key   string
	label string
	value string
	color gp.Color
}

// Update implements [gp.SceneObject].
func (s *hudSprite) Update(ctx gp.SceneObjectContext) {
	s.CanvasSprite.Update(ctx)
	s.power = max(s.power-1, 0)
	now := s.scene.world.powers
	now.Mystery = 0
	if now != s.last {
		s.power, s.last = popTime, now
	}
	for _, p := range s.scene.hudParts() {
		s.pops[p.key] = max(s.pops[p.key]-1, 0)
		if old, ok := s.shown[p.key]; ok && old != p.value && p.key != "time" {
			s.pops[p.key] = popTime
		}
		s.shown[p.key] = p.value
	}
}

// hudParts returns the values of the status line, without the power-ups.
func (s *playScene) hudParts() []hudPart {
	w, r := s.world, &s.game.round
	timeColor := textColor
	if s.isUrgent() && s.tick/8%2 == 0 {
		timeColor = alarmColor
	}
	stage := fmt.Sprint(w.stage)
	switch w.kind {
	case kindBonus:
		stage = "bonus"
	case kindBoss:
		stage = "boss"
	}
	parts := []hudPart{
		{"time", "Time ", fmt.Sprintf("%03d", w.timeLeft), timeColor},
		{"score", "", fmt.Sprintf("%07d", r.score), lampColor},
		{"lives", "Lives ", fmt.Sprint(r.lives), textColor},
		{"stage", "Stage ", stage, textColor},
	}
	if w.kind != kindBoss {
		parts = append(parts, hudPart{"enemies", "Enemies ", fmt.Sprint(w.numLiving()), textColor})
	}
	return parts
}

// powerPixels returns the power-ups as symbols in their colors.
func (s *playScene) powerPixels(bg gp.Color, glow float32) []gp.Pixel {
	w := s.world
	p := w.powers
	var pxs []gp.Pixel
	add := func(up power, text string) {
		color := mix(powerColors[up], white, 0.7*glow)
		pxs = append(pxs, gp.StyledStringBg(text, color, bg)...)
	}
	add(powerBomb, fmt.Sprintf("@%d/%d ", w.bombsLeft(), p.Bombs))
	add(powerFlame, fmt.Sprintf("<>%d", p.Flame))
	for _, o := range []struct {
		has bool
		up  power
	}{
		{p.Speed, powerSpeed}, {p.WallPass, powerWallPass}, {p.Detonator, powerDetonator}, {p.BombPass, powerBombPass},
		{p.FlamePass, powerFlamePass}, {p.Kick, powerKick}, {p.Throw, powerThrow}, {p.Mystery > 0, powerMystery},
	} {
		if o.has {
			add(o.up, " "+powerSymbols[o.up])
		}
	}
	return pxs
}

// Render implements [gp.SceneObject].
func (s *hudSprite) Render(ctx gp.SceneObjectContext) {
	c, sc := ctx.Canvas(), s.scene
	k := sc.look
	r := hudRect(ctx.CameraFrame())
	bg := gp.ColorBlack
	for x := range r.Width() {
		light := 0.5 + 0.5*sin(float32(x)*0.12-float32(sc.tick/3)*0.25) // It runs along the line.
		line := mix(k.accent.Darker(0.75), k.accent, 0.8*light*light)
		c.DrawPixel(gp.NewPixelBg('─', line, bg), r.X+x, r.Y, hudZ)
		c.DrawPixel(gp.NewPixelBg(' ', line, bg), r.X+x, r.Y+1, hudZ)
	}

	parts := sc.hudParts()
	symbols := sc.powerPixels(bg, float32(s.power)/popTime)
	var last []gp.Pixel
	if !sc.game.snd.isOn() {
		last = append(last, gp.StyledStringBg("Sound off ", dimColor, bg)...)
	}
	last = append(last, gp.StyledStringBg("[Esc] - Menu", dimColor, bg)...)
	width := func(withLabels bool) int {
		n := len(symbols) + len(last) + 2
		for _, p := range parts {
			if n += len(p.value); withLabels {
				n += len(p.label)
			}
		}
		return n
	}
	gaps := len(parts) + 1
	hasLabels := width(true)+gaps <= r.Width()
	if !hasLabels && width(false)+gaps > r.Width() { // Nothing else can be left out.
		last = last[:len(last)-len(" - Menu")]
	}
	gap := min(max((r.Width()-width(hasLabels))/gaps, 1), 4)
	x := r.X + max((r.Width()-width(hasLabels)-gap*gaps)/2, 0) + 1
	draw := func(pxs []gp.Pixel) {
		c.DrawPixels(pxs, x, r.Y+1, hudZ)
		x += len(pxs)
	}
	for _, p := range parts {
		if hasLabels {
			draw(gp.StyledStringBg(p.label, dimColor, bg))
		}
		draw(gp.StyledStringBg(p.value, mix(p.color, white, float32(s.pops[p.key])/popTime), bg))
		x += gap
	}
	draw(symbols)
	x += gap
	draw(last)

	if b := &sc.world.extras.boss; b.world > 0 {
		s.drawHealth(c, b, r)
	}
	if text, color := sc.message(); text != "" {
		text = " " + text + " "
		y := r.Y
		if sc.world.extras.boss.world > 0 {
			y-- // Above its health.
		}
		c.DrawPixels(gp.StyledStringBg(text, color, bg), r.X+(r.Width()-len(text))/2, y, hudZ)
	}
	if ax, ay, text, ok := sc.exitArrow(ctx.CameraFrame()); ok && sc.tick/8%3 != 0 {
		c.DrawPixels(gp.StyledStringBg(text, gp.ColorBlack, openColor), ax, ay, hudZ)
	}
}

// drawHealth draws the health of a boss into the line above the status line.
func (s *hudSprite) drawHealth(c *gp.Canvas, b *boss, r gp.Rect) {
	rules := b.rules()
	part := 40 / rules.health // The width of 1 health.
	barW := part * rules.health
	text := " " + rules.name + " "
	x := r.X + (r.Width()-len(text)-barW-1)/2
	c.DrawPixels(gp.StyledStringBg(text, textColor, gp.ColorBlack), x, r.Y, hudZ)
	x += len(text)
	filled := part * b.health
	for i := range barW {
		color := mix(alarmColor, lampColor, float32(i)/float32(barW))
		if b.hurt > bossHurtTicks-20 {
			color = white
		}
		ch := '█'
		if i >= filled {
			ch, color = '░', hex(0x503038)
		} else if i%part == part-1 {
			ch = '▌'
		}
		c.DrawPixel(gp.NewPixelBg(ch, color, gp.ColorBlack), x+i, r.Y, hudZ)
	}
}
