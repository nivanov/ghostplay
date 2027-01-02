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

	gp "github.com/nivanov/ghostplay"
	"github.com/nivanov/ghostplay/prefabs/particles"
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

// caveView is a world that is shown on the screen, with its light and effects. The title and the end screens
// have one too, in which nobody plays.
type caveView struct {
	world   *world
	skin    *skin
	sprite  *caveSprite
	fx      *particles.Effects
	sparks  *gp.ParticleSprite // Shows fx.
	light   caveLight
	frame   gp.Rect       // The part of the scene that is visible.
	elapsed time.Duration // Since the last tick.
}

func newCaveView(w *world, k *skin) *caveView {
	v := &caveView{world: w, skin: k, sprite: newCaveSprite(w, k), fx: particles.NewEffects()}
	v.fx.SetWall(v.isWall)
	v.sparks = v.fx.NewSprite("particles")
	v.light = caveLight{view: v, tick: -lightTicks}
	return v
}

// setWorld shows another world with the same colors.
func (v *caveView) setWorld(w *world) {
	v.world, v.sprite.world = w, w
	v.elapsed, v.sprite.progress = 0, 1
}

// runTick runs a tick when it is time for one, and reports whether it did. It never runs more than one, so
// that the game doesn't jump after a slow frame.
func (v *caveView) runTick(delta time.Duration, input func() action) bool {
	w := v.world
	period := w.tickTime()
	v.elapsed = min(v.elapsed+delta, period+gp.FrameTime)
	isTime := v.elapsed >= period && w.state != stateWon
	if isTime {
		v.elapsed -= period
		w.tick(input())
		v.sprite.afterTick()
	}
	v.sprite.progress = min(float32(v.elapsed)/float32(w.tickTime()), 1)
	return isTime
}
