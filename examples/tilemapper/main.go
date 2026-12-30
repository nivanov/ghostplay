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

// Command tilemapper shows a scene that is built from a tile map, with bricks, a door and an alien. Run
// it in a terminal of at least 80x42, and press Q to exit:
//
//	go run ./examples/tilemapper
package main

import (
	"fmt"
	"os"
	"slices"
	"time"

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

var (
	bgPx = gp.NewPixelBg('.', gp.ColorGray2, gp.ColorGray1)

	door = gp.ImageFromLines(gp.ArtLines(`
	| ___EXIT__
	||       |x|
	||       |x|
	||      "|x|
	||       |x|
	||     _Jxx|
	||  _,Jxxxx|
	||,Jxxxxxxx|
`), func(ch rune, _, _ int) gp.Pixel {
		switch ch {
		case 'x':
			return gp.NewPixel('/', gp.ColorGray3)
		case 'E', 'X', 'I', 'T':
			return gp.NewPixel(ch, gp.ColorMediumVioletRed)
		default:
			return gp.NewPixel(ch, gp.ColorSandyBrown)
		}
	}).TrimBg()

	// The bricks are 8x3.
	brick = gp.ImageFromLines(gp.ArtLines(`
	|^^~^^~^^
	|___[___[
	|_[___{__
`), func(ch rune, _, _ int) gp.Pixel {
		switch ch {
		case '^':
			return gp.NewPixelBg('^', gp.ColorDarkOliveGreen3, gp.ColorGreenYellow)
		case '~':
			return gp.NewPixelBg('~', gp.ColorDarkOliveGreen1, gp.ColorGreenYellow)
		case '{':
			return gp.NewPixelBg('[', gp.ColorSandyBrown, gp.ColorDarkOrange3)
		case '-':
			return gp.NewPixelBg('_', gp.ColorSandyBrown, gp.ColorDarkOrange3)
		default:
			return gp.NewPixelBg(ch, gp.ColorMaroon, gp.ColorDarkOrange3)
		}
	})

	alien = gp.ImageFromLines(gp.ArtLines(`
	|                  .-.
	|    .-""`+"`"+`""-.    |(@ @)
	| _/`+"`"+`oOoOoOoOo`+"`"+`\_ \ \-/
	|'.-=-=-=-=-=-=-.' \/ \
	|  `+"`"+`-=.=-.-=.=-'    \ /\
	|     ^  ^  ^       _H_ \
	|
`), func(ch rune, _, _ int) gp.Pixel {
		c := gp.ColorLime
		switch ch {
		case '@':
			c = gp.ColorIndianRed
		case 'o', 'O':
			c = gp.ColorSkyBlue1
		case '^':
			c = gp.ColorOrange1
		case '=':
			c = gp.ColorDarkGreen
		}
		return gp.NewPixel(ch, c)
	}).TrimBg()

	// Only the characters of the tile map matter, not the colors.
	tileMap = gp.ImageFromLines(gp.ArtLines(`
	|#        #
	| #
	|  #
	|   #
	|      D
	|    ####
	|####
	|
	|      ##
	|    ##
	|  ##
	|##
	|       X
	|##########
`), func(ch rune, _, _ int) gp.Pixel {
		return gp.NewPixel(ch, gp.ColorBlue)
	})
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "tilemapper:", err)
		os.Exit(1)
	}
}

func run() error {
	eng, err := gp.NewEngine(gp.NewGameInfo("TileMapper Example"))
	if err != nil {
		return err
	}
	defer eng.Close()

	brickDim := brick.Dim()
	dim := gp.MustDim(tileMap.Width()*brickDim.Width(), tileMap.Height()*brickDim.Height())
	objs := gp.LayoutTiles(0, 0, tileMap, brickDim, tile)
	// The alien overlaps the bricks below it. In reverse order it is drawn over them.
	slices.Reverse(objs)
	fadeIn := shaders.NewFadeInShader(gp.DurationShaderOptions{
		EntireFrame: true,
		Duration:    1500 * time.Millisecond,
		BgPx:        bgPx,
		AutoStart:   true,
	})
	objs = append(objs,
		gp.NewOffScreenSprite("", []gp.Shader{fadeIn}),
		gp.NewKeySprite(
			gp.SceneObjectContext.ExitGame, gp.KeyLoQ, gp.KeyUpQ, gp.KeyCtrlC,
		),
	)
	return eng.StartGame(gp.NewScene("scene", dim, bgPx, objs...))
}

// tile returns the sprite for a pixel of the tile map.
func tile(px gp.PosPixel, x, y int) (gp.SceneObject, bool) {
	var img *gp.Image
	switch px.Px.Char {
	case '#':
		img = brick
	case 'D':
		img, x, y = door, x+1, y-5
	case 'X':
		img, y = alien, y-alien.Height()+brick.Height()+1
	default:
		return nil, false
	}
	return gp.NewImageSprite(img, gp.SpriteOptions{X: x, Y: y}), true
}
