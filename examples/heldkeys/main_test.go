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
	"slices"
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

// testContext has the keyboard of one frame.
type testContext struct {
	gp.SceneObjectContext
	hasReleases bool
	down        []gp.KeyboardKey // In the order they were pressed.
	pressed     gp.KeyboardKey
}

func (c testContext) CameraFrame() gp.Rect { return gp.NewRect(0, 0, gp.MustDim(sceneW, sceneH)) }
func (c testContext) HasKeyReleases() bool { return c.hasReleases }

func (c testContext) IsKeyDown(key gp.KeyboardKey) bool { return slices.Contains(c.down, key) }

func (c testContext) LastKeyDown(keys ...gp.KeyboardKey) (gp.KeyboardKey, bool) {
	for _, key := range slices.Backward(c.down) {
		if slices.Contains(keys, key) {
			return key, true
		}
	}
	return gp.KeyUnknown, false
}

func (c testContext) KeyboardEvent() (gp.KeyboardEvent, bool) {
	return gp.KeyboardEvent{Key: c.pressed}, c.pressed != gp.KeyUnknown
}

func TestShip(t *testing.T) {
	held := func(keys ...gp.KeyboardKey) testContext { return testContext{hasReleases: true, down: keys} }
	pressed := func(key gp.KeyboardKey) testContext { return testContext{pressed: key} }
	tests := []struct {
		name string
		ctx  testContext
		dx   int
	}{
		{"left", held(gp.KeyLeft), -1},
		{"left, then also right", held(gp.KeyLeft, gp.KeyRight), 1},
		{"left again", held(gp.KeyLeft), -1},
		{"released", held(), 0},
		{"no releases: right", pressed(gp.KeyRight), 1},
		{"no releases: no key", pressed(gp.KeyUnknown), 1},
		{"no releases: A", pressed(gp.KeyUpA), -1},
		{"no releases: down", pressed(gp.KeyDown), 0},
	}
	s := newShip()
	for _, tt := range tests {
		x := s.x
		s.Update(tt.ctx)
		if got := s.x - x; got != tt.dx {
			t.Errorf("%s: the ship moved by %d, want %d", tt.name, got, tt.dx)
		}
	}
}

func TestShots(t *testing.T) {
	s := newShip()
	for range 2 * shotEvery {
		s.Update(testContext{hasReleases: true, down: []gp.KeyboardKey{gp.KeyLeft, gp.KeySpace}})
	}
	if len(s.shots) != 2 {
		t.Errorf("there are %d shots, want 2", len(s.shots))
	}
}
