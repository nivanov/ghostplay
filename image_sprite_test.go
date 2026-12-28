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

func TestImageSprite(t *testing.T) {
	small, big := textImage("ab"), textImage("cde", "fgh")
	s := NewImageSprite(small, SpriteOptions{ID: "s", X: 1, Y: 1, Z: 2, Collidable: true})
	var o SceneObject = s

	if got, want := o.Rect(), NewRect(1, 1, MustDim(2, 1)); got != want {
		t.Errorf("Rect = %v, want %v", got, want)
	}

	s.SetImage(big)
	s.SetXY(-1, 3)
	want := NewRect(-1, 3, MustDim(3, 2))
	if got := o.Rect(); s.Image() != big || got != want {
		t.Errorf("Rect after SetImage = %v, want %v", got, want)
	}
	if got, ok := o.CollisionRect(); !ok || got != want {
		t.Errorf("CollisionRect = %v, %t, want %v", got, ok, want)
	}

	s.SetZ(9)
	s.Reset()
	if s.Image() != small || s.X() != 1 || s.Y() != 1 || s.Z() != 2 {
		t.Errorf("after Reset: rect = %v, z = %d", s.Rect(), s.Z())
	}

	if _, ok := NewImageSprite(small, SpriteOptions{}).CollisionRect(); ok {
		t.Error("a sprite should have no collision shape by default")
	}
}

func TestImageSpriteRender(t *testing.T) {
	canv := NewCanvas(MustDim(4, 3), NewPixelBg('.', ColorWhite, ColorBlack))
	s := NewImageSprite(textImage("abc", "def"), SpriteOptions{X: 2, Y: 1, Z: 5})
	s.Render(&testContext{canvas: canv})
	if got, want := imageLines(canv.Capture(canv.Rect())), []string{"....", "..ab", "..de"}; !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
	if z := canv.ZPixel(2, 1).Z; z != 5 {
		t.Errorf("z = %d, want 5", z)
	}
}

// centeredSprite has its own Update, as the sprites of games do.
type centeredSprite struct{ *ImageSprite }

func (s centeredSprite) Update(ctx SceneObjectContext) {
	canv, img := ctx.Canvas(), s.Image()
	s.SetXY((canv.Width()-img.Width())/2, (canv.Height()-img.Height())/2)
}

func TestEmbeddedImageSprite(t *testing.T) {
	var o SceneObject = centeredSprite{NewImageSprite(textImage("ab"), SpriteOptions{})}
	o.Update(&testContext{canvas: NewCanvas(MustDim(10, 5), testBgPx)})
	if got, want := o.Rect(), NewRect(4, 2, MustDim(2, 1)); got != want {
		t.Errorf("Rect = %v, want %v", got, want)
	}
}

func TestImageSpriteFunc(t *testing.T) {
	img := textImage("ab")
	s := NewImageSpriteFunc(img, func(c *Canvas) (x, y int) {
		return c.Width() - 2, c.Height() - 1
	}, SpriteOptions{Z: 3})
	s.SetImage(textImage("cd"))
	if s.InitImage() != img {
		t.Error("InitImage should be the first image")
	}
	for _, dim := range []Dim{MustDim(5, 4), MustDim(9, 2)} {
		s.Update(&testContext{canvas: newTestCanvas(dim.w, dim.h)})
		if s.X() != dim.w-2 || s.Y() != dim.h-1 || s.Z() != 3 {
			t.Errorf("position on %v = (%d, %d, %d)", dim, s.X(), s.Y(), s.Z())
		}
	}
}
