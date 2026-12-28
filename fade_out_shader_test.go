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
	"testing"
	"time"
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

func TestFadeOutShader(t *testing.T) {
	from := NewPixelBg('x', NewColor(200, 100, 0), NewColor(0, 40, 80)).WithTag(7)
	to := NewPixelBg(' ', NewColor(0, 100, 200), NewColor(80, 0, 0))
	tests := []struct {
		name    string
		balance func(frame, frames int) float32
		want    []Pixel
	}{
		{"default", nil, []Pixel{
			from,
			NewPixelBg('x', NewColor(150, 100, 50), NewColor(20, 30, 60)).WithTag(7),
			NewPixelBg('x', NewColor(100, 100, 100), NewColor(40, 20, 40)).WithTag(7),
			NewPixelBg('x', NewColor(50, 100, 150), NewColor(60, 10, 20)).WithTag(7),
			from, // Finished.
		}},
		{"custom", func(int, int) float32 { return 1 }, []Pixel{
			NewPixelBg('x', to.Fg, NewColor(80, 0, 0)).WithTag(7),
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var sh Shader = NewFadeOutShader(DurationShaderOptions{
				Duration: 4 * FrameTime, BgPx: to, AutoStart: true, Balance: tt.balance,
			})
			for i, want := range tt.want {
				// The engine draws the object again on each frame.
				ctx := newShaderContext(from)
				sh.Render(ctx, ctx.canvas.Rect(), true)
				if got := ctx.canvas.ZPixel(3, 1); got != (ZPixel{want, 1}) {
					t.Errorf("frame %d: got %v, want %v", i, got, want)
				}
			}
		})
	}
}

// TestFadeOutShaderInGame ends a game with a fade out, as the examples do.
func TestFadeOutShaderInGame(t *testing.T) {
	playTest(t, func(e *Engine, _ *gameDevice) error {
		rendered := 0
		sh := NewFadeOutShader(DurationShaderOptions{
			EntireFrame: true,
			Duration:    300 * time.Millisecond,
			BgPx:        testBgPx,
			OnFinish:    func(ctx SceneObjectContext) { ctx.ExitGame() },
			AutoStart:   true,
		})
		spr := newActor("a", nil)
		spr.render = func(SceneObjectContext) { rendered++ }
		err := e.StartGame(newTestScene("s", spr, NewOffScreenSprite("", []Shader{sh})))
		if rendered != 9 || sh.IsActive() {
			t.Errorf("%d frames, IsActive = %t, want 9, false", rendered, sh.IsActive())
		}
		return err
	})
}
