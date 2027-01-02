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
	"github.com/nivanov/ghostplay/prefabs/fonts"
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

const (
	endLavaH = 6 // Rows of the lava after a loss.
	endLogoY = 1 // Row of the big title.
	stageX   = 8 // From the side of the field to the actors beside the dialog.
)

// endSprite is the picture behind the last dialog. After a win there are fireworks, a rain of yams and a
// player that jumps for joy. After a loss the lava rises, and the guards dance.
type endSprite struct {
	*gp.CanvasSprite
	fx     *effects
	won    *gp.Image
	lost   *gp.Image
	isWon  bool
	start  int // Tick when it was shown.
	lights shaders.LightMap
}

func newEndSprite(fx *effects) *endSprite {
	s := &endSprite{
		fx:   fx,
		won:  fonts.ANSIShadow().Render("YOU WIN!", yamPx.Fg).TrimBg(),
		lost: fonts.ANSIShadow().Render("GAME OVER", lostColor).TrimBg(),
	}
	s.CanvasSprite = gp.NewCanvasSprite("end", s.draw, nil)
	s.SetVisible(false)
	return s
}

func (s *endSprite) show(isWon bool) {
	s.isWon, s.start = isWon, s.fx.Tick()
	s.SetVisible(true)
}

func (s *endSprite) logo() *gp.Image {
	if s.isWon {
		return s.won
	}
	return s.lost
}

// origin returns the position of the field in the area of the effects, which is the whole screen.
func (s *endSprite) origin() (x, y int) {
	return max(0, (s.fx.area.Width()-fieldW)/2), max(0, (s.fx.area.Height()-fieldH-hudH)/2)
}

// lavaTop returns the first row of the lava, which rises at the start.
func (s *endSprite) lavaTop() int {
	return s.fx.area.Height() - min(1+(s.fx.Tick()-s.start)/8, endLavaH)
}

// animate adds the particles of a frame.
func (s *endSprite) animate() {
	fx := s.fx
	w, h := float32(fx.area.Width()), float32(fx.area.Height())
	x0, y0 := s.origin()
	logoX := x0 + (fieldW-s.logo().Width())/2
	if !s.isWon {
		for range 1 + fx.area.Width()/90 {
			fx.ember(gp.RandFloat(0, w), float32(s.lavaTop()))
		}
		if chance(0.12) {
			fx.lavaBubble(gp.RandFloat(0, w), float32(s.lavaTop()))
		}
		if chance(0.25) { // The title melts.
			fx.add(particles.Particle{
				X: float32(logoX) + gp.RandFloat(0, float32(s.lost.Width())), Y: float32(y0 + endLogoY + s.lost.Height()),
				Gravity: 0.02, Life: 40, Chars: "'│!·", Colors: playerColors[1:], Z: emberZ,
			})
		}
		return
	}
	if (fx.Tick()-s.start)%22 == 1 {
		fx.firework(gp.RandFloat(0.08, 0.92)*w, h-2)
	}
	if fx.Tick()%4 == 0 {
		fx.add(particles.Particle{
			X: gp.RandFloat(0, w), Y: 0, VY: gp.RandFloat(0.12, 0.3), Sway: 0.15, Life: int(h / 0.12), Chars: []string{"■", "*", "▪", "o"}[floor(gp.RandFloat(0, 4))],
			Colors: goldColors[1:3], Z: emberZ,
		})
	}
	if chance(0.3) {
		fx.sparkle(float32(logoX)+gp.RandFloat(0, float32(s.won.Width())), float32(y0+endLogoY)+gp.RandFloat(0, 6), goldColors[:2], fxZ)
	}
}

func (s *endSprite) draw(ctx gp.SceneObjectContext) {
	c, area, tick := ctx.Canvas(), s.fx.area, s.fx.Tick()
	if area.IsEmpty() {
		return
	}
	x0, y0 := s.origin()
	m := &s.lights
	m.Reset(area, shaders.RGB{R: 0.5, G: 0.5, B: 0.6})
	s.fx.addFlashes(m)
	logo := s.logo()
	logoX, logoY := x0+(fieldW-logo.Width())/2, y0+endLogoY
	age := tick - s.start
	left, right := x0+stageX, x0+fieldW-stageX-actorW
	if s.isWon {
		s.drawRays(c)
		drawLogo(c, logo, logoX, logoY, age, func(x, y int) gp.Color {
			hue := float32(math.Mod(float64(x)*0.012+float64(y)*0.03+float64(tick/2)*0.015, 1))
			return gp.ColorFromHSB(hue, 0.45, 1)
		})
		floorY := area.Height() - 1
		drawLedge(c, area.Width(), floorY, m)
		for i, x := range []int{left, right} {
			heapX := left + actorW + 2 // Next to the player, on the side of the dialog.
			if x == right {
				heapX = right - 12
			}
			jump := sin(float32(tick)*0.25 + float32(i)*math.Pi/2)
			a, y := runRightArt[1], floorY-actorH
			if jump > 0 {
				a, y = fallArt, y-floor(jump*2.9)
			}
			drawArt(c, a, playerLook, x, y, playerZ)
			for j := range 5 { // Heaps of yams.
				for k := range 5 - j {
					drawArt(c, yamArt, yamLook, heapX+2*k+j, floorY-actorH-j, 0)
				}
			}
		}
		return
	}

	top := s.lavaTop()
	addGlow(m, top, tick, 1.1)
	drawCave(c, m, shaders.RGB{R: 0.18, G: 0.04, B: 0.11}) // Bordeaux.
	drawLavaSea(c, area.Width(), top, area.Height(), tick)
	drawLogo(c, logo, logoX, logoY, age, func(x, y int) gp.Color {
		return hotColor(x, y, tick*2, float32(y)*0.1).Mix(shaders.RGB{R: 1, G: 0.25, B: 0.15}, 0.5).Color()
	})
	ledgeY := area.Height() - endLavaH - 2
	for i, x := range []int{left, right} {
		for dx := -4; dx < actorW+4; dx++ {
			c.DrawPixel(brickPixel(brickPx, x+dx, ledgeY), x+dx, ledgeY, 0)
		}
		beat := (tick/6 + i) % 4
		a, y := [...]art{runLeftArt[0], fallArt, runRightArt[0], fallArt}[beat], ledgeY-actorH
		if beat%2 == 1 {
			y--
		}
		drawGuard(c, a, true, x, y, guardZ)
	}
	// The soul of the player flies over the lava.
	soulX := area.Width()/2 + floor(float32(area.Width())*0.3*sin(float32(tick)*0.02))
	soulY := ledgeY + floor(1.4*sin(float32(tick)*0.11))
	drawArt(c, fallArt, soulLook(shaders.Gradient(soulColors, 0.35+0.2*sin(float32(tick/lightTicks)*0.3))), soulX, soulY, playerZ)
}

// drawRays draws rays of light that turn slowly around the dialog.
func (s *endSprite) drawRays(c *gp.Canvas) {
	area, t := s.fx.area, float32(s.fx.Tick()/lightTicks*lightTicks)
	cx, cy := float32(area.Width())/2, float32(area.Height())/2
	for x, y := range area.Points() {
		dx, dy := float32(x)+0.5-cx, (float32(y)+0.5-cy)*2
		angle := float32(math.Atan2(float64(dy), float64(dx)))
		ray := max(0, sin(angle*7+t*0.03))
		light := s.lights.At(x, y)
		bg := shaders.RGB{R: 0.22, G: 0.15, B: 0.03}.Scale(ray / (1 + sqrt(dx*dx+dy*dy)/60)).Add(shaders.RGB{R: 0.03, G: 0.03, B: 0.07})
		bg = bg.Add(shaders.RGB{R: light.R - 0.5, G: light.G - 0.5, B: light.B - 0.6}.Scale(0.25))
		c.DrawPixel(gp.NewPixelBg(' ', gp.ColorBlack, bg.Color()), x, y, 0)
	}
}

// drawCave draws the wall of a cave in the light of m, from the top left corner of the canvas.
func drawCave(c *gp.Canvas, m *shaders.LightMap, tint shaders.RGB) {
	for y := range m.Area().Height() {
		for x := range m.Area().Width() {
			dot := func(half int) gp.Color {
				return caveColor(x, 2*y+half, tint, shaders.RGB{R: 0.5, G: 0.5, B: 0.6}, m.At(x, y), 0.16).Color()
			}
			c.DrawPixel(gp.NewPixelBg('▀', dot(0), dot(1)), x, y, 0)
		}
	}
}

// lowerBlocks are the characters that fill 1 to 7 eighths of a cell from the bottom.
var lowerBlocks = []rune("▁▂▃▄▅▆▇")

// lavaWave returns the height of the waves of lava in column x, from -1.7 to 1.7. It changes by less
// than 0.272 from one column to the next.
func lavaWave(x, tick int) float32 {
	fx, t := float32(x), float32(tick/lightTicks*lightTicks)
	return sin(fx*0.11+t*0.06) + 0.7*sin(fx*0.23-t*0.045)
}

// lavaLevel returns the height of the lava sea in column x, in eighths of a row above its top. It is
// between -5 and 8. The waves are so flat that close columns differ by one eighth at most.
func lavaLevel(x, tick int) int { return floor(8*(0.2+0.46*lavaWave(x, tick)) + 0.5) }

// surfaceGlow returns the light that is added to lava with the given depth in rows. The surface is brighter.
func surfaceGlow(depth float32) shaders.RGB {
	return shaders.RGB{R: 0.15, G: 0.12, B: 0}.Scale(max(1-depth, 0))
}

// drawLavaSea draws waves of lava around the top of row top. bottom is the first row below the lava. The
// cave has to be on the canvas already, because it is visible above the waves.
func drawLavaSea(c *gp.Canvas, w, top, bottom, tick int) {
	for x := range w {
		level := lavaLevel(x, tick)
		for y := max(top-1, 0); y < bottom; y++ {
			fill := level + 8*(y-top+1) // In eighths, from the bottom of the row.
			if fill <= 0 {
				continue
			}
			depth := max(float32(fill)/8-1, 0) // Of the top of the row, in rows.
			lava := lavaPixel(x, y, tick, depth, float32(bottom-top+1))
			if fill < 8 {
				lava = gp.NewPixelBg(lowerBlocks[fill-1], lava.Fg, shaders.BgOf(c.ZPixel(x, y).Px).Color())
			}
			c.DrawPixel(lava, x, y, 0)
		}
	}
}

// drawLedge draws a floor over the whole width in the light of m.
func drawLedge(c *gp.Canvas, w, y int, m *shaders.LightMap) {
	for x := range w {
		light := m.At(x, y)
		px := floorPixel(x, y)
		c.DrawPixel(px.WithFg(shaders.ToRGB(px.Fg).Mul(light.Add(shaders.RGB{R: 0.3, G: 0.3, B: 0.2})).Color()), x, y, 0)
	}
}

const logoTime = 18 // Frames in which a column of a logo falls down.

// drawLogo draws a title whose columns fall down from the left to the right and bounce. Then a glint runs
// over it now and then. age is the number of frames since the start. The shadows of the letters are the
// characters of the font that aren't full blocks.
func drawLogo(c *gp.Canvas, img *gp.Image, x0, y0, age int, color func(x, y int) gp.Color) {
	for x, y := range gp.NewRect(0, 0, img.Dim()).Points() {
		px := img.Pixel(x, y)
		if px.IsXRay() || px.Char == ' ' {
			continue
		}
		part := min(max((float32(age)-float32(x)*0.3)/logoTime, 0), 1)
		if part == 0 {
			continue
		}
		dy := floor((1 - bounce(part)) * float32(y0+img.Height()))
		fg := color(x, y)
		if px.Char != '█' {
			fg = fg.Darker(0.55)
		}
		if pos := (age*3 - x - 2*y) % 330; pos >= 0 && pos < 7 && part == 1 {
			fg = fg.Lighter(0.8)
		}
		c.DrawPixel(gp.NewPixel(px.Char, fg), x0+x, y0+y-dy, bulletZ)
	}
}

// bounce returns the position from 0 to 1 of something that falls to 1 and bounces twice.
func bounce(t float32) float32 {
	switch {
	case t < 0.5:
		return 4 * t * t
	case t < 0.8:
		return 1 - 0.25*(1-(t-0.65)*(t-0.65)/0.0225)
	default:
		return 1 - 0.06*(1-(t-0.9)*(t-0.9)/0.01)
	}
}
