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

import (
	"slices"
	"testing"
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

func TestTitlePanelSprite(t *testing.T) {
	border := NewBorder("-.|'-'|.", func(ch rune) Pixel { return NewPixel(ch, ColorRed) })
	s := NewTitlePanelSprite(MustDim(9, 3), TitlePanelOptions{
		Bg:     ColorBlue,
		Border: border,
		Title:  StyledString("Hey", ColorWhite),
		BorderSkin: func(px Pixel, x, y int) Pixel {
			if x == 0 && y == 1 {
				return px.WithChar('#')
			}
			return px
		},
	}, SpriteOptions{X: 1, Y: 1, Collidable: true})
	want := NewRect(1, 1, MustDim(9, 3))
	if r, ok := s.CollisionRect(); !ok || r != want {
		t.Errorf("CollisionRect = %v, %t", r, ok)
	}
	canv := NewCanvas(MustDim(12, 5), testBgPx)
	s.Render(&testContext{canvas: canv})
	img := canv.Capture(want)
	if got := imageLines(img); !slices.Equal(got, []string{".--Hey--.", "#       |", "'-------'"}) {
		t.Errorf("got %q", got)
	}
	if got := img.Pixel(4, 1); got != NewPixelBg(' ', ColorBlue, ColorBlue) {
		t.Errorf("area pixel = %v", got)
	}
	if bg, ok := img.Pixel(1, 0).Bg(); !ok || bg != ColorBlue {
		t.Errorf("border background = %v, %t", bg, ok)
	}
}
