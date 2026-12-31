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
	"strings"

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

const (
	barW = 10 // Of the bar for the time to the anger.

	lifeGlyph = '¤' // A small lantern.
)

// hudSprite draws the status line, always in the last 2 rows of the camera frame, and the arrows to the
// creatures outside of it.
type hudSprite struct {
	*gp.CanvasSprite
	scene *playScene
}

// hudValues is what the status line shows.
type hudValues struct {
	round               string
	score, high         int
	lives, left         int
	angerIn, angerTicks int // Ticks until the anger, and all of them.
	isAngry, isSoundOff bool
	isDigging           bool // There is no round yet, so no creatures and no time.
}

// hudPart is one value of the status line, with a label in front of it.
type hudPart struct {
	label, value string
	color        gp.Color
}

func (v hudValues) parts(accent gp.Color, frames int) []hudPart {
	filled := 0
	if v.angerTicks > 0 {
		filled = min((v.angerIn*barW+v.angerTicks-1)/v.angerTicks, barW)
	}
	bar, barColor := "["+strings.Repeat("=", filled)+strings.Repeat(" ", barW-filled)+"]", accent
	if v.isAngry {
		bar, barColor = "[ ANGRY!!! ]", angryEye
		if frames/10%2 == 0 {
			barColor = scarfColor
		}
	}
	parts := []hudPart{
		{"Round ", v.round, textColor},
		{"Score ", fmt.Sprintf("%06d", v.score), textColor},
		{"High ", fmt.Sprintf("%06d", v.high), dimColor},
		{"Lives ", strings.Repeat(string(lifeGlyph), max(v.lives, 0)), lanternColor},
	}
	if !v.isDigging {
		parts = append(parts, hudPart{"Foes ", fmt.Sprintf("oo×%d", v.left), textColor}, hudPart{"Calm ", bar, barColor})
	}
	if v.isSoundOff {
		parts = append(parts, hudPart{"", "Sound off", dimColor})
	}
	return parts
}

// layoutHud returns the parts and the space between them for a line of the given width. Labels are left out
// if there is no room for them.
func layoutHud(parts []hudPart, width int) ([]hudPart, int) {
	length := func() int {
		n := 0
		for _, p := range parts {
			n += len([]rune(p.label)) + len([]rune(p.value))
		}
		return n
	}
	for i := len(parts) - 1; i >= 0 && length()+2*(len(parts)-1) > width-2; i-- {
		parts[i].label = ""
	}
	return parts, min(max((width-2-length())/max(len(parts)-1, 1), 1), 5)
}

// Render implements [gp.SceneObject].
func (s *hudSprite) Render(ctx gp.SceneObjectContext) {
	c, sc := ctx.Canvas(), s.scene
	k := sc.round.colors
	frame := ctx.CameraFrame()
	r := hudRect(frame)
	bg := gp.ColorBlack
	for x := range r.Width() {
		c.DrawPixel(gp.NewPixelBg('─', mix(bg, k.accent, 0.4), bg), r.X+x, r.Y, hudZ)
		c.DrawPixel(gp.NewPixelBg(' ', textColor, bg), r.X+x, r.Y+1, hudZ)
	}
	parts, gap := layoutHud(sc.hudValues().parts(k.accent, sc.round.frames), r.Width())
	w := gap * (len(parts) - 1)
	for _, p := range parts {
		w += len([]rune(p.label)) + len([]rune(p.value))
	}
	x := r.X + max((r.Width()-w)/2, 0)
	for _, p := range parts {
		c.DrawPixels(gp.StyledStringBg(p.label, dimColor, bg), x, r.Y+1, hudZ)
		x += len([]rune(p.label))
		c.DrawPixels(gp.StyledStringBg(p.value, p.color, bg), x, r.Y+1, hudZ)
		x += len([]rune(p.value)) + gap
	}
	if sc.phase != phaseCard && !sc.paused {
		s.drawArrows(c, playRect(frame))
	}
	if text := sc.message(); text != "" {
		text = " " + text + " "
		c.DrawPixels(gp.StyledStringBg(text, k.accent, bg), r.X+(r.Width()-len([]rune(text)))/2, r.Y, hudZ)
	}
}

// drawArrows points at the edge of the frame to each awake creature that is outside of it.
func (s *hudSprite) drawArrows(c *gp.Canvas, view gp.Rect) {
	rs := s.scene.round
	for i := range rs.world.creatures {
		cr := &rs.world.creatures[i]
		x, y, ok := rs.creaturePos(cr)
		if !ok || cr.mood != moodAwake {
			continue
		}
		if ax, ay, ch, ok := arrowTo(view, gp.NewRect(x, y, gp.MustDim(cellW, cellH))); ok {
			c.DrawPixel(gp.NewPixelBg(ch, gp.ColorBlack, kindColors[cr.kind]), ax, ay, hudZ)
		}
	}
}

// arrowTo returns the place and the character of the arrow to a thing that is outside of the view.
func arrowTo(view, thing gp.Rect) (x, y int, ch rune, ok bool) {
	if view.Overlaps(thing) {
		return 0, 0, 0, false
	}
	cx, cy := thing.CenterX(), thing.CenterY()
	x = min(max(cx, view.X), view.XMax())
	y = min(max(cy, view.Y), view.YMax())
	dx, dy := cx-x, cy-y
	switch {
	case dx*dx > 4*dy*dy && dx < 0: // A row is about as high as two columns are wide.
		ch = '◄'
	case dx*dx > 4*dy*dy:
		ch = '►'
	case dy < 0:
		ch = '▲'
	default:
		ch = '▼'
	}
	return x, y, ch, true
}
