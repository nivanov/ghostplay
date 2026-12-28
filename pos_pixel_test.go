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

func TestPosPixelCompare(t *testing.T) {
	a, b := NewPixel('a', ColorRed), NewPixel('b', ColorBlue)
	tests := []struct {
		p, other PosPixel
		want     int
	}{
		{PosPixel{a, 1, 5}, PosPixel{a, 2, 0}, -1},
		{PosPixel{a, 2, 0}, PosPixel{a, 1, 5}, 1},
		{PosPixel{a, 1, 1}, PosPixel{a, 1, 2}, -1},
		{PosPixel{a, 1, 1}, PosPixel{b, 1, 1}, 0},
	}
	for _, tt := range tests {
		if got := tt.p.Compare(tt.other); got != tt.want {
			t.Errorf("%v.Compare(%v) = %d, want %d", tt.p, tt.other, got, tt.want)
		}
	}
}

func TestPosPixelPos(t *testing.T) {
	if got, want := (PosPixel{X: 1, Y: 2}).Pos(), (Int2{1, 2}); got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}
