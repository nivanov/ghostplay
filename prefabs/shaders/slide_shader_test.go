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

// The shaders are tested with 4 frames on a row of 4 pixels, which are finished on the frames 1 to 4.
// All colors have one value for red, green and blue: 0 for the background and 120 for the object.
var (
	slideBgPx = ghostplay.NewPixelBg(' ', ghostplay.NewColor(0, 0, 0), ghostplay.NewColor(0, 0, 0))
	slidePx   = ghostplay.NewPixelBg('x', ghostplay.NewColor(120, 120, 120), ghostplay.NewColor(120, 120, 120)).WithTag(7)
)

func testSlide(t *testing.T, sh ghostplay.Shader, area ghostplay.Rect, want [][]uint8) {
	t.Helper()
	ctx := &testContext{}
	for i, want := range want {
		ctx.draw(slidePx)
		ctx.camera = ghostplay.NewRect(0, 0, ghostplay.MustDim(4, 1))
		sh.Render(ctx, area, true)
		var got []uint8
		for x := range 4 {
			zpx := ctx.canvas.ZPixel(x, 0)
			bg, _ := zpx.Px.Bg()
			if zpx.Px.Char != 'x' || zpx.Px.Tag != 7 || zpx.Z != 1 || zpx.Px.Fg != bg {
				t.Errorf("frame %d: got %v at x = %d", i, zpx, x)
			}
			got = append(got, bg.R)
		}
		if !slices.Equal(got, want) {
			t.Errorf("frame %d: got %v, want %v", i, got, want)
		}
	}
}

func TestSlideInShader(t *testing.T) {
	want := [][]uint8{{0, 0, 0, 0}, {120, 60, 40, 30}, {120, 120, 80, 60}, {120, 120, 120, 90}, {120, 120, 120, 120}}
	for _, entireFrame := range []bool{false, true} {
		finished := 0
		sh := NewSlideInShader(SlideLeftToRight, ghostplay.DurationShaderOptions{
			EntireFrame: entireFrame,
			Duration:    4 * ghostplay.FrameTime,
			BgPx:        slideBgPx,
			AutoStart:   true,
			OnFinish:    func(ghostplay.SceneObjectContext) { finished++ },
		})
		area := ghostplay.NewRect(0, 0, ghostplay.MustDim(4, 1))
		if entireFrame {
			area = ghostplay.Rect{}
		}
		testSlide(t, sh, area, want)
		if finished != 1 || sh.IsActive() {
			t.Errorf("OnFinish was called %d times, want 1. Active: %t", finished, sh.IsActive())
		}
	}
}

func TestSlideOutShader(t *testing.T) {
	sh := NewSlideOutShader(SlideRightToLeft, ghostplay.DurationShaderOptions{
		Duration: 4 * ghostplay.FrameTime,
		BgPx:     slideBgPx,
	})
	area := ghostplay.NewRect(0, 0, ghostplay.MustDim(4, 1))
	testSlide(t, sh, area, [][]uint8{{120, 120, 120, 120}}) // Not started.
	sh.Start()
	testSlide(t, sh, area, [][]uint8{
		{120, 120, 120, 120}, {90, 80, 60, 0}, {60, 40, 0, 0}, {30, 0, 0, 0}, {120, 120, 120, 120},
	})
}

func TestSlideShaderChanges(t *testing.T) {
	sh := NewSlideInShader(SlideLeftToRight, ghostplay.DurationShaderOptions{
		Duration:  4 * ghostplay.FrameTime,
		BgPx:      slideBgPx,
		AutoStart: true,
	})
	area := ghostplay.NewRect(0, 0, ghostplay.MustDim(4, 1))
	testSlide(t, sh, area, [][]uint8{{0, 0, 0, 0}, {120, 60, 40, 30}})

	// The object is partly outside of the canvas and has another size.
	testSlide(t, sh, ghostplay.NewRect(-4, 0, ghostplay.MustDim(8, 1)), [][]uint8{{80, 80, 60, 60}})

	// With twice as many frames the pixels are finished on the frames 2, 4, 6 and 8.
	sh.SetDuration(8 * ghostplay.FrameTime)
	sh.Start()
	testSlide(t, sh, area, [][]uint8{{0, 0, 0, 0}, {60, 30, 20, 15}, {120, 60, 40, 30}})
}
