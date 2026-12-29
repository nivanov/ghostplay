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
	"github.com/nivanov/ghostplay/prefabs/shaders"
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

func TestLogoShimmerSpeed(t *testing.T) {
	tests := []struct {
		name     string
		keyFrame int
		want     []int64 // Frames with new colors.
	}{
		{"default", 0, []int64{0, 3, 5, 8, 10, 13}},
		{"key frame", 4, []int64{0, 4, 8, 12}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Shaders that are not started, so only the shimmer changes the logo.
			off := shaders.NewShimmerShader(shaders.ShimmerOptions{Colors: ghostplay.ColorsX11Reds, KeyFrame: 1})
			logo := newLogo(bgPx, ghostplay.ColorsX11Reds, tt.keyFrame, off, off)
			ctx := &testContext{}
			var got []int64
			var last []ghostplay.Color
			for frame := range int64(15) {
				ctx.play(logo, ghostplay.MustDim(100, 40))
				var colors []ghostplay.Color
				for x, y := range logo.Rect().Points() {
					colors = append(colors, ctx.canvas.ZPixel(x, y).Px.Fg)
				}
				if !slices.Equal(colors, last) {
					got = append(got, frame)
				}
				last = colors
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("new colors on frames %v, want %v", got, tt.want)
			}
		})
	}
}
