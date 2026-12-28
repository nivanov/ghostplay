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
	init Animation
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
	s.init = s.animation(initID)
	s.cur = s.init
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

// Animations returns all animations of the sprite.
func (s *AnimationSprite) Animations() []Animation { return slices.Clone(s.anis) }

// HasAnimation reports whether the sprite has an animation with the given ID.
func (s *AnimationSprite) HasAnimation(id string) bool {
	return slices.ContainsFunc(s.anis, func(ani Animation) bool { return ani.ID() == id })
}

// Animation returns the current animation. After [AnimationSprite.Change] and
// [AnimationSprite.Splice] it is still the old one until that one reaches its last key frame.
func (s *AnimationSprite) Animation() Animation { return s.cur }

// ChangeOptions are the options of [AnimationSprite.ChangeWith] and [AnimationSprite.SpliceWith].
type ChangeOptions struct {
	// Now changes the animation without waiting for the last key frame of the current one.
	Now bool

	// Continue doesn't reset the new animation, so it continues where it was when it was last
	// played. An animation that has already ended stays ended.
	Continue bool
}

// Change changes to the animation with the given ID and plays it from the start. The current one
// is first played up to its last key frame, which is then shown for a single frame of the game. To
// change without waiting, use [AnimationSprite.ChangeNow].
//
// The last call wins: a new one replaces a change that is still waiting. If the animation is
// already the current one, it continues, and a waiting change is canceled. Change panics if the
// sprite has no animation with that ID.
func (s *AnimationSprite) Change(id string) { s.ChangeWith(id, ChangeOptions{}) }

// ChangeNow is like [AnimationSprite.Change], but doesn't wait for the current animation.
func (s *AnimationSprite) ChangeNow(id string) { s.ChangeWith(id, ChangeOptions{Now: true}) }

// ChangeWith is like [AnimationSprite.Change] with options.
func (s *AnimationSprite) ChangeWith(id string, opts ChangeOptions) {
	ani := s.animation(id)
	s.held = nil
	s.switchTo(ani, opts)
}

// Rewind is [AnimationSprite.Change] to the initial animation.
func (s *AnimationSprite) Rewind() { s.Change(s.init.ID()) }

// RewindNow is [AnimationSprite.ChangeNow] to the initial animation.
func (s *AnimationSprite) RewindNow() { s.ChangeNow(s.init.ID()) }

// Splice is like [AnimationSprite.Change], but when the new animation ends, the old one continues.
// The new one has to be an animation that ends, such as one with [LoopNone]. If it is already the
// current one, Splice does nothing.
//
// Only one animation can be on hold. If another animation is spliced in while a spliced one is
// playing, the first one is not continued.
func (s *AnimationSprite) Splice(id string) { s.SpliceWith(id, ChangeOptions{}) }

// SpliceNow is like [AnimationSprite.Splice], but doesn't wait for the last key frame of the
// current animation.
func (s *AnimationSprite) SpliceNow(id string) { s.SpliceWith(id, ChangeOptions{Now: true}) }

// SpliceWith is like [AnimationSprite.Splice] with options.
func (s *AnimationSprite) SpliceWith(id string, opts ChangeOptions) {
	if ani := s.animation(id); ani.ID() != s.cur.ID() {
		s.held = s.cur
		s.switchTo(ani, opts)
	}
}

func (s *AnimationSprite) switchTo(ani Animation, opts ChangeOptions) {
	s.next = nil
	if ani.ID() == s.cur.ID() {
		return
	}
	if !opts.Continue {
		ani.Reset()
	}
	if opts.Now {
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
	if s.next != nil && s.hasKf && s.kf.IsLastOf(s.cur) {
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
