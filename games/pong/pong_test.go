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
	"math"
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
	event  ghostplay.KeyboardEvent // The key is KeyUnknown if no key is pressed.
	now    time.Time
	scene  string // Where the game switches to.
}

func (c *testContext) Canvas() *ghostplay.Canvas                   { return c.canvas }
func (c *testContext) CameraFrame() ghostplay.Rect                 { return c.canvas.Rect() }
func (c *testContext) FrameStart() time.Time                       { return c.now }
func (c *testContext) SwitchScene(id string)                       { c.scene = id }
func (c *testContext) IsKeyPressed(key ghostplay.KeyboardKey) bool { return c.event.Key == key }
func (c *testContext) KeyboardEvent() (ghostplay.KeyboardEvent, bool) {
	return c.event, c.event.Key != ghostplay.KeyUnknown
}

// newTestScene returns a silent 80x24 play scene where the player has to serve.
func newTestScene(t *testing.T) (*playScene, *testContext) {
	t.Helper()
	snd, err := loadAudio()
	if err != nil {
		t.Fatal(err)
	}
	snd.on = false
	s := newPlayScene(snd)
	ctx := &testContext{canvas: ghostplay.NewCanvas(ghostplay.MustDim(80, 24), bgPx), now: time.Now()}
	s.OnActivate()
	s.control(ctx)
	return s, ctx
}

// serve presses Space for one frame.
func serve(t *testing.T, s *playScene, ctx *testContext) {
	t.Helper()
	ctx.event.Key = ghostplay.KeySpace
	s.control(ctx)
	ctx.event.Key = ghostplay.KeyUnknown
	if !s.playing || s.serve.IsVisible() {
		t.Fatalf("playing = %t, dialog = %t after Space", s.playing, s.serve.IsVisible())
	}
}

func TestServe(t *testing.T) {
	s, ctx := newTestScene(t)
	if s.playing || !s.serve.IsVisible() {
		t.Fatalf("playing = %t, dialog = %t before Space", s.playing, s.serve.IsVisible())
	}
	if s.player.X() != 0 || s.npc.X() != 79 || s.player.Y() != 10 || s.npc.Y() != 10 {
		t.Errorf("paddles at %v and %v", s.player.Rect(), s.npc.Rect())
	}
	x := s.ball.X()
	s.ball.Update(ctx)
	if s.ball.X() != x {
		t.Error("the ball should wait for the player")
	}
	serve(t, s, ctx)
	s.ball.Update(ctx)
	if s.ball.X() >= x {
		t.Error("the ball should fly to the player")
	}
}

func TestPlayerMoves(t *testing.T) {
	s, ctx := newTestScene(t)
	serve(t, s, ctx)
	for _, tt := range []struct {
		key    ghostplay.KeyboardKey
		repeat bool
		want   float64
	}{
		{ghostplay.KeyLoW, false, -1},
		{ghostplay.KeyUp, true, -1.2},
		{ghostplay.KeyLoS, false, 1},
		{ghostplay.KeyDown, true, 1.2},
		{ghostplay.KeyLoA, false, 0},
	} {
		s.player.moveTo(0, 10)
		ctx.event = ghostplay.KeyboardEvent{Key: tt.key, SameAsLast: tt.repeat, Frame: 1}
		s.player.Update(ctx)
		if got := s.player.y - 10; math.Abs(got-tt.want) > 1e-9 {
			t.Errorf("key %v, repeated %t: moved by %v, want %v", tt.key, tt.repeat, got, tt.want)
		}
	}
	for key, want := range map[ghostplay.KeyboardKey]int{ghostplay.KeyUp: 0, ghostplay.KeyDown: 19} {
		ctx.event = ghostplay.KeyboardEvent{Key: key}
		for range 30 {
			s.player.Update(ctx)
		}
		if s.player.Y() != want {
			t.Errorf("key %v: the paddle stops at %d, want %d", key, s.player.Y(), want)
		}
	}
}

func TestNPCFollowsBall(t *testing.T) {
	s, ctx := newTestScene(t)
	serve(t, s, ctx)
	for _, y := range []int{0, 22} {
		s.ball.moveTo(40, y)
		for range 200 {
			s.npc.Update(ctx)
		}
		if !s.npc.hits(float64(y)) {
			t.Errorf("paddle at %d doesn't reach the ball at %d", s.npc.Y(), y)
		}
	}
}

func TestBallBouncesOffPaddles(t *testing.T) {
	for _, tt := range []struct {
		name  string
		ballY int
		boost bool
	}{{"center", 12, false}, {"top", 9, true}, {"bottom", 14, true}} {
		t.Run(tt.name, func(t *testing.T) {
			s, ctx := newTestScene(t)
			serve(t, s, ctx)
			check := func(p *paddle, x, angle int, wantRight bool) {
				t.Helper()
				s.ball.moveTo(x, tt.ballY)
				s.ball.angle = angle
				s.ball.Update(ctx)
				if right := math.Cos(float64(s.ball.angle)*math.Pi/180) > 0; right != wantRight {
					t.Errorf("angle = %d after the bounce", s.ball.angle)
				}
				if s.ball.boost.active != tt.boost || s.boost.IsVisible() != tt.boost {
					t.Errorf("boost = %t, want %t", s.ball.boost.active, tt.boost)
				}
				if !p.flash.active {
					t.Error("the paddle should flash")
				}
			}
			check(s.player, 1, 180, true)
			check(s.npc, 76, 0, false)
			if s.player.score != 0 || s.npc.score != 0 {
				t.Errorf("score = %d:%d", s.player.score, s.npc.score)
			}
		})
	}
}

func TestBallBouncesOffWalls(t *testing.T) {
	s, ctx := newTestScene(t)
	serve(t, s, ctx)
	for _, tt := range []struct{ y, angle float64 }{{0, 30}, {22, -30}, {-3, 30}, {25, -30}} {
		s.ball.x, s.ball.y, s.ball.angle = 30, tt.y, int(tt.angle)
		for range 5 {
			s.ball.Update(ctx)
			if y := s.ball.Y(); y < 0 || y > 22 {
				t.Fatalf("the ball is drawn at %d", y)
			}
		}
		// It bounces only once, also if it needs more than one frame to come back.
		if s.ball.angle != -int(tt.angle) {
			t.Errorf("angle = %d, want %v", s.ball.angle, -tt.angle)
		}
	}
}

func TestPoints(t *testing.T) {
	s, ctx := newTestScene(t)
	miss := func(x, angle int) {
		t.Helper()
		serve(t, s, ctx)
		s.ball.moveTo(x, 2) // The paddles are in the center.
		s.ball.angle = angle
		for range 3 {
			s.ball.Update(ctx)
		}
		if s.playing {
			t.Fatal("the ball should be out")
		}
		s.control(ctx)
	}
	miss(0, 180)
	if s.player.score != 0 || s.npc.score != 1 || s.speeds != initSpeeds {
		t.Errorf("score = %d:%d, speeds = %v", s.player.score, s.npc.score, s.speeds)
	}
	miss(77, 0)
	if s.player.score != 1 || s.npc.score != 1 || s.speeds.ball <= initSpeeds.ball || s.speeds.npc <= initSpeeds.npc {
		t.Errorf("score = %d:%d, speeds = %v", s.player.score, s.npc.score, s.speeds)
	}
	if !s.serve.IsVisible() || s.over {
		t.Error("the player should serve again")
	}
}

func TestGameOver(t *testing.T) {
	for _, playerWins := range []bool{true, false} {
		s, ctx := newTestScene(t)
		serve(t, s, ctx)
		p := s.npc
		if playerWins {
			p = s.player
		}
		p.score = winScore - 1
		s.addPoint(p)
		s.control(ctx)
		if !s.over || s.won.IsVisible() != playerWins || s.lost.IsVisible() == playerWins || s.serve.IsVisible() {
			t.Errorf("over = %t, won = %t, lost = %t, serve = %t",
				s.over, s.won.IsVisible(), s.lost.IsVisible(), s.serve.IsVisible())
		}
		ctx.event.Key = ghostplay.KeySpace
		s.control(ctx)
		if ctx.scene != "title" {
			t.Errorf("scene = %q after Space, want the title", ctx.scene)
		}

		s.OnActivate()
		if s.over || s.player.score != 0 || s.npc.score != 0 || s.won.IsVisible() || s.lost.IsVisible() || s.speeds != initSpeeds {
			t.Error("the next game should start from the beginning")
		}
	}
}

func TestPaddleShader(t *testing.T) {
	s, ctx := newTestScene(t)
	bg := func() ghostplay.Color {
		s.player.Render(ctx)
		s.player.flash.Render(ctx, s.player.Rect(), true)
		c, _ := ctx.canvas.ZPixel(s.player.X(), s.player.Y()).Px.Bg()
		return c
	}
	normal := bg()
	s.player.flash.start(ctx)
	if bg() == normal {
		t.Error("the paddle should have another color")
	}
	ctx.now = ctx.now.Add(300 * time.Millisecond)
	s.player.Render(ctx)
	if bg() != normal || s.player.flash.active {
		t.Error("the flash should be over")
	}
}

func TestNewTitleScene(t *testing.T) {
	if _, err := newTitleScene(&audio{}); err != nil {
		t.Error(err)
	}
}
