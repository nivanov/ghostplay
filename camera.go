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

import "fmt"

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

// Camera moves the visible part of a scene, so that a scene object stays in view. This is
// called tracking. Without it the camera shows the top left corner of the scene, and an
// object can move out of view.
//
// The focus frame is a part of the screen, set as insets from its sides. The tracked object
// can move freely inside the focus frame. When a part of it moves outside, the camera pans
// until the object is inside again:
//
//	+--------------------------------------------------+
//	|scene                                             |
//	|         +-------------------------------+        |
//	|         |screen                         |        |
//	|         |     +--------------------+    |        |
//	|         |     |focus frame         |    |        |
//	|         |     |                    |    |        |
//	|         |     |       o            |    |        |
//	|         |     |      /|\ tracked   |    |        |
//	|         |     |      / \ object    |    |        |
//	|         |     |                    |    |        |
//	|         |     +--------------------+    |        |
//	|         |                               |        |
//	|         +-------------------------------+        |
//	|                                                  |
//	+--------------------------------------------------+
//
// Each scene has its own camera. Tracking is off until SetFocusTrackID is called.
type Camera struct {
	focusTrackID     string // Empty if tracking is off.
	focusFrameInsets Insets
	panStepX         float32
	panStepY         float32
	minPanX          bool
	minPanY          bool
}

func newCamera() *Camera {
	return &Camera{panStepX: 1, panStepY: 1, minPanX: true, minPanY: true}
}

// FocusTrackID returns the ID of the tracked scene object, or false if tracking is off.
func (c *Camera) FocusTrackID() (string, bool) { return c.focusTrackID, c.focusTrackID != "" }

// SetFocusTrackID sets the ID of the scene object to track. An empty ID turns tracking off,
// and the camera stays where it is.
func (c *Camera) SetFocusTrackID(id string) { c.focusTrackID = id }

// FocusFrameInsets returns the insets of the focus frame from the sides of the screen.
func (c *Camera) FocusFrameInsets() Insets { return c.focusFrameInsets }

// SetFocusFrameInsets sets the insets of the focus frame from the sides of the screen. The
// default is no insets. It panics if any of them is negative.
func (c *Camera) SetFocusFrameInsets(in Insets) {
	if !in.IsWhole() {
		panic(fmt.Sprintf("ghostplay: focus frame insets must be >= 0: %v", in))
	}
	c.focusFrameInsets = in
}

// PanningStepX returns the horizontal panning step. See SetPanningStepX.
func (c *Camera) PanningStepX() float32 { return c.panStepX }

// SetPanningStepX sets how many characters the camera moves horizontally on each frame while
// it pans. The default of 1 is usually the smoothest. An object that moves faster than the
// camera can move out of view. It panics if step is not > 0.
func (c *Camera) SetPanningStepX(step float32) {
	checkPanningStep(step)
	c.panStepX = step
}

// PanningStepY returns the vertical panning step. See SetPanningStepY.
func (c *Camera) PanningStepY() float32 { return c.panStepY }

// SetPanningStepY sets how many characters the camera moves vertically on each frame while
// it pans. The default of 1 is usually the smoothest. An object that moves faster than the
// camera can move out of view. It panics if step is not > 0.
func (c *Camera) SetPanningStepY(step float32) {
	checkPanningStep(step)
	c.panStepY = step
}

func checkPanningStep(step float32) {
	if !(step > 0) { // Also true for NaN.
		panic(fmt.Sprintf("ghostplay: panning step must be > 0: %v", step))
	}
}

// IsMinPanningX reports whether horizontal panning is minimal. See SetMinPanningX.
func (c *Camera) IsMinPanningX() bool { return c.minPanX }

// SetMinPanningX sets when horizontal panning stops. If on is true, which is the default, it
// stops as soon as the object is inside the focus frame. Otherwise it goes on until the
// object is in the center of the focus frame.
func (c *Camera) SetMinPanningX(on bool) { c.minPanX = on }

// IsMinPanningY reports whether vertical panning is minimal. See SetMinPanningY.
func (c *Camera) IsMinPanningY() bool { return c.minPanY }

// SetMinPanningY sets when vertical panning stops. If on is true, which is the default, it
// stops as soon as the object is inside the focus frame. Otherwise it goes on until the
// object is in the center of the focus frame.
func (c *Camera) SetMinPanningY(on bool) { c.minPanY = on }
