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

// Package scenes has ready-made scenes.
package scenes

import (
	"cmp"
	"time"

	"github.com/nivanov/ghostplay"
	"github.com/nivanov/ghostplay/prefabs/shaders"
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

// FadeShimmerLogoOptions has the settings of the scene from [NewFadeShimmerLogoScene]. BgPx, Colors
// and NextScene are required.
type FadeShimmerLogoOptions struct {
	// Dim is the size of the scene. If it is 0x0, the scene always has the size of the terminal.
	Dim ghostplay.Dim

	// BgPx is the background pixel of the scene. It must have a background color.
	BgPx ghostplay.Pixel

	// Colors are the colors that the logo shimmers with, usually the primary colors of the game.
	Colors []ghostplay.Color

	// NextScene is the ID of the scene that the game switches to after the logo.
	NextScene string

	FadeIn   time.Duration // Duration of the fade in. If it is 0, it is 2 seconds.
	FadeOut  time.Duration // Duration of the fade out. If it is 0, it is 1 second.
	KeyFrame int           // How often the colors change, in frames. If it is 0, it is 2.5 on average.
}

// NewFadeShimmerLogoScene returns a scene that shows the GhostPlay logo in the center for a few
// seconds. The logo shimmers, fades in and out, and then the game switches to the next scene. It
// panics if the options are invalid. See also [NewSlideShimmerLogoScene].
func NewFadeShimmerLogoScene(id string, opts FadeShimmerLogoOptions) *ghostplay.BaseScene {
	return ghostplay.NewScene(id, opts.Dim, opts.BgPx, newFadeShimmerLogo(opts))
}

func newFadeShimmerLogo(opts FadeShimmerLogoOptions) *ghostplay.CenteredImageSprite {
	fadeOut := ghostplay.NewFadeOutShader(ghostplay.DurationShaderOptions{
		Duration: cmp.Or(opts.FadeOut, time.Second),
		BgPx:     opts.BgPx,
		OnFinish: func(ctx ghostplay.SceneObjectContext) { ctx.SwitchScene(opts.NextScene) },
	})
	fadeIn := shaders.NewFadeInShader(ghostplay.DurationShaderOptions{
		Duration:  cmp.Or(opts.FadeIn, 2*time.Second),
		BgPx:      opts.BgPx,
		AutoStart: true,
		OnFinish:  func(ghostplay.SceneObjectContext) { fadeOut.Start() },
	})
	return newLogo(opts.BgPx, opts.Colors, opts.KeyFrame, fadeIn, fadeOut)
}
