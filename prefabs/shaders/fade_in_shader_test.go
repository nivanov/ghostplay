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

var bgPx = ghostplay.NewPixelBg(' ', ghostplay.NewColor(0, 100, 200), ghostplay.NewColor(80, 0, 0))

// testContext is a context for calling a shader.
type testContext struct {
	ghostplay.SceneObjectContext
	canvas *ghostplay.Canvas
	camera ghostplay.Rect
	frame  int64
	hidden bool
}

func (c *testContext) Canvas() *ghostplay.Canvas   { return c.canvas }
func (c *testContext) CameraFrame() ghostplay.Rect { return c.camera }
func (c *testContext) Frame() int64                { return c.frame }
func (c *testContext) IsVisible() bool             { return !c.hidden }

// draw starts a new frame with a 4x2 canvas filled with px at z-index 1. The camera frame is the
// left half.
func (c *testContext) draw(px ghostplay.Pixel) {
	c.canvas = ghostplay.NewCanvas(ghostplay.MustDim(4, 2), bgPx)
	c.canvas.FillRect(c.canvas.Rect(), 1, ghostplay.SolidPixel(px))
	c.camera = ghostplay.NewRect(0, 0, ghostplay.MustDim(2, 2))
	c.frame++
}

func TestFadeInShader(t *testing.T) {
	to := ghostplay.NewPixelBg('x', ghostplay.NewColor(200, 100, 0), ghostplay.NewColor(0, 40, 80)).WithTag(7)
	finished := 0
	var sh ghostplay.Shader = NewFadeInShader(ghostplay.DurationShaderOptions{
		Duration:  4 * ghostplay.FrameTime,
		BgPx:      bgPx,
		AutoStart: true,
		OnFinish:  func(ghostplay.SceneObjectContext) { finished++ },
	})
	px := func(fg, bg ghostplay.Color) ghostplay.Pixel { return ghostplay.NewPixelBg('x', fg, bg).WithTag(7) }
	want := []ghostplay.Pixel{
		px(ghostplay.NewColor(0, 100, 200), ghostplay.NewColor(80, 0, 0)),
		px(ghostplay.NewColor(50, 100, 150), ghostplay.NewColor(60, 10, 20)),
		px(ghostplay.NewColor(100, 100, 100), ghostplay.NewColor(40, 20, 40)),
		px(ghostplay.NewColor(150, 100, 50), ghostplay.NewColor(20, 30, 60)),
		to, // Finished.
	}
	ctx := &testContext{}
	for i, want := range want {
		ctx.draw(to)
		sh.Render(ctx, ctx.canvas.Rect(), true)
		if got := ctx.canvas.ZPixel(3, 1); got != (ghostplay.ZPixel{Px: want, Z: 1}) {
			t.Errorf("frame %d: got %v, want %v", i, got, want)
		}
	}
	if finished != 1 {
		t.Errorf("OnFinish was called %d times, want 1", finished)
	}
}
