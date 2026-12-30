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

// testContext is a context for a snake without an engine.
type testContext struct {
	gp.SceneObjectContext
	canvas *gp.Canvas
	key    gp.KeyboardKey // KeyUnknown if no key is pressed.
	added  []gp.SceneObject
}

func (c *testContext) Canvas() *gp.Canvas                   { return c.canvas }
func (c *testContext) CameraFrame() gp.Rect                 { return c.canvas.Rect() }
func (c *testContext) AddObject(obj gp.SceneObject)         { c.added = append(c.added, obj) }
func (c *testContext) IsKeyPressed(key gp.KeyboardKey) bool { return c.key == key }
func (c *testContext) KeyboardEvent() (gp.KeyboardEvent, bool) {
	return gp.KeyboardEvent{Key: c.key}, c.key != gp.KeyUnknown
}

// newTestScene returns a silent 80x24 play scene. The snake moves right, and the yam is far away.
func newTestScene(t *testing.T) (*playScene, *testContext) {
	t.Helper()
	snd, err := loadAudio()
	if err != nil {
		t.Fatal(err)
	}
	snd.on = false
	dim := gp.MustDim(80, 24)
	sc := newPlayScene(dim, snd)
	sc.snake.dx, sc.snake.dy = initSpeed, 0
	sc.yam.SetXY(2, sc.snake.field.Y)
	return sc, &testContext{canvas: gp.NewCanvas(dim, bgPx)}
}

func TestSnakeMovesAndTurns(t *testing.T) {
	sc, ctx := newTestScene(t)
	s := sc.snake
	want := slices.Clone(s.cells)
	step := func(dx, dy int) {
		t.Helper()
		want = slices.Insert(want[:len(want)-1], 0, gp.Int2{X: want[0].X + dx, Y: want[0].Y + dy})
		s.Update(ctx) // At the initial speed, a step takes 2 frames.
		s.Update(ctx)
		if !slices.Equal(s.cells, want) {
			t.Fatalf("cells = %v, want %v", s.cells, want)
		}
	}
	press := func(key gp.KeyboardKey, dx, dy float32) {
		t.Helper()
		ctx.key = key
		s.turn(ctx)
		ctx.key = gp.KeyUnknown
		if s.dx != dx || s.dy != dy {
			t.Fatalf("key %v: direction = (%v, %v), want (%v, %v)", key, s.dx, s.dy, dx, dy)
		}
	}
	step(1, 0)
	press(gp.KeyLeft, initSpeed, 0) // It can't go back.
	press(gp.KeyDown, 0, initSpeed)
	step(0, 1)
	press(gp.KeyLoW, 0, initSpeed)
	press(gp.KeyLoA, -initSpeed, 0)
	step(-1, 0)
	press(gp.KeyUp, 0, -initSpeed)
}

func TestSnakeEatsYam(t *testing.T) {
	sc, ctx := newTestScene(t)
	s := sc.snake
	size := len(s.cells)
	x, y := s.cells[0].X*2+1, s.cells[0].Y
	sc.yam.SetXY(x, y)
	s.Update(ctx)
	sc.yam.SetXY(2, s.field.Y)
	for range 4 {
		s.Update(ctx)
	}
	if sc.score != 1 || len(s.cells) != size+1 || sc.over {
		t.Errorf("score = %d, size = %d, over = %t; want 1, %d, false", sc.score, len(s.cells), sc.over, size+1)
	}
	if s.speed <= initSpeed {
		t.Error("the snake should be faster")
	}
	if len(ctx.added) != 1 {
		t.Errorf("added %d objects, want 1 bubble", len(ctx.added))
	}
}

func TestDropYam(t *testing.T) {
	sc, _ := newTestScene(t)
	for range 1000 {
		sc.dropYam()
		x, y := sc.yam.X(), sc.yam.Y()
		if f := sc.snake.field; !f.Contains(x, y) || !f.Contains(x+1, y) {
			t.Fatalf("yam at (%d, %d) is outside of %v", x, y, f)
		}
	}
}

func TestWin(t *testing.T) {
	sc, ctx := newTestScene(t)
	sc.score = winScore - 1
	head := sc.snake.cells[0]
	sc.yam.SetXY(head.X*2, head.Y)
	sc.snake.Update(ctx)
	if !sc.over || sc.snake.dead || !sc.won.IsVisible() || sc.lost.IsVisible() || sc.yam.IsVisible() {
		t.Errorf("over = %t, dead = %t, won = %t, lost = %t, yam = %t",
			sc.over, sc.snake.dead, sc.won.IsVisible(), sc.lost.IsVisible(), sc.yam.IsVisible())
	}
}

func TestLose(t *testing.T) {
	for _, tt := range []struct {
		name   string
		dx, dy float32
	}{{"right", initSpeed, 0}, {"left", -initSpeed, 0}, {"up", 0, -initSpeed}, {"down", 0, initSpeed}} {
		t.Run(tt.name, func(t *testing.T) {
			sc, ctx := newTestScene(t)
			s := sc.snake
			s.cells = s.cells[:1] // So that it can go left.
			s.dx, s.dy = tt.dx, tt.dy
			for range 200 {
				s.Update(ctx)
				if sc.over {
					break
				}
				if c := s.cells[0]; !s.hasCrashed() && (!s.field.Contains(c.X*2, c.Y) || !s.field.Contains(c.X*2+1, c.Y)) {
					t.Fatalf("the snake is alive at %v, outside of %v", c, s.field)
				}
			}
			if !sc.over || !s.dead || !sc.lost.IsVisible() || sc.won.IsVisible() {
				t.Errorf("over = %t, dead = %t, lost = %t, won = %t",
					sc.over, s.dead, sc.lost.IsVisible(), sc.won.IsVisible())
			}

			ctx.key = gp.KeySpace
			s.Update(ctx)
			if !sc.fadeOut.IsActive() {
				t.Error("Space should end the round")
			}
		})
	}
}

func TestSnakeBitesItself(t *testing.T) {
	sc, _ := newTestScene(t)
	s := sc.snake
	if s.hasCrashed() {
		t.Fatal("a new snake should be alive")
	}
	s.cells[3] = s.cells[0]
	if !s.hasCrashed() {
		t.Error("the snake should die when it bites itself")
	}
}

func TestNewTitleScene(t *testing.T) {
	if _, err := newTitleScene(&audio{}); err != nil {
		t.Error(err)
	}
}
