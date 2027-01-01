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

func silentAudio(t testing.TB) *audio {
	t.Helper()
	snd, err := loadAudio()
	if err != nil {
		t.Fatal(err)
	}
	snd.on = false
	return snd
}

var testDims = []gp.Dim{gp.MustDim(120, 40), gp.MustDim(180, 55)}

func TestTitle(t *testing.T) {
	for _, dim := range testDims {
		t.Run(dim.String(), func(t *testing.T) {
			s := newTitleScene(silentAudio(t))
			c := newScreen(dim.Width(), dim.Height(), s.BaseScene, s.objs)
			c.wait(45)
			c.snap(t, fmt.Sprintf("title-a%d", dim.Width()))
			for range 3000 {
				c.wait(1)
				if c.frames%600 == 0 {
					c.snap(t, fmt.Sprintf("title-%d-%d", dim.Width(), c.frames))
				}
				for _, p := range s.pipes {
					y := floor(s.y)
					if p.x < birdX+birdW && p.x+pipeW > birdX && (y <= p.bottom-demoGap || y+birdH > p.bottom) {
						t.Fatalf("frame %d: the bird at %d hits the pipes at %d", c.frames, y, p.bottom)
					}
				}
			}
			for _, text := range append([]string{"Press [SPACE] to start"}, titleLines...) {
				c.wantText(t, text)
			}
			c.frame(gp.KeySpace)
			c.wait(20)
			if c.next != "play" {
				t.Errorf("scene = %q after Space, want the game", c.next)
			}
		})
	}
}

func TestFlightLooks(t *testing.T) {
	for _, dim := range testDims {
		t.Run(dim.String(), func(t *testing.T) {
			s := newGameScene(silentAudio(t))
			c := newScreen(dim.Width(), dim.Height(), s.BaseScene, s.objs)
			snap := func(name string) { c.snap(t, fmt.Sprintf("play-%s%d", name, dim.Width())) }
			c.wait(25)
			c.wantText(t, "[Space]  Flap")
			for i := 0; s.score < 18; i++ { // Put the bird into each gap.
				s.vel, s.delta = 0, initDelta
				if s.closestPipeX < birdX+12 {
					s.bird.SetY(s.closestPipeCut - 5)
				}
				key := gp.KeyUnknown
				if s.bird.Y() > dim.Height()/2 {
					key = gp.KeySpace
				}
				last := s.score
				c.frame(key)
				if s.dead {
					t.Fatalf("the bird is dead at score %d", s.score)
				}
				if last != s.score && (s.score == 1 || s.score%5 == 1) {
					c.wait(4)
					snap(fmt.Sprintf("s%02d-", s.score))
				}
			}
			for !s.dead {
				c.wait(1)
			}
			c.wait(4)
			snap("x")
			c.wait(16)
			snap("y")
			c.wait(60)
			snap("z")
			c.wantText(t, "YOUR BEST FLIGHT")
			c.wantText(t, "Silver")

			c.frame(gp.KeyEnter)
			c.wait(15) // Without a key, the bird falls down after this.
			if s.dead || s.score != 0 {
				t.Errorf("dead = %t, score = %d after a restart", s.dead, s.score)
			}
			c.wantText(t, "[Space]  Flap")
		})
	}
}

func BenchmarkFrame(b *testing.B) {
	s := newGameScene(silentAudio(b))
	c := newScreen(180, 55, s.BaseScene, s.objs)
	for b.Loop() {
		c.wait(1)
	}
}
