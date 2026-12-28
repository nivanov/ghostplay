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
// Command camera shows a camera that follows a UFO over a scene that is wider than the screen,
// with a parallax background. Run it in a terminal of at least 100x40, fly with the left and
// right arrow keys or A and D, and press Q to exit:
//
//	go run ./examples/camera
package main

import (
	"fmt"
	"math"
	"os"
	"slices"
	"time"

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

const (
	bgW = 200
	bgH = 40
)

var (
	bgPx = ghostplay.NewPixelBg(' ', ghostplay.ColorBlack, ghostplay.ColorGray1)

	brickArt = `
		|^^"^^
		|___[_
		|_[___
`
	palmArt = `
		|    __ _.--..--._ _
		| .-' _/   _/\_   \_'-.
		||__ /   _/x@@z\_   \__|
		|   |___/\_x@@z  \___|
		|          x@@z
		|          x@@z
		|           x@@z
		|            x@@z
		|             x@@z
`
	ufoLines = []string{
		"    .-\"\"`\"\"-.",
		" _/`oOoOoOoOo`\\_",
		"'.-=-=-=-=-=-=-.'",
		"  `-=.=-.-=.=-'",
		"     ^  ^  ^",
	}
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "camera:", err)
		os.Exit(1)
	}
}

func run() error {
	eng, err := ghostplay.NewEngine(ghostplay.NewGameInfo("Camera Example"))
	if err != nil {
		return err
	}
	defer eng.Close()

	fadeIn := shaders.NewFadeInShader(ghostplay.DurationShaderOptions{
		EntireFrame: true,
		Duration:    500 * time.Millisecond,
		BgPx:        bgPx,
		AutoStart:   true,
	})
	fadeOut := ghostplay.NewFadeOutShader(ghostplay.DurationShaderOptions{
		EntireFrame: true,
		Duration:    300 * time.Millisecond,
		BgPx:        bgPx,
		OnFinish:    ghostplay.SceneObjectContext.ExitGame,
	})

	brickImg := ghostplay.ImageFromLines(ghostplay.ArtLines(brickArt), brickSkin)
	bricks := ghostplay.NewCanvas(ghostplay.MustDim(bgW, brickImg.Height()), bgPx)
	for i := range bgW / brickImg.Width() {
		bricks.DrawImage(brickImg, i*brickImg.Width(), 0, 2)
	}
	groundY := bgH - brickImg.Height()

	ufoImg := ghostplay.ImageFromLines(ufoLines, ufoSkin).TrimBg()
	objs := []ghostplay.SceneObject{
		&background{
			ImageSprite: ghostplay.NewImageSprite(mountains(), ghostplay.SpriteOptions{
				ID:      "bg",
				Shaders: []ghostplay.Shader{fadeIn, fadeOut},
			}),
		},
		ghostplay.NewImageSprite(bricks.Capture(bricks.Rect()), ghostplay.SpriteOptions{ID: "bricks", Y: groundY, Z: 2}),
		&ufo{
			ImageSprite: ghostplay.NewImageSprite(ufoImg, ghostplay.SpriteOptions{
				ID: "ufo",
				Y:  groundY - ufoImg.Height(),
				Z:  4,
			}),
		},
		ghostplay.NewKeySprite(
			func(ghostplay.SceneObjectContext) { fadeOut.Start() }, ghostplay.KeyLoQ, ghostplay.KeyUpQ,
		),
		ghostplay.NewKeySprite(ghostplay.SceneObjectContext.ExitGame, ghostplay.KeyCtrlC),
	}
	palmImg := ghostplay.ImageFromLines(ghostplay.ArtLines(palmArt), palmSkin).TrimBg()
	for i := range 6 {
		objs = append(objs, ghostplay.NewImageSprite(palmImg, ghostplay.SpriteOptions{
			ID: fmt.Sprintf("palm%d", i),
			X:  ghostplay.RandInt(10, bgW-10),
			Y:  groundY - palmImg.Height(),
			Z:  3,
		}))
	}

	sc := ghostplay.NewScene("scene", ghostplay.MustDim(bgW, bgH), bgPx, objs...)
	cam := sc.Camera()
	cam.SetFocusTrackID("ufo")
	cam.SetFocusFrameInsets(ghostplay.NewInsets(10, 0))

	return eng.StartGame(
		scenes.NewFadeShimmerLogoScene("logo", scenes.FadeShimmerLogoOptions{
			Dim:  ghostplay.MustDim(bgW/2, bgH),
			BgPx: bgPx,
			Colors: []ghostplay.Color{
				ghostplay.ColorOrange1, ghostplay.ColorSkyBlue1, ghostplay.ColorCyan1,
				ghostplay.ColorDarkOrange3, ghostplay.ColorGreenYellow,
			},
			NextScene: "scene",
		}),
		sc,
	)
}

// mountains paints the starry sky and the mountains. Both are random.
func mountains() *ghostplay.Image {
	canv := ghostplay.NewCanvas(ghostplay.MustDim(bgW, bgH), bgPx)

	starColors := slices.Concat(
		ghostplay.ColorsX11Cyans, ghostplay.ColorsX11Oranges, ghostplay.ColorsX11Reds, ghostplay.ColorsX11Whites,
	)
	canv.FillRect(canv.Rect(), -1, func(_, y int) ghostplay.Pixel {
		if y >= 7 || ghostplay.RandFloat(0, 1) >= 0.02 {
			return ghostplay.XRayPixel
		}
		ch := '*'
		if ghostplay.CoinFlip() {
			ch = '+'
		}
		return ghostplay.NewPixel(ch, ghostplay.Rand(starColors))
	})

	pts := []ghostplay.Int2{{X: 0, Y: 39}}
	for i, x := 0, 0; x < bgW-20; i++ {
		x += ghostplay.RandInt(10, 20)
		y := ghostplay.RandInt(25, 38)
		if i%2 == 0 {
			y = ghostplay.RandInt(5, 20)
		}
		pts = append(pts, ghostplay.Int2{X: x, Y: y})
	}
	pts = append(pts, ghostplay.Int2{X: bgW - 1, Y: 39}, ghostplay.Int2{X: 0, Y: 39})

	// The outline has white peaks. Tag 1 marks it for the fill below.
	canv.DrawArtPolyline(pts, 0, ghostplay.ArtSmooth, func(p ghostplay.PosPixel) ghostplay.Pixel {
		return p.Px.WithFg(ghostplay.ColorGray1.Lighter(1 - float32(p.Y)/40)).WithTag(1)
	})
	canv.Fill(11, 37,
		func(zpx ghostplay.ZPixel) bool { return zpx.Px.Tag == 1 },
		func(_, y int) ghostplay.Pixel {
			switch {
			case y < 5:
				return ghostplay.NewPixel('X', ghostplay.ColorWhite)
			case y < 20:
				return ghostplay.NewPixel('X', ghostplay.ColorGray1.Lighter(1-float32(y-5)/15))
			}
			return ghostplay.NewPixel(' ', ghostplay.ColorBlack)
		},
	)
	return canv.Capture(canv.Rect())
}

// background is the sky with the mountains. It moves with the camera, but slower than the rest of
// the scene, which is a parallax effect.
type background struct {
	*ghostplay.ImageSprite
	x     float32
	frame ghostplay.Rect // Camera frame of the last render.
}

func (b *background) Render(ctx ghostplay.SceneObjectContext) {
	frame := ctx.CameraFrame()
	if b.frame.Width() == frame.Width() {
		switch {
		case frame.X > b.frame.X:
			b.x += 0.7
		case frame.X < b.frame.X:
			b.x -= 0.7
		}
		b.SetX(round(b.x))
	}
	b.frame = frame
	b.ImageSprite.Render(ctx)
}

// ufo is the sprite that the user flies and the camera follows.
type ufo struct {
	*ghostplay.ImageSprite
	x float32
}

func (u *ufo) Update(ctx ghostplay.SceneObjectContext) {
	u.ImageSprite.Update(ctx)
	e, ok := ctx.KeyboardEvent()
	if !ok {
		return
	}
	// A new key press moves a whole character, so that the first press is not lost. A repeated
	// one moves less, which is smoother.
	step := float32(1)
	if e.IsRepeated() {
		step = 0.8
	}
	switch e.Key {
	case ghostplay.KeyLoA, ghostplay.KeyLeft:
		u.x -= step
	case ghostplay.KeyLoD, ghostplay.KeyRight:
		u.x += step
	}
	u.SetX(round(u.x))
}

func round(f float32) int { return int(math.Floor(float64(f) + 0.5)) }

func brickSkin(ch rune, _, _ int) ghostplay.Pixel {
	switch ch {
	case '^':
		return ghostplay.NewPixelBg('^', ghostplay.ColorDarkGreen, ghostplay.ColorGreenYellow)
	case '"':
		return ghostplay.NewPixelBg('@', ghostplay.ColorGray3, ghostplay.ColorGreenYellow)
	case '{':
		return ghostplay.NewPixelBg('[', ghostplay.ColorSandyBrown, ghostplay.ColorDarkOrange3)
	case '-':
		return ghostplay.NewPixelBg('_', ghostplay.ColorDarkOrange3, ghostplay.ColorDarkOrange3)
	}
	return ghostplay.NewPixelBg(ch, ghostplay.ColorMaroon, ghostplay.ColorDarkOrange3)
}

func palmSkin(ch rune, _, _ int) ghostplay.Pixel {
	switch ch {
	case 'x':
		return ghostplay.NewPixel('\\', ghostplay.ColorOrange1)
	case 'z':
		return ghostplay.NewPixel('/', ghostplay.ColorOrange1)
	case '@':
		return ghostplay.NewPixel('_', ghostplay.ColorOrange1)
	}
	return ghostplay.NewPixel(ch, ghostplay.ColorGreen1)
}

func ufoSkin(ch rune, _, _ int) ghostplay.Pixel {
	switch ch {
	case 'o', 'O':
		return ghostplay.NewPixel(ch, ghostplay.ColorSkyBlue1)
	case '^':
		return ghostplay.NewPixel(ch, ghostplay.ColorOrange1)
	case '=':
		return ghostplay.NewPixel(ch, ghostplay.ColorIndianRed)
	}
	return ghostplay.NewPixel(ch, ghostplay.ColorCyan1)
}
