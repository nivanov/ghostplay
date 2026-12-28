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
	snd      *audio
	slideIn  *shaders.SlideInShader
	slideOut *shaders.SlideOutShader
	sparkle  *shaders.SparkleShader // Sparkles the background.
}

func newTitleScene(snd *audio) (*titleScene, error) {
	logo, err := ghostplay.LoadImage(assets, "pong_logo.xp")
	if err != nil {
		return nil, err
	}

	s := &titleScene{
		snd: snd,
		slideIn: shaders.NewSlideInShader(shaders.SlideCentrifugal, ghostplay.DurationShaderOptions{
			EntireFrame: true,
			Duration:    3 * time.Second,
			BgPx:        bgPx,
		}),
		slideOut: shaders.NewSlideOutShader(shaders.SlideCentripetal, ghostplay.DurationShaderOptions{
			EntireFrame: true,
			Duration:    500 * time.Millisecond,
			BgPx:        bgPx,
			OnFinish:    func(ctx ghostplay.SceneObjectContext) { ctx.SwitchScene("play") },
		}),
		sparkle: shaders.NewSparkleShader(shaders.SparkleOptions{
			EntireFrame: true,
			Colors:      palette.Colors(),
			Skip:        func(zpx ghostplay.ZPixel, _, _ int) bool { return zpx.Px != bgPx },
		}),
	}
	s.BaseScene = ghostplay.NewScene("title", ghostplay.Dim{}, bgPx,
		ghostplay.NewCenteredImageSprite(logo.TrimBg(), ghostplay.CenterBoth, ghostplay.SpriteOptions{ID: "logo"}),
		ghostplay.NewOffScreenSprite("", []ghostplay.Shader{s.slideIn, s.slideOut, s.sparkle}),
		newQuitSprite(),
		ghostplay.NewKeySprite(func(ghostplay.SceneObjectContext) { s.toggleAudio() }, ghostplay.KeyCtrlA),
		ghostplay.NewKeySprite(func(ghostplay.SceneObjectContext) {
			if !s.slideOut.IsActive() {
				s.slideOut.Start()
			}
		}, ghostplay.KeyEnter),
	)
	return s, nil
}

func (s *titleScene) OnActivate() {
	s.slideIn.Start()
	s.sparkle.Start()
	if s.snd.on {
		s.startMusic()
	}
}

func (s *titleScene) OnDeactivate() {
	s.sparkle.Stop()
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
