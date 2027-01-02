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

func silentAudio(t testing.TB) *audio {
	t.Helper()
	snd, err := loadAudio()
	if err != nil {
		t.Fatal(err)
	}
	snd.on = false
	return snd
}

var testDims = []gp.Dim{gp.MustDim(80, 24), gp.MustDim(130, 45)}

func TestTitle(t *testing.T) {
	for _, dim := range testDims {
		t.Run(dim.String(), func(t *testing.T) {
			s := newTitleScene(silentAudio(t))
			c := newScreen(dim.Width(), dim.Height(), s.BaseScene, s.objs)
			s.OnActivate()
			c.wait(24)
			c.snap(t, fmt.Sprintf("title-a%d", dim.Width()))
			c.wait(300)
			c.snap(t, fmt.Sprintf("title-b%d", dim.Width()))
			for _, text := range append([]string{"Press [ENTER] to start"}, titleLines...) {
				c.wantText(t, text)
			}
			c.frame(gp.KeyEnter)
			c.wait(30)
			if c.next != "play" {
				t.Errorf("scene = %q after Enter, want the game", c.next)
			}
		})
	}
}

// TestDemo checks that the paddles on the title screen always reach the ball.
func TestDemo(t *testing.T) {
	for _, dim := range testDims {
		d, fx := newDemo(dim.Width(), dim.Height()), particles.NewEffects()
		for range 10000 {
			d.update(fx)
			for i, hit := range d.hits {
				if y := d.paddles[i]; hit == 1 && (d.y <= y-ballH || d.y >= y+paddleH) {
					t.Fatalf("%v: paddle %d at %v misses the ball at %v", dim, i, y, d.y)
				}
			}
		}
	}
}

func TestGameLooks(t *testing.T) {
	for _, dim := range testDims {
		t.Run(dim.String(), func(t *testing.T) {
			w := dim.Width()
			s := newPlayScene(silentAudio(t))
			c := newScreen(w, dim.Height(), s.BaseScene, s.objs)
			snap := func(name string) { c.snap(t, fmt.Sprintf("play-%s%d", name, w)) }
			s.OnActivate()
			s.player.setScore(9)
			s.npc.setScore(4)
			c.wait(40)
			snap("a")
			c.wantText(t, "PLAYER 1 READY")
			c.wantText(t, "MATCH POINT")
			c.wantText(t, "CPU")

			c.frame(gp.KeySpace)
			c.wait(8)
			snap("b")
			s.ball.moveTo(5, s.player.Y()-1) // At the edge of the paddle.
			s.ball.angle = 180
			for !s.ball.isBoosted {
				c.wait(1)
			}
			c.wait(5)
			snap("c")
			s.ball.moveTo(w-6, 1)
			s.ball.angle = 0
			for s.playing {
				s.npc.moveTo(w-1, dim.Height()-paddleH)
				c.wait(1)
			}
			c.wait(5)
			snap("d")
			c.wait(60)
			snap("e")
			c.wantText(t, "YOU WON")
			c.wantText(t, "You       10")
		})
	}
}

func BenchmarkFrame(b *testing.B) {
	s := newPlayScene(silentAudio(b))
	c := newScreen(160, 50, s.BaseScene, s.objs)
	s.OnActivate()
	for b.Loop() {
		c.frame(gp.KeySpace)
	}
}
