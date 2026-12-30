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

	gp "github.com/nivanov/ghostplay"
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
	bgPx = gp.NewPixelBg(' ', gp.ColorBlack, gp.ColorGray1)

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
	eng, err := gp.NewEngine(gp.NewGameInfo("Camera Example"))
	if err != nil {
		return err
	}
	defer eng.Close()

	fadeIn := shaders.NewFadeInShader(gp.DurationShaderOptions{
		EntireFrame: true,
		Duration:    500 * time.Millisecond,
		BgPx:        bgPx,
		AutoStart:   true,
	})
	fadeOut := gp.NewFadeOutShader(gp.DurationShaderOptions{
		EntireFrame: true,
		Duration:    300 * time.Millisecond,
		BgPx:        bgPx,
		OnFinish:    gp.SceneObjectContext.ExitGame,
	})

	brickImg := gp.ImageFromLines(gp.ArtLines(brickArt), brickSkin)
	bricks := gp.NewCanvas(gp.MustDim(bgW, brickImg.Height()), bgPx)
	for i := range bgW / brickImg.Width() {
		bricks.DrawImage(brickImg, i*brickImg.Width(), 0, 2)
	}
	groundY := bgH - brickImg.Height()

	ufoImg := gp.ImageFromLines(ufoLines, ufoSkin).TrimBg()
	objs := []gp.SceneObject{
		&background{
			ImageSprite: gp.NewImageSprite(mountains(), gp.SpriteOptions{
				ID:      "bg",
				Shaders: []gp.Shader{fadeIn, fadeOut},
			}),
		},
		gp.NewImageSprite(bricks.Capture(bricks.Rect()), gp.SpriteOptions{ID: "bricks", Y: groundY, Z: 2}),
		&ufo{
			ImageSprite: gp.NewImageSprite(ufoImg, gp.SpriteOptions{
				ID: "ufo",
				Y:  groundY - ufoImg.Height(),
				Z:  4,
			}),
		},
		gp.NewKeySprite(
			func(gp.SceneObjectContext) { fadeOut.Start() }, gp.KeyLoQ, gp.KeyUpQ,
		),
		gp.NewKeySprite(gp.SceneObjectContext.ExitGame, gp.KeyCtrlC),
	}
	palmImg := gp.ImageFromLines(gp.ArtLines(palmArt), palmSkin).TrimBg()
	for i := range 6 {
		objs = append(objs, gp.NewImageSprite(palmImg, gp.SpriteOptions{
			ID: fmt.Sprintf("palm%d", i),
			X:  gp.RandInt(10, bgW-10),
			Y:  groundY - palmImg.Height(),
			Z:  3,
		}))
	}

	sc := gp.NewScene("scene", gp.MustDim(bgW, bgH), bgPx, objs...)
	cam := sc.Camera()
	cam.SetFocusTrackID("ufo")
	cam.SetFocusFrameInsets(gp.NewInsets(10, 0))

	return eng.StartGame(
		scenes.NewFadeShimmerLogoScene("logo", scenes.FadeShimmerLogoOptions{
			Dim:  gp.MustDim(bgW/2, bgH),
			BgPx: bgPx,
			Colors: []gp.Color{
				gp.ColorOrange1, gp.ColorSkyBlue1, gp.ColorCyan1,
				gp.ColorDarkOrange3, gp.ColorGreenYellow,
			},
			NextScene: "scene",
		}),
		sc,
	)
}

// mountains paints the starry sky and the mountains. Both are random.
func mountains() *gp.Image {
	canv := gp.NewCanvas(gp.MustDim(bgW, bgH), bgPx)

	starColors := slices.Concat(
		gp.ColorsX11Cyans, gp.ColorsX11Oranges, gp.ColorsX11Reds, gp.ColorsX11Whites,
	)
	canv.FillRect(canv.Rect(), -1, func(_, y int) gp.Pixel {
		if y >= 7 || gp.RandFloat(0, 1) >= 0.02 {
			return gp.XRayPixel
		}
		ch := '*'
		if gp.CoinFlip() {
			ch = '+'
		}
		return gp.NewPixel(ch, gp.Rand(starColors))
	})

	pts := []gp.Int2{{X: 0, Y: 39}}
	for i, x := 0, 0; x < bgW-20; i++ {
		x += gp.RandInt(10, 20)
		y := gp.RandInt(25, 38)
		if i%2 == 0 {
			y = gp.RandInt(5, 20)
		}
		pts = append(pts, gp.Int2{X: x, Y: y})
	}
	pts = append(pts, gp.Int2{X: bgW - 1, Y: 39}, gp.Int2{X: 0, Y: 39})

	// The outline has white peaks. Tag 1 marks it for the fill below.
	canv.DrawArtPolyline(pts, 0, gp.ArtSmooth, func(p gp.PosPixel) gp.Pixel {
		return p.Px.WithFg(gp.ColorGray1.Lighter(1 - float32(p.Y)/40)).WithTag(1)
	})
	canv.Fill(11, 37,
		func(zpx gp.ZPixel) bool { return zpx.Px.Tag == 1 },
		func(_, y int) gp.Pixel {
			switch {
			case y < 5:
				return gp.NewPixel('X', gp.ColorWhite)
			case y < 20:
				return gp.NewPixel('X', gp.ColorGray1.Lighter(1-float32(y-5)/15))
			}
			return gp.NewPixel(' ', gp.ColorBlack)
		},
	)
	return canv.Capture(canv.Rect())
}

// background is the sky with the mountains. It moves with the camera, but slower than the rest of
// the scene, which is a parallax effect.
type background struct {
	*gp.ImageSprite
	x     float32
	frame gp.Rect // Camera frame of the last render.
}

func (b *background) Render(ctx gp.SceneObjectContext) {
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
	*gp.ImageSprite
	x float32
}

func (u *ufo) Update(ctx gp.SceneObjectContext) {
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
	case gp.KeyLoA, gp.KeyLeft:
		u.x -= step
	case gp.KeyLoD, gp.KeyRight:
		u.x += step
	}
	u.SetX(round(u.x))
}

func round(f float32) int { return int(math.Floor(float64(f) + 0.5)) }

func brickSkin(ch rune, _, _ int) gp.Pixel {
	switch ch {
	case '^':
		return gp.NewPixelBg('^', gp.ColorDarkGreen, gp.ColorGreenYellow)
	case '"':
		return gp.NewPixelBg('@', gp.ColorGray3, gp.ColorGreenYellow)
	case '{':
		return gp.NewPixelBg('[', gp.ColorSandyBrown, gp.ColorDarkOrange3)
	case '-':
		return gp.NewPixelBg('_', gp.ColorDarkOrange3, gp.ColorDarkOrange3)
	}
	return gp.NewPixelBg(ch, gp.ColorMaroon, gp.ColorDarkOrange3)
}

func palmSkin(ch rune, _, _ int) gp.Pixel {
	switch ch {
	case 'x':
		return gp.NewPixel('\\', gp.ColorOrange1)
	case 'z':
		return gp.NewPixel('/', gp.ColorOrange1)
	case '@':
		return gp.NewPixel('_', gp.ColorOrange1)
	}
	return gp.NewPixel(ch, gp.ColorGreen1)
}

func ufoSkin(ch rune, _, _ int) gp.Pixel {
	switch ch {
	case 'o', 'O':
		return gp.NewPixel(ch, gp.ColorSkyBlue1)
	case '^':
		return gp.NewPixel(ch, gp.ColorOrange1)
	case '=':
		return gp.NewPixel(ch, gp.ColorIndianRed)
	}
	return gp.NewPixel(ch, gp.ColorCyan1)
}
