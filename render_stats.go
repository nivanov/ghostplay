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

import "time"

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

// RenderStats has numbers about the speed of the game. The engine updates them on every third
// frame, so that they can be read on the screen.
type RenderStats struct {
	Frame      int64 // Number of the frame since the start of the game.
	SceneFrame int64 // Number of the frame since the start of the scene.

	FPS        int // Frames per second that this frame's speed allows, without the wait between frames.
	AvgFPS     int // Average FPS of the last 500 frames.
	Low1PctFPS int // Average FPS of the slowest 1% of the last 500 frames.

	UserTime time.Duration // Time spent in the code of the game on this frame.
	SysTime  time.Duration // Time spent in the engine on this frame, mostly for rendering.

	Objects         int // Number of scene objects.
	RenderedObjects int // Number of scene objects that are visible and inside the camera frame.

	kbEvent    KeyboardEvent
	hasKbEvent bool
}

// KeyboardEvent returns the key press on this frame, or false if there was none.
func (s RenderStats) KeyboardEvent() (KeyboardEvent, bool) { return s.kbEvent, s.hasKbEvent }

// RenderStatsListener gets the rendering stats from the engine.
type RenderStatsListener interface {
	// OnStats is called at the end of each frame. The stats are the same as on the previous
	// frame if the engine has not updated them.
	OnStats(stats RenderStats)
}
