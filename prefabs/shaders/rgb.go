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

package shaders

import (
	gp "github.com/nivanov/ghostplay"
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

// RGB is a color or an amount of light. 1 is the full brightness of a channel, and light can be more.
type RGB struct{ R, G, B float32 }

// ToRGB returns the parts of a color, from 0 to 1.
func ToRGB(c gp.Color) RGB {
	return RGB{float32(c.R) / 255, float32(c.G) / 255, float32(c.B) / 255}
}

// BgOf returns the background color of a pixel. It is black if the pixel has none. Pixels on a canvas always
// have one.
func BgOf(px gp.Pixel) RGB {
	bg, _ := px.Bg()
	return ToRGB(bg)
}

// Add returns the sum of two lights.
func (a RGB) Add(b RGB) RGB { return RGB{a.R + b.R, a.G + b.G, a.B + b.B} }

// Mul returns the product of each channel. It is how a color looks in a light.
func (a RGB) Mul(b RGB) RGB { return RGB{a.R * b.R, a.G * b.G, a.B * b.B} }

// Scale returns a with f times the brightness.
func (a RGB) Scale(f float32) RGB { return RGB{a.R * f, a.G * f, a.B * f} }

// Mix returns a value between a, for part 0, and b, for part 1.
func (a RGB) Mix(b RGB, part float32) RGB { return a.Scale(1 - part).Add(b.Scale(part)) }

// Limit returns a with channels of at most the given value.
func (a RGB) Limit(most float32) RGB { return RGB{min(a.R, most), min(a.G, most), min(a.B, most)} }

// Color returns the closest color out of 64 steps per channel. Values outside of 0 to 1 are cut off. The
// engine only sends characters that have changed to the terminal, so without the steps the slightest flicker
// of a light would send all of them.
func (a RGB) Color() gp.Color {
	f := func(v float32) uint8 { return uint8(min(max(int(v*63.75+0.5)*4, 0), 255)) }
	return gp.NewColor(f(a.R), f(a.G), f(a.B))
}

// Shade returns px with other colors. The foreground of a space stays, because nobody sees it.
func Shade(px gp.Pixel, fg, bg RGB) gp.Pixel {
	if px.Char != ' ' {
		px = px.WithFg(fg.Color())
	}
	return px.WithBg(bg.Color())
}

// Mix returns a color between a, for part 0, and b, for part 1. Other parts are moved into this range. Unlike
// [gp.MixColors], it has only 64 steps per channel, see [RGB.Color].
func Mix(a, b gp.Color, part float32) gp.Color {
	return ToRGB(a).Mix(ToRGB(b), min(max(part, 0), 1)).Color()
}

// Gradient returns the color at a position from 0, for the first color, to 1, for the last one. Other
// positions are moved into this range. It panics if there are no colors.
func Gradient(colors []gp.Color, pos float32) gp.Color {
	switch len(colors) {
	case 0:
		panic("shaders: gradient needs at least one color")
	case 1:
		return colors[0]
	}
	f := min(max(pos, 0), 1) * float32(len(colors)-1)
	i := min(int(f), len(colors)-2)
	return Mix(colors[i], colors[i+1], f-float32(i))
}
