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

import "testing"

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

func TestSystemFont(t *testing.T) {
	if h := SystemFont.Height(); h != 1 {
		t.Errorf("Height() = %d, want 1", h)
	}
	if b, w := SystemFont.Baseline(), SystemFont.MaxWidth(); b != 1 || w != 1 {
		t.Errorf("Baseline() = %d and MaxWidth() = %d, want 1 and 1", b, w)
	}
	const text = "Go, Змейка!"
	img, imgBg := SystemFont.Render(text, ColorLime), SystemFont.RenderBg(text, ColorLime, ColorNavy)
	checkImage(t, "Render", img, text)
	checkImage(t, "RenderBg", imgBg, text)
	for x, ch := range []rune(text) {
		if got, want := img.Pixel(x, 0), NewPixel(ch, ColorLime); got != want {
			t.Errorf("Render: pixel %d is %v, want %v", x, got, want)
		}
		if got, want := imgBg.Pixel(x, 0), NewPixelBg(ch, ColorLime, ColorNavy); got != want {
			t.Errorf("RenderBg: pixel %d is %v, want %v", x, got, want)
		}
	}
}

// Labels start with an empty text in some games.
func TestSystemFontEmpty(t *testing.T) {
	img := SystemFont.Render("", ColorWhite)
	if img.Width() != 0 {
		t.Errorf("width is %d, want 0", img.Width())
	}
	img.TrimBg()
	NewCanvas(MustDim(2, 2), NewPixel('.', ColorWhite)).DrawImage(img, 0, 0, 0)
}

// The text is from CPFontsExample.
func TestSystemFontRenderText(t *testing.T) {
	const text = `
Rendering multi-line text
using system font with RIGHT (1) alignment.
`
	checkImage(t, "right", RenderText(SystemFont, text, ColorWhite, AlignRight),
		"                  Rendering multi-line text",
		"using system font with RIGHT (1) alignment.")
}
