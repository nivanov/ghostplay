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

package shaders

import (
	"fmt"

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

const (
	irisEdge = 4   // Width of the edge in columns.
	irisGlow = 0.8 // How much of the edge color there is at the hole's border.
)

// IrisOptions has the settings of an [IrisShader]. BgPx is required.
type IrisOptions struct {
	// BgPx is what is outside of the hole. It must have a background color.
	BgPx gp.Pixel

	// EdgeFg and EdgeBg are the colors in which characters and backgrounds glow at the edge of the hole. The
	// zero values are black, which makes the edge soft.
	EdgeFg, EdgeBg gp.Color

	// Area returns the part of the camera frame that the shader changes. If it is nil, it changes all of it.
	Area func(frame gp.Rect) gp.Rect

	// Skip returns true for pixels that the shader must not change, for example those of a status line. The
	// position is the one on the canvas. Can be nil.
	Skip func(zpx gp.ZPixel, x, y int) bool

	// OnFinish is called on the last frame of opening or closing, for example to switch the scene. Can be
	// nil.
	OnFinish func(ctx gp.SceneObjectContext)
}

// IrisShader shows the picture through a round hole with a glowing edge, which opens at the start of a level
// or closes at its end. After it has closed, the picture stays hidden until [IrisShader.Open] or
// [IrisShader.Stop] is called.
//
// It always works on the camera frame, so attach it to a [gp.OffScreenSprite], after the other shaders.
type IrisShader struct {
	opts          IrisOptions
	x, y          float32 // The center in the scene.
	frame, frames int
	isActive      bool
	isClosing     bool
}

// NewIrisShader returns a shader that does nothing until Open or Close is called. It panics if BgPx has no
// background color.
func NewIrisShader(opts IrisOptions) *IrisShader {
	if _, ok := opts.BgPx.Bg(); !ok {
		panic(fmt.Sprintf("shaders: background pixel of an iris shader needs a background color: %v", opts.BgPx))
	}
	return &IrisShader{opts: opts}
}

// Open opens the hole around a position in the scene. It panics if frames is not positive.
func (s *IrisShader) Open(x, y float32, frames int) { s.start(x, y, frames, false) }

// Close closes the hole around a position in the scene. It panics if frames is not positive.
func (s *IrisShader) Close(x, y float32, frames int) { s.start(x, y, frames, true) }

func (s *IrisShader) start(x, y float32, frames int, isClosing bool) {
	if frames <= 0 {
		panic(fmt.Sprintf("shaders: frames of an iris shader must be > 0: %d", frames))
	}
	s.x, s.y, s.frame, s.frames, s.isActive, s.isClosing = x, y, 0, frames, true, isClosing
}

// Stop shows the whole picture again.
func (s *IrisShader) Stop() { s.isActive = false }

// IsActive reports whether the hole opens, closes or is closed.
func (s *IrisShader) IsActive() bool { return s.isActive }

// Render implements [gp.Shader].
func (s *IrisShader) Render(ctx gp.SceneObjectContext, _ gp.Rect, _ bool) {
	if !s.isActive {
		return
	}
	isLast := s.frame == s.frames-1
	s.frame = min(s.frame+1, s.frames)
	part := float32(s.frame) / float32(s.frames)
	if s.isClosing {
		part = 1 - part
	}
	area := shadedArea(ctx, s.opts.Area)
	// The hole is open when it reaches the corner that is the farthest away.
	farX := max(s.x-float32(area.X), float32(area.X+area.Width())-s.x)
	farY := 2 * max(s.y-float32(area.Y), float32(area.Y+area.Height())-s.y)
	radius := part * (sqrt(farX*farX+farY*farY) + irisEdge)
	canv := ctx.Canvas()
	for x, y := range area.Points() {
		zpx := canv.ZPixel(x, y)
		if s.opts.Skip != nil && s.opts.Skip(zpx, x, y) {
			continue
		}
		dx, dy := float32(x)+0.5-s.x, (float32(y)+0.5-s.y)*2
		switch d := radius - sqrt(dx*dx+dy*dy); {
		case d <= 0:
			canv.DrawPixel(s.opts.BgPx, x, y, zpx.Z)
		case d < irisEdge:
			glow := irisGlow * (1 - d/irisEdge)
			bg, _ := zpx.Px.Bg()
			px := zpx.Px.WithFg(gp.MixColors(zpx.Px.Fg, s.opts.EdgeFg, glow)).WithBg(gp.MixColors(bg, s.opts.EdgeBg, glow))
			canv.DrawPixel(px, x, y, zpx.Z)
		}
	}
	if isLast {
		if !s.isClosing {
			s.isActive = false
		}
		if s.opts.OnFinish != nil {
			s.opts.OnFinish(ctx)
		}
	}
}
