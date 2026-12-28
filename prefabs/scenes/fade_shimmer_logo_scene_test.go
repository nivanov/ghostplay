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

var bgPx = ghostplay.NewPixelBg('.', ghostplay.ColorGray2, ghostplay.ColorGray1)

// testContext is a context for playing one sprite.
type testContext struct {
	ghostplay.SceneObjectContext
	canvas   *ghostplay.Canvas
	frame    int64
	switched []string
}

func (c *testContext) Canvas() *ghostplay.Canvas   { return c.canvas }
func (c *testContext) CameraFrame() ghostplay.Rect { return c.canvas.Rect() }
func (c *testContext) Frame() int64                { return c.frame }
func (c *testContext) IsVisible() bool             { return true }
func (c *testContext) SwitchScene(id string)       { c.switched = append(c.switched, id) }

func (c *testContext) play(obj ghostplay.SceneObject, dim ghostplay.Dim) {
	c.canvas = ghostplay.NewCanvas(dim, bgPx)
	obj.Update(c)
	obj.Render(c)
	for _, sh := range obj.Shaders() {
		sh.Render(c, obj.Rect(), true)
	}
	c.frame++
}

func TestFadeShimmerLogo(t *testing.T) {
	color := ghostplay.NewColor(200, 100, 50)
	logo := newFadeShimmerLogo(FadeShimmerLogoOptions{
		BgPx:      bgPx,
		Colors:    []ghostplay.Color{color},
		NextScene: "next",
		FadeIn:    10 * ghostplay.FrameTime,
		FadeOut:   5 * ghostplay.FrameTime,
	})
	ctx := &testContext{}
	// fg is the color of the P in "POWERED BY".
	fg := func() ghostplay.Color {
		px := ctx.canvas.ZPixel(logo.Rect().X, logo.Rect().Y).Px
		if px.Char != 'P' {
			t.Fatalf("frame %d: got %v at the top left corner of the logo, want P", ctx.frame-1, px)
		}
		return px.Fg
	}

	// The fade out starts on the last frame of the fade in, so there are 10 + 5 - 1 frames.
	for i := range 14 {
		if len(ctx.switched) != 0 {
			t.Fatalf("the scene was switched before frame %d", i)
		}
		dim := ghostplay.MustDim(100+i, 40) // The logo stays in the center of a terminal that is resized.
		ctx.play(logo, dim)
		if got, want := logo.Rect().X, (dim.Width()-logo.Rect().Width())/2; got != want {
			t.Errorf("frame %d: X = %d, want %d", i, got, want)
		}
		if got := ctx.canvas.ZPixel(0, 0).Px; got != bgPx {
			t.Errorf("frame %d: background is %v, want %v", i, got, bgPx)
		}
		var want ghostplay.Color
		switch i {
		case 0:
			want = bgPx.Fg
		case 5:
			want = ghostplay.MixColors(bgPx.Fg, color, 0.5)
		case 9:
			want = ghostplay.MixColors(bgPx.Fg, color, 0.9)
		case 13:
			want = ghostplay.MixColors(color, bgPx.Fg, 0.8)
		default:
			continue
		}
		if got := fg(); got != want {
			t.Errorf("frame %d: color is %v, want %v", i, got, want)
		}
	}
	if want := []string{"next"}; !slices.Equal(ctx.switched, want) {
		t.Errorf("switched to %q, want %q", ctx.switched, want)
	}
}

func TestFadeShimmerLogoDefaults(t *testing.T) {
	logo := newFadeShimmerLogo(FadeShimmerLogoOptions{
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

func TestNewFadeShimmerLogoScene(t *testing.T) {
	opts := FadeShimmerLogoOptions{
		Dim: ghostplay.MustDim(100, 40), BgPx: bgPx, Colors: ghostplay.ColorsX11Reds, NextScene: "next",
	}
	sc := NewFadeShimmerLogoScene("logo", opts)
	if dim, ok := sc.Dim(); sc.ID() != "logo" || dim != opts.Dim || !ok || sc.BgPixel() != bgPx {
		t.Errorf("got scene %q with dimension %v and background %v", sc.ID(), dim, sc.BgPixel())
	}

	defer func() {
		if recover() == nil {
			t.Error("no panic without colors")
		}
	}()
	opts.Colors = nil
	NewFadeShimmerLogoScene("logo", opts)
}
