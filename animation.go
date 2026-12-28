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

// Animation is a sequence of images, called key frames. On each frame of the game it decides which
// of them to show. It doesn't draw them, that is what [AnimationSprite] is for.
//
// [NewFilmStrip] and [NewTimeBasedAnimation] return the usual kinds of animations.
//
// An animation is an asset, but it also has a state, such as the current key frame. If two sprites
// are to play the same images independently, create an animation for each. They can share the
// images.
type Animation interface {
	Asset

	// ID returns the unique ID.
	ID() string

	// KeyFrame returns the key frame for the current frame of the game, or false if there is
	// nothing to show, usually because the animation has ended. It can return the same key frame
	// many times in a row. A sprite calls it once per frame.
	KeyFrame(ctx AnimationContext) (AnimationKeyFrame, bool)

	// KeyFrameCount returns the number of key frames.
	KeyFrameCount() int

	// Reset sets the animation back to its initial state.
	Reset()
}

// AnimationLoop is what an animation does after its last image.
type AnimationLoop int

const (
	// LoopForward starts again from the first image.
	LoopForward AnimationLoop = iota

	// LoopBounce plays backward to the first image, then forward again, and so on.
	LoopBounce

	// LoopNone ends the animation. From then on it has no key frame.
	LoopNone
)

// TimedImage is an image and how long it is shown.
type TimedImage struct {
	Image    *Image
	Duration time.Duration
}

// TimeBasedAnimation is an [Animation] that shows each image for a given time. Create it with
// [NewTimeBasedAnimation] or [NewFilmStrip].
type TimeBasedAnimation struct {
	GameObject
	loop   AnimationLoop
	frames []TimedImage

	idx, step int
	start     time.Time // When the current image was first shown, or zero if not yet.
	ended     bool
}

var _ Animation = (*TimeBasedAnimation)(nil)

// NewTimeBasedAnimation returns an animation in which each image has its own duration. If id is
// empty, the animation gets a random one. It panics if there are no images or if a duration is not
// positive.
//
// The image changes on the first frame of the game after its time has passed. At 30 FPS an image
// with 100 ms is shown for 4 frames, which is 133 ms.
func NewTimeBasedAnimation(id string, loop AnimationLoop, frames ...TimedImage) *TimeBasedAnimation {
	if len(frames) == 0 {
		panic(fmt.Sprintf("ghostplay: animation %q has no images", id))
	}
	for _, f := range frames {
		if f.Duration <= 0 {
			panic(fmt.Sprintf("ghostplay: duration in animation %q must be positive: %v", id, f.Duration))
		}
	}
	return &TimeBasedAnimation{GameObject: NewGameObject(id), loop: loop, frames: slices.Clone(frames)}
}

// NewFilmStrip is like [NewTimeBasedAnimation], but shows all images for the same time:
//
//	frames, err := ani.Dancer.TrimBg().Split(6, 4)
//	...
//	dance := ghostplay.NewFilmStrip("dance", 200*time.Millisecond, ghostplay.LoopForward, frames...)
func NewFilmStrip(id string, d time.Duration, loop AnimationLoop, imgs ...*Image) *TimeBasedAnimation {
	frames := make([]TimedImage, len(imgs))
	for i, img := range imgs {
		frames[i] = TimedImage{img, d}
	}
	return NewTimeBasedAnimation(id, loop, frames...)
}

// Origin implements [Asset].
func (a *TimeBasedAnimation) Origin() string { return codeOrigin }

// KeyFrameCount implements [Animation].
func (a *TimeBasedAnimation) KeyFrameCount() int { return len(a.frames) }

// Reset implements [Animation].
func (a *TimeBasedAnimation) Reset() { a.idx, a.start, a.ended = 0, time.Time{}, false }

// KeyFrame implements [Animation].
func (a *TimeBasedAnimation) KeyFrame(ctx AnimationContext) (AnimationKeyFrame, bool) {
	now := ctx.FrameStart()
	if a.start.IsZero() {
		a.start = now
	}
	if !a.ended && now.Sub(a.start) > a.frames[a.idx].Duration {
		a.start = now
		a.next()
	}
	if a.ended {
		return AnimationKeyFrame{}, false
	}
	return AnimationKeyFrame{a.ID(), a.frames[a.idx].Image, a.idx}, true
}

// next goes to the next image or ends the animation.
func (a *TimeBasedAnimation) next() {
	last := len(a.frames) - 1
	switch {
	case a.idx == last && a.loop == LoopNone:
		a.ended = true
	case last == 0: // The only image is shown all the time.
	case a.idx == last && a.loop == LoopForward:
		a.idx = 0
	default:
		if a.idx == 0 {
			a.step = 1
		} else if a.idx == last {
			a.step = -1
		}
		a.idx += a.step
	}
}

// PreviewAnimation plays ani in the terminal until Q or Ctrl-C is pressed. frameDim is the size of
// its images. Like a game, it can be called only once per process. See [NewEngine].
func PreviewAnimation(ani Animation, frameDim Dim) error {
	return PreviewAnimationBg(ani, frameDim, previewBgPx)
}

// PreviewAnimationBg is like [PreviewAnimation] with another background pixel.
func PreviewAnimationBg(ani Animation, frameDim Dim, bgPx Pixel) error {
	spr := NewAnimationSprite([]Animation{ani}, ani.ID(), previewOptions)
	return preview("Animation Preview", frameDim, bgPx, spr)
}
