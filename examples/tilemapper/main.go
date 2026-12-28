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

	"github.com/nivanov/ghostplay"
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

	door = ghostplay.ImageFromLines(ghostplay.ArtLines(`
	| ___EXIT__
	||       |x|
	||       |x|
	||      "|x|
	||       |x|
	||     _Jxx|
	||  _,Jxxxx|
	||,Jxxxxxxx|
`), func(ch rune, _, _ int) ghostplay.Pixel {
		switch ch {
		case 'x':
			return ghostplay.NewPixel('/', ghostplay.ColorGray3)
		case 'E', 'X', 'I', 'T':
			return ghostplay.NewPixel(ch, ghostplay.ColorMediumVioletRed)
		default:
			return ghostplay.NewPixel(ch, ghostplay.ColorSandyBrown)
		}
	}).TrimBg()

	// The bricks are 8x3.
	brick = ghostplay.ImageFromLines(ghostplay.ArtLines(`
	|^^~^^~^^
	|___[___[
	|_[___{__
`), func(ch rune, _, _ int) ghostplay.Pixel {
		switch ch {
		case '^':
			return ghostplay.NewPixelBg('^', ghostplay.ColorDarkOliveGreen3, ghostplay.ColorGreenYellow)
		case '~':
			return ghostplay.NewPixelBg('~', ghostplay.ColorDarkOliveGreen1, ghostplay.ColorGreenYellow)
		case '{':
			return ghostplay.NewPixelBg('[', ghostplay.ColorSandyBrown, ghostplay.ColorDarkOrange3)
		case '-':
			return ghostplay.NewPixelBg('_', ghostplay.ColorSandyBrown, ghostplay.ColorDarkOrange3)
		default:
			return ghostplay.NewPixelBg(ch, ghostplay.ColorMaroon, ghostplay.ColorDarkOrange3)
		}
	})

	alien = ghostplay.ImageFromLines(ghostplay.ArtLines(`
	|                  .-.
	|    .-""`+"`"+`""-.    |(@ @)
	| _/`+"`"+`oOoOoOoOo`+"`"+`\_ \ \-/
	|'.-=-=-=-=-=-=-.' \/ \
	|  `+"`"+`-=.=-.-=.=-'    \ /\
	|     ^  ^  ^       _H_ \
	|
`), func(ch rune, _, _ int) ghostplay.Pixel {
		c := ghostplay.ColorLime
		switch ch {
		case '@':
			c = ghostplay.ColorIndianRed
		case 'o', 'O':
			c = ghostplay.ColorSkyBlue1
		case '^':
			c = ghostplay.ColorOrange1
		case '=':
			c = ghostplay.ColorDarkGreen
		}
		return ghostplay.NewPixel(ch, c)
	}).TrimBg()

	// Only the characters of the tile map matter, not the colors.
	tileMap = ghostplay.ImageFromLines(ghostplay.ArtLines(`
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
`), func(ch rune, _, _ int) ghostplay.Pixel {
		return ghostplay.NewPixel(ch, ghostplay.ColorBlue)
	})
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "tilemapper:", err)
		os.Exit(1)
	}
}

func run() error {
	eng, err := ghostplay.NewEngine(ghostplay.NewGameInfo("TileMapper Example"))
	if err != nil {
		return err
	}
	defer eng.Close()

	brickDim := brick.Dim()
	dim := ghostplay.MustDim(tileMap.Width()*brickDim.Width(), tileMap.Height()*brickDim.Height())
	objs := ghostplay.LayoutTiles(0, 0, tileMap, brickDim, tile)
	// The alien overlaps the bricks below it. In reverse order it is drawn over them.
	slices.Reverse(objs)
	fadeIn := shaders.NewFadeInShader(ghostplay.DurationShaderOptions{
		EntireFrame: true,
		Duration:    1500 * time.Millisecond,
		BgPx:        bgPx,
		AutoStart:   true,
	})
	objs = append(objs,
		ghostplay.NewOffScreenSprite("", []ghostplay.Shader{fadeIn}),
		ghostplay.NewKeySprite(
			ghostplay.SceneObjectContext.ExitGame, ghostplay.KeyLoQ, ghostplay.KeyUpQ, ghostplay.KeyCtrlC,
		),
	)
	return eng.StartGame(ghostplay.NewScene("scene", dim, bgPx, objs...))
}

// tile returns the sprite for a pixel of the tile map.
func tile(px ghostplay.PosPixel, x, y int) (ghostplay.SceneObject, bool) {
	var img *ghostplay.Image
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
	return ghostplay.NewImageSprite(img, ghostplay.SpriteOptions{X: x, Y: y}), true
}
