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

package scenes

import (
	"slices"
	"testing"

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

func TestSlideShimmerLogo(t *testing.T) {
	color := ghostplay.NewColor(200, 100, 50)
	logo := newSlideShimmerLogo(SlideShimmerLogoOptions{
		BgPx:        bgPx,
		Colors:      []ghostplay.Color{color},
		NextScene:   "next",
		SlideIn:     10 * ghostplay.FrameTime,
		SlideOut:    5 * ghostplay.FrameTime,
		SlideOutDir: shaders.SlideRightToLeft,
	})
	ctx := &testContext{}
	// left and right are the colors of the first and the last letter of the logo.
	colors := func() (left, right ghostplay.Color) {
		r := logo.Rect()
		return ctx.canvas.ZPixel(r.X, r.Y).Px.Fg, ctx.canvas.ZPixel(r.XMax(), r.Y+3).Px.Fg
	}
	for i := range 14 { // As in TestFadeShimmerLogo.
		if len(ctx.switched) != 0 {
			t.Fatalf("the scene was switched before frame %d", i)
		}
		ctx.play(logo, ghostplay.MustDim(100, 40))
		left, right := colors()
		switch i {
		case 0:
			if left != color || right != bgPx.Fg {
				t.Errorf("frame %d: got %v and %v, want only the left side to be visible", i, left, right)
			}
		case 13:
			if left == bgPx.Fg || right != bgPx.Fg {
				t.Errorf("frame %d: got %v and %v, want only the right side to be hidden", i, left, right)
			}
		}
	}
	if want := []string{"next"}; !slices.Equal(ctx.switched, want) {
		t.Errorf("switched to %q, want %q", ctx.switched, want)
	}
}

func TestSlideShimmerLogoDefaults(t *testing.T) {
	logo := newSlideShimmerLogo(SlideShimmerLogoOptions{
		BgPx: bgPx, Colors: ghostplay.ColorsX11Reds, NextScene: "next",
	})
	ctx := &testContext{}
	for len(ctx.switched) == 0 && ctx.frame < 1000 {
		ctx.play(logo, ghostplay.MustDim(100, 40))
	}
	if want := int64(3*ghostplay.FPS - 1); ctx.frame != want {
		t.Errorf("the logo is shown for %d frames, want %d", ctx.frame, want)
	}
}

func TestNewSlideShimmerLogoScene(t *testing.T) {
	sc := NewSlideShimmerLogoScene("logo", SlideShimmerLogoOptions{
		BgPx: bgPx, Colors: ghostplay.ColorsX11Reds, NextScene: "next",
	})
	if _, ok := sc.Dim(); sc.ID() != "logo" || ok || sc.BgPixel() != bgPx {
		t.Errorf("got scene %q with a dimension: %t, and background %v", sc.ID(), ok, sc.BgPixel())
	}
}
