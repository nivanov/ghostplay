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

package images

import (
	"testing"
	"unicode"

	"github.com/nivanov/ghostplay"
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

func TestImages(t *testing.T) {
	tests := []struct {
		name string
		img  *ghostplay.Image
		w, h int
	}{
		{"Aardvark", Aardvark, 47, 12},
		{"Alien", Alien, 12, 7},
		{"AlienPlanet", AlienPlanet, 75, 22},
		{"Amiga", Amiga, 15, 8},
		{"Arrow", Arrow, 3, 9},
		{"Astronaut1", Astronaut1, 23, 16},
		{"Astronaut2", Astronaut2, 23, 16},
		{"Atari2080ST", Atari2080ST, 66, 17},
		{"Banana", Banana, 13, 9},
		{"Bat", Bat, 16, 4},
		{"Bear", Bear, 47, 25},
		{"Bed", Bed, 27, 6},
		{"Beetle", Beetle, 23, 14},
		{"BrickN", BrickN, 8, 3},
		{"BrickW", BrickW, 8, 3},
		{"Cactus", Cactus, 12, 8},
		{"Calculator", Calculator, 23, 14},
		{"Capsule", Capsule, 21, 22},
		{"Car", Car, 14, 4},
		{"Castle", Castle, 23, 15},
		{"Cloud", Cloud, 30, 6},
		{"Crown", Crown, 15, 6},
		{"Cubes", Cubes, 31, 15},
		{"Dog", Dog, 60, 34},
		{"Dolphin", Dolphin, 66, 14},
		{"Flamingo", Flamingo, 35, 20},
		{"GameBoy", GameBoy, 5, 4},
		{"Gingerbread", Gingerbread, 9, 5},
		{"Globe", Globe, 21, 10},
		{"GrimReaper", GrimReaper, 70, 36},
		{"Guitar", Guitar, 45, 8},
		{"Helicopter", Helicopter, 36, 6},
		{"IceCream", IceCream, 15, 12},
		{"Knife", Knife, 92, 13},
		{"Lander", Lander, 63, 23},
		{"Moon1", Moon1, 27, 15},
		{"Moon2", Moon2, 58, 29},
		{"Motorcycle", Motorcycle, 9, 3},
		{"Mouse", Mouse, 6, 6},
		{"OceanLiner", OceanLiner, 22, 5},
		{"Plane", Plane, 32, 8},
		{"Rocket1", Rocket1, 15, 30},
		{"Rocket2", Rocket2, 24, 21},
		{"Satellite1", Satellite1, 39, 14},
		{"Satellite2", Satellite2, 22, 14},
		{"Satellite3", Satellite3, 56, 19},
		{"Saturn", Saturn, 49, 21},
		{"Shield", Shield, 12, 9},
		{"Skull", Skull, 33, 21},
		{"SpaceShip", SpaceShip, 61, 14},
		{"Speck", Speck, 8, 6},
		{"SunGlasses", SunGlasses, 22, 8},
		{"Sword", Sword, 11, 11},
		{"Telescope", Telescope, 40, 26},
		{"Tnt", Tnt, 32, 3},
		{"Tornado", Tornado, 12, 8},
		{"Truck", Truck, 29, 4},
		{"Umbrella", Umbrella, 15, 6},
	}
	for _, tt := range tests {
		if got, want := tt.img.Dim(), ghostplay.MustDim(tt.w, tt.h); got != want {
			t.Errorf("%s: got dimension %v, want %v", tt.name, got, want)
		}
	}
}

func TestSkins(t *testing.T) {
	white := func(ch rune) ghostplay.Pixel { return ghostplay.NewPixel(ch, ghostplay.ColorWhite) }
	tests := []struct {
		name string
		img  *ghostplay.Image
		want func(px ghostplay.Pixel) bool
	}{
		{"Amiga", Amiga, func(px ghostplay.Pixel) bool { return px.Char != 'x' }},
		{"BrickN", BrickN, func(px ghostplay.Pixel) bool { _, ok := px.Bg(); return ok }},
		{"Astronaut1", Astronaut1, func(px ghostplay.Pixel) bool {
			bg, ok := px.Bg()
			if unicode.IsLetter(px.Char) {
				return px.Fg == ghostplay.ColorRed && ok && bg == ghostplay.ColorWhite
			}
			return px == white(px.Char)
		}},
		{"Speck", Speck, func(px ghostplay.Pixel) bool { _, ok := px.Bg(); return !ok }},
		{"Guitar", Guitar, func(px ghostplay.Pixel) bool {
			switch px.Char {
			case ' ':
				return px.Fg == ghostplay.ColorBlack
			case 'o':
				return px.Fg == ghostplay.ColorGrey27
			case '=':
				return px.Fg == ghostplay.ColorGrey70
			}
			return px.IsXRay() || px == white(px.Char)
		}},
	}
	for _, tt := range tests {
		for x, y := range tt.img.Rect().PointsByColumn() {
			if px := tt.img.Pixel(x, y); !tt.want(px) {
				t.Errorf("%s: unexpected pixel %v at %d,%d", tt.name, px, x, y)
			}
		}
	}
}
