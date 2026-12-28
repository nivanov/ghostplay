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
	"math"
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

// TestArrayPane is a port of CPZPixelPaneTests.newTest, with checks for SetZPixel.
func TestArrayPane(t *testing.T) {
	bgPx := NewPixel('x', ColorBlack)
	bg := ZPixel{bgPx, math.MinInt}
	arr := NewFilledArray2D(MustDim(10, 5), bg)
	pane := newArrayPane(arr, bgPx)

	if pane.Dim() != MustDim(10, 5) || pane.BgPixel() != bgPx {
		t.Errorf("Dim = %v, BgPixel = %v", pane.Dim(), pane.BgPixel())
	}
	if pane.ZPixel(0, 0) != bg || pane.ZPixel(1, 1) != bg {
		t.Error("a new pane should have only background pixels")
	}

	// The second pixel has a smaller z-index and should still replace the first one.
	for _, zpx := range []ZPixel{{NewPixel('a', ColorRed), 5}, {NewPixel('b', ColorRed), 1}} {
		pane.SetZPixel(7, 2, zpx)
		if pane.ZPixel(7, 2) != zpx || arr.Get(7, 2) != zpx {
			t.Errorf("pixel = %v, in the array %v, want %v", pane.ZPixel(7, 2), arr.Get(7, 2), zpx)
		}
	}
}

func TestArrayPaneTransparentBg(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("a transparent background pixel should panic")
		}
	}()
	newArrayPane(NewArray2D[ZPixel](MustDim(1, 1)), XRayPixel)
}
