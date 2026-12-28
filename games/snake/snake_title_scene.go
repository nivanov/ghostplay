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
	"time"

	"github.com/nivanov/ghostplay"
	"github.com/nivanov/ghostplay/games/palette"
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

// titleScene shows the logo until the player presses Enter.
type titleScene struct {
	*ghostplay.BaseScene
	snd     *audio
	slideIn *shaders.SlideInShader
	stars   *shaders.StarStreakShader
	eyes    *shaders.ShimmerShader // Shimmers the eyes of the snake.
	fadeOut *ghostplay.FadeOutShader
}

func newTitleScene(snd *audio) (*titleScene, error) {
	logo, err := ghostplay.LoadImage(assets, "snake_logo.xp")
	if err != nil {
		return nil, err
	}

	const logoZ = 1
	colors := palette.Colors()
	s := &titleScene{snd: snd}
	s.eyes = shaders.NewShimmerShader(shaders.ShimmerOptions{
		Colors:   colors,
		KeyFrame: 7,
		Skip:     func(zpx ghostplay.ZPixel, _, _ int) bool { return zpx.Px.Char != '8' },
	})
	s.slideIn = shaders.NewSlideInShader(shaders.SlideLeftToRight, ghostplay.DurationShaderOptions{
		EntireFrame: true,
		Duration:    3 * time.Second,
		BgPx:        bgPx,
		Balance:     ghostplay.SigmoidBalance,
		OnFinish:    func(ghostplay.SceneObjectContext) { s.eyes.Start() },
	})
	s.stars = shaders.NewStarStreakShader(shaders.StarStreakOptions{
		EntireFrame: true,
		Bg:          blueBlack,
		Streaks: []shaders.StarStreak{
			{Char: '.', Colors: colors, Ratio: 0.025, Steps: 30, DX: -0.5},
			{Char: '.', Colors: colors, Ratio: 0.015, Steps: 25, DX: -1.5},
			{Char: '_', Colors: colors, Ratio: 0.005, Steps: 50, DX: -2},
		},
		Skip: func(zpx ghostplay.ZPixel, _, _ int) bool { return zpx.Z == logoZ },
	})
	s.fadeOut = ghostplay.NewFadeOutShader(ghostplay.DurationShaderOptions{
		EntireFrame: true,
		Duration:    500 * time.Millisecond,
		BgPx:        bgPx,
		OnFinish: func(ctx ghostplay.SceneObjectContext) {
			// The size of the play scene stays the same, also if the size of the terminal changes.
			play := newPlayScene(ctx.Canvas().Dim(), snd)
			ctx.AddScene(play)
			ctx.SwitchScene(play.ID())
		},
	})

	s.BaseScene = ghostplay.NewScene("title", ghostplay.Dim{}, bgPx,
		ghostplay.NewCenteredImageSprite(logo.TrimBg(), ghostplay.CenterBoth, ghostplay.SpriteOptions{
			ID:      "logo",
			Z:       logoZ,
			Shaders: []ghostplay.Shader{s.eyes},
		}),
		ghostplay.NewOffScreenSprite("", []ghostplay.Shader{s.slideIn, s.stars, s.fadeOut}),
		newQuitSprite(),
		ghostplay.NewKeySprite(func(ghostplay.SceneObjectContext) { s.toggleAudio() }, ghostplay.KeyCtrlA),
		ghostplay.NewKeySprite(func(ghostplay.SceneObjectContext) {
			if !s.fadeOut.IsActive() {
				s.fadeOut.Start()
			}
		}, ghostplay.KeyEnter),
	)
	return s, nil
}

func (s *titleScene) OnActivate() {
	s.slideIn.Start()
	s.stars.Start()
	if s.snd.on {
		s.startMusic()
	}
}

func (s *titleScene) OnDeactivate() {
	s.stars.Stop()
	s.eyes.Stop()
	s.stopMusic()
}

func (s *titleScene) startMusic() { s.snd.intro.Loop(2 * time.Second) }
func (s *titleScene) stopMusic()  { s.snd.intro.Stop(400 * time.Millisecond) }

func (s *titleScene) toggleAudio() {
	s.snd.on = !s.snd.on
	if s.snd.on {
		s.startMusic()
	} else {
		s.stopMusic()
	}
}
