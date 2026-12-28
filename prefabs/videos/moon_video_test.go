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

package videos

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

func TestMoon(t *testing.T) {
	if got := Moon.ID(); got != "moon_vid" {
		t.Errorf("ID() = %q", got)
	}
	if got := Moon.FrameCount(); got != 90 {
		t.Fatalf("FrameCount() = %d, want 90", got)
	}
	want, _ := ghostplay.NewDim(100, 50)
	if got := Moon.FrameDim(); got != want {
		t.Errorf("FrameDim() = %v, want %v", got, want)
	}
	for i := range Moon.FrameCount() {
		if got := Moon.Frame(i).Dim(); got != want {
			t.Errorf("frame %d: dim %v, want %v", i, got, want)
		}
	}
	f := Moon.Frame(0)
	if got := f.Pixel(0, 0); got != ghostplay.XRayPixel {
		t.Errorf("Pixel(0, 0) = %v, want XRay", got)
	}
	if got, px := f.Pixel(40, 0), ghostplay.NewPixel('.', ghostplay.ColorWhite); got != px {
		t.Errorf("Pixel(40, 0) = %v, want %v", got, px)
	}
}
