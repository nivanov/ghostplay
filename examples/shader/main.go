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

// Command shader shows a lamp that can be moved over a background of dots. Its light is a custom
// shader. Run it in a terminal of at least 80x40 to see everything, and press Q to exit:
//
//	go run ./examples/shader
package main

import (
	"fmt"
	"math"
	"os"
	"time"
	"unicode"

	"github.com/nivanov/ghostplay"
	"github.com/nivanov/ghostplay/prefabs/scenes"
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

var (
	bgPx = ghostplay.NewPixelBg('.', ghostplay.ColorGray2, ghostplay.ColorGray1)

	bulbImg = ghostplay.ImageFromLines(ghostplay.ArtLines(`
		|  ___
		| /   \
		|{ -+~ }
		| \   /
		|  ]#[
		|  ]#[
	`), bulbSkin).TrimBg()

	// The lines are separate strings, because a raw string can't have a backtick.
	ctrlImg = ghostplay.ImageFromLines([]string{
		"                    UP",
		"               .----..----.",
		"               | /\\ || W  |",
		"    LEFT       `----'`----'         RIGHT",
		".----..----.                    .----..----.",
		"| <= || A  |                    | D  || => |",
		"`----'`----'       DOWN         `----'`----'",
		"               .----..----.",
		"               | \\/ || S  |",
		"               `----'`----'",
		"",
		"            [Q]      Quit",
		"            [CTRL+Q] FPS Overlay",
		"            [SPACE]  Toggle Light",
	}, ctrlSkin).TrimBg()
)

func bulbSkin(ch rune, _, _ int) ghostplay.Pixel {
	switch ch {
	case '-', '~', '+':
		return ghostplay.NewPixel(ch, ghostplay.ColorOrange1)
	case '#', '[', ']':
		return ghostplay.NewPixel(ch, ghostplay.ColorGray6)
	case '_':
		return ghostplay.NewPixel(ch, ghostplay.ColorSkyBlue1)
	}
	return ghostplay.NewPixel(ch, ghostplay.ColorWhite)
}

func ctrlSkin(ch rune, _, _ int) ghostplay.Pixel {
	switch {
	case unicode.IsLetter(ch):
		return ghostplay.NewPixel(ch, ghostplay.ColorSteelBlue1)
	case ch == '|' || ch == '.' || ch == '`' || ch == '-' || ch == '\'':
		return ghostplay.NewPixel(ch, ghostplay.ColorLime)
	}
	return ghostplay.NewPixel(ch, ghostplay.ColorDarkOrange)
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "shader:", err)
		os.Exit(1)
	}
}

func run() error {
	eng, err := ghostplay.NewEngine(ghostplay.NewGameInfo("Shaders Example"))
	if err != nil {
		return err
	}
	defer eng.Close()

	dim := ghostplay.MustDim(80, 40)
	fadeIn := shaders.NewFadeInShader(ghostplay.DurationShaderOptions{
		EntireFrame: true,
		Duration:    1500 * time.Millisecond,
		BgPx:        bgPx,
		AutoStart:   true,
	})
	return eng.StartGame(
		scenes.NewFadeShimmerLogoScene("logo", scenes.FadeShimmerLogoOptions{
			Dim:       dim,
			BgPx:      bgPx,
			Colors:    []ghostplay.Color{ghostplay.ColorSteelBlue1, ghostplay.ColorLime, ghostplay.ColorOrange1},
			NextScene: "scene",
		}),
		ghostplay.NewScene("scene", dim, bgPx,
			newBulb((dim.Width()-bulbImg.Width())/2, (dim.Height()-bulbImg.Height())/2-5),
			ghostplay.NewImageSprite(ctrlImg, ghostplay.SpriteOptions{X: (dim.Width() - ctrlImg.Width()) / 2, Y: 24}),
			ghostplay.NewOffScreenSprite("", []ghostplay.Shader{fadeIn}), // Only for the shader.
			ghostplay.NewKeySprite(
				ghostplay.SceneObjectContext.ExitGame, ghostplay.KeyLoQ, ghostplay.KeyUpQ, ghostplay.KeyCtrlC,
			),
		),
	)
}

// bulb is the lamp. The arrow keys and WASD move it, and the space key turns its light on and off.
type bulb struct {
	*ghostplay.ImageSprite
	x, y  float64 // Exact position. The sprite is at the closest character.
	light *light
}

func newBulb(x, y int) *bulb {
	l := &light{}
	return &bulb{
		ImageSprite: ghostplay.NewImageSprite(bulbImg, ghostplay.SpriteOptions{
			ID: "bulb", X: x, Y: y, Z: 1, Shaders: []ghostplay.Shader{l},
		}),
		x:     float64(x),
		y:     float64(y),
		light: l,
	}
}

// Update implements [ghostplay.SceneObject].
func (b *bulb) Update(ctx ghostplay.SceneObjectContext) {
	evt, ok := ctx.KeyboardEvent()
	if !ok {
		return
	}
	// A new key press moves the bulb by a whole character, so that there is a reaction to each one.
	// While a key is held down, the steps are smaller for a smooth movement.
	dx, dy := 1.0, 1.0
	if evt.IsRepeated() {
		dx, dy = 0.6, 0.4
	}
	switch evt.Key {
	case ghostplay.KeyLoA, ghostplay.KeyLeft:
		b.x -= dx
	case ghostplay.KeyLoD, ghostplay.KeyRight:
		b.x += dx
	case ghostplay.KeyLoW, ghostplay.KeyUp:
		b.y -= dy
	case ghostplay.KeyLoS, ghostplay.KeyDown:
		b.y += dy
	case ghostplay.KeySpace:
		b.light.on = !b.light.on
	}
	b.SetXY(int(math.Round(b.x)), int(math.Round(b.y)))
}

// light is a shader that draws a circle of light around the center of its object. It is an example
// of a custom shader. [shaders.FlashlightShader] is a ready-made one with a weaker light.
type light struct {
	on bool
}

// Render implements [ghostplay.Shader].
func (l *light) Render(ctx ghostplay.SceneObjectContext, objRect ghostplay.Rect, _ bool) {
	if !l.on {
		return
	}
	const (
		radius = 8 // In rows.

		// The height of a character divided by its width. The real value depends on the font, and a
		// terminal doesn't tell it.
		charRatio = 1.85
	)
	canv := ctx.Canvas()
	cx, cy := objRect.CenterX(), objRect.CenterY()
	area := ghostplay.NewRect(cx-radius*2, cy-radius, ghostplay.MustDim(radius*4+1, radius*2+1))
	for x, y := range area.Intersect(canv.Rect()).Points() {
		dist := float32(math.Hypot(float64(x-cx)/charRatio, float64(y-cy))) / radius
		if dist < 1 { // Closer to the center it is lighter.
			zpx := canv.ZPixel(x, y)
			canv.DrawPixel(zpx.Px.WithLighterFg(0.8*(1-dist)), x, y, zpx.Z)
		}
	}
}
