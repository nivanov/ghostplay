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
	_ "embed"
	"slices"
	"strings"
	"sync"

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

//go:embed tunnel.txt
var tunnelText string

// The footage is known to have 40 frames of the same number of lines. Empty lines don't count.
const tunnelFrameCount = 40

var tunnelFrames = sync.OnceValue(func() []*ghostplay.Image {
	var lines []string
	for line := range strings.Lines(tunnelText) {
		if strings.TrimSpace(line) != "" {
			lines = append(lines, strings.TrimRight(line, "\r\n"))
		}
	}
	var frames []*ghostplay.Image
	for frame := range slices.Chunk(lines, len(lines)/tunnelFrameCount) {
		c := ghostplay.Rand(ghostplay.ColorsX11All)
		frames = append(frames, ghostplay.ImageFromLines(frame, func(ch rune, _, _ int) ghostplay.Pixel {
			switch ch {
			case '.':
				return ghostplay.NewPixel(ch, c.Darker(0.4))
			case ',':
				return ghostplay.NewPixel(ch, c.Darker(0.3))
			case ':':
				return ghostplay.NewPixel(ch, c.Darker(0.25))
			case ';':
				return ghostplay.NewPixel(ch, c.Darker(0.2))
			case 'i':
				return ghostplay.NewPixel(ch, c.Darker(0.15))
			case '1':
				return ghostplay.NewPixel(ch, c.Darker(0.05))
			case ' ':
				return ghostplay.XRayPixel
			default:
				return ghostplay.NewPixel(ch, c)
			}
		}))
	}
	return frames
})

type tunnelVideo struct{ ghostplay.GameObject }

func (*tunnelVideo) Origin() string {
	return "https://ascii.co.uk/animated-art/3d-tunnel-animated-ascii-art.html"
}
func (*tunnelVideo) FrameCount() int              { return len(tunnelFrames()) }
func (*tunnelVideo) FrameDim() ghostplay.Dim      { return tunnelFrames()[0].Dim() }
func (*tunnelVideo) Frame(i int) *ghostplay.Image { return tunnelFrames()[i] }

var tunnel ghostplay.Video = &tunnelVideo{ghostplay.NewGameObject("vid")}
