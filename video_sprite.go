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

// VideoSpriteListener gets the frames that a [VideoSprite] shows.
type VideoSpriteListener interface {
	// OnFrame is called on each frame of the game on which the sprite is drawn, after it has drawn
	// the frame of the video with the given index. The same one can come many times in a row.
	// playing is whether the playback is on.
	OnFrame(vid Video, idx int, frame *Image, playing bool)
}

// VideoOptions has the settings for the playback of a [VideoSprite].
type VideoOptions struct {
	// FPS is how many frames of the video are shown per second. It is required. The sprite never
	// skips a frame, so a value above the constant [FPS] is the same as that constant.
	FPS int

	// AutoPlay is whether the playback starts by itself. If it is false, call
	// [VideoSprite.StartPlayback].
	AutoPlay bool

	// Loop is whether the video starts again after its last frame. If it is false, the last frame
	// stays on the screen.
	Loop bool
}

// VideoSprite is a sprite that plays a [Video]. Create it with [NewVideoSprite]. It has no controls
// for the user, so use its methods in a scene object, such as a [NewKeyboardSprite].
//
// The playback pauses while the sprite is invisible or outside the camera frame.
type VideoSprite struct {
	DynamicSprite
	vid       Video
	opts      VideoOptions
	listeners []VideoSpriteListener
	playing   bool
	idx       int
	shown     time.Time // When the current frame was due, or zero if it was not shown yet.
}

// NewVideoSprite returns a sprite that plays vid. It panics if the video has no frames, FPS is not
// positive or the ID is invalid. See [NewBaseSceneObject].
func NewVideoSprite(vid Video, video VideoOptions, opts SpriteOptions) *VideoSprite {
	if vid.FrameCount() <= 0 {
		panic(fmt.Sprintf("ghostplay: video %q has no frames", vid.ID()))
	}
	if video.FPS <= 0 {
		panic(fmt.Sprintf("ghostplay: FPS of a video must be > 0: %d", video.FPS))
	}
	return &VideoSprite{DynamicSprite: NewDynamicSprite(opts), vid: vid, opts: video, playing: video.AutoPlay}
}

// Video returns the video.
func (s *VideoSprite) Video() Video { return s.vid }

// AddListener adds a listener. Adding it again does nothing. Listeners are compared with ==, so use a
// pointer.
func (s *VideoSprite) AddListener(l VideoSpriteListener) {
	if !slices.Contains(s.listeners, l) {
		s.listeners = append(s.listeners, l)
	}
}

// RemoveListener removes a listener that was added with [VideoSprite.AddListener].
func (s *VideoSprite) RemoveListener(l VideoSpriteListener) {
	s.listeners = slices.DeleteFunc(s.listeners, func(other VideoSpriteListener) bool { return other == l })
}

// StartPlayback starts the playback or continues it from the current frame.
func (s *VideoSprite) StartPlayback() {
	if !s.playing {
		s.playing, s.shown = true, time.Time{}
	}
}

// StopPlayback pauses the playback. The current frame stays on the screen.
func (s *VideoSprite) StopPlayback() { s.playing = false }

// Toggle stops the playback if it is on, and starts it if it is off.
func (s *VideoSprite) Toggle() {
	if s.playing {
		s.StopPlayback()
	} else {
		s.StartPlayback()
	}
}

// IsPlaying reports whether the playback is on. It stays on after the last frame of a video without a
// loop, so the video plays again after [VideoSprite.Rewind].
func (s *VideoSprite) IsPlaying() bool { return s.playing }

// FrameIndex returns the index of the current frame of the video.
func (s *VideoSprite) FrameIndex() int { return s.idx }

// Rewind goes to the first frame. It doesn't start or stop the playback.
func (s *VideoSprite) Rewind() { s.Seek(0) }

// Seek goes to the frame with the given index. It doesn't start or stop the playback. It panics if
// there is no such frame.
func (s *VideoSprite) Seek(idx int) {
	if idx < 0 || idx >= s.vid.FrameCount() {
		panic(fmt.Sprintf("ghostplay: video %q has no frame %d, only 0 to %d", s.vid.ID(), idx, s.vid.FrameCount()-1))
	}
	s.idx, s.shown = idx, time.Time{}
}

// Rect implements [SceneObject].
func (s *VideoSprite) Rect() Rect { return NewRect(s.x, s.y, s.vid.FrameDim()) }

// CollisionRect implements [SceneObject].
func (s *VideoSprite) CollisionRect() (Rect, bool) { return s.Rect(), s.IsCollidable() }

// Render implements [SceneObject]. It goes to the next frame if it is time for it, draws the
// current frame and calls the listeners.
func (s *VideoSprite) Render(ctx SceneObjectContext) {
	if s.playing {
		s.advance(ctx.FrameStart())
	}
	idx, frame, playing := s.idx, s.vid.Frame(s.idx), s.playing
	ctx.Canvas().DrawImage(frame, s.x, s.y, s.z)
	for _, l := range slices.Clone(s.listeners) { // A listener can remove itself.
		l.OnFrame(s.vid, idx, frame, playing)
	}
}

// advance goes to the next frame if the current one was shown long enough.
func (s *VideoSprite) advance(now time.Time) {
	d := time.Second / time.Duration(s.opts.FPS)
	switch late := now.Sub(s.shown) - d; {
	case s.shown.IsZero():
		s.shown = now
		return
	case late < -FrameTime/2: // The next frame of the game is closer to the right time.
		return
	case late > max(d, FrameTime): // After a pause, or if the video is too fast for the game.
		s.shown = now
	default:
		s.shown = s.shown.Add(d)
	}
	if s.idx++; s.idx == s.vid.FrameCount() {
		s.idx = 0
		if !s.opts.Loop {
			s.idx = s.vid.FrameCount() - 1
		}
	}
}
