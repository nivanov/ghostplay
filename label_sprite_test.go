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

func TestLabelSprite(t *testing.T) {
	s := NewLabelSprite("a b", ColorRed, LabelOptions{}, SpriteOptions{X: 1, Y: 1, Collidable: true})
	if s.Text() != "a b" || s.Rect() != NewRect(1, 1, MustDim(3, 1)) {
		t.Errorf("Text = %q, Rect = %v", s.Text(), s.Rect())
	}
	s.SetText("hello")
	if r, ok := s.CollisionRect(); !ok || r != NewRect(1, 1, MustDim(5, 1)) {
		t.Errorf("CollisionRect = %v, %t", r, ok)
	}
	canv := NewCanvas(MustDim(7, 2), testBgPx)
	s.Render(&testContext{canvas: canv})
	if got := imageLines(canv.Capture(NewRect(1, 1, MustDim(5, 1)))); !slices.Equal(got, []string{"hello"}) {
		t.Errorf("got %q", got)
	}
}

func TestLabelSpriteBg(t *testing.T) {
	skin := func(px Pixel, x, _ int) Pixel {
		if x == 1 {
			return px.WithFg(ColorBlue)
		}
		return px
	}
	s := NewLabelSpriteBg("ab", ColorRed, ColorLime, LabelOptions{Skin: skin}, SpriteOptions{})
	for x, want := range []Pixel{NewPixelBg('a', ColorRed, ColorLime), NewPixelBg('b', ColorBlue, ColorLime)} {
		if got := s.img.Pixel(x, 0); got != want {
			t.Errorf("pixel %d = %v, want %v", x, got, want)
		}
	}
}
