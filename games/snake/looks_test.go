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
	"slices"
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

func TestTitle(t *testing.T) {
	for _, dim := range []gp.Dim{gp.MustDim(80, 24), gp.MustDim(130, 45)} {
		t.Run(dim.String(), func(t *testing.T) {
			s := newTitleScene(silentAudio(t))
			s.OnActivate()
			c := newScreen(dim.Width(), dim.Height(), s.BaseScene, s.objs)
			c.wait(12)
			c.snap(t, fmt.Sprintf("title-a%d", dim.Width()))
			c.wait(400)
			c.snap(t, fmt.Sprintf("title-b%d", dim.Width()))
			for _, text := range append([]string{"Press [ENTER] to start"}, titleLines...) {
				c.wantText(t, text)
			}
			c.frame(gp.KeyEnter)
			c.wait(6)
			c.snap(t, fmt.Sprintf("title-c%d", dim.Width()))
			c.wait(40)
			if c.newScene == nil || c.next != c.newScene.ID() {
				t.Error("Enter should start a round")
			}
		})
	}
}

// TestDemo checks that the snake on the title screen stays away from the text, and eats.
func TestDemo(t *testing.T) {
	text := gp.NewRect(10, 6, gp.MustDim(60, 14))
	d := newDemo(gp.NewRect(0, 0, gp.MustDim(81, 24)), []gp.Rect{text}, particles.NewEffects())
	longest := 0
	for range 5000 {
		d.update()
		head := d.cells[0]
		if !d.field.Contains(head.X*2, head.Y) || text.Contains(head.X*2, head.Y) || slices.Contains(d.cells[1:], head) {
			t.Fatalf("the head is at %v", head)
		}
		longest = max(longest, len(d.cells))
	}
	if longest < demoMinSize+5 {
		t.Errorf("the snake only gets %d cells long", longest)
	}
}

func TestRoundLooks(t *testing.T) {
	for _, dim := range []gp.Dim{gp.MustDim(80, 24), gp.MustDim(120, 40)} {
		t.Run(dim.String(), func(t *testing.T) {
			s := newPlayScene(dim, silentAudio(t))
			c := newScreen(dim.Width(), dim.Height(), s.BaseScene, s.objs)
			s.snake.dx, s.snake.dy = initSpeed, 0
			s.score = 41
			for i := range 30 { // A longer snake.
				x, y := s.snake.cells[5].X, s.snake.cells[5].Y
				if i < 10 {
					s.snake.cells = append(s.snake.cells, gp.Int2{X: x - i, Y: y})
				} else {
					s.snake.cells = append(s.snake.cells, gp.Int2{X: x - 9 + (i - 10), Y: y - 1})
				}
			}
			head := s.snake.cells[0]
			s.yam.SetXY(head.X*2+34, head.Y)
			c.wait(18)
			c.snap(t, fmt.Sprintf("play-a%d", dim.Width()))
			s.yam.SetXY(s.snake.cells[0].X*2+4, head.Y)
			c.wait(8)
			c.snap(t, fmt.Sprintf("play-b%d", dim.Width()))
			c.wantText(t, "42 / 100")
			for !s.over {
				c.wait(1)
			}
			c.wait(5)
			c.snap(t, fmt.Sprintf("play-c%d", dim.Width()))
			c.wait(25)
			c.snap(t, fmt.Sprintf("play-d%d", dim.Width()))
			c.wait(60)
			c.snap(t, fmt.Sprintf("play-e%d", dim.Width()))
			c.wantText(t, "YOU LOST")
			c.wantText(t, "of 100")
		})
	}
}

func TestWinLooks(t *testing.T) {
	s := newPlayScene(gp.MustDim(80, 24), silentAudio(t))
	c := newScreen(80, 24, s.BaseScene, s.objs)
	s.score = winScore - 1
	s.yam.SetXY(s.snake.cells[0].X*2, s.snake.cells[0].Y)
	c.wait(80)
	c.snap(t, "play-won")
	c.wantText(t, "YOU WON")
	c.wantText(t, "100 / 100")
}

func BenchmarkFrame(b *testing.B) {
	s := newPlayScene(gp.MustDim(160, 50), silentAudio(b))
	c := newScreen(160, 50, s.BaseScene, s.objs)
	for b.Loop() {
		c.wait(1)
	}
}
