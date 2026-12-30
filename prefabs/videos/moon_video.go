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

// Package ani has ready-made images with the frames of animations. Use
// [gp.Image.Split] with the size of a frame to get the frames.
// Package videos has ready-made videos.
package videos

import (
	_ "embed"
	"strings"
	"sync"

	gp "github.com/nivanov/ghostplay"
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

// moon.txt has the frames of [Moon], with a line holding a form feed between them.
//
//go:embed moon.txt
var moonText string

var moonFrames = sync.OnceValue(func() []*gp.Image {
	text := strings.TrimSuffix(strings.ReplaceAll(moonText, "\r", ""), "\n")
	var frames []*gp.Image
	for _, frame := range strings.Split(text, "\n\f\n") {
		frames = append(frames, gp.ImageFromLines(strings.Split(frame, "\n"), func(ch rune, _, _ int) gp.Pixel {
			if ch == ' ' {
				return gp.XRayPixel
			}
			return gp.NewPixel(ch, gp.ColorWhite)
		}))
	}
	return frames
})

const moonOrigin = "https://ascii.co.uk/animated-art/moon-animated-ascii-art2.html"

type moonVideo struct{ gp.GameObject }

func (*moonVideo) Origin() string        { return moonOrigin }
func (*moonVideo) FrameCount() int       { return len(moonFrames()) }
func (*moonVideo) FrameDim() gp.Dim      { return moonFrames()[0].Dim() }
func (*moonVideo) Frame(i int) *gp.Image { return moonFrames()[i] }

// Moon is a video of the moon. The art is from
// https://ascii.co.uk/animated-art/moon-animated-ascii-art2.html.
var Moon gp.Video = &moonVideo{gp.NewGameObject("moon_vid")}
