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

import "testing"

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

func TestCenteredImageSprite(t *testing.T) {
	small, big := textImage("ab"), textImage("abcdefghijklm", "abcdefghijklm")
	tests := []struct {
		name      string
		img       *Image
		centering Centering
		x, y      int
	}{
		{"both", small, CenterBoth, 4, 2},
		{"horizontal", small, CenterHor, 4, 7},
		{"vertical", small, CenterVert, 6, 2},
		{"larger than the canvas", big, CenterBoth, -1, 1},
	}
	ctx := &testContext{canvas: NewCanvas(MustDim(10, 5), testBgPx)}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var o SceneObject = NewCenteredImageSprite(tt.img, tt.centering, SpriteOptions{X: 6, Y: 7, Z: 3, Collidable: true})
			o.Update(ctx)
			want := NewRect(tt.x, tt.y, tt.img.Dim())
			if o.Rect() != want || o.Z() != 3 {
				t.Errorf("Rect = %v, Z = %d, want %v and 3", o.Rect(), o.Z(), want)
			}
			if got, ok := o.CollisionRect(); !ok || got != want {
				t.Errorf("CollisionRect = %v, %t, want %v", got, ok, want)
			}
		})
	}
}

func TestCenteredImageSpriteChanges(t *testing.T) {
	s := NewCenteredImageSprite(textImage("ab"), CenterBoth, SpriteOptions{})
	s.Update(&testContext{canvas: NewCanvas(MustDim(10, 5), testBgPx)})

	// Both the image and the size of the canvas change.
	s.SetImage(textImage("abcd", "efgh"))
	s.Update(&testContext{canvas: NewCanvas(MustDim(20, 10), testBgPx)})
	if got, want := s.Rect(), NewRect(8, 4, MustDim(4, 2)); got != want {
		t.Errorf("Rect = %v, want %v", got, want)
	}
}
