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

func TestIrisShader(t *testing.T) {
	finished := 0
	sh := NewIrisShader(IrisOptions{
		BgPx: bgPx, EdgeBg: gp.ColorWhite,
		Skip:     func(_ gp.ZPixel, x, y int) bool { return x == 0 && y == 0 },
		OnFinish: func(gp.SceneObjectContext) { finished++ },
	})
	// count plays a frame, and returns how many pixels are visible and how many of them are in the edge.
	count := func() (visible, edge int) {
		ctx := newColumns()
		sh.Render(ctx, gp.Rect{}, false)
		if ctx.canvas.ZPixel(0, 0).Px.Char != '0' {
			t.Error("a skipped pixel has changed")
		}
		for x, y := range ctx.canvas.Rect().Points() {
			if px := ctx.canvas.ZPixel(x, y).Px; px != bgPx {
				visible++
				if bg, _ := px.Bg(); bg != gp.ColorBlack {
					edge++
				}
			}
		}
		return visible, edge
	}
	const all = 60 * 20
	if n, _ := count(); n != all || sh.IsActive() {
		t.Errorf("before the start: %d pixels are visible, active = %t", n, sh.IsActive())
	}
	sh.Close(30, 10, 5)
	last := all
	for i := range 5 {
		n, edge := count()
		if n >= last && i > 0 || i < 4 && edge == 0 || (finished == 1) != (i == 4) {
			t.Errorf("closing, frame %d: %d of %d pixels are left, %d in the edge, finished %d times", i, n, last, edge, finished)
		}
		last = n
	}
	if n, _ := count(); n != 1 || !sh.IsActive() || finished != 1 { // Only the skipped one.
		t.Errorf("closed: %d pixels are visible, active = %t, finished %d times", n, sh.IsActive(), finished)
	}
	sh.Open(30, 10, 5)
	last = 0
	for i := range 5 {
		n, _ := count()
		if n <= last && last < all {
			t.Errorf("opening, frame %d: %d pixels after %d", i, n, last)
		}
		last = n
	}
	if last != all || sh.IsActive() || finished != 2 {
		t.Errorf("open: %d pixels are visible, active = %t, finished %d times", last, sh.IsActive(), finished)
	}
	sh.Close(30, 10, 1)
	count()
	sh.Stop()
	if n, _ := count(); n != all {
		t.Errorf("after Stop: %d pixels are visible", n)
	}
}

func TestIrisShaderPanics(t *testing.T) {
	wantPanic(t, "background", func() { NewIrisShader(IrisOptions{BgPx: gp.NewPixel('x', gp.ColorRed)}) })
	wantPanic(t, "frames", func() { NewIrisShader(IrisOptions{BgPx: bgPx}).Open(0, 0, 0) })
}
