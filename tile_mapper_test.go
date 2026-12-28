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

func TestLayoutTiles(t *testing.T) {
	tileMap := ImageFromLines([]string{"#.", "@#"}, func(ch rune, _, _ int) Pixel { return NewPixel(ch, ColorRed) })
	dim := MustDim(3, 2)
	var got []Rect
	for _, o := range LayoutTiles(10, 20, tileMap, dim, func(px PosPixel, x, y int) (SceneObject, bool) {
		if px.Px != tileMap.Pixel(px.X, px.Y) {
			t.Errorf("wrong pixel %v", px)
		}
		if px.Px.Char != '#' {
			return nil, false
		}
		return NewSpacerSprite(dim, SpriteOptions{X: x, Y: y}), true
	}) {
		got = append(got, o.Rect())
	}
	if want := []Rect{NewRect(10, 20, dim), NewRect(13, 22, dim)}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
