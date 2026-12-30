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

// Command canvas shows what can be drawn on a canvas: images, lines, filled shapes, circles, text and
// borders. Run it in a terminal of at least 100x40 to see everything, and press Q to exit:
//
//	go run ./examples/canvas
package main

import (
	"fmt"
	"os"
	"slices"
	"time"

	gp "github.com/nivanov/ghostplay"
	"github.com/nivanov/ghostplay/prefabs/images"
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
	c1 = gp.ColorSteelBlue1
	c2 = gp.ColorIndianRed
	c3 = gp.ColorLightSteelBlue

	colors = slices.Concat(
		gp.ColorsX11Greens, gp.ColorsX11Cyans, gp.ColorsX11Reds, gp.ColorsX11Blues,
	)

	bgPx     = gp.NewPixelBg('.', gp.ColorGray2, gp.ColorGray1)
	fillPxs  = gp.PixelSeq("~!@#$%^&*()[]:;'<>?", randColor)
	alienImg = images.Alien.TrimBg()
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "canvas:", err)
		os.Exit(1)
	}
}

func run() error {
	eng, err := gp.NewEngine(gp.NewGameInfo("Canvas Example"))
	if err != nil {
		return err
	}
	defer eng.Close()

	dim := gp.MustDim(100, 40)
	fadeIn := shaders.NewFadeInShader(gp.DurationShaderOptions{
		EntireFrame: true,
		Duration:    1500 * time.Millisecond,
		BgPx:        bgPx,
		AutoStart:   true,
	})
	return eng.StartGame(
		scenes.NewFadeShimmerLogoScene("logo", scenes.FadeShimmerLogoOptions{
			Dim:       dim,
			BgPx:      bgPx,
			Colors:    []gp.Color{c1, c2, c3},
			NextScene: "scene",
		}),
		gp.NewScene("scene", dim, bgPx,
			gp.NewCanvasSprite("", draw, nil),
			gp.NewOffScreenSprite("", []gp.Shader{fadeIn}), // Only for the shader.
			gp.NewKeySprite(
				gp.SceneObjectContext.ExitGame, gp.KeyLoQ, gp.KeyUpQ, gp.KeyCtrlC,
			),
		),
	)
}

// randColor returns the pixel for ch in a random color.
func randColor(ch rune) gp.Pixel { return gp.NewPixel(ch, gp.Rand(colors)) }

// draw draws one frame.
func draw(ctx gp.SceneObjectContext) {
	canv := ctx.Canvas()
	label := func(s string, x, y int) { canv.DrawPixels(gp.StyledString(s, c1), x, y, 0) }

	// An image.
	canv.DrawImage(alienImg, 2, 2, 0)
	label("Image", 5, alienImg.Height()+4)

	// A shape from straight lines, filled with random pixels on each frame.
	canv.DrawPolyline(
		[]gp.Int2{{X: 15, Y: 2}, {X: 25, Y: 3}, {X: 30, Y: 15}, {X: 22, Y: 17}, {X: 18, Y: 5}, {X: 15, Y: 2}},
		100, gp.SolidPixel(gp.NewPixel('*', c3)),
	)
	canv.Fill(17, 3,
		func(zpx gp.ZPixel) bool { return zpx.Px.Char == '*' },
		func(_, _ int) gp.Pixel { return gp.Rand(fillPxs) },
	)
	label("Filled shape", 18, 19)

	// The same shape from smooth ASCII art lines, filled with dark gray.
	canv.DrawArtPolyline(
		[]gp.Int2{{X: 32, Y: 2}, {X: 42, Y: 3}, {X: 47, Y: 15}, {X: 39, Y: 17}, {X: 35, Y: 5}, {X: 32, Y: 2}},
		100, gp.ArtSmooth,
		func(p gp.PosPixel) gp.Pixel { return p.Px.WithFg(c3) },
	)
	canv.Fill(35, 4,
		func(zpx gp.ZPixel) bool { return zpx.Px != bgPx },
		gp.SolidPixel(gp.NewPixel('x', gp.ColorGray3)),
	)
	label("Filled smooth shape", 34, 19)

	// A circle with smooth edges, its center and a rotating radius.
	center := gp.Int2{X: 75, Y: 12}
	circle := canv.DrawCircle(center, 10, 0, gp.DefaultCircle, gp.SolidPixel(gp.NewPixel('x', c2)))
	canv.Antialias(circle, func(px gp.Pixel) bool { return px.Char != 'x' })
	canv.DrawPixel(gp.NewPixel('X', c1), center.X, center.Y, 1)
	end := gp.VectorEnd(center, float32(ctx.Frame()%360), 9, 2, 1)
	canv.DrawArtLine(center, end, 0, gp.ArtSmooth, func(p gp.PosPixel) gp.Pixel {
		return p.Px.WithFg(gp.Rand(colors))
	})
	label("Antialias circle", 68, 24)

	// Text whose characters get new colors on each frame.
	canv.DrawPixels(gp.PixelSeq("Flickering String Example", randColor), 2, 24, 0)

	// A panel with a border and a title.
	panel := gp.RectFromPoints(gp.Int2{X: 2, Y: 26}, gp.Int2{X: 41, Y: 38})
	canv.FillRect(panel, 0, gp.SolidPixel(gp.NewPixel(' ', gp.ColorBlack)))
	canv.DrawBorder(panel, 0, gp.SimpleBorder(
		gp.NewPixel('|', c3), gp.NewPixel('-', c3), gp.NewPixel('+', c1),
	), nil)
	canv.DrawPixels(slices.Concat(
		gp.StyledString("/ ", c3), gp.StyledString("Titled Panel", c2), gp.StyledString(" /", c3),
	), 5, 26, 0)
}
