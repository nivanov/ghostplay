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

//go:embed guitar.txt
var assets embed.FS

var (
	c1   = ghostplay.ColorSteelBlue1
	bgPx = ghostplay.NewPixelBg('.', ghostplay.ColorGray2, ghostplay.ColorGray1)

	alienImg = ghostplay.ImageFromLines(ghostplay.ArtLines(`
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
`), func(ch rune, _, _ int) ghostplay.Pixel {
		c := ghostplay.ColorLime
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
		return ghostplay.NewPixel(ch, c)
	}).TrimBg().Antialias(func(px ghostplay.Pixel) bool { return px.Char != '#' })

	markup = ghostplay.NewMarkupBg(ghostplay.ColorDeepPink3, ghostplay.ColorBlack,
		ghostplay.MarkupElement{OpenTag: "<$", CloseTag: "$>", Skin: markupPx(ghostplay.ColorRed, ghostplay.ColorWhite)},
		ghostplay.MarkupElement{OpenTag: "{#", CloseTag: "#}", Skin: markupPx(ghostplay.ColorX11Brown, ghostplay.ColorYellow)},
		ghostplay.MarkupElement{OpenTag: "(?", CloseTag: "?)", Skin: markupPx(ghostplay.ColorBlack, ghostplay.ColorWhite)},
	)
	markupImg = ghostplay.ImageFromText(markup.Process(`
Default text (PINK ON BLACK).
Some <$ RED ON WHITE $>
Another one (? BLACK ON WHITE ?)
And yet another span of {# BROWN ON YELLOW #}
`), bgPx, ghostplay.AlignLeft)
)

// markupPx returns the pixels of a markup element with the given colors.
func markupPx(fg, bg ghostplay.Color) func(rune) ghostplay.Pixel {
	return func(ch rune) ghostplay.Pixel { return ghostplay.NewPixelBg(ch, fg, bg) }
}

// guitarPx changes the pixels of guitar.txt.
func guitarPx(px ghostplay.Pixel, _, _ int) ghostplay.Pixel {
	switch px.Char {
	case 'x':
		return ghostplay.NewPixel(' ', ghostplay.ColorBlack)
	case ' ':
		return ghostplay.XRayPixel
	case 'o':
		return ghostplay.NewPixel('o', ghostplay.ColorGrey78)
	case '=':
		return ghostplay.NewPixel('=', ghostplay.ColorGrey93)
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
	guitar, err := ghostplay.LoadImage(assets, "guitar.txt")
	if err != nil {
		return err
	}
	eng, err := ghostplay.NewEngine(ghostplay.NewGameInfo("Image Formats Example"))
	if err != nil {
		return err
	}
	defer eng.Close()

	dim := ghostplay.MustDim(100, 42)
	sprite := func(img *ghostplay.Image, x, y int) ghostplay.SceneObject {
		return ghostplay.NewImageSprite(img, ghostplay.SpriteOptions{X: x, Y: y})
	}
	label := func(text string, x, y int) ghostplay.SceneObject {
		return ghostplay.NewLabelSprite(text, c1, ghostplay.LabelOptions{}, ghostplay.SpriteOptions{X: x, Y: y})
	}
	fadeIn := shaders.NewRandomFadeInShader(shaders.RandomFadeInOptions{
		DurationShaderOptions: ghostplay.DurationShaderOptions{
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
			Colors: []ghostplay.Color{
				ghostplay.ColorLime, ghostplay.ColorPurple, ghostplay.ColorGrey, ghostplay.ColorSteelBlue1,
			},
			NextScene: "scene",
		}),
		ghostplay.NewScene("scene", dim, bgPx,
			sprite(alienImg, 2, 2), label("In-code image", 18, 28),
			sprite(images.Speck.TrimBg(), 70, 2), label("REXPaint *.xp image", 67, 9),
			sprite(guitar.Skin(guitarPx), 50, 20), label("*.txt image", 70, 29),
			sprite(markupImg, 15, 32), label("Markup image", 25, 37),
			ghostplay.NewOffScreenSprite("", []ghostplay.Shader{fadeIn}),
			ghostplay.NewKeySprite(
				ghostplay.SceneObjectContext.ExitGame, ghostplay.KeyLoQ, ghostplay.KeyUpQ, ghostplay.KeyCtrlC,
			),
		),
	)
}
