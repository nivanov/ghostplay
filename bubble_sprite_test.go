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

func TestBubbleSprite(t *testing.T) {
	bubble := func(calls *[]string, keep bool) *BubbleSprite {
		s := NewBubbleSprite(textImage("ab"), BubbleOptions{
			DX:       func(SceneObjectContext) float32 { return 0.5 },
			DY:       func(SceneObjectContext) float32 { return -0.4 },
			BgPx:     testBgPx,
			Duration: 4 * FrameTime,
			Keep:     keep,
		}, SpriteOptions{ID: "bubble", X: 1, Y: 4})
		s.SetOnFinish(func(SceneObjectContext) { *calls = append(*calls, "finish") })
		return s
	}
	for _, keep := range []bool{false, true} {
		var calls []string
		var pos []Int2
		playTest(t, func(e *Engine, _ *gameDevice) error {
			watch := newActor("watch", nil)
			watch.monitor = func(ctx SceneObjectContext) {
				if o, ok := ctx.Object("bubble"); ok {
					pos = append(pos, Int2{o.Rect().X, o.Rect().Y})
				}
				if ctx.Frame() == 5 {
					ctx.ExitGame()
				}
			}
			return e.StartGame(newTestScene("s", watch, bubble(&calls, keep)))
		})
		want := []Int2{{2, 4}, {2, 3}, {3, 3}, {3, 2}, {4, 2}, {4, 2}}
		if !keep {
			want = want[:4] // Deleted after the last frame of the effect.
		}
		if !slices.Equal(pos, want) {
			t.Errorf("keep = %t: positions = %v, want %v", keep, pos, want)
		}
		if !slices.Equal(calls, []string{"finish"}) {
			t.Errorf("keep = %t: calls = %v", keep, calls)
		}
	}
}

func TestBubbleSpriteFade(t *testing.T) {
	first := ShaderFunc(func(SceneObjectContext, Rect, bool) {})
	s := NewBubbleSprite(textImage("abc"), BubbleOptions{BgPx: testBgPx, Duration: 2 * FrameTime},
		SpriteOptions{Shaders: []Shader{first}, Z: 1})
	if len(s.Shaders()) != 2 {
		t.Fatalf("got %d shaders, want the one from the options and the fade", len(s.Shaders()))
	}
	ctx := newShaderContext(testBgPx)
	for i, want := range []Color{ColorRed, MixColors(ColorRed, ColorWhite, 0.5)} {
		if i == 1 {
			s.SetOnFinish(nil)
			s.bubble.Keep = true
		}
		s.SetImage(ImageFromPixels(StyledString("abc", ColorRed)))
		s.Update(ctx) // Without DX and DY it doesn't move.
		s.Render(ctx)
		ctx.canvas.DrawPixel(NewPixel('^', ColorRed), 2, 0, 2)
		s.Shaders()[1].Render(ctx, s.Rect(), true)
		if got := ctx.canvas.ZPixel(0, 0).Px; got.Char != 'a' || got.Fg != want {
			t.Errorf("frame %d: got %v, want the color %v", i, got, want)
		}
		if got := ctx.canvas.ZPixel(2, 0).Px; got.Char != '^' || got.Fg != ColorRed {
			t.Errorf("frame %d: the pixel above the sprite was changed to %v", i, got)
		}
	}

	// The position can be changed during the effect.
	s.SetXY(7, 8)
	s.Update(ctx)
	if s.X() != 7 || s.Y() != 8 {
		t.Errorf("position after SetXY = (%d, %d), want (7, 8)", s.X(), s.Y())
	}
	expectPanic(t, "no duration", func() {
		NewBubbleSprite(textImage("a"), BubbleOptions{BgPx: testBgPx}, SpriteOptions{})
	})
}
