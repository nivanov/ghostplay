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

package ani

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

func TestFrames(t *testing.T) {
	tests := []struct {
		name         string
		img          *ghostplay.Image
		w, h, frames int
	}{
		{"Biking", Biking, 66, 11, 63},
		{"Bird", Bird, 5, 3, 2},
		{"Cube", Cube, 13, 7, 8},
		{"Curve", Curve, 14, 6, 5},
		{"Dancer", Dancer, 6, 4, 5},
		{"Hand", Hand, 25, 17, 8},
		{"LogoCat", LogoCat, 9, 3, 5},
		{"Macarena1", Macarena1, 3, 3, 9},
		{"Macarena2", Macarena2, 3, 3, 9},
		{"Macarena3", Macarena3, 3, 4, 10},
		{"Macarena4", Macarena4, 3, 3, 8},
		{"Macarena5", Macarena5, 3, 3, 8},
		{"PointMan", PointMan, 6, 5, 2},
		{"Runner", Runner, 7, 4, 4},
		{"Somersault", Somersault, 6, 3, 9},
		{"SpinningGlobe", SpinningGlobe, 47, 23, 30},
	}
	for _, tt := range tests {
		frames, err := tt.img.Split(tt.w, tt.h)
		if err != nil {
			t.Errorf("%s: %v", tt.name, err)
		} else if len(frames) != tt.frames {
			t.Errorf("%s: got %d frames, want %d", tt.name, len(frames), tt.frames)
		}
	}
}
