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
	"slices"
	"strings"
	"unicode"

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

// dotChar returns the character for a dot at a position. Large and small dots are in one of the halves or
// quarters of the character, so that they move in smaller steps than characters. Other characters stay.
func dotChar(ch rune, x, y float32) rune {
	isRight, isLower := x-float32(floor(x)) >= 0.5, y-float32(floor(y)) >= 0.5
	switch {
	case ch == '■' && isLower:
		return '▄'
	case ch == '■':
		return '▀'
	case ch != '▪':
		return ch
	case isRight && isLower:
		return '▗'
	case isRight:
		return '▝'
	case isLower:
		return '▖'
	default:
		return '▘'
	}
}

// label is a short text that goes up and fades out.
type label struct {
	text string // Only ASCII.
	x, y int    // Where it starts.
	age  int
}

const labelTime = gp.FPS // Frames for which a label is visible.

// effects are [particles.Effects] with labels, for a field that isn't at the corner of the screen. All positions
// of its own methods are in the area. Effects only depend on the world and never change it.
type effects struct {
	*particles.Effects
	area   gp.Rect             // Where the particles are visible. (0, 0) of a particle is its corner.
	wall   func(x, y int) bool // Whether there is a wall in the area. Can be nil.
	hides  func(x, y int) bool // Whether dots and ASCII particles are behind something in the area. Can be nil.
	labels []label             // [fieldShader] draws them.
}

func newEffects() *effects {
	fx := &effects{Effects: particles.NewEffects()}
	fx.SetWall(func(x, y int) bool { return fx.wall != nil && fx.wall(x-fx.area.X, y-fx.area.Y) })
	fx.SetGlyph(fx.glyph)
	return fx
}

// glyph returns the character of a particle at a position of the screen, or false if it can't be seen there.
func (fx *effects) glyph(ch rune, x, y float32) (rune, bool) {
	cx, cy := floor(x), floor(y)
	if !fx.area.Contains(cx, cy) {
		return 0, false
	}
	dot := dotChar(ch, x, y)
	isBehind := dot != ch || ch == '·' || ch <= unicode.MaxASCII // Lines and blocks are in front.
	return dot, !isBehind || fx.hides == nil || !fx.hides(cx-fx.area.X, cy-fx.area.Y)
}

// newWaveShader returns the shader that draws the waves and shakes the picture.
func (fx *effects) newWaveShader() gp.Shader {
	return shaders.NewWaveShader(shaders.WaveOptions{
		Waves: fx.Waves(),
		Area:  func(gp.Rect) gp.Rect { return fx.area },
		Skip:  func(zpx gp.ZPixel, _, _ int) bool { return zpx.Z >= bubbleZ },
	})
}

// clear deletes all effects.
func (fx *effects) clear() {
	fx.Clear()
	fx.labels = nil
}

// update has to be called on each frame.
func (fx *effects) update() {
	fx.Update()
	for i := range fx.labels {
		fx.labels[i].age++
	}
	fx.labels = slices.DeleteFunc(fx.labels, func(l label) bool { return l.age >= labelTime })
}

// onScreen returns a position of the area on the screen.
func (fx *effects) onScreen(x, y float32) (float32, float32) {
	return x + float32(fx.area.X), y + float32(fx.area.Y)
}

// moved returns p with its position on the screen.
func (fx *effects) moved(p particles.Particle) particles.Particle {
	p.X, p.Y = fx.onScreen(p.X, p.Y)
	if onEnd := p.OnEnd; onEnd != nil {
		p.OnEnd = func(x, y float32) { onEnd(x-float32(fx.area.X), y-float32(fx.area.Y)) }
	}
	return p
}

// add adds a particle. '■', '▪' and '·' in its characters are a large, a small and a tiny dot, see [dotChar].
func (fx *effects) add(p particles.Particle) *particles.LiveParticle { return fx.Add(fx.moved(p)) }

// burst is like [particles.Effects.Burst], but every second particle has squares instead of ASCII characters, so
// that a burst is always a mix of both.
func (fx *effects) burst(n int, speed float32, p particles.Particle) {
	p = fx.moved(p)
	mixed := [2]string{p.Chars, squares(p.Chars)}
	for i := range n {
		p.Chars = mixed[i%2]
		fx.Burst(1, speed, p)
	}
}

// squares returns chars with dots in place of the ASCII characters.
func squares(chars string) string {
	return strings.Map(func(ch rune) rune {
		switch {
		case ch > unicode.MaxASCII:
			return ch
		case strings.ContainsRune(".,'", ch):
			return '·'
		default:
			return '▪'
		}
	}, chars)
}

func (fx *effects) gather(n int, dist float32, p particles.Particle) { fx.Gather(n, dist, fx.moved(p)) }

// breakArt lets the parts of a shape fly apart.
func (fx *effects) breakArt(a art, x, y int, colors []gp.Color, speed float32) {
	for dy, row := range a.glyphs {
		for dx, ch := range []rune(row) {
			if ch == ' ' {
				continue
			}
			for range 3 {
				fx.add(particles.Particle{
					X: float32(x+dx) + 0.5, Y: float32(y+dy) + 0.5,
					VX: speed * gp.RandFloat(-2, 2), VY: speed * gp.RandFloat(-1.6, 0.3), Gravity: 0.035,
					Life: int(gp.RandFloat(20, 40)), Chars: "■■▪", Colors: colors, Z: fxZ, Wall: particles.BounceOffWall,
				})
			}
		}
	}
}

func (fx *effects) flash(x, y, radius float32, light shaders.RGB, life int) {
	x, y = fx.onScreen(x, y)
	fx.Flash(x, y, radius, light, life)
}

func (fx *effects) wave(x, y, radius float32, light shaders.RGB, push float32, life int) {
	x, y = fx.onScreen(x, y)
	fx.Wave(x, y, radius, light, push, life)
}

func (fx *effects) label(text string, x, y int) {
	fx.labels = append(fx.labels, label{text: text, x: x, y: y})
}

// addFlashes adds the light of the flashes to m. (0, 0) of m is the corner of the area.
func (fx *effects) addFlashes(m *shaders.LightMap) {
	for f := range fx.Flashes() {
		m.Add(f.X-float32(fx.area.X), f.Y-float32(fx.area.Y), f.Radius, f.Light)
	}
}

// ember adds a spark that goes up from lava and is gone after 1 to 2 seconds.
func (fx *effects) ember(x, y float32) {
	fx.add(particles.Particle{
		X: x, Y: y, VX: gp.RandFloat(-0.03, 0.03), VY: gp.RandFloat(-0.22, -0.08), Sway: gp.RandFloat(0, 0.12),
		Life: int(gp.RandFloat(30, 60)), Chars: "▪▪*+*''.", Colors: emberColors, Z: emberZ, Wall: particles.EndAtWall,
	})
}

// lavaBubble adds a bubble on the lava that grows and bursts.
func (fx *effects) lavaBubble(x, y float32) {
	fx.add(particles.Particle{
		X: x, Y: y, Life: 15, Chars: "·▪oo■", Colors: emberColors[:2], Z: emberZ,
		OnEnd: func(x, y float32) {
			fx.flash(x, y, 10, lavaLight.Scale(0.6), 8)
			fx.burst(6, 0.2, particles.Particle{
				X: x, Y: y - 0.5, VY: -0.3, Gravity: 0.03, Life: 24, Chars: "▪*+'.", Colors: emberColors, Z: emberZ, Wall: particles.EndAtWall,
			})
		},
	})
}

// sparkle adds a star that twinkles once.
func (fx *effects) sparkle(x, y float32, colors []gp.Color, z int) {
	fx.add(particles.Particle{X: x, Y: y, VY: -0.04, Life: 14, Chars: "·+*+·", Colors: colors, Z: z})
}

// firework adds a rocket that explodes after some time.
func (fx *effects) firework(x, y float32) {
	hue := gp.RandFloat(0, 1)
	c := gp.ColorFromHSB(hue, 0.8, 1)
	colors := []gp.Color{playerPx.Fg, c, c, c.Darker(0.8)}
	fx.add(particles.Particle{
		X: x, Y: y, VX: gp.RandFloat(-0.15, 0.15), VY: gp.RandFloat(-1.1, -0.8), Drag: 0.02, Life: int(gp.RandFloat(16, 26)),
		Chars: "│", Colors: []gp.Color{yamPx.Fg, lostColor}, Z: emberZ,
		OnEnd: func(x, y float32) {
			fx.flash(x, y, 36, shaders.ToRGB(c).Scale(0.9), 14)
			fx.burst(46, 0.55, particles.Particle{
				X: x, Y: y, Gravity: 0.008, Drag: 0.05, Life: 44, Chars: "■▪**+··", Colors: colors, Z: emberZ,
			})
		},
	})
}

// chance returns true with the given probability.
func chance(p float32) bool { return gp.RandFloat(0, 1) < p }

func sin(x float32) float32  { return float32(math.Sin(float64(x))) }
func cos(x float32) float32  { return float32(math.Cos(float64(x))) }
func sqrt(x float32) float32 { return float32(math.Sqrt(float64(x))) }
func floor(x float32) int    { return int(math.Floor(float64(x))) }
