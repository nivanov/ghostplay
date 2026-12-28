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

func TestCameraDefaults(t *testing.T) {
	c := newCamera()
	if id, ok := c.FocusTrackID(); ok {
		t.Errorf("a new camera tracks %q", id)
	}
	if !c.FocusFrameInsets().IsZero() {
		t.Errorf("FocusFrameInsets() = %v", c.FocusFrameInsets())
	}
	if c.PanningStepX() != 1 || c.PanningStepY() != 1 {
		t.Errorf("panning steps are %v and %v, want 1", c.PanningStepX(), c.PanningStepY())
	}
	if !c.IsMinPanningX() || !c.IsMinPanningY() {
		t.Error("panning should be minimal by default")
	}
}

func TestCameraSetters(t *testing.T) {
	c := newCamera()
	c.SetFocusTrackID("ufo")
	c.SetFocusFrameInsets(NewInsets(10, 0))
	c.SetPanningStepX(0.5)
	c.SetPanningStepY(2)
	c.SetMinPanningX(false)
	want := Camera{"ufo", Insets{0, 10, 0, 10}, 0.5, 2, false, true}
	if *c != want {
		t.Errorf("got %+v, want %+v", *c, want)
	}
	if id, ok := c.FocusTrackID(); !ok || id != "ufo" {
		t.Errorf("FocusTrackID() = %q, %t", id, ok)
	}
	c.SetMinPanningY(false)
	if c.IsMinPanningX() || c.IsMinPanningY() {
		t.Error("minimal panning should be off")
	}
	c.SetFocusTrackID("")
	if _, ok := c.FocusTrackID(); ok {
		t.Error("an empty ID should turn tracking off")
	}
}

func TestCameraPanics(t *testing.T) {
	nan := float32(math.NaN())
	tests := []struct {
		name string
		f    func(c *Camera)
	}{
		{"insets", func(c *Camera) { c.SetFocusFrameInsets(Insets{1, 1, -1, 1}) }},
		{"zero step x", func(c *Camera) { c.SetPanningStepX(0) }},
		{"negative step y", func(c *Camera) { c.SetPanningStepY(-1) }},
		{"NaN step x", func(c *Camera) { c.SetPanningStepX(nan) }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newCamera()
			defer func() {
				if recover() == nil {
					t.Error("should panic")
				}
				if *c != *newCamera() {
					t.Errorf("the camera has changed: %+v", *c)
				}
			}()
			tt.f(c)
		})
	}
}
