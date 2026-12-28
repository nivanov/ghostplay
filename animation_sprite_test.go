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
	"strings"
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

// newTestAnimation returns an animation with an image for each character. Each image is shown for
// 2 frames of playSprite.
func newTestAnimation(id string, loop AnimationLoop, chars string) Animation {
	var imgs []*Image
	for _, ch := range chars {
		imgs = append(imgs, textImage(string(ch)))
	}
	return NewFilmStrip(id, 15*time.Millisecond, loop, imgs...)
}

func newTestAniSprite() *AnimationSprite {
	return NewAnimationSprite([]Animation{
		newTestAnimation("abc", LoopForward, "abc"),
		newTestAnimation("xy", LoopForward, "xy"),
		newTestAnimation("12", LoopNone, "12"),
	}, "abc", SpriteOptions{ID: "spr", Collidable: true})
}

// playSprite plays n frames and returns the character that is shown on each, or a space.
func playSprite(s *AnimationSprite, ctx *aniTestContext, n int) string {
	var sb strings.Builder
	for range n {
		s.Update(ctx)
		ctx.canvas = NewCanvas(MustDim(1, 1), NewPixelBg(' ', ColorWhite, ColorBlack))
		s.Render(ctx)
		sb.WriteRune(ctx.canvas.ZPixel(0, 0).Px.Char)
		ctx.now = ctx.now.Add(10 * time.Millisecond)
	}
	return sb.String()
}

func TestAnimationSpriteChange(t *testing.T) {
	type sprite = *AnimationSprite
	tests := []struct {
		name string
		f    func(s sprite) // Called after 3 frames, which are "aab".
		want string
	}{
		{"no change", func(sprite) {}, "bccaabbcca"},
		{"Change", func(s sprite) { s.Change("xy") }, "bcxxyyxxyy"},
		{"ChangeNow", func(s sprite) { s.ChangeNow("xy") }, "xxyyxxyyxx"},
		{"Change to the current one", func(s sprite) { s.Change("abc") }, "bccaabbcca"},
		{"ChangeNow to the current one", func(s sprite) { s.ChangeNow("abc") }, "bccaabbcca"},
		{"Change to one that ends", func(s sprite) { s.Change("12") }, "bc1122    "},
		{"last Change wins", func(s sprite) { s.Change("12"); s.Change("xy") }, "bcxxyyxxyy"},
		{"Change is canceled", func(s sprite) { s.Change("xy"); s.Change("abc") }, "bccaabbcca"},
		{"ChangeNow replaces Change", func(s sprite) { s.Change("12"); s.ChangeNow("xy") }, "xxyyxxyyxx"},
		{"Splice", func(s sprite) { s.Splice("12") }, "bc1122aabb"},
		{"SpliceNow", func(s sprite) { s.SpliceNow("12") }, "1122ccaabb"},
		{"Splice of the current one", func(s sprite) { s.Splice("abc") }, "bccaabbcca"},
		{"Change after SpliceNow", func(s sprite) { s.SpliceNow("12"); s.Change("xy") }, "112xxyyxxy"},
		{"ChangeNow after SpliceNow", func(s sprite) { s.SpliceNow("12"); s.ChangeNow("xy") }, "xxyyxxyyxx"},
	}
	for _, tt := range tests {
		s, ctx := newTestAniSprite(), newAniTestContext()
		if got := playSprite(s, ctx, 3); got != "aab" {
			t.Fatalf("first frames are %q", got)
		}
		tt.f(s)
		if got := playSprite(s, ctx, len(tt.want)); got != tt.want {
			t.Errorf("%s: got %q, want %q", tt.name, got, tt.want)
		}
	}
}

func TestAnimationSpriteChangeAfterEnd(t *testing.T) {
	s, ctx := newTestAniSprite(), newAniTestContext()
	s.ChangeNow("12")
	if got := playSprite(s, ctx, 5); got != "1122 " {
		t.Errorf("got %q", got)
	}
	s.Change("xy")
	if s.Animation().ID() != "12" {
		t.Errorf("current animation is %q before Update", s.Animation().ID())
	}
	if got := playSprite(s, ctx, 5); got != "xxyyx" || s.Animation().ID() != "xy" {
		t.Errorf("got %q, current animation is %q", got, s.Animation().ID())
	}
}

func TestAnimationSpriteRect(t *testing.T) {
	small, big := textImage("a"), textImage("bcd", "efg")
	ani := NewFilmStrip("ani", 15*time.Millisecond, LoopNone, small, big)
	s := NewAnimationSprite([]Animation{ani}, "ani", SpriteOptions{X: 1, Y: 2, Collidable: true})
	var o SceneObject = s
	ctx := newAniTestContext()
	check := func(name string, dim Dim) {
		t.Helper()
		want := NewRect(1, 2, dim)
		if got := o.Rect(); got != want {
			t.Errorf("%s: Rect = %v, want %v", name, got, want)
		}
		if got, ok := o.CollisionRect(); got != want || ok != !dim.IsZero() {
			t.Errorf("%s: CollisionRect = %v, %t", name, got, ok)
		}
	}
	update := func(n int) {
		for range n {
			o.Update(ctx)
			ctx.now = ctx.now.Add(10 * time.Millisecond)
		}
	}
	check("before Update", Dim{})
	update(1)
	check("first image", small.Dim())
	update(2)
	check("second image", big.Dim())
	update(2)
	check("after the end", Dim{})

	s = NewAnimationSprite([]Animation{ani}, "ani", SpriteOptions{})
	ani.Reset()
	s.Update(ctx)
	if _, ok := s.CollisionRect(); ok {
		t.Error("a sprite should have no collision shape by default")
	}
}

func TestOnKeyFrameChange(t *testing.T) {
	s, ctx := newTestAniSprite(), newAniTestContext()
	var got strings.Builder
	log := func(ani Animation, c SceneObjectContext) {
		if c != ctx || ani != s.Animation() {
			t.Error("wrong arguments")
		}
		got.WriteRune(s.kf.Image.Pixel(0, 0).Char)
	}
	s.SetOnKeyFrameChange("abc", log)
	s.SetOnKeyFrameChange("12", log)
	playSprite(s, ctx, 7) // aabbcca
	s.ChangeNow("xy")     // Has no function.
	playSprite(s, ctx, 4) // xxyy
	s.ChangeNow("12")
	playSprite(s, ctx, 6) // 1122
	s.SetOnKeyFrameChange("abc", nil)
	s.ChangeNow("abc")
	playSprite(s, ctx, 4)
	if got.String() != "abca12" {
		t.Errorf("called for %q, want %q", got.String(), "abca12")
	}
}

// contextAnimation has one image and passes its context to f.
type contextAnimation struct {
	*TimeBasedAnimation
	f func(ctx AnimationContext)
}

func (a contextAnimation) KeyFrame(ctx AnimationContext) (AnimationKeyFrame, bool) {
	a.f(ctx)
	return a.TimeBasedAnimation.KeyFrame(ctx)
}

func TestAnimationContext(t *testing.T) {
	ctx := newAniTestContext()
	ani := contextAnimation{NewFilmStrip("ani", 1, LoopForward, textImage("a")), func(c AnimationContext) {
		if c.ID() != "spr" || c.X() != 4 || c.Y() != 5 || c.Z() != 6 || c.FrameStart() != ctx.now {
			t.Errorf("ID = %q, position = (%d, %d, %d), FrameStart = %v", c.ID(), c.X(), c.Y(), c.Z(), c.FrameStart())
		}
		c.SendMessage("other", "hi")
	}}
	s := NewAnimationSprite([]Animation{ani}, "ani", SpriteOptions{ID: "spr", Z: 6})
	s.SetXY(4, 5)
	s.Update(ctx)
	checkSlice(t, "messages", ctx.sent, any("hi"))
}

func TestUnknownAnimation(t *testing.T) {
	expectPanic(t, "no animations", func() { NewAnimationSprite(nil, "a", SpriteOptions{}) })
	s := newTestAniSprite()
	expectPanic(t, "NewAnimationSprite", func() { NewAnimationSprite(s.anis, "a", SpriteOptions{}) })
	expectPanic(t, "Change", func() { s.Change("a") })
	expectPanic(t, "SpliceNow", func() { s.SpliceNow("a") })
}

func TestPreviewScene(t *testing.T) {
	playTest(t, func(e *Engine, dev *gameDevice) error {
		dev.w, dev.h = 12, 9
		time.AfterFunc(time.Second/2, func() { dev.press("q") })
		ani := NewFilmStrip("ani", time.Second, LoopForward, textImage("ab"), textImage("cd"))
		spr := NewAnimationSprite([]Animation{ani}, "ani", previewOptions)
		err := e.StartGame(newPreviewScene(MustDim(2, 1), previewBgPx, spr))
		dev.check(t, "first image", 0, // Nothing changed on the last frames.
			" .......... ", " .......... ", " .......... ", " .......... ",
			" ....ab.... ", " .......... ", " .......... ", " .......... ", " .......... ")
		return err
	})
}

func TestAnimationSpriteContinue(t *testing.T) {
	s, ctx := newTestAniSprite(), newAniTestContext()
	play := func(name string, n int, want string) {
		t.Helper()
		if got := playSprite(s, ctx, n); got != want {
			t.Errorf("%s: got %q, want %q", name, got, want)
		}
	}
	play("start", 3, "aab")
	s.ChangeNow("xy")
	play("other", 2, "xx")
	// The time of b has passed in the meantime.
	s.ChangeWith("abc", ChangeOptions{Now: true, Continue: true})
	play("continued", 4, "ccaa")
	s.ChangeWith("xy", ChangeOptions{Continue: true})
	play("continued after the last key frame", 6, "bbcyyx")

	s.ChangeNow("12")
	play("to the end", 5, "1122 ")
	s.ChangeNow("abc")
	play("abc again", 1, "a")
	s.SpliceWith("12", ChangeOptions{Now: true, Continue: true})
	play("splice of an ended animation", 3, "abb")
}

func TestAnimationSpriteRewind(t *testing.T) {
	s, ctx := newTestAniSprite(), newAniTestContext()
	s.Rewind() // Does nothing.
	s.ChangeNow("xy")
	playSprite(s, ctx, 1)
	s.Rewind()
	if got := playSprite(s, ctx, 4); got != "xyaa" {
		t.Errorf("after Rewind: %q", got)
	}
	s.ChangeNow("xy")
	playSprite(s, ctx, 1)
	s.RewindNow()
	if got := playSprite(s, ctx, 3); got != "aab" {
		t.Errorf("after RewindNow: %q", got)
	}
}

func TestAnimationSpriteAnimations(t *testing.T) {
	s := newTestAniSprite()
	if anis := s.Animations(); len(anis) != 3 || anis[1].ID() != "xy" {
		t.Errorf("Animations = %v", anis)
	}
	if !s.HasAnimation("12") || s.HasAnimation("1") {
		t.Error("HasAnimation is wrong")
	}
}
