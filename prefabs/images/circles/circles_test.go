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

package circles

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

func TestCircles(t *testing.T) {
	tests := []struct {
		name string
		img  *ghostplay.Image
		w, h int
	}{
		{"Circle1a", Circle1a, 1, 1},
		{"Circle1b", Circle1b, 1, 1},
		{"Circle1c", Circle1c, 2, 1},
		{"Circle2a", Circle2a, 3, 2},
		{"Circle2b", Circle2b, 4, 2},
		{"Circle3", Circle3, 4, 3},
		{"Circle4", Circle4, 7, 4},
		{"Circle5", Circle5, 10, 5},
		{"Circle6", Circle6, 10, 6},
		{"Circle9", Circle9, 18, 9},
	}
	for _, tt := range tests {
		if got, want := tt.img.Dim(), ghostplay.MustDim(tt.w, tt.h); got != want {
			t.Errorf("%s: got dimension %v, want %v", tt.name, got, want)
		}
	}
}
