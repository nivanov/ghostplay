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
	gp "github.com/nivanov/ghostplay"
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

// warpShader draws the waves of the effects, lets hot air flicker, and shakes the picture.
type warpShader struct {
	view *arenaView
	buf  []gp.PosPixel
}

// Render implements [gp.Shader].
func (s *warpShader) Render(ctx gp.SceneObjectContext, _ gp.Rect, _ bool) {
	v := s.view
	waves := v.fx.Waves()
	if !waves.IsShaking() && waves.Len() == 0 && v.fire.isOut {
		return
	}
	c, area := ctx.Canvas(), ctx.CameraFrame()
	s.buf = s.buf[:0] // All pixels are read before the first one is changed.
	for cx, cy := range area.Points() {
		zpx := c.ZPixel(cx, cy)
		if zpx.Z >= hudZ {
			continue
		}
		dx, dy, light := waves.At(cx, cy)
		dx += v.hotAir(cx, cy)
		sx, sy := cx-floor(dx+0.5), cy-floor(dy+0.5)
		if sx == cx && sy == cy && light == (shaders.RGB{}) {
			continue
		}
		px := zpx.Px
		if area.Contains(sx, sy) && c.ZPixel(sx, sy).Z < hudZ {
			if v.isFire(cx, cy) && !v.isFire(sx, sy) { // Tiles that kill always look like that.
				continue
			}
			px = c.ZPixel(sx, sy).Px
		}
		if light != (shaders.RGB{}) {
			px = shaders.Shade(px, shaders.ToRGB(px.Fg).Add(light.Scale(0.5)), shaders.BgOf(px).Add(light.Scale(0.5)))
		}
		s.buf = append(s.buf, gp.PosPixel{Px: px, X: cx, Y: cy})
	}
	for _, p := range s.buf {
		c.DrawPixel(p.Px, p.X, p.Y, c.ZPixel(p.X, p.Y).Z)
	}
}

// isFire reports whether a position is on a tile that kills.
func (v *arenaView) isFire(x, y int) bool {
	cell, ok := v.cellAt(x, y)
	return ok && v.world.isHot(cell)
}

// hotAir returns how far a character is moved by the heat below it.
func (v *arenaView) hotAir(x, y int) float32 {
	if v.fire.isOut || v.isCalm {
		return 0
	}
	x, y = x-v.sprite.x0, y-v.sprite.y0
	if h := max(v.fire.at(x, 2*y+3), v.fire.at(x, 2*y+7)); h < 0.12 || v.fire.at(x, 2*y) > maxOutside {
		return 0
	}
	return 0.9 * sin(float32(y)*1.1-float32(v.tick)*0.22)
}

// newIris returns the shader that closes the arena in a circle with a glowing edge. When it is closed, it stays
// closed.
func newIris() *shaders.IrisShader {
	return shaders.NewIrisShader(shaders.IrisOptions{
		BgPx: bgPx, EdgeFg: fireColors[2], EdgeBg: fireColors[3], Area: arenaRect, Skip: isHUD,
	})
}

func isHUD(zpx gp.ZPixel, _, _ int) bool { return zpx.Z >= hudZ }
