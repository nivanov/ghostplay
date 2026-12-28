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

// aniTestContext is a context for animations with a clock that tests can set.
type aniTestContext struct {
	testContext
	now  time.Time
	sent []any
}

func newAniTestContext() *aniTestContext {
	return &aniTestContext{now: time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)}
}

func (c *aniTestContext) X() int                         { return 0 }
func (c *aniTestContext) Y() int                         { return 0 }
func (c *aniTestContext) Z() int                         { return 0 }
func (c *aniTestContext) FrameStart() time.Time          { return c.now }
func (c *aniTestContext) ID() string                     { return "spr" }
func (c *aniTestContext) SendMessage(_ string, m ...any) { c.sent = append(c.sent, m...) }

const noKeyFrame = -1

// playAnimation calls KeyFrame n times, each time d later, and returns the indexes.
func playAnimation(t *testing.T, ani Animation, ctx *aniTestContext, imgs []*Image, n int, d time.Duration) []int {
	t.Helper()
	var res []int
	for range n {
		kf, ok := ani.KeyFrame(ctx)
		switch {
		case !ok:
			res = append(res, noKeyFrame)
		case kf.AnimationID != ani.ID() || kf.Image != imgs[kf.Index]:
			t.Fatalf("wrong key frame: %+v", kf)
		default:
			res = append(res, kf.Index)
		}
		ctx.now = ctx.now.Add(d)
	}
	return res
}

func TestFilmStripLoops(t *testing.T) {
	imgs := []*Image{textImage("a"), textImage("b"), textImage("c")}
	const end = noKeyFrame
	tests := []struct {
		name string
		loop AnimationLoop
		imgs []*Image
		want []int
	}{
		{"forward", LoopForward, imgs, []int{0, 1, 2, 0, 1, 2, 0, 1}},
		{"bounce", LoopBounce, imgs, []int{0, 1, 2, 1, 0, 1, 2, 1}},
		{"none", LoopNone, imgs, []int{0, 1, 2, end, end, end, end, end}},
		{"forward, two images", LoopForward, imgs[:2], []int{0, 1, 0, 1, 0, 1, 0, 1}},
		{"bounce, two images", LoopBounce, imgs[:2], []int{0, 1, 0, 1, 0, 1, 0, 1}},
		{"forward, one image", LoopForward, imgs[:1], []int{0, 0, 0, 0, 0, 0, 0, 0}},
		{"bounce, one image", LoopBounce, imgs[:1], []int{0, 0, 0, 0, 0, 0, 0, 0}},
		{"none, one image", LoopNone, imgs[:1], []int{0, end, end, end, end, end, end, end}},
	}
	for _, tt := range tests {
		ani := NewFilmStrip("ani", 100*time.Millisecond, tt.loop, tt.imgs...)
		if ani.KeyFrameCount() != len(tt.imgs) {
			t.Errorf("%s: KeyFrameCount = %d", tt.name, ani.KeyFrameCount())
		}
		ctx := newAniTestContext()
		got := playAnimation(t, ani, ctx, tt.imgs, len(tt.want), 101*time.Millisecond)
		checkSlice(t, tt.name, got, tt.want...)

		ani.Reset()
		got = playAnimation(t, ani, ctx, tt.imgs, len(tt.want), 101*time.Millisecond)
		checkSlice(t, tt.name+" after Reset", got, tt.want...)
	}
}

func TestTimeBasedAnimation(t *testing.T) {
	const ms = time.Millisecond
	imgs := []*Image{textImage("a"), textImage("b")}
	frames := []TimedImage{{imgs[0], 20 * ms}, {imgs[1], 45 * ms}}
	ani := NewTimeBasedAnimation("ani", LoopForward, frames...)
	frames[0].Image = nil // The animation has its own copy.
	if ani.ID() != "ani" || ani.Origin() != "code" {
		t.Errorf("ID = %q, Origin = %q", ani.ID(), ani.Origin())
	}

	// The image changes only after its time has passed: at 30, 80 and 110 ms.
	got := playAnimation(t, ani, newAniTestContext(), imgs, 12, 10*ms)
	checkSlice(t, "key frames", got, 0, 0, 0, 1, 1, 1, 1, 1, 0, 0, 0, 1)
}

func TestNewAnimationInvalid(t *testing.T) {
	img := textImage("a")
	expectPanic(t, "no images", func() { NewFilmStrip("ani", time.Second, LoopForward) })
	expectPanic(t, "zero duration", func() { NewFilmStrip("ani", 0, LoopForward, img) })
	expectPanic(t, "negative duration", func() {
		NewTimeBasedAnimation("ani", LoopForward, TimedImage{img, time.Second}, TimedImage{img, -1})
	})
	if a, b := NewFilmStrip("", 1, LoopForward, img), NewFilmStrip("", 1, LoopForward, img); a.ID() == b.ID() {
		t.Errorf("both random IDs are %q", a.ID())
	}
}

func TestKeyFrameIsFirstAndLast(t *testing.T) {
	img := textImage("a")
	ani := NewFilmStrip("ani", 1, LoopForward, img, img, img)
	tests := []struct {
		kf          AnimationKeyFrame
		first, last bool
	}{
		{AnimationKeyFrame{"ani", img, 0}, true, false},
		{AnimationKeyFrame{"ani", img, 1}, false, false},
		{AnimationKeyFrame{"ani", img, 2}, false, true},
		{AnimationKeyFrame{"other", img, 0}, false, false},
		{AnimationKeyFrame{"other", img, 2}, false, false},
	}
	for _, tt := range tests {
		if tt.kf.IsFirstOf(ani) != tt.first || tt.kf.IsLastOf(ani) != tt.last {
			t.Errorf("%s %d: first %t, last %t", tt.kf.AnimationID, tt.kf.Index, tt.kf.IsFirstOf(ani), tt.kf.IsLastOf(ani))
		}
	}
}
