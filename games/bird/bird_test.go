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
	"testing"
	"time"

	"github.com/nivanov/ghostplay"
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

// testContext is a context for scene objects without an engine.
type testContext struct {
	ghostplay.SceneObjectContext
	canvas   *ghostplay.Canvas
	key      ghostplay.KeyboardKey // KeyUnknown if no key is pressed.
	frame    int64
	objs     []ghostplay.SceneObject
	deleted  int
	nextRuns []func(ghostplay.SceneObjectContext)
}

func (c *testContext) Canvas() *ghostplay.Canvas           { return c.canvas }
func (c *testContext) CameraFrame() ghostplay.Rect         { return c.canvas.Rect() }
func (c *testContext) ID() string                          { return "test" }
func (c *testContext) IsVisible() bool                     { return true }
func (c *testContext) Frame() int64                        { return c.frame }
func (c *testContext) FrameStart() time.Time               { return time.Unix(0, 0) }
func (c *testContext) AddObject(obj ghostplay.SceneObject) { c.objs = append(c.objs, obj) }
func (c *testContext) DeleteObject(string)                 { c.deleted++ }
func (c *testContext) RunNextFrame(f func(ghostplay.SceneObjectContext)) {
	c.nextRuns = append(c.nextRuns, f)
}
func (c *testContext) ObjectsWithAnyTag(tags ...string) []ghostplay.SceneObject {
	var res []ghostplay.SceneObject
	for _, obj := range c.objs {
		if o, ok := obj.(interface{ HasAnyTag(...string) bool }); ok && o.HasAnyTag(tags...) {
			res = append(res, obj)
		}
	}
	return res
}
func (c *testContext) IsKeyPressed(key ghostplay.KeyboardKey) bool { return c.key == key }
func (c *testContext) KeyboardEvent() (ghostplay.KeyboardEvent, bool) {
	return ghostplay.KeyboardEvent{Key: c.key}, c.key != ghostplay.KeyUnknown
}

// newTestScene returns a silent game scene with a 120x40 canvas.
func newTestScene(t *testing.T) (*gameScene, *testContext) {
	t.Helper()
	snd, err := loadAudio()
	if err != nil {
		t.Fatal(err)
	}
	snd.on = false
	s, err := newGameScene(snd)
	if err != nil {
		t.Fatal(err)
	}
	return s, &testContext{canvas: ghostplay.NewCanvas(ghostplay.MustDim(120, 40), gameBgPx)}
}

func TestFlying(t *testing.T) {
	s, ctx := newTestScene(t)
	ctx.key = ghostplay.KeySpace
	s.bird.Update(ctx) // No control in the first second.
	if s.bird.Y() != birdY || s.vel != 0 {
		t.Fatalf("y = %d, vel = %v before the first second", s.bird.Y(), s.vel)
	}
	s.frames = ghostplay.FPS
	s.bird.Update(ctx)
	if s.bird.Y() != birdY-1 || s.delta != 0.6 {
		t.Errorf("after a jump: y = %d, delta = %v", s.bird.Y(), s.delta)
	}
	ctx.key = ghostplay.KeyUnknown
	for range 30 {
		s.bird.Update(ctx)
	}
	if s.bird.Y() <= birdY {
		t.Errorf("y = %d, the bird should fall", s.bird.Y())
	}
}

func TestCollisions(t *testing.T) {
	for _, tt := range []struct {
		name         string
		y, pipeX     int
		cut          int
		dead         bool
		wantX        int
		wantVelocity float32
	}{
		{"free", 10, noPipeX, 0, false, birdX, 0},
		{"through the gap", 10, 18, 20, false, birdX, 0},
		{"bottom pipe", 18, 18, 20, true, 18 - 5 + 2, 0},
		{"top pipe", 5, 18, 20, true, 18 - 5 + 2, 0},
		{"top of screen", 0, noPipeX, 0, true, birdX, 5},
		{"bottom of screen", 40, noPipeX, 0, true, birdX, 0},
	} {
		t.Run(tt.name, func(t *testing.T) {
			s, _ := newTestScene(t)
			s.bird.SetY(tt.y)
			s.closestPipeX, s.closestPipeCut = tt.pipeX, tt.cut
			s.bird.collide(40)
			if s.dead != tt.dead || s.bird.X() != tt.wantX || s.vel != tt.wantVelocity {
				t.Errorf("dead = %t, x = %d, vel = %v", s.dead, s.bird.X(), s.vel)
			}
		})
	}
}

func TestLostWithoutAudio(t *testing.T) {
	s, ctx := newTestScene(t)
	s.kill(0, false)
	s.bird.Update(ctx)
	if !s.lostSpr.IsVisible() || s.bird.IsVisible() {
		t.Error("the dialog should replace the bird on the frame after a crash")
	}
}

func TestSpawnAndRestart(t *testing.T) {
	s, ctx := newTestScene(t)
	s.bird.Update(ctx)
	count := func(tag string) int { return len(ctx.ObjectsWithAnyTag(tag)) }
	if b, g, p := count("building"), count("grass"), count("pipe"); b != 23 || g != 26 || p != 5 {
		t.Fatalf("buildings = %d, grass = %d, pipes = %d", b, g, p)
	}

	s.dead, s.score = true, 7
	s.showLost()
	ctx.key = ghostplay.KeyEnter
	s.lostSpr.Update(ctx)
	if ctx.deleted != 23+26+5 || s.score != 0 || s.lostSpr.IsVisible() || !s.bird.IsVisible() || !s.dead {
		t.Errorf("deleted = %d, score = %d, dead = %t", ctx.deleted, s.score, s.dead)
	}
	for _, f := range ctx.nextRuns {
		f(ctx)
	}
	if s.dead || s.closestPipeX != noPipeX {
		t.Error("the bird should be alive on the next frame")
	}
}

func TestPipeScores(t *testing.T) {
	s, ctx := newTestScene(t)
	pipe := s.newPipe(birdX + 2)
	pipe.Render(ctx)
	if s.score != 0 || s.closestPipeX != birdX+1 || s.closestPipeCut < 12 {
		t.Fatalf("score = %d, closest = %d, cut = %d", s.score, s.closestPipeX, s.closestPipeCut)
	}
	for range 3 {
		pipe.Render(ctx)
	}
	if s.score != 1 || s.closestPipeX != noPipeX {
		t.Errorf("score = %d, closest = %d", s.score, s.closestPipeX)
	}
}

func TestDifficulty(t *testing.T) {
	s, _ := newTestScene(t)
	for _, tt := range []struct{ score, width, gap int }{
		{5, 6, 13}, {7, 6, 13}, {10, 10, 10}, {15, 13, 7}, {0, 5, 15},
	} {
		s.score = tt.score
		s.setDifficulty()
		if s.pipeWidth != tt.width || s.pipeGapHeight != tt.gap {
			t.Errorf("score %d: width = %d, gap = %d", tt.score, s.pipeWidth, s.pipeGapHeight)
		}
	}
}

func TestSceneryRenders(t *testing.T) {
	s, ctx := newTestScene(t)
	s.newBuilding(8, 10, 3).Render(ctx)
	if px := ctx.canvas.ZPixel(5, 32).Px; px.Tag != 1 {
		t.Errorf("no window: %v", px)
	}
	for range 50 {
		s.sparkle.Render(ctx, ctx.canvas.Rect(), true)
	}
	s.newGrass(0, 37).Update(ctx)
}

func TestNewTitleScene(t *testing.T) {
	if _, err := newTitleScene(&audio{}); err != nil {
		t.Error(err)
	}
}
