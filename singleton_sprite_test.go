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

type frameContext struct {
	testContext
	frame, sceneFrame int64
}

func (c *frameContext) Frame() int64      { return c.frame }
func (c *frameContext) SceneFrame() int64 { return c.sceneFrame }

func TestSingletonSprite(t *testing.T) {
	// The sprite is processed from frame 0 of the game, and the scene starts again in frame 3.
	frames := []*frameContext{{frame: 0}, {frame: 1, sceneFrame: 1}, {frame: 3}, {frame: 4, sceneFrame: 1}}
	for _, tt := range []struct {
		scope SingletonScope
		skip  int // Number of frames before the sprite is added.
		want  int
	}{
		{SingletonObject, 0, 1},
		{SingletonObject, 1, 1},
		{SingletonScene, 0, 2},
		{SingletonScene, 1, 1},
		{SingletonGame, 0, 1},
		{SingletonGame, 1, 0},
	} {
		for _, inMonitor := range []bool{false, true} {
			var updates, monitors int
			inUpdate := true
			s := NewSingletonSprite(func(SceneObjectContext) {
				if inUpdate {
					updates++
				} else {
					monitors++
				}
			}, SingletonOptions{ID: "s", Scope: tt.scope, InMonitor: inMonitor, Tags: []string{"a"}})
			for _, ctx := range frames[tt.skip:] {
				inUpdate = true
				s.Update(ctx)
				inUpdate = false
				s.Monitor(ctx)
			}
			got, other := updates, monitors
			if inMonitor {
				got, other = monitors, updates
			}
			if got != tt.want || other != 0 {
				t.Errorf("%+v, InMonitor = %t: %d calls, and %d in the wrong method", tt, inMonitor, got, other)
			}
			if s.ID() != "s" || !s.HasAnyTag("a") || s.IsVisible() {
				t.Errorf("ID = %q, Tags = %q, IsVisible = %t", s.ID(), s.Tags(), s.IsVisible())
			}
		}
	}
}
