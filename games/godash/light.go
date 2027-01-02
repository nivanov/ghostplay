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
	"math"

	gp "github.com/nivanov/ghostplay"
	"github.com/nivanov/ghostplay/prefabs/particles"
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

// The light of the things in the cave. Without any light a cell still has more than 80% of its color.
var (
	ambientLight = shaders.RGB{R: 0.82, G: 0.82, B: 0.87}
	lampLight    = shaders.RGB{R: 0.52, G: 0.42, B: 0.24} // Of the player.
	fireLight    = shaders.RGB{R: 1.00, G: 0.50, B: 0.12}
	exitLight    = shaders.RGB{R: 0.12, G: 0.90, B: 0.28}
	bloodLight   = shaders.RGB{R: 1.10, G: 0.22, B: 0.14}
	flashLight   = shaders.RGB{R: 0.90, G: 0.85, B: 0.70}
)

const maxLight = 1.45

// fullEdge is the difference in brightness, out of 255, from which on an outline is as bright as it gets.
const fullEdge = 90

var outlineColor = shaders.RGB{R: 0.35, G: 0.94, B: 1.00} // Of everything in the cave during a pause.

// caveShader lights the cave of a play scene. It is dark while the game is paused, with outlines that shine.
type caveShader struct {
	scene   *playScene
	dark    float32 // From 0 to 1.
	outline float32 // From 0 to 1.
}

// Render implements [gp.Shader].
func (s *caveShader) Render(ctx gp.SceneObjectContext, _ gp.Rect, _ bool) {
	sc := s.scene
	if sc.paused || sc.isWaiting {
		s.dark = min(s.dark+0.15, 1)
	} else {
		s.dark = max(s.dark-0.15, 0)
	}
	if sc.paused {
		s.outline = min(s.outline+0.15, 1)
	} else {
		s.outline = max(s.outline-0.15, 0)
	}
	alarm := float32(0)
	if sc.isUrgent() {
		alarm = 0.55 * (0.5 + 0.5*cos(float32(sc.sprite.tick/2)*math.Pi/4)) // In the same rhythm as the time.
	}
	sc.light.shade(ctx.Canvas(), caveRect(ctx.CameraFrame()), 1-0.6*s.dark, alarm, s.outline)
}

// caveLight lights a cave: the lamp of the player, the diamonds, the flies and everything else that shines
// make what is around them brighter.
type caveLight struct {
	view *caveView
	m    shaders.LightMap
	tick int // When the light was calculated.
}

// shade changes the colors in the frame. dim is the brightness of everything, and alarm is how red the edge
// is, and outline is how bright the outlines of everything are, all from 0 to 1.
func (l *caveLight) shade(c *gp.Canvas, frame gp.Rect, dim, alarm, outline float32) {
	tick := l.view.sprite.tick
	if tick-l.tick >= lightTicks || !l.m.Area().ContainsRect(frame) {
		l.tick = tick
		// It is larger than the frame, so that it still fits when the camera has moved a bit.
		const margin = lightTicks * panStep
		l.m.Reset(gp.NewRect(frame.X-margin, frame.Y-margin, gp.MustDim(frame.Width()+2*margin, frame.Height()+2*margin)), ambientLight)
		l.addLights()
	}
	var edges *gp.Array2D[gp.Gradient]
	if outline > 0 {
		edges = c.Sobel(frame, nil) // Before the light, so that they are the same everywhere in the cave.
	}
	is8Bit := gp.Uses8BitColors()
	for x, y := range frame.Points() {
		zpx := c.ZPixel(x, y)
		if zpx.Z >= hudZ {
			continue
		}
		light := l.m.At(x, y)
		light = shaders.RGB{R: min(light.R, maxLight), G: min(light.G, maxLight), B: min(light.B, maxLight)}
		fg, bg := shaders.ToRGB(zpx.Px.Fg), shaders.BgOf(zpx.Px)
		isEdge := is8Bit && zpx.Px.Char >= '▀' && zpx.Px.Char <= '▐' // Of dirt, which has to fit to its surface.
		if zpx.Z != fxZ && zpx.Z != dustZ && !isEdge {               // Particles shine by themselves.
			fg = fg.Mul(light)
		}
		if !is8Bit { // With few colors, the light would only make spots on the surfaces.
			// Even black air is a bit brighter in the light.
			bg = bg.Mul(light).Add(shaders.RGB{R: light.R - ambientLight.R, G: light.G - ambientLight.G, B: light.B - ambientLight.B}.Scale(0.07))
		}
		if alarm > 0 {
			side := min(x-frame.X, frame.XMax()-x, 2*(y-frame.Y), 2*(frame.YMax()-y))
			if red := alarm * (1 - float32(side)/14); red > 0 {
				fg, bg = fg.Mix(shaders.RGB{R: 1, G: 0.2, B: 0.1}, red), bg.Mix(shaders.RGB{R: 0.8, G: 0.05, B: 0.02}, red)
			}
		}
		fg, bg = fg.Scale(dim), bg.Scale(dim)
		if edges != nil && !isNextToDialog(c, x, y) {
			part := outline * min(edges.Get(x-frame.X, y-frame.Y).Magnitude()/fullEdge, 1)
			fg = fg.Mix(outlineColor, part)
			if !is8Bit {
				bg = bg.Mix(outlineColor.Scale(0.45), part)
			}
		}
		c.DrawPixel(shaders.Shade(zpx.Px, fg, bg), x, y, zpx.Z)
	}
}

// isNextToDialog reports whether a dialog or the status line is next to a pixel. Its border isn't an outline
// of something in the cave.
func isNextToDialog(c *gp.Canvas, x, y int) bool {
	for nx, ny := range gp.NewRect(x-1, y-1, gp.MustDim(3, 3)).Intersect(c.Rect()).Points() {
		if c.ZPixel(nx, ny).Z >= hudZ {
			return true
		}
	}
	return false
}

// addLights adds the light of everything near the frame.
func (l *caveLight) addLights() {
	v, m := l.view, &l.m
	w, k, sp, tick := v.world, v.skin, v.sprite, float32(v.sprite.tick/lightTicks)
	gem, fly := shaders.ToRGB(k.c3).Scale(0.26), shaders.ToRGB(k.c3).Add(shaders.RGB{R: 0.3, G: 0.3, B: 0.3}).Scale(0.32)
	slimeLight, amoebaLight := shaders.ToRGB(k.slime).Scale(0.1), shaders.ToRGB(k.amoeba.Lighter(0.2)).Scale(0.16)
	area := m.Area()
	near := gp.NewRect(area.X-10, area.Y-5, gp.MustDim(area.Width()+20, area.Height()+10))
	for i, e := range w.cells {
		x, y := sp.cellPos(i)
		if e == elSpace || e == elDirt || !near.Contains(x, y) || sp.isCovered(i) {
			continue
		}
		dx, dy := sp.offset(w.moved[i])
		cx, cy := float32(x+dx)+cellW/2, float32(y+dy)+cellH/2
		flicker := 0.75 + 0.5*shaders.Noise(float32(i)*0.37, tick*0.25)
		switch {
		case e.isDiamond():
			m.Add(cx, cy, 9, gem)
		case e.isFirefly() || e.isButterfly():
			m.Add(cx, cy, 13, fly.Scale(flicker))
		case e == elAmoeba:
			m.Add(cx, cy, 8, amoebaLight.Scale(0.7+0.6*sin(tick*0.2+float32(i%mapW)*0.4)))
		case e == elSlime:
			m.Add(cx, cy, 7, slimeLight)
		case e == elMagicWall && w.magic == magicActive:
			m.Add(cx, cy, 12, shaders.ToRGB(k.c3).Scale(0.3*flicker))
		case e == elExitOpen:
			m.Add(cx, cy, 24, exitLight.Scale(0.7+0.3*sin(tick*0.5)))
		case e.isBirth():
			m.Add(cx, cy, 26, lampLight.Scale(1.4*flicker))
		case e.isExplosion():
			m.Add(cx, cy, 12, fireLight.Scale(0.3*float32(elExplosion5+1-e)/4))
		case e.isDiamondBirth():
			m.Add(cx, cy, 10, gem.Scale(1.5))
		case e == elPlayer:
			m.Add(cx, cy, 30, lampLight)
		}
	}
	v.fx.AddFlashes(m)
}

// newWaveShader returns the shader that draws the waves of fx and shakes the picture.
func newWaveShader(fx *particles.Effects) gp.Shader {
	return shaders.NewWaveShader(shaders.WaveOptions{Waves: fx.Waves(), Skip: isHUD})
}

// newIris returns the shader that closes the cave in a circle with a glowing edge. When it is closed, it stays
// closed.
func newIris() *shaders.IrisShader {
	return shaders.NewIrisShader(shaders.IrisOptions{
		BgPx: bgPx, EdgeFg: fireColors[2], EdgeBg: fireColors[3], Area: caveRect, Skip: isHUD,
	})
}

func isHUD(zpx gp.ZPixel, _, _ int) bool { return zpx.Z >= hudZ }

// lightTicks is how often lights and most animations change, in frames.
const lightTicks = 3

// chance returns true with the given probability.
func chance(p float32) bool { return gp.RandFloat(0, 1) < p }

func sin(x float32) float32  { return float32(math.Sin(float64(x))) }
func cos(x float32) float32  { return float32(math.Cos(float64(x))) }
func sqrt(x float32) float32 { return float32(math.Sqrt(float64(x))) }
func floor(x float32) int    { return int(math.Floor(float64(x))) }
