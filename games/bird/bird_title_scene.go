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

// titleScene shows the logo until the player presses Space.
type titleScene struct {
	*ghostplay.BaseScene
	snd *audio
}

func newTitleScene(snd *audio) (*titleScene, error) {
	logo, err := ghostplay.LoadImage(assets, "bird_logo.xp")
	if err != nil {
		return nil, err
	}

	const logoZ = 1
	s := &titleScene{snd: snd}
	slideIn := shaders.NewSlideInShader(shaders.SlideCentrifugal, ghostplay.DurationShaderOptions{
		EntireFrame: true,
		Duration:    3 * time.Second,
		BgPx:        gameBgPx,
		Balance:     ghostplay.SigmoidBalance,
		AutoStart:   true,
	})
	s.BaseScene = ghostplay.NewScene("title", ghostplay.Dim{}, gameBgPx,
		ghostplay.NewCenteredImageSprite(logo.TrimBg(), ghostplay.CenterBoth, ghostplay.SpriteOptions{
			ID:      "logoSpr",
			Z:       logoZ,
			Shaders: []ghostplay.Shader{ghostplay.ShaderFunc(blink)},
		}),
		ghostplay.NewOffScreenSprite("", []ghostplay.Shader{
			slideIn, newStars(0, logoZ), newBorder(true, 5),
		}),
		newQuitSprite(),
		ghostplay.NewKeySprite(func(ghostplay.SceneObjectContext) { s.toggleAudio() }, ghostplay.KeyCtrlA),
		ghostplay.NewKeySprite(func(ctx ghostplay.SceneObjectContext) { ctx.SwitchScene("play") },
			ghostplay.KeySpace),
	)
	return s, nil
}

// blink replaces some of the '@' characters on the screen with '-' for one frame.
func blink(ctx ghostplay.SceneObjectContext, _ ghostplay.Rect, inCamera bool) {
	if !ctx.IsVisible() || !inCamera {
		return
	}
	canv, r := ctx.Canvas(), ctx.CameraFrame()
	for y := r.Y; y <= r.YMax(); y++ {
		for x := r.X; x <= r.XMax(); x++ {
			if !canv.Rect().Contains(x, y) {
				continue
			}
			if zpx := canv.ZPixel(x, y); zpx.Px.Char == '@' && ghostplay.RandFloat(0, 1) < 0.06 {
				canv.DrawPixel(zpx.Px.WithChar('-'), x, y, zpx.Z)
			}
		}
	}
}

// newStars returns the falling stars of the background, which move by dx columns on each frame. No
// star appears on pixels with the z-index skipZ.
func newStars(dx float32, skipZ int) *shaders.StarStreakShader {
	colors := sceneColors()
	return shaders.NewStarStreakShader(shaders.StarStreakOptions{
		EntireFrame: true,
		Bg:          origBlue,
		Streaks: []shaders.StarStreak{
			{Char: '.', Colors: colors, Ratio: 0.025, Steps: 30, DX: dx, DY: 0.2},
			{Char: ':', Colors: colors, Ratio: 0.015, Steps: 25, DX: dx, DY: 0.4},
			{Char: '|', Colors: colors, Ratio: 0.005, Steps: 50, DX: dx, DY: 0.8},
		},
		AutoStart: true,
		Skip:      func(zpx ghostplay.ZPixel, _, _ int) bool { return zpx.Z == skipZ },
	})
}

// newBorder returns a shader that darkens the edges.
func newBorder(entireFrame bool, width int) *shaders.BorderShader {
	return shaders.NewBorderShader(shaders.BorderOptions{
		EntireFrame: entireFrame,
		Width:       width,
		MixPerStep:  -0.03,
		AutoStart:   true,
	})
}

func (s *titleScene) OnActivate() {
	if s.snd.on {
		s.startMusic()
	}
}

func (s *titleScene) OnDeactivate() {
	if s.snd.on {
		s.stopMusic()
	}
}

func (s *titleScene) startMusic() { s.snd.titleBg.Loop(2 * time.Second) }
func (s *titleScene) stopMusic()  { s.snd.titleBg.Stop(2 * time.Second) }

func (s *titleScene) toggleAudio() {
	s.snd.on = !s.snd.on
	if s.snd.on {
		s.startMusic()
	} else {
		s.stopMusic()
	}
}
