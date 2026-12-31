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
	"fmt"
	"testing"

	gp "github.com/nivanov/ghostplay"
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

func TestCameraKeepsPlayerInView(t *testing.T) {
	for _, size := range [][2]int{{96, 32}, {120, 40}, {186, 50}, {220, 60}} {
		for _, kind := range []worldKind{kindStage, kindBoss} {
			t.Run(fmt.Sprintf("%dx%d-%d", size[0], size[1], kind), func(t *testing.T) {
				g := newTestGame(normalRules, 10)
				if kind == kindBoss {
					g.round.leg = legBoss
				}
				s := newPlayScene(g, g.round.newWorld(1))
				c := newPlayContext(size[0], size[1], s)
				all := c.objs
				w := s.world
				maxX, maxY := w.w-2, w.h-2
				for _, corner := range [][2]int{{1, 1}, {maxX, 1}, {maxX, maxY}, {1, maxY}} {
					w.player.place = placeAt(corner[0], corner[1])
					w.extras.boss.place = placeAt(w.w-1-corner[0], w.h-1-corner[1]) // As far away as it can be.
					// Only what moves the camera, because drawing is slow.
					c.objs = []gp.SceneObject{s.control, s.focus}
					s.flight, s.phase, s.paused = 0, phasePlay, true
					c.wait(100)
					c.objs = all
					c.wait(1)
					x, y := s.sprite.actorPos(w.player.place)
					player := gp.NewRect(x, y, gp.MustDim(tileW, tileH))
					if area := arenaRect(c.camera); !area.ContainsRect(player) {
						t.Errorf("corner %v: player at %+v, arena visible in %+v", corner, player, area)
					}
					if hud := hudRect(c.camera); hud.Overlaps(player) {
						t.Errorf("corner %v: the player is behind the status line", corner)
					}
				}
			})
		}
	}
}
