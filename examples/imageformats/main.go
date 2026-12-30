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

// Command imageformats shows images from different sources: art in the code, a REXPaint XP file, a text
// file and text with markup. Run it in a terminal of at least 100x42, and press Q to exit:
//
//	go run ./examples/imageformats
package main

import (
	"embed"
	"fmt"
	"os"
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

//go:embed guitar.txt
var assets embed.FS

var (
	c1   = gp.ColorSteelBlue1
	bgPx = gp.NewPixelBg('.', gp.ColorGray2, gp.ColorGray1)

	alienImg = gp.ImageFromLines(gp.ArtLines(`
	|.     .       .  .   . .   .   . .    +  .
	|  .     .  :     .    .. :. .___---------___.
	|       .  .   .    .  :.:. _".^ .^ ^.  '.. :"-_. .
	|    .  :       .  .  .:../:            . .^  :.:\.
	|        .   . :: +. :.:/: .   .    .        . . .:\
	| .  :    .     . _ :::/:               .  ^ .  . .:\
	|  .. . .   . - : :.:./.                        .  .:\
	|  .      .     . :..|:                    .  .  ^. .:|
	|    .       . : : ..||        .                . . !:|
	|  .     . . . ::. ::\(                           . :)/
	| .   .     : . : .:.|. ######              .#######::|
	|  :.. .  :-  : .:  ::|.#######           ..########:|
	| .  .  .  ..  .  .. :\ ########          :######## :/
	|  .        .+ :: : -.:\ ########       . ########.:/
	|    .  .+   . . . . :.:\. #######       #######..:/
	|      :: . . . . ::.:..:.\           .   .   ..:/
	|   .   .   .  .. :  -::::.\.       | |     . .:/
	|      .  :  .  .  .-:.+:.::.\             ..:/
	| .      -.   . . . .: .:::.:.\.           .:/
	|.   .   .  :      : ....::_:..:\   ___.  :/
	|   .   .  .   .:. .. .  .: :.:.:\       :/
	|     +   .   .   : . ::. :.:. .:.|\  .:/|
	|     .         +   .  .  ...:: ..| `+"`"+`--.:|
	|.      . . .   .  .  . ... :..:.."(  ..)"
	| .   .       .      :  .   .: ::/  .  .::\
`), func(ch rune, _, _ int) gp.Pixel {
		c := gp.ColorLime
		switch ch {
		case '#':
			c = c.Lighter(0.3)
		case ':':
			c = c.Darker(0.5)
		case '+':
			c = c.Darker(0.4)
		case '.':
			c = c.Darker(0.6)
		}
		return gp.NewPixel(ch, c)
	}).TrimBg().Antialias(func(px gp.Pixel) bool { return px.Char != '#' })

	markup = gp.NewMarkupBg(gp.ColorDeepPink3, gp.ColorBlack,
		gp.MarkupElement{OpenTag: "<$", CloseTag: "$>", Skin: markupPx(gp.ColorRed, gp.ColorWhite)},
		gp.MarkupElement{OpenTag: "{#", CloseTag: "#}", Skin: markupPx(gp.ColorX11Brown, gp.ColorYellow)},
		gp.MarkupElement{OpenTag: "(?", CloseTag: "?)", Skin: markupPx(gp.ColorBlack, gp.ColorWhite)},
	)
	markupImg = gp.ImageFromText(markup.Process(`
Default text (PINK ON BLACK).
Some <$ RED ON WHITE $>
Another one (? BLACK ON WHITE ?)
And yet another span of {# BROWN ON YELLOW #}
`), bgPx, gp.AlignLeft)
)

// markupPx returns the pixels of a markup element with the given colors.
func markupPx(fg, bg gp.Color) func(rune) gp.Pixel {
	return func(ch rune) gp.Pixel { return gp.NewPixelBg(ch, fg, bg) }
}

// guitarPx changes the pixels of guitar.txt.
func guitarPx(px gp.Pixel, _, _ int) gp.Pixel {
	switch px.Char {
	case 'x':
		return gp.NewPixel(' ', gp.ColorBlack)
	case ' ':
		return gp.XRayPixel
	case 'o':
		return gp.NewPixel('o', gp.ColorGrey78)
	case '=':
		return gp.NewPixel('=', gp.ColorGrey93)
	default:
		return px
	}
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "imageformats:", err)
		os.Exit(1)
	}
}

func run() error {
	guitar, err := gp.LoadImage(assets, "guitar.txt")
	if err != nil {
		return err
	}
	eng, err := gp.NewEngine(gp.NewGameInfo("Image Formats Example"))
	if err != nil {
		return err
	}
	defer eng.Close()

	dim := gp.MustDim(100, 42)
	sprite := func(img *gp.Image, x, y int) gp.SceneObject {
		return gp.NewImageSprite(img, gp.SpriteOptions{X: x, Y: y})
	}
	label := func(text string, x, y int) gp.SceneObject {
		return gp.NewLabelSprite(text, c1, gp.LabelOptions{}, gp.SpriteOptions{X: x, Y: y})
	}
	fadeIn := shaders.NewRandomFadeInShader(shaders.RandomFadeInOptions{
		DurationShaderOptions: gp.DurationShaderOptions{
			EntireFrame: true,
			Duration:    2500 * time.Millisecond,
			BgPx:        bgPx,
			AutoStart:   true,
		},
		KeyFrame: 3,
	})
	return eng.StartGame(
		scenes.NewFadeShimmerLogoScene("logo", scenes.FadeShimmerLogoOptions{
			Dim:  dim,
			BgPx: bgPx,
			Colors: []gp.Color{
				gp.ColorLime, gp.ColorPurple, gp.ColorGrey, gp.ColorSteelBlue1,
			},
			NextScene: "scene",
		}),
		gp.NewScene("scene", dim, bgPx,
			sprite(alienImg, 2, 2), label("In-code image", 18, 28),
			sprite(images.Speck.TrimBg(), 70, 2), label("REXPaint *.xp image", 67, 9),
			sprite(guitar.Skin(guitarPx), 50, 20), label("*.txt image", 70, 29),
			sprite(markupImg, 15, 32), label("Markup image", 25, 37),
			gp.NewOffScreenSprite("", []gp.Shader{fadeIn}),
			gp.NewKeySprite(
				gp.SceneObjectContext.ExitGame, gp.KeyLoQ, gp.KeyUpQ, gp.KeyCtrlC,
			),
		),
	)
}
