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

// Command imagecarousel shows the built-in images of GhostPlay one at a time. Run it in a terminal of at
// least 100x45. Press Left or A and Right or D to move through the images, and Q to exit:
//
//	go run ./examples/imagecarousel
package main

import (
	"fmt"
	"os"
	"slices"
	"time"
	"unicode"

	"github.com/nivanov/ghostplay"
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
	blueBlack = ghostplay.ColorFromRGB(0x00000F)
	bgPx      = ghostplay.NewPixelBg(' ', blueBlack, blueBlack)

	imgs = []*ghostplay.Image{
		images.Aardvark.TrimBg(),
		images.Cubes.TrimBg(),
		images.Alien.TrimBg(),
		images.Amiga,
		images.Atari2080ST,
		images.Bear.TrimBg(),
		images.Beetle,
		images.Castle.TrimBg(),
		images.Globe,
		images.Helicopter.TrimBg(),
		images.Astronaut1.TrimBg(),
		images.OceanLiner,
		images.Plane.TrimBg(),
		images.Saturn.TrimBg(),
		images.Skull.TrimBg(),
		images.Truck.TrimBg(),
		images.Banana.TrimBg(),
		images.Bat.TrimBg(),
		images.Crown.TrimBg(),
		images.Dolphin.TrimBg(),
		images.GameBoy.TrimBg(),
		images.GrimReaper.TrimBg(),
		images.IceCream.TrimBg(),
		images.SunGlasses.TrimBg(),
		images.Sword.TrimBg(),
		images.Flamingo.TrimBg(),
		images.Calculator.TrimBg(),
		images.Car.TrimBg(),
		images.Umbrella.TrimBg(),
		images.SpaceShip.TrimBg(),
		images.Bed.TrimBg(),
		images.Moon1.TrimBg(),
		images.Knife.TrimBg(),
		images.Tnt.TrimBg(),
		images.Cactus.TrimBg(),
		images.Shield.TrimBg(),
		images.Cloud,
		images.Tornado.TrimBg(),
		images.Guitar,
		images.Speck,
	}

	ctrlImg = ghostplay.ImageFromLines(ghostplay.ArtLines(`
	|              LEFT            RIGHT
	|          .----..----.    .----..----.
	|          | <= || A  |    | D  || => |
	|          `+"`"+`----'`+"`"+`----'    `+"`"+`----'`+"`"+`----'
	|
	|        [Q] Quit   [CTRL+Q] FPS Overlay
`), func(ch rune, _, _ int) ghostplay.Pixel {
		switch {
		case unicode.IsLetter(ch):
			return ghostplay.NewPixel(ch, ghostplay.ColorSteelBlue1)
		case ch == '|' || ch == '.' || ch == '`' || ch == '-' || ch == '\'':
			return ghostplay.NewPixel(ch, ghostplay.ColorLime)
		default:
			return ghostplay.NewPixel(unicode.ToUpper(ch), ghostplay.ColorDarkOrange)
		}
	}).TrimBg()
)

// carouselSprite is an image that slides into the center of the view and out of it.
type carouselSprite struct {
	ghostplay.DynamicSprite

	img             *ghostplay.Image
	fadeIn          *shaders.FadeInShader
	fadeOut         *ghostplay.FadeOutShader
	center          int // X position in the center of the view.
	left, right     int // X positions outside of the view.
	step, targetPos int
}

func newCarouselSprite(img *ghostplay.Image, view ghostplay.Dim) *carouselSprite {
	s := &carouselSprite{
		img:    img,
		fadeIn: shaders.NewFadeInShader(ghostplay.DurationShaderOptions{Duration: 2 * time.Second, BgPx: bgPx}),
		center: (view.Width() - img.Width()) / 2,
		left:   -(img.Width() + 1),
		right:  view.Width(),
	}
	s.fadeOut = ghostplay.NewFadeOutShader(ghostplay.DurationShaderOptions{
		Duration: time.Second,
		BgPx:     bgPx,
		OnFinish: func(ghostplay.SceneObjectContext) { s.SetVisible(false) },
	})
	s.DynamicSprite = ghostplay.NewDynamicSprite(ghostplay.SpriteOptions{
		X:       s.left,
		Y:       (view.Height() - img.Height()) / 2,
		Shaders: []ghostplay.Shader{s.fadeIn, s.fadeOut},
	})
	s.targetPos = s.left
	return s
}

func (s *carouselSprite) Rect() ghostplay.Rect { return ghostplay.NewRect(s.X(), s.Y(), s.img.Dim()) }

func (s *carouselSprite) isMoving() bool { return s.step != 0 }

func (s *carouselSprite) move(from, step, to int) {
	s.SetX(from)
	s.step, s.targetPos = step, to
}

// enter shows the sprite, which moves from the given position to the center.
func (s *carouselSprite) enter(from, step int) {
	s.move(from, step, s.center)
	s.SetVisible(true)
	s.fadeIn.Start()
}

// leave moves the sprite from the center to the given position while it fades out.
func (s *carouselSprite) leave(step, to int) {
	s.move(s.center, step, to)
	s.fadeOut.Start()
}

func (s *carouselSprite) Update(ghostplay.SceneObjectContext) {
	if s.X() != s.targetPos {
		s.SetX(s.X() + s.step)
	} else {
		s.step = 0
	}
}

func (s *carouselSprite) Render(ctx ghostplay.SceneObjectContext) {
	ctx.Canvas().DrawImage(s.img, s.X(), s.Y(), s.Z())
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "imagecarousel:", err)
		os.Exit(1)
	}
}

func run() error {
	maxW := slices.MaxFunc(imgs, func(a, b *ghostplay.Image) int { return a.Width() - b.Width() }).Width()
	maxH := slices.MaxFunc(imgs, func(a, b *ghostplay.Image) int { return a.Height() - b.Height() }).Height()
	dim := ghostplay.MustDim(maxW+8*2, maxH+ctrlImg.Height()+4)
	view := ghostplay.MustDim(dim.Width(), maxH)

	sprites := make([]*carouselSprite, len(imgs))
	objs := []ghostplay.SceneObject{
		ghostplay.NewImageSprite(ctrlImg, ghostplay.SpriteOptions{
			X: (dim.Width() - ctrlImg.Width()) / 2,
			Y: dim.Height() - ctrlImg.Height() - 2,
		}),
	}
	idx := 0
	objs = append(objs,
		ghostplay.NewKeyboardSprite(func(ctx ghostplay.SceneObjectContext, key ghostplay.KeyboardKey) {
			cur := sprites[idx]
			switch key {
			case ghostplay.KeyLeft, ghostplay.KeyLoA: // Scroll the carousel left.
				if !cur.isMoving() {
					cur.leave(-1, cur.left)
					idx = (idx + len(sprites) - 1) % len(sprites)
					sprites[idx].enter(sprites[idx].right, -1)
				}
			case ghostplay.KeyRight, ghostplay.KeyLoD: // Scroll the carousel right.
				if !cur.isMoving() {
					cur.leave(1, cur.right)
					idx = (idx + 1) % len(sprites)
					sprites[idx].enter(sprites[idx].left, 1)
				}
			case ghostplay.KeyLoQ, ghostplay.KeyCtrlC:
				ctx.ExitGame()
			}
		}),
		ghostplay.NewOffScreenSprite("", []ghostplay.Shader{shaders.NewFadeInShader(ghostplay.DurationShaderOptions{
			EntireFrame: true,
			Duration:    1500 * time.Millisecond,
			BgPx:        bgPx,
			AutoStart:   true,
		})}),
	)
	for i, img := range imgs {
		sprites[i] = newCarouselSprite(img, view)
		objs = append(objs, sprites[i])
	}
	sprites[0].enter(sprites[0].center, 0)

	eng, err := ghostplay.NewEngine(ghostplay.NewGameInfo("Image Carousel Example"))
	if err != nil {
		return err
	}
	defer eng.Close()

	return eng.StartGame(
		scenes.NewFadeShimmerLogoScene("logo", scenes.FadeShimmerLogoOptions{
			Dim:       dim,
			BgPx:      bgPx,
			Colors:    []ghostplay.Color{ghostplay.ColorSteelBlue1, ghostplay.ColorLime, ghostplay.ColorOrange1},
			NextScene: "scene",
		}),
		ghostplay.NewScene("scene", dim, bgPx, objs...),
	)
}
