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
	"strings"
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

func TestCanvasSprite(t *testing.T) {
	playTest(t, func(e *Engine, dev *gameDevice) error {
		var sprRects, shaderRects []Rect
		var drawn int
		sh := ShaderFunc(func(_ SceneObjectContext, r Rect, inCamera bool) {
			shaderRects = append(shaderRects, r)
			if !inCamera {
				t.Error("the sprite should be in the camera frame")
			}
		})
		s := NewCanvasSprite("canv", func(ctx SceneObjectContext) {
			drawn++
			sprRects = append(sprRects, ctx.Owner().Rect())
		}, []Shader{sh}, "b", "a")

		if s.ID() != "canv" || !slices.Equal(s.Tags(), []string{"a", "b"}) || !s.IsVisible() || s.Z() != 0 {
			t.Errorf("ID = %q, Tags = %q, IsVisible = %t, Z = %d", s.ID(), s.Tags(), s.IsVisible(), s.Z())
		}
		if s.Rect() != (Rect{}) {
			t.Errorf("Rect before the first Update = %v", s.Rect())
		}
		if _, ok := s.CollisionRect(); ok {
			t.Error("a canvas sprite should have no collision shape")
		}

		// The camera is centered on the tracked object, which is not at the start of the scene.
		a := newActor("a", func(ctx SceneObjectContext) {
			if ctx.Frame() == 1 {
				ctx.ExitGame()
			}
		})
		a.rect = NewRect(15, 2, MustDim(1, 1))
		sc := NewScene("s", MustDim(30, 5), testBgPx, s, a)
		sc.Camera().SetFocusTrackID("a")
		err := e.StartGame(sc)

		want := NewRect(10, 0, MustDim(10, 5))
		if drawn == 0 {
			t.Error("draw was not called")
		}
		for _, r := range slices.Concat(sprRects, shaderRects) {
			if r != want {
				t.Errorf("Rect = %v, want %v", r, want)
			}
		}
		return err
	})
}

func TestCanvasSpriteWithoutDraw(t *testing.T) {
	a, b := NewCanvasSprite("", nil, nil), NewCanvasSprite("", nil, nil)
	if a.ID() == b.ID() {
		t.Errorf("both random IDs are %q", a.ID())
	}
	a.Render(nil) // Does nothing.
}

// TestCanvasSpriteArtPolyline draws the shape of CPArtPolylineApp.
func TestCanvasSpriteArtPolyline(t *testing.T) {
	pts := []Int2{{1, 2}, {6, 10}, {21, 15}, {36, 20}, {21, 25}, {36, 10}, {31, 35}, {4, 31}, {1, 2}}
	s := NewCanvasSprite("spr", func(ctx SceneObjectContext) {
		ctx.Canvas().DrawArtPolyline(pts, 0, ArtSmooth, func(p PosPixel) Pixel { return p.Px.WithFg(ColorWhite) })
	}, nil)
	canv := NewCanvas(MustDim(38, 36), NewPixelBg(' ', ColorGray2, ColorGray1))
	s.Render(&testContext{canvas: canv})

	var got []string
	for _, line := range imageLines(canv.Capture(canv.Rect())) {
		got = append(got, strings.TrimRight(line, " "))
	}
	want := strings.Split(strings.ReplaceAll(artPolyline, "~", "`"), "\n")
	if !slices.Equal(got, want) {
		t.Errorf("got:\n%s", strings.Join(got, "\n"))
	}
}

// artPolyline has ~ in place of `, which a raw string can't have.
const artPolyline = `

 |
 |\
 ||
 | \
 |  \
  \ |
  |  \
  |  |
  |   __                            |
  |     ~-.                        /|
  |        ~-.                    / |
  |           ~-.                / /
  |              ~-.            /  |
  |                 \__        /   |
  |                    ~-.    /    |
   \                      ~-./     |
   |                        /~-.  /
   |                       /    ~-|
   |                      /       |__
   |                     /      ,-|
   |                    /    ,-'  |
   |                   /  ,-'    /
   |                  /,-'       |
   |                 //          |
   |                             |
    \                            |
    |                           /
    |                           |
    |                           |
    |___                        |
        ~-.____                 |
               ~-.___          /
                     ~-.____   |
                            ~-._`
