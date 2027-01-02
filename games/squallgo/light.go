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

// The view of the field, the colors of the weather and the light map.

const (
	fieldCols = fieldW
	seaRows   = 5  // Rows of the field that are the mirror.
	skyFPS    = 30 // Frames per second.
	skyStep   = 3  // Large areas change each skyStep frames, 10 times per second.

	skyTopZ = zHUD // Shaders leave this z-index and all above it alone.
)

// fieldView converts field dots to characters of the scene. x0 and y0 are the
// character of the top left of the field, w and h are the size of the scene.
type fieldView struct{ x0, y0, w, h int }

// newFieldView centers the field and the status line below it in a scene.
func newFieldView(w, h int) fieldView {
	return fieldView{(w - fieldCols) / 2, (h - fieldRows - statusRows) / 2, w, h}
}

// dot returns the position in the scene, in characters, of a point in field dots.
func (v fieldView) dot(x, y float32) (float32, float32) {
	return float32(v.x0) + x, float32(v.y0) + y/2
}

// pos is dot for a position of the world.
func (v fieldView) pos(p vec) (float32, float32) {
	return v.dot(float32(p.x)/float32(fixOne), float32(p.y)/float32(fixOne))
}

// point is pos as a skyPoint.
func (v fieldView) point(p vec) skyPoint {
	x, y := v.pos(p)
	return skyPoint{x, y}
}

// water returns the first row of the sea.
func (v fieldView) water() int { return v.y0 + fieldRows - seaRows }

// skyPoint is a position in the scene, in characters.
type skyPoint struct{ x, y float32 }

// Colors of the regions, from the spec.
type skyTheme struct{ top, horizon, cloud, sea, accent shaders.RGB }

var skyThemes = func() (all [5]skyTheme) {
	for i, p := range regionPalettes {
		all[i] = skyTheme{shaders.ToRGB(p.skyTop), shaders.ToRGB(p.skyHorizon), shaders.ToRGB(p.cloud), shaders.ToRGB(p.sea), shaders.ToRGB(p.accent)}
	}
	return all
}()

// Colors of the things that the effects are made of.
var (
	skyWhite    = shaders.ToRGB(colWhite)
	skySpark    = shaders.ToRGB(colSpark)
	skyBlue     = shaders.ToRGB(colSparkEdge)
	skyViolet   = skyHex(0x8A5CFF)
	skySkiff    = shaders.ToRGB(colSkiff)
	skyFins     = shaders.ToRGB(colFin)
	skyDrizzlet = shaders.ToRGB(creatureColors[drizzlet])
	skyGustling = shaders.ToRGB(creatureColors[gustling])
	skyMurk     = shaders.ToRGB(creatureColors[murk])
	skyHailback = shaders.ToRGB(creatureColors[hailback])
	skyCrown    = shaders.ToRGB(creatureColors[stormcrown])
	skyDanger   = colDanger // Only for things that kill. Never changed by a shader.
)

func (t skyTheme) mix(o skyTheme, f float32) skyTheme {
	return skyTheme{t.top.Mix(o.top, f), t.horizon.Mix(o.horizon, f), t.cloud.Mix(o.cloud, f),
		t.sea.Mix(o.sea, f), t.accent.Mix(o.accent, f)}
}

func skyHex(v int) shaders.RGB { return shaders.ToRGB(gp.ColorFromRGB(v)) }

// skySmooth goes from 0 at a to 1 at b, with soft ends.
func skySmooth(a, b, v float32) float32 {
	t := min(max((v-a)/(b-a), 0), 1)
	return t * t * (3 - 2*t)
}

func skySin(x float32) float32  { return float32(math.Sin(float64(x))) }
func skyCos(x float32) float32  { return float32(math.Cos(float64(x))) }
func skySqrt(x float32) float32 { return float32(math.Sqrt(float64(x))) }
func skyFloor(x float32) int    { return int(math.Floor(float64(x))) }

// skyHash returns a number from 0 to below 1 that is always the same for a position.
func skyHash(x, y int) float32 {
	n := uint32(x)*0x9e3779b1 ^ uint32(y)*0x85ebca77
	n = (n ^ n>>15) * 0x2c1b3c6d
	n = (n ^ n>>12) * 0x297a2d39
	return float32((n^n>>15)&0xffff) / 0x10000
}

// skyLight is a round light. The position is in characters and the radius in columns.
type skyLight struct {
	x, y, radius float32
	color        shaders.RGB
	strength     float32
}

// lightShader adds the lights of a stormLook to everything below skyTopZ.
type lightShader struct {
	look *stormLook
	m    []shaders.RGB // Row by row, for the whole scene.
	used []int         // Places in m that are lit.
	w, h int
	tick int // When m was calculated.
}

// build calculates the light map.
func (s *lightShader) build(w, h int, lights []skyLight) {
	if w != s.w || h != s.h {
		s.w, s.h, s.m, s.used = w, h, make([]shaders.RGB, w*h), s.used[:0]
	}
	for _, i := range s.used {
		s.m[i] = shaders.RGB{}
	}
	s.used = s.used[:0]
	for _, l := range lights {
		if l.radius <= 0 || l.strength <= 0 {
			continue
		}
		col := l.color.Scale(l.strength)
		for y := max(skyFloor(l.y-l.radius/2), 0); y <= min(skyFloor(l.y+l.radius/2), h-1); y++ {
			for x := max(skyFloor(l.x-l.radius), 0); x <= min(skyFloor(l.x+l.radius), w-1); x++ {
				dx, dy := float32(x)+0.5-l.x, (float32(y)+0.5-l.y)*2
				d := 1 - (dx*dx+dy*dy)/(l.radius*l.radius)
				if d <= 0 {
					continue
				}
				i := y*w + x
				if s.m[i] == (shaders.RGB{}) {
					s.used = append(s.used, i)
				}
				s.m[i] = s.m[i].Add(col.Scale(d * d))
			}
		}
	}
}

// Render implements [gp.Shader].
func (s *lightShader) Render(ctx gp.SceneObjectContext, _ gp.Rect, _ bool) {
	c, frame := ctx.Canvas(), ctx.CameraFrame()
	k := s.look
	if k.frame-s.tick >= skyStep || c.Width() != s.w || c.Height() != s.h {
		s.tick = k.frame
		s.build(c.Width(), c.Height(), k.gatherLights())
	}
	for _, i := range s.used {
		x, y := i%s.w, i/s.w
		if !frame.Contains(x, y) {
			continue
		}
		zpx := c.ZPixel(x, y)
		if zpx.Z >= skyTopZ {
			continue
		}
		light := s.m[i]
		light = shaders.RGB{R: min(light.R, 1), G: min(light.G, 1), B: min(light.B, 1)}
		px := zpx.Px
		if px.Char != ' ' && px.Fg != skyDanger {
			// Things take more of the light than the air behind them. Half blocks of the
			// sky are air too.
			f := float32(0.6)
			if zpx.Z <= zClouds {
				f = 0.3
			}
			px = px.WithFg(shaders.ToRGB(px.Fg).Add(light.Scale(f)).Color())
		}
		if bg, ok := px.Bg(); ok && !k.plain && bg != skyDanger {
			px = px.WithBg(shaders.ToRGB(bg).Add(light.Scale(0.3)).Color())
		}
		c.DrawPixel(px, x, y, zpx.Z)
	}
}
