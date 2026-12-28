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

// Video is a sequence of images of the same size, called frames. Play it with a [VideoSprite]. A
// [VideoSpriteListener] can synchronize other things in the game with it, such as sounds.
//
// It is an asset, so scenes and sprites can share it. To make one, embed a [GameObject]:
//
//	type clip struct {
//		ghostplay.GameObject
//		frames []*ghostplay.Image
//	}
//
//	func (c *clip) Origin() string                 { return "clip.txt" }
//	func (c *clip) FrameCount() int                { return len(c.frames) }
//	func (c *clip) FrameDim() ghostplay.Dim        { return c.frames[0].Dim() }
//	func (c *clip) Frame(idx int) *ghostplay.Image { return c.frames[idx] }
//
//	vid := &clip{ghostplay.NewGameObject("clip"), frames}
//
// To convert a real video, split it into images with https://www.ffmpeg.org and convert these to
// ASCII art with https://github.com/cslarsen/jp2a.
type Video interface {
	Asset

	// ID returns the unique ID.
	ID() string

	// FrameCount returns the number of frames. A video must have at least one.
	FrameCount() int

	// FrameDim returns the size of the frames.
	FrameDim() Dim

	// Frame returns the frame with the given index, which is from 0 to FrameCount() - 1.
	Frame(idx int) *Image
}

// PreviewVideo plays vid in the terminal at 30 FPS until Q or Ctrl-C is pressed. Space pauses the
// video, and R rewinds it. Like a game, it can be called only once per process. See [NewEngine].
func PreviewVideo(vid Video) error { return PreviewVideoBg(vid, previewBgPx) }

// PreviewVideoBg is like [PreviewVideo] with another background pixel.
func PreviewVideoBg(vid Video, bgPx Pixel) error {
	dim, objs := videoPreview(vid)
	return preview("Video Preview", dim, bgPx, objs...)
}

// videoPreview returns the objects for the preview of vid and the size of the area for them.
func videoPreview(vid Video) (Dim, []SceneObject) {
	keys := NewStyledBuilder(ColorGreen1)
	for _, s := range [][2]string{
		{"[SPACE]", " Play|Pause    "}, {"[R]", " Rewind    "}, {"[Q]", " Quit    "}, {"[CTRL-Q]", " FPS Overlay"},
	} {
		keys.Fg(ColorMediumPurple3).Str(s[0]).Fg(ColorGreen1).Str(s[1])
	}
	help := ImageFromPixels(keys.Pixels()).TrimBg()
	dim := MustDim(max(vid.FrameDim().w, help.Width()), vid.FrameDim().h)

	spr := NewVideoSprite(vid, VideoOptions{FPS: FPS, AutoPlay: true, Loop: true}, SpriteOptions{
		X: previewMargin + (dim.w-vid.FrameDim().w)/2,
		Y: previewMargin,
	})
	return dim, []SceneObject{
		spr,
		NewImageSprite(help, SpriteOptions{
			X: previewMargin + (dim.w-help.Width())/2,
			Y: previewMargin + dim.h + previewMargin/2,
		}),
		NewKeyboardSprite(func(_ SceneObjectContext, key KeyboardKey) {
			switch key {
			case KeyLoR, KeyUpR:
				spr.Rewind()
			case KeySpace:
				spr.Toggle()
			}
		}),
	}
}
