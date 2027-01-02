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
	"github.com/nivanov/ghostplay/prefabs/fonts"
	"github.com/nivanov/ghostplay/prefabs/shaders"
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

const cardTime = 75 // In frames. A key ends it.

// card returns a scene with the name of what comes now: the first stage of a world, a bonus stage or a boss. It
// returns nil if there is none, or if it was already shown.
func (g *game) card() gp.Scene {
	r := &g.round
	world := looks[worldOf(r.stage)]
	id := fmt.Sprintf("card-%d-%d", r.stage, r.leg)
	if id == g.carded {
		return nil
	}
	var title, sub string
	switch {
	case r.leg == legBoss:
		title, sub = bosses[world.world].name, "Get it with your bombs. Stay out of the red tiles."
	case r.leg == legBonus:
		title, sub = "Bonus stage", fmt.Sprintf("Nothing can hurt you. Get as many of the %ss as you can.", enemyType(min(r.stage/5, numTypes)))
	case r.stage%10 == 1:
		title, sub = world.name, fmt.Sprintf("World %d", world.world)
	default:
		return nil
	}
	g.carded = id
	s := &cardScene{game: g, look: world, sub: sub}
	for _, font := range []func() *gp.FIGletFont{fonts.ANSIShadow, fonts.Small} { // The first one that fits.
		if s.title = font().Render(title, white).TrimBg(); s.title.Width() <= 90 {
			break
		}
	}
	s.id = fmt.Sprintf("%s-%d", id, g.count)
	s.BaseScene = gp.NewScene(s.id, gp.Dim{}, bgPx, newQuitSprite(), &cardSprite{gp.NewCanvasSprite("card", s.draw, nil), s})
	return s
}

// cardScene shows a title for a moment.
type cardScene struct {
	*gp.BaseScene
	id    string
	game  *game
	look  *look
	title *gp.Image
	sub   string
	age   int
	isEnd bool
}

type cardSprite struct {
	*gp.CanvasSprite
	scene *cardScene
}

// Update implements [gp.SceneObject].
func (s *cardSprite) Update(ctx gp.SceneObjectContext) {
	s.CanvasSprite.Update(ctx)
	sc := s.scene
	sc.age++
	if ev, ok := ctx.KeyboardEvent(); ok {
		if ev.Key == gp.KeyCtrlA {
			sc.game.snd.toggle()
		} else {
			sc.age = max(sc.age, cardTime)
		}
	}
	if sc.age >= cardTime && !sc.isEnd {
		sc.isEnd = true
		next := sc.game.newScene()
		ctx.AddScene(next)
		ctx.DeleteAndSwitchScene(next.ID())
	}
}

func (s *cardScene) draw(ctx gp.SceneObjectContext) {
	c, k := ctx.Canvas(), s.look
	w, h := c.Width(), c.Height()
	open := min(float32(s.age)/10, float32(cardTime-s.age)/8, 1) // The band opens and closes.
	bandH := max(floor(float32(s.title.Height()+6)*open), 1)
	y0 := (h - bandH) / 2
	for y := y0; y < y0+bandH; y++ {
		for x := range w {
			n := shaders.Noise(float32(x)*0.05+float32(s.age)*0.05, float32(y)*0.2)
			bg := mix(k.floor[1], k.accent, 0.05+0.30*n*n)
			if y == y0 || y == y0+bandH-1 {
				bg = k.accent
			}
			c.DrawPixel(gp.NewPixelBg(' ', bg, shaders.ToRGB(bg).Color()), x, y, 0)
		}
	}
	if open < 1 {
		return
	}
	x0, y0 := (w-s.title.Width())/2, (h-s.title.Height()-2)/2
	for x, y := range gp.NewRect(0, 0, s.title.Dim()).Points() {
		px := s.title.Pixel(x, y)
		if px.IsXRay() || px.Char == ' ' {
			continue
		}
		color := mix(white, k.accent, float32(y)/float32(s.title.Height()))
		if shine := x + 2*y - (s.age-10)*4; shine < 0 && shine > -8 {
			color = white
		}
		c.DrawPixel(px.WithFg(color), x0+x, y0+y, 1)
	}
	c.DrawPixels(gp.StyledString(s.sub, textColor), (w-len(s.sub))/2, y0+s.title.Height()+1, 1)
}
