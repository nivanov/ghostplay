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

package ghostplay

import "slices"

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

// System colors.
var (
	ColorBlack   = Color{0, 0, 0}
	ColorMaroon  = Color{128, 0, 0}
	ColorGreen   = Color{0, 128, 0}
	ColorOlive   = Color{128, 128, 0}
	ColorNavy    = Color{0, 0, 128}
	ColorPurple  = Color{128, 0, 128}
	ColorTeal    = Color{0, 128, 128}
	ColorSilver  = Color{192, 192, 192}
	ColorGrey    = Color{128, 128, 128}
	ColorRed     = Color{255, 0, 0}
	ColorLime    = Color{0, 255, 0}
	ColorYellow  = Color{255, 255, 0}
	ColorBlue    = Color{0, 0, 255}
	ColorFuchsia = Color{255, 0, 255}
	ColorAqua    = Color{0, 255, 255}
	ColorWhite   = Color{255, 255, 255}
)

// Xterm colors. See https://www.ditig.com/256-colors-cheat-sheet.
var (
	ColorGrey0             = Color{0, 0, 0}
	ColorNavyBlue          = Color{0, 0, 95}
	ColorDarkBlue          = Color{0, 0, 135}
	ColorBlue3             = Color{0, 0, 175}
	ColorBlue31            = Color{0, 0, 215}
	ColorBlue1             = Color{0, 0, 255}
	ColorDarkGreen         = Color{0, 95, 0}
	ColorSteelBlue14       = Color{0, 95, 95}
	ColorSteelBlue14A      = Color{0, 95, 135}
	ColorSteelBlue14B      = Color{0, 95, 175}
	ColorDodgerBlue3       = Color{0, 95, 215}
	ColorDodgerBlue2       = Color{0, 95, 255}
	ColorGreen4            = Color{0, 135, 0}
	ColorSpringGreen4      = Color{0, 135, 95}
	ColorTurquoise4        = Color{0, 135, 135}
	ColorSteelBlue13       = Color{0, 135, 175}
	ColorSteelBlue13A      = Color{0, 135, 215}
	ColorDodgerBlue1       = Color{0, 135, 255}
	ColorGreen3            = Color{0, 175, 0}
	ColorSpringGreen3      = Color{0, 175, 95}
	ColorDarkCyan          = Color{0, 175, 135}
	ColorLightSeaGreen     = Color{0, 175, 175}
	ColorSteelBlue12       = Color{0, 175, 215}
	ColorSteelBlue11       = Color{0, 175, 255}
	ColorGreen3A           = Color{0, 215, 0}
	ColorSpringGreen3A     = Color{0, 215, 95}
	ColorSpringGreen2      = Color{0, 215, 135}
	ColorCyan3             = Color{0, 215, 175}
	ColorDarkTurquoise     = Color{0, 215, 215}
	ColorTurquoise2        = Color{0, 215, 255}
	ColorGreen1            = Color{0, 255, 0}
	ColorSpringGreen2A     = Color{0, 255, 95}
	ColorSpringGreen1      = Color{0, 255, 135}
	ColorMediumSpringGreen = Color{0, 255, 175}
	ColorCyan2             = Color{0, 255, 215}
	ColorCyan1             = Color{0, 255, 255}
	ColorDarkRed           = Color{95, 0, 0}
	ColorDeepPink4         = Color{95, 0, 95}
	ColorPurple4           = Color{95, 0, 135}
	ColorPurple4A          = Color{95, 0, 175}
	ColorPurple3           = Color{95, 0, 215}
	ColorBlueViolet        = Color{95, 0, 255}
	ColorOrange4           = Color{95, 95, 0}
	ColorGrey37            = Color{95, 95, 95}
	ColorMediumPurple34    = Color{95, 95, 135}
	ColorSlateBlue3        = Color{95, 95, 175}
	ColorSlateBlue3A       = Color{95, 95, 215}
	ColorRoyalBlue1        = Color{95, 95, 255}
	ColorChartreuse4       = Color{95, 135, 0}
	ColorDarkSeaGreen4     = Color{95, 135, 95}
	ColorPaleTurquoise4    = Color{95, 135, 135}
	ColorSteelBlue         = Color{95, 135, 175}
	ColorSteelBlue3        = Color{95, 135, 215}
	ColorCornflowerBlue    = Color{95, 135, 255}
	ColorChartreuse3       = Color{95, 175, 0}
	ColorDarkSeaGreen4A    = Color{95, 175, 95}
	ColorCadetBlue         = Color{95, 175, 135}
	ColorCadetBlue1        = Color{95, 175, 175}
	ColorSkyBlue1          = Color{95, 175, 215}
	ColorSteelBlue1        = Color{95, 175, 255}
	ColorChartreuse3A      = Color{95, 215, 0}
	ColorPaleGreen3        = Color{95, 215, 95}
	ColorSeaGreen3         = Color{95, 215, 135}
	ColorAquamarine3       = Color{95, 215, 175}
	ColorMediumTurquoise   = Color{95, 215, 215}
	ColorSteelBlue1A       = Color{95, 215, 255}
	ColorChartreuse2       = Color{95, 255, 0}
	ColorSeaGreen2         = Color{95, 255, 95}
	ColorSeaGreen1         = Color{95, 255, 135}
	ColorSeaGreen1A        = Color{95, 255, 175}
	ColorAquamarine1       = Color{95, 255, 215}
	ColorDarkSlateGray2    = Color{95, 255, 255}
	ColorDarkRed1          = Color{135, 0, 0}
	ColorDeepPink4A        = Color{135, 0, 95}
	ColorDarkMagenta       = Color{135, 0, 135}
	ColorDarkMagenta1      = Color{135, 0, 175}
	ColorDarkViolet        = Color{135, 0, 215}
	ColorPurple1           = Color{135, 0, 255}
	ColorOrange4A          = Color{135, 95, 0}
	ColorLightPink4        = Color{135, 95, 95}
	ColorPlum4             = Color{135, 95, 135}
	ColorMediumPurple33    = Color{135, 95, 175}
	ColorMediumPurple33A   = Color{135, 95, 215}
	ColorSlateBlue1        = Color{135, 95, 255}
	ColorYellow4           = Color{135, 135, 0}
	ColorWheat4            = Color{135, 135, 95}
	ColorGrey53            = Color{135, 135, 135}
	ColorLightSlateGrey    = Color{135, 135, 175}
	ColorMediumPurple3     = Color{135, 135, 215}
	ColorLightSlateBlue    = Color{135, 135, 255}
	ColorYellow4A          = Color{135, 175, 0}
	ColorDarkOliveGreen3   = Color{135, 175, 95}
	ColorDarkSeaGreen      = Color{135, 175, 135}
	ColorLightSkyBlue3     = Color{135, 175, 175}
	ColorLightSkyBlue3A    = Color{135, 175, 215}
	ColorSkyBlue12         = Color{135, 175, 255}
	ColorChartreuse2A      = Color{135, 215, 0}
	ColorDarkOliveGreen3A  = Color{135, 215, 95}
	ColorPaleGreen3A       = Color{135, 215, 135}
	ColorDarkSeaGreen3     = Color{135, 215, 175}
	ColorDarkSlateGray3    = Color{135, 215, 215}
	ColorSkyBlue11         = Color{135, 215, 255}
	ColorChartreuse1       = Color{135, 255, 0}
	ColorLightGreen        = Color{135, 255, 95}
	ColorLightGreen1       = Color{135, 255, 135}
	ColorPaleGreen1        = Color{135, 255, 175}
	ColorAquamarine1A      = Color{135, 255, 215}
	ColorDarkSlateGray1    = Color{135, 255, 255}
	ColorRed3              = Color{175, 0, 0}
	ColorDeepPink4B        = Color{175, 0, 95}
	ColorMediumVioletRed   = Color{175, 0, 135}
	ColorMagenta3          = Color{175, 0, 175}
	ColorDarkViolet1       = Color{175, 0, 215}
	ColorPurple2           = Color{175, 0, 255}
	ColorDarkOrange3       = Color{175, 95, 0}
	ColorIndianRed         = Color{175, 95, 95}
	ColorHotPink3          = Color{175, 95, 135}
	ColorMediumOrchid3     = Color{175, 95, 175}
	ColorMediumOrchid      = Color{175, 95, 215}
	ColorMediumPurple32    = Color{175, 95, 255}
	ColorDarkGoldenRod     = Color{175, 135, 0}
	ColorLightSalmon3      = Color{175, 135, 95}
	ColorRosyBrown         = Color{175, 135, 135}
	ColorGrey63            = Color{175, 135, 175}
	ColorMediumPurple32A   = Color{175, 135, 215}
	ColorMediumPurple31    = Color{175, 135, 255}
	ColorGold3             = Color{175, 175, 0}
	ColorDarkKhaki         = Color{175, 175, 95}
	ColorNavajoWhite3      = Color{175, 175, 135}
	ColorGrey69            = Color{175, 175, 175}
	ColorLightSteelBlue3   = Color{175, 175, 215}
	ColorLightSteelBlue    = Color{175, 175, 255}
	ColorYellow3           = Color{175, 215, 0}
	ColorDarkOliveGreen3B  = Color{175, 215, 95}
	ColorDarkSeaGreen3A    = Color{175, 215, 135}
	ColorDarkSeaGreen2     = Color{175, 215, 175}
	ColorLightCyan3        = Color{175, 215, 215}
	ColorLightSkyblue1     = Color{175, 215, 255}
	ColorGreenYellow       = Color{175, 255, 0}
	ColorDarkOliveGreen2   = Color{175, 255, 95}
	ColorPaleGreen1A       = Color{175, 255, 135}
	ColorDarkSeaGreen2A    = Color{175, 255, 175}
	ColorDarkSeaGreen1     = Color{175, 255, 215}
	ColorPaleTurquoise1    = Color{175, 255, 255}
	ColorRed3A             = Color{215, 0, 0}
	ColorDeepPink3         = Color{215, 0, 95}
	ColorDeepPink3A        = Color{215, 0, 135}
	ColorMagenta3A         = Color{215, 0, 175}
	ColorMagenta3B         = Color{215, 0, 215}
	ColorMagenta2          = Color{215, 0, 255}
	ColorDarkOrange3A      = Color{215, 95, 0}
	ColorIndianRed1        = Color{215, 95, 95}
	ColorHotPink3A         = Color{215, 95, 135}
	ColorHotPink2          = Color{215, 95, 175}
	ColorOrchid            = Color{215, 95, 215}
	ColorMediumOrchid1     = Color{215, 95, 255}
	ColorOrange3           = Color{215, 135, 0}
	ColorLightSalmon3A     = Color{215, 135, 95}
	ColorLightPink3        = Color{215, 135, 135}
	ColorPink3             = Color{215, 135, 175}
	ColorPlum3             = Color{215, 135, 215}
	ColorViolet            = Color{215, 135, 255}
	ColorGold3A            = Color{215, 175, 0}
	ColorLightGoldenRod3   = Color{215, 175, 95}
	ColorTan               = Color{215, 175, 135}
	ColorMistyRose3        = Color{215, 175, 175}
	ColorThistle3          = Color{215, 175, 215}
	ColorPlum2             = Color{215, 175, 255}
	ColorYellow3A          = Color{215, 215, 0}
	ColorKhaki3            = Color{215, 215, 95}
	ColorLightGoldenRod2   = Color{215, 215, 135}
	ColorLightYellow3      = Color{215, 215, 175}
	ColorGrey84            = Color{215, 215, 215}
	ColorLightSteelBlue1   = Color{215, 215, 255}
	ColorYellow2           = Color{215, 255, 0}
	ColorDarkOliveGreen1   = Color{215, 255, 95}
	ColorDarkOliveGreen1A  = Color{215, 255, 135}
	ColorDarkSeaGreen1A    = Color{215, 255, 175}
	ColorHoneydew2         = Color{215, 255, 215}
	ColorLightCyan1        = Color{215, 255, 255}
	ColorRed1              = Color{255, 0, 0}
	ColorDeepPink2         = Color{255, 0, 95}
	ColorDeepPink1         = Color{255, 0, 135}
	ColorDeepPink1A        = Color{255, 0, 175}
	ColorMagenta2A         = Color{255, 0, 215}
	ColorMagenta1          = Color{255, 0, 255}
	ColorOrangeRed1        = Color{255, 95, 0}
	ColorIndianRed1A       = Color{255, 95, 95}
	ColorIndianRed1B       = Color{255, 95, 135}
	ColorHotPink           = Color{255, 95, 175}
	ColorHotPink1          = Color{255, 95, 215}
	ColorMediumOrchid1A    = Color{255, 95, 255}
	ColorDarkOrange        = Color{255, 135, 0}
	ColorSalmon1           = Color{255, 135, 95}
	ColorLightCoral        = Color{255, 135, 135}
	ColorHotPink31         = Color{255, 135, 175}
	ColorOrchid2           = Color{255, 135, 215}
	ColorOrchid1           = Color{255, 135, 255}
	ColorOrange1           = Color{255, 175, 0}
	ColorSandyBrown        = Color{255, 175, 95}
	ColorLightSalmon1      = Color{255, 175, 135}
	ColorLightPink1        = Color{255, 175, 175}
	ColorPink1             = Color{255, 175, 215}
	ColorPlum1             = Color{255, 175, 255}
	ColorGold1             = Color{255, 215, 0}
	ColorLightGoldenRod2B  = Color{255, 215, 95}
	ColorLightGoldenRod2A  = Color{255, 215, 135}
	ColorNavajoWhite1      = Color{255, 215, 175}
	ColorMistyRose1        = Color{255, 215, 215}
	ColorThistle1          = Color{255, 215, 255}
	ColorYellow1           = Color{255, 255, 0}
	ColorLightGoldenRod1   = Color{255, 255, 95}
	ColorKhaki1            = Color{255, 255, 135}
	ColorWheat1            = Color{255, 255, 175}
	ColorCornSilk1         = Color{255, 255, 215}
	ColorGrey100           = Color{255, 255, 255}
	ColorGrey3             = Color{8, 8, 8}
	ColorGrey7             = Color{18, 18, 18}
	ColorGrey11            = Color{28, 28, 28}
	ColorGrey15            = Color{38, 38, 38}
	ColorGrey19            = Color{48, 48, 48}
	ColorGrey23            = Color{58, 58, 58}
	ColorGrey27            = Color{68, 68, 68}
	ColorGrey30            = Color{78, 78, 78}
	ColorGrey35            = Color{88, 88, 88}
	ColorGrey39            = Color{98, 98, 98}
	ColorGrey42            = Color{108, 108, 108}
	ColorGrey46            = Color{118, 118, 118}
	ColorGrey50            = Color{128, 128, 128}
	ColorGrey54            = Color{138, 138, 138}
	ColorGrey58            = Color{148, 148, 148}
	ColorGrey62            = Color{158, 158, 158}
	ColorGrey66            = Color{168, 168, 168}
	ColorGrey70            = Color{178, 178, 178}
	ColorGrey74            = Color{188, 188, 188}
	ColorGrey78            = Color{198, 198, 198}
	ColorGrey82            = Color{208, 208, 208}
	ColorGrey85            = Color{218, 218, 218}
	ColorGrey89            = Color{228, 228, 228}
	ColorGrey93            = Color{238, 238, 238}
	ColorDfltBg            = Color{17, 17, 17}
)

// Basic grays.
var (
	ColorGray0 = Color{0, 0, 0}
	ColorGray1 = Color{17, 17, 17}
	ColorGray2 = Color{34, 34, 34}
	ColorGray3 = Color{51, 51, 51}
	ColorGray4 = Color{68, 68, 68}
	ColorGray5 = Color{85, 85, 85}
	ColorGray6 = Color{102, 102, 102}
	ColorGray7 = Color{119, 119, 119}
	ColorGray8 = Color{136, 136, 136}
	ColorGray9 = Color{153, 153, 153}
	ColorGrayA = Color{170, 170, 170}
	ColorGrayB = Color{187, 187, 187}
	ColorGrayC = Color{204, 204, 204}
	ColorGrayD = Color{221, 221, 221}
	ColorGrayE = Color{238, 238, 238}
	ColorGrayF = Color{255, 255, 255}
)

// Dark grays from 0x101010 to 0x1f1f1f.
var (
	ColorGray10 = Color{16, 16, 16}
	ColorGray11 = Color{17, 17, 17}
	ColorGray12 = Color{18, 18, 18}
	ColorGray13 = Color{19, 19, 19}
	ColorGray14 = Color{20, 20, 20}
	ColorGray15 = Color{21, 21, 21}
	ColorGray16 = Color{22, 22, 22}
	ColorGray17 = Color{23, 23, 23}
	ColorGray18 = Color{24, 24, 24}
	ColorGray19 = Color{25, 25, 25}
	ColorGray1A = Color{26, 26, 26}
	ColorGray1B = Color{27, 27, 27}
	ColorGray1C = Color{28, 28, 28}
	ColorGray1D = Color{29, 29, 29}
	ColorGray1E = Color{30, 30, 30}
	ColorGray1F = Color{31, 31, 31}
)

// X11 colors. See https://en.wikipedia.org/wiki/X11_color_names.
var (
	ColorX11LightSalmon          = Color{255, 160, 122}
	ColorX11Salmon               = Color{250, 128, 114}
	ColorX11DarkSalmon           = Color{233, 150, 122}
	ColorX11LightCoral           = Color{240, 128, 128}
	ColorX11IndianRed            = Color{205, 92, 92}
	ColorX11Crimson              = Color{220, 20, 60}
	ColorX11FireBrick            = Color{178, 34, 34}
	ColorX11Red                  = Color{255, 0, 0}
	ColorX11DarkRed              = Color{139, 0, 0}
	ColorX11Coral                = Color{255, 127, 80}
	ColorX11Tomato               = Color{255, 99, 71}
	ColorX11OrangeRed            = Color{255, 69, 0}
	ColorX11Gold                 = Color{255, 215, 0}
	ColorX11Orange               = Color{255, 165, 0}
	ColorX11DarkOrange           = Color{255, 140, 0}
	ColorX11Gainsboro            = Color{220, 220, 220}
	ColorX11LightGray            = Color{211, 211, 211}
	ColorX11Silver               = Color{192, 192, 192}
	ColorX11DarkGray             = Color{169, 169, 169}
	ColorX11Gray                 = Color{128, 128, 128}
	ColorX11DimGray              = Color{105, 105, 105}
	ColorX11LightSlateGray       = Color{119, 136, 153}
	ColorX11SlateGray            = Color{112, 128, 144}
	ColorX11DarkSlateGray        = Color{47, 79, 79}
	ColorX11Black                = Color{0, 0, 0}
	ColorX11CornSilk             = Color{255, 248, 220}
	ColorX11BlanchedAlmond       = Color{255, 235, 205}
	ColorX11Bisque               = Color{255, 228, 196}
	ColorX11NavajoWhite          = Color{255, 222, 173}
	ColorX11Wheat                = Color{245, 222, 179}
	ColorX11BurlyWood            = Color{222, 184, 135}
	ColorX11Tan                  = Color{210, 180, 140}
	ColorX11RosyBrown            = Color{188, 143, 143}
	ColorX11SandyBrown           = Color{244, 164, 96}
	ColorX11GoldenRod            = Color{218, 165, 32}
	ColorX11Peru                 = Color{205, 133, 63}
	ColorX11Chocolate            = Color{210, 105, 30}
	ColorX11SaddleBrown          = Color{139, 69, 19}
	ColorX11Sienna               = Color{160, 82, 45}
	ColorX11Brown                = Color{165, 42, 42}
	ColorX11Maroon               = Color{128, 0, 0}
	ColorX11White                = Color{255, 255, 255}
	ColorX11Snow                 = Color{255, 250, 250}
	ColorX11HoneyDew             = Color{240, 255, 240}
	ColorX11MintCream            = Color{245, 255, 250}
	ColorX11Azure                = Color{240, 255, 255}
	ColorX11AliceBlue            = Color{240, 248, 255}
	ColorX11GhostWhite           = Color{248, 248, 255}
	ColorX11WhiteSmoke           = Color{245, 245, 245}
	ColorX11SeaShell             = Color{255, 245, 238}
	ColorX11Beige                = Color{245, 245, 220}
	ColorX11OldLace              = Color{253, 245, 230}
	ColorX11FloralWhite          = Color{255, 250, 240}
	ColorX11Ivory                = Color{255, 255, 240}
	ColorX11AntiqueWhite         = Color{250, 235, 215}
	ColorX11Linen                = Color{250, 240, 230}
	ColorX11LavenderBlush        = Color{255, 240, 245}
	ColorX11MistyRose            = Color{255, 228, 225}
	ColorX11Pink                 = Color{255, 192, 203}
	ColorX11LightPink            = Color{255, 182, 193}
	ColorX11HotPink              = Color{255, 105, 180}
	ColorX11DeepPink             = Color{255, 20, 147}
	ColorX11PaleVioletRed        = Color{219, 112, 147}
	ColorX11MediumVioletRed      = Color{199, 21, 133}
	ColorX11Lavender             = Color{230, 230, 250}
	ColorX11Thistle              = Color{216, 191, 216}
	ColorX11Plum                 = Color{221, 160, 221}
	ColorX11Violet               = Color{238, 130, 238}
	ColorX11Orchid               = Color{218, 112, 214}
	ColorX11Fuchsia              = Color{255, 0, 255}
	ColorX11Magenta              = Color{255, 0, 255}
	ColorX11MediumOrchid         = Color{186, 85, 211}
	ColorX11MediumPurple         = Color{147, 112, 219}
	ColorX11BlueViolet           = Color{138, 43, 226}
	ColorX11DarkViolet           = Color{148, 0, 211}
	ColorX11DarkOrchid           = Color{153, 50, 204}
	ColorX11DarkMagenta          = Color{139, 0, 139}
	ColorX11Purple               = Color{128, 0, 128}
	ColorX11Indigo               = Color{75, 0, 130}
	ColorX11PowderBlue           = Color{176, 224, 230}
	ColorX11LightBlue            = Color{173, 216, 230}
	ColorX11LightSkyBlue         = Color{135, 206, 250}
	ColorX11SkyBlue              = Color{135, 206, 235}
	ColorX11DeepSkyBlue          = Color{0, 191, 255}
	ColorX11LightSteelBlue       = Color{176, 196, 222}
	ColorX11DodgerBlue           = Color{30, 144, 255}
	ColorX11CornFlowerBlue       = Color{100, 149, 237}
	ColorX11SteelBlue            = Color{70, 130, 180}
	ColorX11RoyalBlue            = Color{65, 105, 225}
	ColorX11Blue                 = Color{0, 0, 255}
	ColorX11MediumBlue           = Color{0, 0, 205}
	ColorX11DarkBlue             = Color{0, 0, 139}
	ColorX11Navy                 = Color{0, 0, 128}
	ColorX11MidnightBlue         = Color{25, 25, 112}
	ColorX11MediumSlateBlue      = Color{123, 104, 238}
	ColorX11SlateBlue            = Color{106, 90, 205}
	ColorX11DarkSlateBlue        = Color{72, 61, 139}
	ColorX11LightCyan            = Color{224, 255, 255}
	ColorX11Cyan                 = Color{0, 255, 255}
	ColorX11Aqua                 = Color{0, 255, 255}
	ColorX11Aquamarine           = Color{127, 255, 212}
	ColorX11MediumAquamarine     = Color{102, 205, 170}
	ColorX11PaleTurquoise        = Color{175, 238, 238}
	ColorX11Turquoise            = Color{64, 224, 208}
	ColorX11MediumTurquoise      = Color{72, 209, 204}
	ColorX11DarkTurquoise        = Color{0, 206, 209}
	ColorX11LightSeaGreen        = Color{32, 178, 170}
	ColorX11CadetBlue            = Color{95, 158, 160}
	ColorX11DarkCyan             = Color{0, 139, 139}
	ColorX11Teal                 = Color{0, 128, 128}
	ColorX11LawnGreen            = Color{124, 252, 0}
	ColorX11Chartreuse           = Color{127, 255, 0}
	ColorX11LimeGreen            = Color{50, 205, 50}
	ColorX11Lime                 = Color{0, 255, 0}
	ColorX11ForestGreen          = Color{34, 139, 34}
	ColorX11Green                = Color{0, 128, 0}
	ColorX11DarkGreen            = Color{0, 100, 0}
	ColorX11GreenYellow          = Color{173, 255, 47}
	ColorX11YellowGreen          = Color{154, 205, 50}
	ColorX11SpringGreen          = Color{0, 255, 127}
	ColorX11MediumSpringGreen    = Color{0, 250, 154}
	ColorX11LightGreen           = Color{144, 238, 144}
	ColorX11PaleGreen            = Color{152, 251, 152}
	ColorX11DarkSeaGreen         = Color{143, 188, 143}
	ColorX11MediumSeaGreen       = Color{60, 179, 113}
	ColorX11SeaGreen             = Color{46, 139, 87}
	ColorX11Olive                = Color{128, 128, 0}
	ColorX11DarkOliveGreen       = Color{85, 107, 47}
	ColorX11OliveDrab            = Color{107, 142, 35}
	ColorX11LightYellow          = Color{255, 255, 224}
	ColorX11LemonChiffon         = Color{255, 250, 205}
	ColorX11LightGoldenRodYellow = Color{250, 250, 210}
	ColorX11PapayaWhip           = Color{255, 239, 213}
	ColorX11Moccasin             = Color{255, 228, 181}
	ColorX11PeachPuff            = Color{255, 218, 185}
	ColorX11PaleGoldenRod        = Color{238, 232, 170}
	ColorX11Khaki                = Color{240, 230, 140}
	ColorX11DarkKhaki            = Color{189, 183, 107}
	ColorX11Yellow               = Color{255, 255, 0}
)

// ColorsX11Reds has the X11 reds, sorted by RGB value.
var ColorsX11Reds = sortedColors(
	ColorX11LightSalmon,
	ColorX11Salmon,
	ColorX11DarkSalmon,
	ColorX11LightCoral,
	ColorX11IndianRed,
	ColorX11Crimson,
	ColorX11FireBrick,
	ColorX11Red,
	ColorX11DarkRed,
)

// ColorsX11Oranges has the X11 oranges, sorted by RGB value.
var ColorsX11Oranges = sortedColors(
	ColorX11Coral,
	ColorX11Tomato,
	ColorX11OrangeRed,
	ColorX11Gold,
	ColorX11Orange,
	ColorX11DarkOrange,
)

// ColorsXtermAll has all xterm colors, without the system colors, sorted by RGB value.
var ColorsXtermAll = sortedColors(
	ColorGrey0,
	ColorNavyBlue,
	ColorDarkBlue,
	ColorBlue3,
	ColorBlue31,
	ColorBlue1,
	ColorDarkGreen,
	ColorSteelBlue14,
	ColorSteelBlue14A,
	ColorSteelBlue14B,
	ColorDodgerBlue3,
	ColorDodgerBlue2,
	ColorGreen4,
	ColorSpringGreen4,
	ColorTurquoise4,
	ColorSteelBlue13,
	ColorSteelBlue13A,
	ColorDodgerBlue1,
	ColorGreen3,
	ColorSpringGreen3,
	ColorDarkCyan,
	ColorLightSeaGreen,
	ColorSteelBlue12,
	ColorSteelBlue11,
	ColorGreen3A,
	ColorSpringGreen3A,
	ColorSpringGreen2,
	ColorCyan3,
	ColorDarkTurquoise,
	ColorTurquoise2,
	ColorGreen1,
	ColorSpringGreen2A,
	ColorSpringGreen1,
	ColorMediumSpringGreen,
	ColorCyan2,
	ColorCyan1,
	ColorDarkRed,
	ColorDeepPink4,
	ColorPurple4,
	ColorPurple4A,
	ColorPurple3,
	ColorBlueViolet,
	ColorOrange4,
	ColorGrey37,
	ColorMediumPurple34,
	ColorSlateBlue3,
	ColorSlateBlue3A,
	ColorRoyalBlue1,
	ColorChartreuse4,
	ColorDarkSeaGreen4,
	ColorPaleTurquoise4,
	ColorSteelBlue,
	ColorSteelBlue3,
	ColorCornflowerBlue,
	ColorChartreuse3,
	ColorDarkSeaGreen4A,
	ColorCadetBlue,
	ColorCadetBlue1,
	ColorSkyBlue1,
	ColorSteelBlue1,
	ColorChartreuse3A,
	ColorPaleGreen3,
	ColorSeaGreen3,
	ColorAquamarine3,
	ColorMediumTurquoise,
	ColorSteelBlue1A,
	ColorChartreuse2,
	ColorSeaGreen2,
	ColorSeaGreen1,
	ColorSeaGreen1A,
	ColorAquamarine1,
	ColorDarkSlateGray2,
	ColorDarkRed1,
	ColorDeepPink4A,
	ColorDarkMagenta,
	ColorDarkMagenta1,
	ColorDarkViolet,
	ColorPurple1,
	ColorOrange4A,
	ColorLightPink4,
	ColorPlum4,
	ColorMediumPurple33,
	ColorMediumPurple33A,
	ColorSlateBlue1,
	ColorYellow4,
	ColorWheat4,
	ColorGrey53,
	ColorLightSlateGrey,
	ColorMediumPurple3,
	ColorLightSlateBlue,
	ColorYellow4A,
	ColorDarkOliveGreen3,
	ColorDarkSeaGreen,
	ColorLightSkyBlue3,
	ColorLightSkyBlue3A,
	ColorSkyBlue12,
	ColorChartreuse2A,
	ColorDarkOliveGreen3A,
	ColorPaleGreen3A,
	ColorDarkSeaGreen3,
	ColorDarkSlateGray3,
	ColorSkyBlue11,
	ColorChartreuse1,
	ColorLightGreen,
	ColorLightGreen1,
	ColorPaleGreen1,
	ColorAquamarine1A,
	ColorDarkSlateGray1,
	ColorRed3,
	ColorDeepPink4B,
	ColorMediumVioletRed,
	ColorMagenta3,
	ColorDarkViolet1,
	ColorPurple2,
	ColorDarkOrange3,
	ColorIndianRed,
	ColorHotPink3,
	ColorMediumOrchid3,
	ColorMediumOrchid,
	ColorMediumPurple32,
	ColorDarkGoldenRod,
	ColorLightSalmon3,
	ColorRosyBrown,
	ColorGrey63,
	ColorMediumPurple32A,
	ColorMediumPurple31,
	ColorGold3,
	ColorDarkKhaki,
	ColorNavajoWhite3,
	ColorGrey69,
	ColorLightSteelBlue3,
	ColorLightSteelBlue,
	ColorYellow3,
	ColorDarkOliveGreen3B,
	ColorDarkSeaGreen3A,
	ColorDarkSeaGreen2,
	ColorLightCyan3,
	ColorLightSkyblue1,
	ColorGreenYellow,
	ColorDarkOliveGreen2,
	ColorPaleGreen1A,
	ColorDarkSeaGreen2A,
	ColorDarkSeaGreen1,
	ColorPaleTurquoise1,
	ColorRed3A,
	ColorDeepPink3,
	ColorDeepPink3A,
	ColorMagenta3A,
	ColorMagenta3B,
	ColorMagenta2,
	ColorDarkOrange3A,
	ColorIndianRed1,
	ColorHotPink3A,
	ColorHotPink2,
	ColorOrchid,
	ColorMediumOrchid1,
	ColorOrange3,
	ColorLightSalmon3A,
	ColorLightPink3,
	ColorPink3,
	ColorPlum3,
	ColorViolet,
	ColorGold3A,
	ColorLightGoldenRod3,
	ColorTan,
	ColorMistyRose3,
	ColorThistle3,
	ColorPlum2,
	ColorYellow3A,
	ColorKhaki3,
	ColorLightGoldenRod2,
	ColorLightYellow3,
	ColorGrey84,
	ColorLightSteelBlue1,
	ColorYellow2,
	ColorDarkOliveGreen1,
	ColorDarkOliveGreen1A,
	ColorDarkSeaGreen1A,
	ColorHoneydew2,
	ColorLightCyan1,
	ColorRed1,
	ColorDeepPink2,
	ColorDeepPink1,
	ColorDeepPink1A,
	ColorMagenta2A,
	ColorMagenta1,
	ColorOrangeRed1,
	ColorIndianRed1A,
	ColorIndianRed1B,
	ColorHotPink,
	ColorHotPink1,
	ColorMediumOrchid1A,
	ColorDarkOrange,
	ColorSalmon1,
	ColorLightCoral,
	ColorHotPink31,
	ColorOrchid2,
	ColorOrchid1,
	ColorOrange1,
	ColorSandyBrown,
	ColorLightSalmon1,
	ColorLightPink1,
	ColorPink1,
	ColorPlum1,
	ColorGold1,
	ColorLightGoldenRod2B,
	ColorLightGoldenRod2A,
	ColorNavajoWhite1,
	ColorMistyRose1,
	ColorThistle1,
	ColorYellow1,
	ColorLightGoldenRod1,
	ColorKhaki1,
	ColorWheat1,
	ColorCornSilk1,
	ColorGrey100,
	ColorGrey3,
	ColorGrey7,
	ColorGrey11,
	ColorGrey15,
	ColorGrey19,
	ColorGrey23,
	ColorGrey27,
	ColorGrey30,
	ColorGrey35,
	ColorGrey39,
	ColorGrey42,
	ColorGrey46,
	ColorGrey50,
	ColorGrey54,
	ColorGrey58,
	ColorGrey62,
	ColorGrey66,
	ColorGrey70,
	ColorGrey74,
	ColorGrey78,
	ColorGrey82,
	ColorGrey85,
	ColorGrey89,
	ColorGrey93,
)

// ColorsX11Grays has the X11 grays, sorted by RGB value.
var ColorsX11Grays = sortedColors(
	ColorX11Gainsboro,
	ColorX11LightGray,
	ColorX11Silver,
	ColorX11DarkGray,
	ColorX11Gray,
	ColorX11DimGray,
	ColorX11LightSlateGray,
	ColorX11SlateGray,
	ColorX11DarkSlateGray,
	ColorX11Black,
)

// ColorsX11Browns has the X11 browns, sorted by RGB value.
var ColorsX11Browns = sortedColors(
	ColorX11CornSilk,
	ColorX11BlanchedAlmond,
	ColorX11Bisque,
	ColorX11NavajoWhite,
	ColorX11Wheat,
	ColorX11BurlyWood,
	ColorX11Tan,
	ColorX11RosyBrown,
	ColorX11SandyBrown,
	ColorX11GoldenRod,
	ColorX11Peru,
	ColorX11Chocolate,
	ColorX11SaddleBrown,
	ColorX11Sienna,
	ColorX11Brown,
	ColorX11Maroon,
)

// ColorsX11Whites has the X11 whites, sorted by RGB value.
var ColorsX11Whites = sortedColors(
	ColorX11White,
	ColorX11Snow,
	ColorX11HoneyDew,
	ColorX11MintCream,
	ColorX11Azure,
	ColorX11AliceBlue,
	ColorX11GhostWhite,
	ColorX11WhiteSmoke,
	ColorX11SeaShell,
	ColorX11Beige,
	ColorX11OldLace,
	ColorX11FloralWhite,
	ColorX11Ivory,
	ColorX11AntiqueWhite,
	ColorX11Linen,
	ColorX11LavenderBlush,
	ColorX11MistyRose,
)

// ColorsX11Pinks has the X11 pinks, sorted by RGB value.
var ColorsX11Pinks = sortedColors(
	ColorX11Pink,
	ColorX11LightPink,
	ColorX11HotPink,
	ColorX11DeepPink,
	ColorX11PaleVioletRed,
	ColorX11MediumVioletRed,
)

// ColorsX11Purples has the X11 purples, sorted by RGB value.
var ColorsX11Purples = sortedColors(
	ColorX11Lavender,
	ColorX11Thistle,
	ColorX11Plum,
	ColorX11Violet,
	ColorX11Orchid,
	ColorX11Fuchsia,
	ColorX11Magenta,
	ColorX11MediumOrchid,
	ColorX11MediumPurple,
	ColorX11BlueViolet,
	ColorX11DarkViolet,
	ColorX11DarkOrchid,
	ColorX11DarkMagenta,
	ColorX11Purple,
	ColorX11Indigo,
)

// ColorsX11Blues has the X11 blues, sorted by RGB value.
var ColorsX11Blues = sortedColors(
	ColorX11PowderBlue,
	ColorX11LightBlue,
	ColorX11LightSkyBlue,
	ColorX11SkyBlue,
	ColorX11DeepSkyBlue,
	ColorX11LightSteelBlue,
	ColorX11DodgerBlue,
	ColorX11CornFlowerBlue,
	ColorX11SteelBlue,
	ColorX11RoyalBlue,
	ColorX11Blue,
	ColorX11MediumBlue,
	ColorX11DarkBlue,
	ColorX11Navy,
	ColorX11MidnightBlue,
	ColorX11MediumSlateBlue,
	ColorX11SlateBlue,
	ColorX11DarkSlateBlue,
)

// ColorsX11Cyans has the X11 cyans, sorted by RGB value.
var ColorsX11Cyans = sortedColors(
	ColorX11LightCyan,
	ColorX11Cyan,
	ColorX11Aqua,
	ColorX11Aquamarine,
	ColorX11MediumAquamarine,
	ColorX11PaleTurquoise,
	ColorX11Turquoise,
	ColorX11MediumTurquoise,
	ColorX11DarkTurquoise,
	ColorX11LightSeaGreen,
	ColorX11CadetBlue,
	ColorX11DarkCyan,
	ColorX11Teal,
)

// ColorsX11Greens has the X11 greens, sorted by RGB value.
var ColorsX11Greens = sortedColors(
	ColorX11LawnGreen,
	ColorX11Chartreuse,
	ColorX11LimeGreen,
	ColorX11Lime,
	ColorX11ForestGreen,
	ColorX11Green,
	ColorX11DarkGreen,
	ColorX11GreenYellow,
	ColorX11YellowGreen,
	ColorX11SpringGreen,
	ColorX11MediumSpringGreen,
	ColorX11LightGreen,
	ColorX11PaleGreen,
	ColorX11DarkSeaGreen,
	ColorX11MediumSeaGreen,
	ColorX11SeaGreen,
	ColorX11Olive,
	ColorX11DarkOliveGreen,
	ColorX11OliveDrab,
)

// ColorsX11Yellows has the X11 yellows, sorted by RGB value.
var ColorsX11Yellows = sortedColors(
	ColorX11LightYellow,
	ColorX11LemonChiffon,
	ColorX11LightGoldenRodYellow,
	ColorX11PapayaWhip,
	ColorX11Moccasin,
	ColorX11PeachPuff,
	ColorX11PaleGoldenRod,
	ColorX11Khaki,
	ColorX11DarkKhaki,
	ColorX11Yellow,
)

// ColorsX11All has all X11 colors, group by group.
var ColorsX11All = slices.Concat(
	ColorsX11Whites,
	ColorsX11Cyans,
	ColorsX11Oranges,
	ColorsX11Yellows,
	ColorsX11Reds,
	ColorsX11Purples,
	ColorsX11Greens,
	ColorsX11Browns,
	ColorsX11Blues,
	ColorsX11Pinks,
	ColorsX11Grays,
)

// ColorsX11Groups has the groups of X11 colors.
var ColorsX11Groups = [][]Color{
	ColorsX11Reds,
	ColorsX11Grays,
	ColorsX11Pinks,
	ColorsX11Cyans,
	ColorsX11Blues,
	ColorsX11Browns,
	ColorsX11Greens,
	ColorsX11Oranges,
	ColorsX11Purples,
	ColorsX11Whites,
	ColorsX11Yellows,
}

// ColorsSystem has the system colors, in the order of the xterm 256-color table.
var ColorsSystem = []Color{
	ColorBlack,
	ColorMaroon,
	ColorGreen,
	ColorOlive,
	ColorNavy,
	ColorPurple,
	ColorTeal,
	ColorSilver,
	ColorGrey,
	ColorRed,
	ColorLime,
	ColorYellow,
	ColorBlue,
	ColorFuchsia,
	ColorAqua,
	ColorWhite,
}

func sortedColors(colors ...Color) []Color {
	slices.SortFunc(colors, Color.Compare)
	return colors
}
