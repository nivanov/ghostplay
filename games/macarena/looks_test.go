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

func TestLooks(t *testing.T) {
	for _, dim := range []gp.Dim{gp.MustDim(100, 23), gp.MustDim(101, 30), gp.MustDim(150, 48)} {
		t.Run(dim.String(), func(t *testing.T) {
			s := newTestScene(t)
			c := newScreen(dim.Width(), dim.Height(), s.BaseScene, s.objs)
			snap := func(name string) { c.snap(t, fmt.Sprintf("%s-%d", name, dim.Width())) }
			c.wait(24)
			snap("a")
			c.wait(60)
			snap("b")
			c.wantText(t, "Press [1] to [5] to get everybody dancing")
			c.wantText(t, helpText)
			c.wantText(t, "[1]")
			keys := []gp.KeyboardKey{gp.Key1, gp.Key2, gp.Key3, gp.Key4, gp.Key5}
			for i, key := range keys {
				c.frame(key)
				c.wait(6)
				if i == 1 {
					snap("c")
					c.wantText(t, "2 of 5 dance")
				}
			}
			c.wait(8)
			snap("d")
			c.wantText(t, "EVERYBODY DANCES!")
			c.wait(150)
			snap("e")
			c.frame(gp.Key3)
			c.wait(20)
			snap("f")
			c.wantText(t, "4 of 5 dance")
		})
	}
}

func TestSound(t *testing.T) {
	s := newTestScene(t)
	c := newScreen(100, 23, s.BaseScene, s.objs)
	c.frame(gp.KeyCtrlA)
	c.wantText(t, "(sound off)")
	if v := s.music.Volume(); v != 0 {
		t.Errorf("volume = %v after Ctrl-A, want 0", v)
	}
	c.frame(gp.KeyCtrlA)
	if v := s.music.Volume(); v != 1 {
		t.Errorf("volume = %v after Ctrl-A again, want 1", v)
	}
}

// BenchmarkFrame is a frame of the party in a large terminal.
func BenchmarkFrame(b *testing.B) {
	s := newTestScene(b)
	c := newScreen(200, 60, s.BaseScene, s.objs)
	for _, key := range []gp.KeyboardKey{gp.Key1, gp.Key2, gp.Key3, gp.Key4, gp.Key5} {
		c.frame(key)
	}
	for b.Loop() {
		c.wait(1)
	}
}
