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

	gp "github.com/nivanov/ghostplay"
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
	eng, err := gp.NewEngine(gp.NewGameInfo("Particle Example"))
	if err != nil {
		return err
	}
	defer eng.Close()

	boom, err := gp.LoadSound(sounds, "sounds/boom.wav")
	if err != nil {
		return err
	}

	const w, h = 100, 40
	dim := gp.MustDim(w, h)
	bgPx := gp.NewPixelBg('.', gp.ColorGray2, gp.ColorGray1)
	colors := slices.Concat(gp.ColorsX11Reds, gp.ColorsX11Oranges, gp.ColorsX11Cyans)

	bomb := gp.ImageFromLines(bombLines, func(ch rune, _, _ int) gp.Pixel {
		return gp.NewPixel(ch, gp.ColorGreenYellow)
	}).TrimBg()
	bombX, bombY := (w-bomb.Width())/2, (h-bomb.Height())/2

	// The particles start in the center of the bomb. They are confetti made of random symbols.
	emitter := particles.NewConfettiEmitter(
		func() (int, int) { return bombX + bomb.Width()/2, bombY + bomb.Height()/2 },
		21,
		particles.ConfettiOptions{
			MaxAge: 15,
			Colors: colors,
			BgFg:   gp.ColorGray1,
			Char:   func(int) rune { return gp.RandSymbol() },
			Z:      1,
		},
	)
	// The emitter is paused until Space is pressed.
	kaboom := gp.NewParticleSprite([]gp.ParticleEmitter{emitter}, gp.ParticleSpriteOptions{
		ID:      "kaboom",
		OnStart: func(gp.SceneObjectContext) { boom.Play(0) },
		OnEnd:   func(gp.SceneObjectContext) { boom.Stop(time.Second) },
	})

	c1, c2 := gp.ColorLightGreen, gp.ColorOrange1
	help := gp.ImageFromPixels(slices.Concat(
		gp.StyledString("[SPACE]", c1), gp.StyledString(" Kaboom!    ", c2),
		gp.StyledString("[Q]", c1), gp.StyledString(" Quit    ", c2),
		gp.StyledString("[CTRL-Q]", c1), gp.StyledString(" FPS Overlay", c2),
	)).TrimBg()

	fadeIn := shaders.NewFadeInShader(gp.DurationShaderOptions{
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
		gp.NewScene("scene", dim, bgPx,
			kaboom,
			gp.NewKeySprite(func(gp.SceneObjectContext) {
				kaboom.Reset()
				kaboom.Resume()
			}, gp.KeySpace),
			gp.NewImageSprite(bomb, gp.SpriteOptions{ID: "bomb", X: bombX, Y: bombY}),
			gp.NewImageSprite(help, gp.SpriteOptions{X: (w - help.Width()) / 2, Y: h - 4}),
			gp.NewOffScreenSprite("", []gp.Shader{fadeIn}), // Only for the shader.
			gp.NewKeySprite(
				gp.SceneObjectContext.ExitGame, gp.KeyLoQ, gp.KeyUpQ, gp.KeyCtrlC,
			),
		),
	)
}
