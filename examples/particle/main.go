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
// Command particle shows a particle effect: the explosion of a bomb, with a sound. Run it in a
// terminal of at least 100x40, press Space for the explosion and Q to exit:
//
//	go run ./examples/particle
package main

import (
	"embed"
	"fmt"
	"os"
	"slices"
	"time"

	"github.com/nivanov/ghostplay"
	"github.com/nivanov/ghostplay/prefabs/particles"
	"github.com/nivanov/ghostplay/prefabs/scenes"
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

//go:embed sounds/*.wav
var sounds embed.FS

var bombLines = []string{
	" )",
	" (",
	".-`-.",
	":   :",
	":TNT:",
	":___:",
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "particle:", err)
		os.Exit(1)
	}
}

func run() error {
	eng, err := ghostplay.NewEngine(ghostplay.NewGameInfo("Particle Example"))
	if err != nil {
		return err
	}
	defer eng.Close()

	boom, err := ghostplay.LoadSound(sounds, "sounds/boom.wav")
	if err != nil {
		return err
	}

	const w, h = 100, 40
	dim := ghostplay.MustDim(w, h)
	bgPx := ghostplay.NewPixelBg('.', ghostplay.ColorGray2, ghostplay.ColorGray1)
	colors := slices.Concat(ghostplay.ColorsX11Reds, ghostplay.ColorsX11Oranges, ghostplay.ColorsX11Cyans)

	bomb := ghostplay.ImageFromLines(bombLines, func(ch rune, _, _ int) ghostplay.Pixel {
		return ghostplay.NewPixel(ch, ghostplay.ColorGreenYellow)
	}).TrimBg()
	bombX, bombY := (w-bomb.Width())/2, (h-bomb.Height())/2

	// The particles start in the center of the bomb. They are confetti made of random symbols.
	emitter := particles.NewConfettiEmitter(
		func() (int, int) { return bombX + bomb.Width()/2, bombY + bomb.Height()/2 },
		21,
		particles.ConfettiOptions{
			MaxAge: 15,
			Colors: colors,
			BgFg:   ghostplay.ColorGray1,
			Char:   func(int) rune { return ghostplay.RandSymbol() },
			Z:      1,
		},
	)
	// The emitter is paused until Space is pressed.
	kaboom := ghostplay.NewParticleSprite([]ghostplay.ParticleEmitter{emitter}, ghostplay.ParticleSpriteOptions{
		ID:      "kaboom",
		OnStart: func(ghostplay.SceneObjectContext) { boom.Play(0) },
		OnEnd:   func(ghostplay.SceneObjectContext) { boom.Stop(time.Second) },
	})

	c1, c2 := ghostplay.ColorLightGreen, ghostplay.ColorOrange1
	help := ghostplay.ImageFromPixels(slices.Concat(
		ghostplay.StyledString("[SPACE]", c1), ghostplay.StyledString(" Kaboom!    ", c2),
		ghostplay.StyledString("[Q]", c1), ghostplay.StyledString(" Quit    ", c2),
		ghostplay.StyledString("[CTRL-Q]", c1), ghostplay.StyledString(" FPS Overlay", c2),
	)).TrimBg()

	fadeIn := shaders.NewFadeInShader(ghostplay.DurationShaderOptions{
		EntireFrame: true,
		Duration:    1500 * time.Millisecond,
		BgPx:        bgPx,
		AutoStart:   true,
	})
	return eng.StartGame(
		scenes.NewFadeShimmerLogoScene("logo", scenes.FadeShimmerLogoOptions{
			Dim:       dim,
			BgPx:      bgPx,
			Colors:    colors,
			NextScene: "scene",
		}),
		ghostplay.NewScene("scene", dim, bgPx,
			kaboom,
			ghostplay.NewKeySprite(func(ghostplay.SceneObjectContext) {
				kaboom.Reset()
				kaboom.Resume()
			}, ghostplay.KeySpace),
			ghostplay.NewImageSprite(bomb, ghostplay.SpriteOptions{ID: "bomb", X: bombX, Y: bombY}),
			ghostplay.NewImageSprite(help, ghostplay.SpriteOptions{X: (w - help.Width()) / 2, Y: h - 4}),
			ghostplay.NewOffScreenSprite("", []ghostplay.Shader{fadeIn}), // Only for the shader.
			ghostplay.NewKeySprite(
				ghostplay.SceneObjectContext.ExitGame, ghostplay.KeyLoQ, ghostplay.KeyUpQ, ghostplay.KeyCtrlC,
			),
		),
	)
}
