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
	"strings"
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

// testContext is a context for the objects of a scene without an engine.
type testContext struct {
	ghostplay.SceneObjectContext
	canvas *ghostplay.Canvas
	key    ghostplay.KeyboardKey // KeyUnknown if no key is pressed.
	now    time.Time
}

func (c *testContext) Canvas() *ghostplay.Canvas   { return c.canvas }
func (c *testContext) CameraFrame() ghostplay.Rect { return c.canvas.Rect() }
func (c *testContext) FrameStart() time.Time       { return c.now }
func (c *testContext) KeyboardEvent() (ghostplay.KeyboardEvent, bool) {
	return ghostplay.KeyboardEvent{Key: c.key}, c.key != ghostplay.KeyUnknown
}

// frame updates the scene for one frame with a key.
func (c *testContext) frame(s *playScene, key ghostplay.KeyboardKey) {
	c.key = key
	c.now = c.now.Add(time.Second / 30)
	s.update(c)
}

func newTestScene(t *testing.T) (*playScene, *testContext) {
	t.Helper()
	levels, err := embeddedLevels()
	if err != nil {
		t.Fatal(err)
	}
	canvas := ghostplay.NewCanvas(ghostplay.MustDim(fieldW, fieldH+hudH), bgPx)
	return newPlayScene(levels, 0), &testContext{canvas: canvas, now: time.Now()}
}

func TestSceneTicks(t *testing.T) {
	s, ctx := newTestScene(t)
	for range 30 {
		ctx.frame(s, ghostplay.KeyUnknown)
	}
	ctx.frame(s, ghostplay.KeySpace)
	if s.world.ticks != 0 {
		t.Fatalf("%d ticks before the first key, want 0", s.world.ticks)
	}
	ctx.frame(s, ghostplay.KeyUp)
	for range 30 {
		ctx.frame(s, ghostplay.KeyUnknown)
	}
	if n := s.world.ticks; n < 17 || n > 19 {
		t.Errorf("%d ticks in a second, want 18", n)
	}
	if s.world.player.py >= playerStartY*cellH {
		t.Error("the key should be kept until the tick")
	}

	ctx.frame(s, ghostplay.KeyLoP)
	n := s.world.ticks
	for range 30 {
		ctx.frame(s, ghostplay.KeyUnknown)
	}
	if s.world.ticks != n {
		t.Error("the world moves during the pause")
	}

	ctx.frame(s, ghostplay.KeyLoR)
	if s.round.lives != startLives-1 || s.world.ticks != 0 || s.started {
		t.Errorf("lives = %d, ticks = %d, started = %t", s.round.lives, s.world.ticks, s.started)
	}
}

func TestSceneRender(t *testing.T) {
	s, ctx := newTestScene(t)
	s.field.Render(ctx)
	s.drawHUD(ctx)
	line := func(y int) string {
		var sb strings.Builder
		for x := range ctx.canvas.Width() {
			sb.WriteRune(ctx.canvas.ZPixel(x, y).Px.Char)
		}
		return strings.TrimRight(sb.String(), " ")
	}
	if got, want := line(29), "::/|\\|"; !strings.HasPrefix(got, want) {
		t.Errorf("line 29 = %q, want prefix %q", got, want)
	}
	if got, want := line(33), "Score 000000   Yams  22   Lives   5   Level  1   Speed 3"; got != want {
		t.Errorf("HUD = %q, want %q", got, want)
	}
}
