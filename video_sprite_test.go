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

import (
	"fmt"
	"slices"
	"testing"
	"time"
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

// testVideo has a frame with one letter for each character.
type testVideo struct {
	GameObject
	text string
}

func newTestVideo(text string) *testVideo { return &testVideo{NewGameObject("vid"), text} }

func (v *testVideo) Origin() string       { return codeOrigin }
func (v *testVideo) FrameCount() int      { return len(v.text) }
func (v *testVideo) FrameDim() Dim        { return MustDim(1, 1) }
func (v *testVideo) Frame(idx int) *Image { return textImage(v.text[idx : idx+1]) }

type videoContext struct {
	testContext
	now time.Time
}

func (c *videoContext) FrameStart() time.Time { return c.now }

// videoLog is a listener that logs the frames.
type videoLog struct{ got string }

func (l *videoLog) OnFrame(vid Video, idx int, frame *Image, playing bool) {
	l.got += string(frame.Pixel(0, 0).Char)
	if !playing {
		l.got += "-"
	}
	if frame.Pixel(0, 0) != vid.Frame(idx).Pixel(0, 0) {
		l.got += "?"
	}
}

func newVideoContext() *videoContext {
	return &videoContext{testContext{canvas: newTestCanvas(4, 2)}, time.Unix(1000, 0)}
}

// playVideo draws n frames of the game and returns what the listener has got.
func playVideo(s *VideoSprite, ctx *videoContext, n int) string {
	var log videoLog
	s.AddListener(&log)
	s.AddListener(&log) // Does nothing.
	defer s.RemoveListener(&log)
	for range n {
		s.Render(ctx)
		ctx.now = ctx.now.Add(FrameTime)
	}
	return log.got
}

func TestVideoSpriteFPS(t *testing.T) {
	tests := []struct {
		fps  int
		loop bool
		want string
	}{
		{30, true, "abcabcabcabc"},
		{60, true, "abcabcabcabc"},
		{15, true, "aabbccaabbcc"},
		{10, false, "aaabbbcccccc"},
		{20, true, "aabccabbcaab"},
	}
	for _, tt := range tests {
		s := NewVideoSprite(newTestVideo("abc"), VideoOptions{FPS: tt.fps, AutoPlay: true, Loop: tt.loop}, SpriteOptions{})
		if got := playVideo(s, newVideoContext(), 12); got != tt.want {
			t.Errorf("%d FPS: got %q, want %q", tt.fps, got, tt.want)
		}
	}

	// Small delays of the frames of the game don't matter.
	s := NewVideoSprite(newTestVideo("abc"), VideoOptions{FPS: 30, AutoPlay: true, Loop: true}, SpriteOptions{})
	ctx, start := newVideoContext(), time.Unix(1000, 0)
	got := ""
	for i := range 90 {
		ctx.now = start.Add(time.Duration(i)*FrameTime + time.Duration(i*7%10-5)*time.Millisecond)
		s.Render(ctx)
		if s.FrameIndex() != i%3 {
			got += fmt.Sprint(i, " ")
		}
	}
	if got != "" {
		t.Errorf("wrong index with delays on the frames %s", got)
	}
}

func TestVideoSpritePlayback(t *testing.T) {
	s, ctx := NewVideoSprite(newTestVideo("abcde"), VideoOptions{FPS: 15}, SpriteOptions{}), newVideoContext()
	play := func(name string, n int, want string) {
		t.Helper()
		if got := playVideo(s, ctx, n); got != want {
			t.Errorf("%s: got %q, want %q", name, got, want)
		}
	}
	play("no AutoPlay", 3, "a-a-a-")
	s.StartPlayback()
	play("StartPlayback", 3, "aab")
	s.Toggle()
	play("Toggle", 3, "b-b-b-")
	s.Toggle()
	play("Toggle again", 3, "bbc")
	s.Rewind()
	play("Rewind", 3, "aab")
	s.Seek(4)
	play("Seek", 5, "eeeee")
	if !s.IsPlaying() || s.FrameIndex() != 4 {
		t.Errorf("at the end: playing = %t, index = %d", s.IsPlaying(), s.FrameIndex())
	}
	s.Rewind()
	play("Rewind at the end", 3, "aab")
	ctx.now = ctx.now.Add(time.Minute) // The sprite was invisible.
	play("after a minute", 3, "ccd")
	s.StopPlayback()
	if s.IsPlaying() {
		t.Error("IsPlaying after StopPlayback")
	}
}

func TestVideoSpriteRect(t *testing.T) {
	vid, ctx := newTestVideo("ab"), newVideoContext()
	s := NewVideoSprite(vid, VideoOptions{FPS: 1}, SpriteOptions{X: 1, Z: 3, Collidable: true})
	var o SceneObject = s
	s.SetXY(2, 1)
	want := NewRect(2, 1, MustDim(1, 1))
	if got, ok := o.CollisionRect(); o.Rect() != want || got != want || !ok {
		t.Errorf("Rect = %v, CollisionRect = %v, %t, want %v", o.Rect(), got, ok, want)
	}
	o.Render(ctx)
	checkCanvas(t, "Render", ctx.canvas, "....", "..a.")
	if s.Video() != vid || ctx.canvas.ZPixel(2, 1).Z != 3 {
		t.Errorf("Video = %v, z = %d", s.Video(), ctx.canvas.ZPixel(2, 1).Z)
	}
}

func TestVideoSpritePanics(t *testing.T) {
	s := NewVideoSprite(newTestVideo("ab"), VideoOptions{FPS: 1}, SpriteOptions{})
	expectPanic(t, "Seek(-1)", func() { s.Seek(-1) })
	expectPanic(t, "Seek(2)", func() { s.Seek(2) })
	expectPanic(t, "no FPS", func() { NewVideoSprite(newTestVideo("ab"), VideoOptions{}, SpriteOptions{}) })
	expectPanic(t, "no frames", func() { NewVideoSprite(newTestVideo(""), VideoOptions{FPS: 1}, SpriteOptions{}) })
}

func TestPreviewVideo(t *testing.T) {
	playTest(t, func(e *Engine, dev *gameDevice) error {
		dim, objs := videoPreview(newTestVideo("ab"))
		dev.w, dev.h = dim.w+2*previewMargin, dim.h+2*previewMargin
		spr := objs[0].(*VideoSprite)
		var got []string
		press := map[int64]string{2: " ", 6: "r", 10: " ", 20: "q"}
		log := newActor("log", func(ctx SceneObjectContext) {
			dev.press(press[ctx.Frame()])
			if f := ctx.Frame(); f == 5 || f == 9 || f == 15 {
				got = append(got, fmt.Sprint(spr.IsPlaying(), f == 5 || spr.FrameIndex() == 0))
			}
		})
		err := e.StartGame(newPreviewScene(dim, previewBgPx, append(objs, log)...))
		if want := []string{"false true", "false true"}; len(got) != 3 || !slices.Equal(got[:2], want) || !spr.IsPlaying() {
			t.Errorf("got %q", got)
		}
		return err
	})
}
