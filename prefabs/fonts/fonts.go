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

// Package fonts has 277 FIGlet fonts:
//
//	img := fonts.Ogre().Render("GhostPlay", ghostplay.ColorWhite).TrimBg()
//
// All font files are embedded in a program that imports this package, which is about 3 MB. To
// embed only some fonts, copy their files and use [ghostplay.LoadFIGletFont].
package fonts

import (
	"embed"
	"slices"
	"sync"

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

//go:embed *.flf
var files embed.FS

// all has the functions of all fonts, in the order of the variables.
var all []func() *ghostplay.FIGletFont

// Each variable is a function that returns a font. The font is loaded on the first call, which
// can come from any goroutine. Names that would start with a digit have the prefix Fig.
var (
	Fig1Row           = lazy("1Row.flf")                 // Height 2.
	Fig3D             = lazy("3-D.flf")                  // Height 8.
	Fig3DDiagonal     = lazy("3D Diagonal.flf")          // Height 16.
	Fig3DASCII        = lazy("3D-ASCII.flf")             // Height 10.
	Fig3x5            = lazy("3x5.flf")                  // Height 6.
	Fig4Max           = lazy("4Max.flf")                 // Height 4.
	Fig5LineOblique   = lazy("5 Line Oblique.flf")       // Height 6.
	Acrobatic         = lazy("Acrobatic.flf")            // Height 12.
	Alligator         = lazy("Alligator.flf")            // Height 7.
	Alligator2        = lazy("Alligator2.flf")           // Height 7.
	Alpha             = lazy("Alpha.flf")                // Height 22.
	Alphabet          = lazy("Alphabet.flf")             // Height 7.
	AMC3Line          = lazy("AMC 3 Line.flf")           // Height 4.
	AMC3Liv1          = lazy("AMC 3 Liv1.flf")           // Height 4.
	AMCAAA01          = lazy("AMC AAA01.flf")            // Height 15.
	AMCNeko           = lazy("AMC Neko.flf")             // Height 10.
	AMCRazor          = lazy("AMC Razor.flf")            // Height 7.
	AMCRazor2         = lazy("AMC Razor2.flf")           // Height 9.
	AMCSlash          = lazy("AMC Slash.flf")            // Height 10.
	AMCSlider         = lazy("AMC Slider.flf")           // Height 6.
	AMCThin           = lazy("AMC Thin.flf")             // Height 7.
	AMCTubes          = lazy("AMC Tubes.flf")            // Height 8.
	AMCUntitled       = lazy("AMC Untitled.flf")         // Height 8.
	ANSIRegular       = lazy("ANSI Regular.flf")         // Height 7.
	ANSIShadow        = lazy("ANSI Shadow.flf")          // Height 7.
	Arrows            = lazy("Arrows.flf")               // Height 8.
	ASCIINewRoman     = lazy("ASCII New Roman.flf")      // Height 4.
	Avatar            = lazy("Avatar.flf")               // Height 6.
	Banner            = lazy("Banner.flf")               // Height 8.
	Banner3           = lazy("Banner3.flf")              // Height 7.
	Banner3D          = lazy("Banner3-D.flf")            // Height 8.
	Banner4           = lazy("Banner4.flf")              // Height 7.
	Barbwire          = lazy("Barbwire.flf")             // Height 8.
	Basic             = lazy("Basic.flf")                // Height 8.
	Bear              = lazy("Bear.flf")                 // Height 9.
	Bell              = lazy("Bell.flf")                 // Height 6.
	Benjamin          = lazy("Benjamin.flf")             // Height 1.
	Big               = lazy("Big.flf")                  // Height 8.
	BigChief          = lazy("Big Chief.flf")            // Height 8.
	BigMoneyNE        = lazy("Big Money-ne.flf")         // Height 11.
	BigMoneyNW        = lazy("Big Money-nw.flf")         // Height 11.
	BigMoneySE        = lazy("Big Money-se.flf")         // Height 12.
	BigMoneySW        = lazy("Big Money-sw.flf")         // Height 12.
	Bigfig            = lazy("Bigfig.flf")               // Height 3.
	Block             = lazy("Block.flf")                // Height 8.
	Blocks            = lazy("Blocks.flf")               // Height 11.
	Bloody            = lazy("Bloody.flf")               // Height 10.
	Bolger            = lazy("Bolger.flf")               // Height 7.
	Braced            = lazy("Braced.flf")               // Height 5.
	Bright            = lazy("Bright.flf")               // Height 6.
	Broadway          = lazy("Broadway.flf")             // Height 11.
	BroadwayKB        = lazy("Broadway KB.flf")          // Height 3.
	Bulbhead          = lazy("Bulbhead.flf")             // Height 4.
	Caligraphy        = lazy("Caligraphy.flf")           // Height 21.
	Caligraphy2       = lazy("Caligraphy2.flf")          // Height 20.
	CalvinS           = lazy("Calvin S.flf")             // Height 3.
	Cards             = lazy("Cards.flf")                // Height 6.
	Catwalk           = lazy("Catwalk.flf")              // Height 8.
	Chiseled          = lazy("Chiseled.flf")             // Height 9.
	Chunky            = lazy("Chunky.flf")               // Height 5.
	Coinstak          = lazy("Coinstak.flf")             // Height 8.
	Cola              = lazy("Cola.flf")                 // Height 6.
	Colossal          = lazy("Colossal.flf")             // Height 11.
	Computer          = lazy("Computer.flf")             // Height 7.
	Contessa          = lazy("Contessa.flf")             // Height 4.
	Contrast          = lazy("Contrast.flf")             // Height 6.
	Cosmike           = lazy("Cosmike.flf")              // Height 6.
	Crawford          = lazy("Crawford.flf")             // Height 8.
	Crawford2         = lazy("Crawford2.flf")            // Height 8.
	Crazy             = lazy("Crazy.flf")                // Height 13.
	Cricket           = lazy("Cricket.flf")              // Height 8.
	Cursive           = lazy("Cursive.flf")              // Height 6.
	Cyberlarge        = lazy("Cyberlarge.flf")           // Height 4.
	Cybermedium       = lazy("Cybermedium.flf")          // Height 4.
	Cybersmall        = lazy("Cybersmall.flf")           // Height 2.
	Cygnet            = lazy("Cygnet.flf")               // Height 5.
	DANC4             = lazy("DANC4.flf")                // Height 4.
	DancingFont       = lazy("Dancing Font.flf")         // Height 7.
	DefLeppard        = lazy("Def Leppard.flf")          // Height 16.
	DeltaCorpsPriest1 = lazy("Delta Corps Priest 1.flf") // Height 9.
	Diamond           = lazy("Diamond.flf")              // Height 8.
	DietCola          = lazy("Diet Cola.flf")            // Height 6.
	Doh               = lazy("Doh.flf")                  // Height 25.
	Doom              = lazy("Doom.flf")                 // Height 8.
	DOSRebel          = lazy("DOS Rebel.flf")            // Height 11.
	DotMatrix         = lazy("Dot Matrix.flf")           // Height 10.
	Double            = lazy("Double.flf")               // Height 5.
	DoubleShorts      = lazy("Double Shorts.flf")        // Height 3.
	DrPepper          = lazy("Dr Pepper.flf")            // Height 5.
	DWhistled         = lazy("DWhistled.flf")            // Height 10.
	EftiChess         = lazy("Efti Chess.flf")           // Height 5.
	EftiFont          = lazy("Efti Font.flf")            // Height 5.
	EftiItalic        = lazy("Efti Italic.flf")          // Height 5.
	EftiPiti          = lazy("Efti Piti.flf")            // Height 3.
	EftiRobot         = lazy("Efti Robot.flf")           // Height 6.
	EftiWall          = lazy("Efti Wall.flf")            // Height 4.
	EftiWater         = lazy("Efti Water.flf")           // Height 4.
	Electronic        = lazy("Electronic.flf")           // Height 12.
	Elite             = lazy("Elite.flf")                // Height 5.
	Epic              = lazy("Epic.flf")                 // Height 9.
	Fender            = lazy("Fender.flf")               // Height 7.
	Filter            = lazy("Filter.flf")               // Height 5.
	FireFontK         = lazy("Fire Font-k.flf")          // Height 9.
	FireFontS         = lazy("Fire Font-s.flf")          // Height 9.
	Flipped           = lazy("Flipped.flf")              // Height 4.
	FlowerPower       = lazy("Flower Power.flf")         // Height 10.
	FourTops          = lazy("Four Tops.flf")            // Height 4.
	Fraktur           = lazy("Fraktur.flf")              // Height 15.
	FunFace           = lazy("Fun Face.flf")             // Height 7.
	FunFaces          = lazy("Fun Faces.flf")            // Height 7.
	Fuzzy             = lazy("Fuzzy.flf")                // Height 7.
	Georgi16          = lazy("Georgi16.flf")             // Height 16.
	Georgia11         = lazy("Georgia11.flf")            // Height 11.
	Ghost             = lazy("Ghost.flf")                // Height 9.
	Ghoulish          = lazy("Ghoulish.flf")             // Height 7.
	Glenyn            = lazy("Glenyn.flf")               // Height 4.
	Goofy             = lazy("Goofy.flf")                // Height 6.
	Gothic            = lazy("Gothic.flf")               // Height 9.
	Graceful          = lazy("Graceful.flf")             // Height 4.
	Gradient          = lazy("Gradient.flf")             // Height 9.
	Graffiti          = lazy("Graffiti.flf")             // Height 6.
	Greek             = lazy("Greek.flf")                // Height 9.
	HeartLeft         = lazy("Heart Left.flf")           // Height 4.
	HeartRight        = lazy("Heart Right.flf")          // Height 4.
	Henry3D           = lazy("Henry 3D.flf")             // Height 8.
	Hex               = lazy("Hex.flf")                  // Height 1.
	Hieroglyphs       = lazy("Hieroglyphs.flf")          // Height 4.
	Hollywood         = lazy("Hollywood.flf")            // Height 10.
	HorizontalLeft    = lazy("Horizontal Left.flf")      // Height 6.
	HorizontalRight   = lazy("Horizontal Right.flf")     // Height 6.
	ICL1900           = lazy("ICL-1900.flf")             // Height 13.
	Impossible        = lazy("Impossible.flf")           // Height 12.
	Invita            = lazy("Invita.flf")               // Height 6.
	Isometric1        = lazy("Isometric1.flf")           // Height 11.
	Isometric2        = lazy("Isometric2.flf")           // Height 11.
	Isometric3        = lazy("Isometric3.flf")           // Height 11.
	Isometric4        = lazy("Isometric4.flf")           // Height 11.
	Italic            = lazy("Italic.flf")               // Height 4.
	Jacky             = lazy("Jacky.flf")                // Height 8.
	Jazmine           = lazy("Jazmine.flf")              // Height 10.
	JSBlockLetters    = lazy("JS Block Letters.flf")     // Height 3.
	JSBracketLetters  = lazy("JS Bracket Letters.flf")   // Height 4.
	JSCapitalCurves   = lazy("JS Capital Curves.flf")    // Height 4.
	JSCursive         = lazy("JS Cursive.flf")           // Height 6.
	JSStickLetters    = lazy("JS Stick Letters.flf")     // Height 4.
	Katakana          = lazy("Katakana.flf")             // Height 8.
	Kban              = lazy("Kban.flf")                 // Height 7.
	Keyboard          = lazy("Keyboard.flf")             // Height 9.
	Knob              = lazy("Knob.flf")                 // Height 4.
	Konto             = lazy("Konto.flf")                // Height 2.
	KontoSlant        = lazy("Konto Slant.flf")          // Height 2.
	Larry3D           = lazy("Larry 3D.flf")             // Height 9.
	Larry3D2          = lazy("Larry 3D 2.flf")           // Height 9.
	LCD               = lazy("LCD.flf")                  // Height 6.
	Lean              = lazy("Lean.flf")                 // Height 8.
	Letters           = lazy("Letters.flf")              // Height 6.
	LilDevil          = lazy("Lil Devil.flf")            // Height 8.
	LineBlocks        = lazy("Line Blocks.flf")          // Height 5.
	Linux             = lazy("Linux.flf")                // Height 4.
	Lockergnome       = lazy("Lockergnome.flf")          // Height 4.
	Madrid            = lazy("Madrid.flf")               // Height 4.
	Marquee           = lazy("Marquee.flf")              // Height 8.
	Maxfour           = lazy("Maxfour.flf")              // Height 4.
	Merlin1           = lazy("Merlin1.flf")              // Height 8.
	Merlin2           = lazy("Merlin2.flf")              // Height 9.
	Mike              = lazy("Mike.flf")                 // Height 3.
	Mini              = lazy("Mini.flf")                 // Height 4.
	Mnemonic          = lazy("Mnemonic.flf")             // Height 1.
	Modular           = lazy("Modular.flf")              // Height 7.
	Morse             = lazy("Morse.flf")                // Height 1.
	Morse2            = lazy("Morse2.flf")               // Height 1.
	Moscow            = lazy("Moscow.flf")               // Height 6.
	Muzzle            = lazy("Muzzle.flf")               // Height 4.
	Nancyj            = lazy("Nancyj.flf")               // Height 8.
	NancyjFancy       = lazy("Nancyj-Fancy.flf")         // Height 8.
	NancyjImproved    = lazy("Nancyj-Improved.flf")      // Height 8.
	NancyjUnderlined  = lazy("Nancyj-Underlined.flf")    // Height 8.
	Nipples           = lazy("Nipples.flf")              // Height 8.
	NScript           = lazy("NScript.flf")              // Height 16.
	NTGreek           = lazy("NT Greek.flf")             // Height 9.
	NVScript          = lazy("NV Script.flf")            // Height 16.
	O8                = lazy("O8.flf")                   // Height 6.
	Octal             = lazy("Octal.flf")                // Height 1.
	Ogre              = lazy("Ogre.flf")                 // Height 6.
	OldBanner         = lazy("Old Banner.flf")           // Height 7.
	OS2               = lazy("OS2.flf")                  // Height 7.
	Pagga             = lazy("Pagga.flf")                // Height 3.
	PatorjkHeX        = lazy("Patorjk-HeX.flf")          // Height 12.
	PatorjksCheese    = lazy("Patorjks Cheese.flf")      // Height 14.
	Pawp              = lazy("Pawp.flf")                 // Height 9.
	Peaks             = lazy("Peaks.flf")                // Height 8.
	PeaksSlant        = lazy("Peaks Slant.flf")          // Height 6.
	Pebbles           = lazy("Pebbles.flf")              // Height 10.
	Pepper            = lazy("Pepper.flf")               // Height 4.
	Poison            = lazy("Poison.flf")               // Height 12.
	Puffy             = lazy("Puffy.flf")                // Height 8.
	Puzzle            = lazy("Puzzle.flf")               // Height 5.
	Rammstein         = lazy("Rammstein.flf")            // Height 7.
	Rectangles        = lazy("Rectangles.flf")           // Height 6.
	RedPhoenix        = lazy("Red Phoenix.flf")          // Height 7.
	Relief            = lazy("Relief.flf")               // Height 7.
	Relief2           = lazy("Relief2.flf")              // Height 7.
	Reverse           = lazy("Reverse.flf")              // Height 11.
	Roman             = lazy("Roman.flf")                // Height 10.
	Rotated           = lazy("Rotated.flf")              // Height 3.
	Rounded           = lazy("Rounded.flf")              // Height 7.
	RowanCap          = lazy("Rowan Cap.flf")            // Height 6.
	Rozzo             = lazy("Rozzo.flf")                // Height 7.
	Runic             = lazy("Runic.flf")                // Height 6.
	Runyc             = lazy("Runyc.flf")                // Height 6.
	SBlood            = lazy("S Blood.flf")              // Height 6.
	SantaClara        = lazy("Santa Clara.flf")          // Height 6.
	Script            = lazy("Script.flf")               // Height 7.
	Serifcap          = lazy("Serifcap.flf")             // Height 4.
	Shadow            = lazy("Shadow.flf")               // Height 5.
	Shimrod           = lazy("Shimrod.flf")              // Height 6.
	Short             = lazy("Short.flf")                // Height 3.
	SLScript          = lazy("SL Script.flf")            // Height 6.
	Slant             = lazy("Slant.flf")                // Height 6.
	SlantRelief       = lazy("Slant Relief.flf")         // Height 9.
	Slide             = lazy("Slide.flf")                // Height 6.
	Small             = lazy("Small.flf")                // Height 5.
	SmallCaps         = lazy("Small Caps.flf")           // Height 5.
	SmallIsometric1   = lazy("Small Isometric1.flf")     // Height 7.
	SmallKeyboard     = lazy("Small Keyboard.flf")       // Height 4.
	SmallPoison       = lazy("Small Poison.flf")         // Height 7.
	SmallScript       = lazy("Small Script.flf")         // Height 5.
	SmallShadow       = lazy("Small Shadow.flf")         // Height 4.
	SmallSlant        = lazy("Small Slant.flf")          // Height 5.
	SmallTengwar      = lazy("Small Tengwar.flf")        // Height 3.
	Soft              = lazy("Soft.flf")                 // Height 7.
	Speed             = lazy("Speed.flf")                // Height 6.
	Spliff            = lazy("Spliff.flf")               // Height 5.
	Stacey            = lazy("Stacey.flf")               // Height 7.
	Stampate          = lazy("Stampate.flf")             // Height 6.
	Stampatello       = lazy("Stampatello.flf")          // Height 6.
	Standard          = lazy("Standard.flf")             // Height 6.
	StarStrips        = lazy("Star Strips.flf")          // Height 9.
	StarWars          = lazy("Star Wars.flf")            // Height 7.
	Stellar           = lazy("Stellar.flf")              // Height 8.
	Stforek           = lazy("Stforek.flf")              // Height 4.
	StickLetters      = lazy("Stick Letters.flf")        // Height 4.
	Stop              = lazy("Stop.flf")                 // Height 7.
	Straight          = lazy("Straight.flf")             // Height 4.
	StrongerThanAll   = lazy("Stronger Than All.flf")    // Height 9.
	SubZero           = lazy("Sub-Zero.flf")             // Height 6.
	SwampLand         = lazy("Swamp Land.flf")           // Height 8.
	Swan              = lazy("Swan.flf")                 // Height 9.
	Sweet             = lazy("Sweet.flf")                // Height 13.
	Tanja             = lazy("Tanja.flf")                // Height 8.
	Tengwar           = lazy("Tengwar.flf")              // Height 10.
	Test1             = lazy("Test1.flf")                // Height 4.
	TheEdge           = lazy("The Edge.flf")             // Height 7.
	Thick             = lazy("Thick.flf")                // Height 5.
	Thin              = lazy("Thin.flf")                 // Height 6.
	THIS              = lazy("THIS.flf")                 // Height 7.
	Thorned           = lazy("Thorned.flf")              // Height 5.
	ThreePoint        = lazy("Three Point.flf")          // Height 3.
	Ticks             = lazy("Ticks.flf")                // Height 6.
	TicksSlant        = lazy("Ticks Slant.flf")          // Height 6.
	Tiles             = lazy("Tiles.flf")                // Height 8.
	TinkerToy         = lazy("Tinker-Toy.flf")           // Height 7.
	Tombstone         = lazy("Tombstone.flf")            // Height 5.
	Train             = lazy("Train.flf")                // Height 6.
	Trek              = lazy("Trek.flf")                 // Height 6.
	Tsalagi           = lazy("Tsalagi.flf")              // Height 5.
	Tubular           = lazy("Tubular.flf")              // Height 8.
	Twisted           = lazy("Twisted.flf")              // Height 8.
	TwoPoint          = lazy("Two Point.flf")            // Height 2.
	Univers           = lazy("Univers.flf")              // Height 11.
	USAFlag           = lazy("USA Flag.flf")             // Height 6.
	Varsity           = lazy("Varsity.flf")              // Height 7.
	Wavy              = lazy("Wavy.flf")                 // Height 4.
	Weird             = lazy("Weird.flf")                // Height 6.
	WetLetter         = lazy("Wet Letter.flf")           // Height 7.
	Whimsy            = lazy("Whimsy.flf")               // Height 10.
	Wow               = lazy("Wow.flf")                  // Height 1.
)

// All returns all fonts, sorted by name. The first call takes longer, because it loads them.
func All() []*ghostplay.FIGletFont {
	res := make([]*ghostplay.FIGletFont, len(all))
	for i, font := range all {
		res[i] = font()
	}
	return res
}

// ByHeight returns the fonts with the given height, sorted by name. Like [All], it loads all
// fonts.
func ByHeight(height int) []*ghostplay.FIGletFont {
	return slices.DeleteFunc(All(), func(f *ghostplay.FIGletFont) bool { return f.Height() != height })
}

func lazy(name string) func() *ghostplay.FIGletFont {
	font := sync.OnceValue(func() *ghostplay.FIGletFont {
		f, err := ghostplay.LoadFIGletFont(files, name)
		if err != nil {
			panic(err) // The files are embedded, and the tests load all of them.
		}
		return f
	})
	all = append(all, font)
	return font
}
