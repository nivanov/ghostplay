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

package shaders

import (
	"fmt"
	"time"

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

// timedShader is the common part of the shaders that measure time instead of counting frames, and
// can last forever. [ghostplay.DurationShader] is the one for effects with a number of frames.
type timedShader struct {
	entireFrame bool
	active      bool
	start       time.Time     // Zero until the first frame of the effect.
	duration    time.Duration // 0 if the effect has no end.
	onFinish    func(ctx ghostplay.SceneObjectContext)
	reset       func() // Removes the state of the effect when it stops.
}

// SetDuration sets the duration of the effect, counted from its start. If d is 0, the effect has no
// end. Otherwise it panics if d is not longer than [ghostplay.FrameTime].
func (s *timedShader) SetDuration(d time.Duration) {
	if d != 0 && d <= ghostplay.FrameTime {
		panic(fmt.Sprintf("shaders: duration of a shader must be 0 or > %v: %v", ghostplay.FrameTime, d))
	}
	s.duration = d
}

// Start starts the effect. If it is already active, only the duration starts again. The duration is
// counted from the next frame.
func (s *timedShader) Start() {
	s.start = time.Time{}
	s.active = true
}

// Stop ends the effect without calling OnFinish.
func (s *timedShader) Stop() {
	s.reset()
	s.active = false
}

// Toggle calls Stop if the effect is active, and Start if it isn't.
func (s *timedShader) Toggle() {
	if s.active {
		s.Stop()
	} else {
		s.Start()
	}
}

// IsActive reports whether the effect has started and is not finished.
func (s *timedShader) IsActive() bool { return s.active }

// nextFrame reports whether the effect must be drawn on this frame. It ends the effect if its time
// is over. Time while the object is invisible or outside the camera frame counts too, but the effect
// only ends when it could be drawn.
func (s *timedShader) nextFrame(ctx ghostplay.SceneObjectContext, inCamera bool) bool {
	if !s.active {
		return false
	}
	if s.start.IsZero() {
		s.start = time.Now()
	}
	if !s.entireFrame && (!inCamera || !ctx.IsVisible()) {
		return false
	}
	if s.duration != 0 && time.Since(s.start) > s.duration {
		s.Stop()
		if s.onFinish != nil {
			s.onFinish(ctx)
		}
		return false
	}
	return true
}
