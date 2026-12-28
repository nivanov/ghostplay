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

func TestSpacerSprite(t *testing.T) {
	s := NewSpacerSprite(MustDim(3, 2), SpriteOptions{X: 1, Y: 4, Collidable: true})
	check := func(w, h int) {
		t.Helper()
		if want := NewRect(1, 4, MustDim(w, h)); s.Rect() != want {
			t.Errorf("Rect = %v, want %v", s.Rect(), want)
		}
	}
	check(3, 2)
	s.SetWidth(5)
	check(5, 2)
	s.SetHeight(0)
	check(5, 0)
	s.SetDim(MustDim(7, 8))
	check(7, 8)
	if r, ok := s.CollisionRect(); !ok || r != s.Rect() {
		t.Errorf("CollisionRect = %v, %t", r, ok)
	}
}
