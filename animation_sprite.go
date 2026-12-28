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

import "fmt"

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

// AnimationSprite is a sprite that shows animations, one at a time. Its size is the size of the
// current image. Create it with [NewAnimationSprite].
//
// To move the sprite or to change animations during the game, embed it and define Update, which has
// to call Update of AnimationSprite too:
//
//	type player struct{ *ghostplay.AnimationSprite }
//
//	func (p player) Update(ctx ghostplay.SceneObjectContext) {
//		p.AnimationSprite.Update(ctx)
//		if ctx.IsKeyPressed(ghostplay.KeyRight) {
//			p.ChangeNow("walk")
//			p.SetX(p.X() + 1)
//		} else {
//			p.Change("idle")
//		}
//	}
type AnimationSprite struct {
	DynamicSprite
	anis []Animation
	cur  Animation
	next Animation // Starts after the last key frame of cur. Can be nil.
	held Animation // Continues after a spliced animation. Can be nil.

	kf    AnimationKeyFrame // Current key frame.
	hasKf bool

	onChange map[string]func(ani Animation, ctx SceneObjectContext) // By ID of the animation.
}

// NewAnimationSprite returns a sprite with the given animations that starts with the one that has
// the ID initID. It panics if there is no such animation, or if the ID of the sprite is invalid.
// See [NewBaseSceneObject].
func NewAnimationSprite(anis []Animation, initID string, opts SpriteOptions) *AnimationSprite {
	s := &AnimationSprite{
		DynamicSprite: NewDynamicSprite(opts),
		anis:          anis,
		onChange:      map[string]func(Animation, SceneObjectContext){},
	}
	s.cur = s.animation(initID)
	return s
}

func (s *AnimationSprite) animation(id string) Animation {
	for _, ani := range s.anis {
		if ani.ID() == id {
			return ani
		}
	}
	panic(fmt.Sprintf("ghostplay: sprite %q has no animation %q", s.ID(), id))
}

// Animation returns the current animation. After [AnimationSprite.Change] and
// [AnimationSprite.Splice] it is still the old one until that one reaches its last key frame.
func (s *AnimationSprite) Animation() Animation { return s.cur }

// Change changes to the animation with the given ID and plays it from the start. The current one
// is first played up to its last key frame, which is then shown for a single frame of the game. To
// change without waiting, use [AnimationSprite.ChangeNow].
//
// The last call wins: a new one replaces a change that is still waiting. If the animation is
// already the current one, it continues, and a waiting change is canceled. Change panics if the
// sprite has no animation with that ID.
func (s *AnimationSprite) Change(id string) { s.change(id, false) }

// ChangeNow is like [AnimationSprite.Change], but doesn't wait for the current animation.
func (s *AnimationSprite) ChangeNow(id string) { s.change(id, true) }

func (s *AnimationSprite) change(id string, now bool) {
	s.held = nil
	s.switchTo(s.animation(id), now)
}

// Splice is like [AnimationSprite.Change], but when the new animation ends, the old one continues.
// The new one has to be an animation that ends, such as one with [LoopNone]. If it is already the
// current one, Splice does nothing.
//
// Only one animation can be on hold. If another animation is spliced in while a spliced one is
// playing, the first one is not continued.
func (s *AnimationSprite) Splice(id string) { s.splice(id, false) }

// SpliceNow is like [AnimationSprite.Splice], but doesn't wait for the last key frame of the
// current animation.
func (s *AnimationSprite) SpliceNow(id string) { s.splice(id, true) }

func (s *AnimationSprite) splice(id string, now bool) {
	if ani := s.animation(id); ani.ID() != s.cur.ID() {
		s.held = s.cur
		s.switchTo(ani, now)
	}
}

func (s *AnimationSprite) switchTo(ani Animation, now bool) {
	s.next = nil
	if ani.ID() == s.cur.ID() {
		return
	}
	ani.Reset()
	if now {
		s.cur = ani
	} else {
		s.next = ani
	}
}

// SetOnKeyFrameChange sets a function that is called each time the sprite shows a new key frame of
// the animation with the given ID, for example to play the sound of a step. It replaces the
// previous function. Use nil to remove it.
func (s *AnimationSprite) SetOnKeyFrameChange(id string, f func(ani Animation, ctx SceneObjectContext)) {
	s.onChange[id] = f
}

// Rect implements [SceneObject]. The size is zero if there is no image to show, which is the case
// before the first Update and after the end of an animation.
func (s *AnimationSprite) Rect() Rect {
	if !s.hasKf {
		return NewRect(s.x, s.y, Dim{})
	}
	return NewRect(s.x, s.y, s.kf.Image.Dim())
}

// CollisionRect implements [SceneObject]. There is no collision shape if there is no image to show.
func (s *AnimationSprite) CollisionRect() (Rect, bool) {
	return s.Rect(), s.IsCollidable() && s.hasKf
}

// Update implements [SceneObject]. It gets the next key frame.
func (s *AnimationSprite) Update(ctx SceneObjectContext) {
	if s.next != nil && s.isLastKeyFrame() {
		s.cur, s.next = s.next, nil
	}
	aniCtx := animationContext{ctx, s}
	kf, ok := s.cur.KeyFrame(aniCtx)
	for !ok && (s.next != nil || s.held != nil) { // The current animation has ended.
		if s.next != nil {
			s.cur, s.next = s.next, nil
		} else {
			s.cur, s.held = s.held, nil
		}
		kf, ok = s.cur.KeyFrame(aniCtx)
	}
	changed := ok && (!s.hasKf || kf != s.kf)
	s.kf, s.hasKf = kf, ok
	if f := s.onChange[s.cur.ID()]; changed && f != nil {
		f(s.cur, ctx)
	}
}

// isLastKeyFrame reports whether the sprite shows the last key frame of the current animation.
func (s *AnimationSprite) isLastKeyFrame() bool {
	return s.hasKf && s.kf.AnimationID == s.cur.ID() && s.kf.Index == s.cur.KeyFrameCount()-1
}

// Render implements [SceneObject].
func (s *AnimationSprite) Render(ctx SceneObjectContext) {
	if s.hasKf {
		ctx.Canvas().DrawImage(s.kf.Image, s.x, s.y, s.z)
	}
}

// animationContext adds the position of the sprite to the context of the sprite.
type animationContext struct {
	SceneObjectContext
	spr *AnimationSprite
}

var _ AnimationContext = animationContext{}

func (c animationContext) X() int { return c.spr.X() }
func (c animationContext) Y() int { return c.spr.Y() }
func (c animationContext) Z() int { return c.spr.Z() }
