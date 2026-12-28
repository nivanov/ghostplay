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

package main

import (
	"time"

	"github.com/nivanov/ghostplay"
	"github.com/nivanov/ghostplay/games/palette"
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

// paddleShader changes the color of a paddle for a short time when it hits the ball.
type paddleShader struct {
	started time.Time
	active  bool
}

// start starts the effect.
func (s *paddleShader) start(ctx ghostplay.SceneObjectContext) {
	s.started = ctx.FrameStart()
	s.active = true
}

func (s *paddleShader) Render(ctx ghostplay.SceneObjectContext, objRect ghostplay.Rect, _ bool) {
	if s.active && ctx.FrameStart().Sub(s.started) > 250*time.Millisecond {
		s.active = false
	}
	if !s.active {
		return
	}
	c := ctx.Canvas()
	for x, y := range objRect.Intersect(c.Rect()).Points() {
		zpx := c.ZPixel(x, y)
		c.DrawPixel(zpx.Px.WithBg(palette.C2), x, y, zpx.Z)
	}
}
